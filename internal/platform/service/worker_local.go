package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/yoskeoka/ai-arena/artifactbundle"
	"github.com/yoskeoka/ai-arena/internal/platform/artifacts"
	"github.com/yoskeoka/ai-arena/internal/platform/catalog"
	"github.com/yoskeoka/ai-arena/internal/platform/game"
	"github.com/yoskeoka/ai-arena/internal/platform/match"
	"github.com/yoskeoka/ai-arena/internal/platform/registry"
	"github.com/yoskeoka/ai-arena/internal/platform/runtime"
	"github.com/yoskeoka/ai-arena/internal/platform/session"
)

const defaultWorkerStderrLimitBytes = 4096

const maxPublicReplayBytes = 1 << 20

// LocalRunnerInvoker resolves local artifact refs and executes one runner invocation in-process.
type LocalRunnerInvoker struct {
	baseDir          string
	registry         *registry.Registry
	stderrLimitBytes int
	matchTimeout     time.Duration
	bundles          BundleStore
	publicStates     PublicStateStore
}

// WithBundleStore enables digest-only WASI player materialization.
func (i *LocalRunnerInvoker) WithBundleStore(bundles BundleStore) *LocalRunnerInvoker {
	i.bundles = bundles
	return i
}

// WithPublicStateStore publishes exported snapshots while a run is in flight.
func (i *LocalRunnerInvoker) WithPublicStateStore(states PublicStateStore) *LocalRunnerInvoker {
	i.publicStates = states
	return i
}

// NewLocalRunnerInvoker constructs the initial local file-backed runner invoker.
func NewLocalRunnerInvoker(baseDir string, reg *registry.Registry, matchTimeout time.Duration) (*LocalRunnerInvoker, error) {
	if baseDir == "" {
		return nil, fmt.Errorf("service: base_dir is required")
	}
	if reg == nil {
		reg = registry.Default()
	}
	return &LocalRunnerInvoker{
		baseDir:          baseDir,
		registry:         reg,
		stderrLimitBytes: defaultWorkerStderrLimitBytes,
		matchTimeout:     matchTimeout,
	}, nil
}

// Run builds one game session plus player sessions and executes a single match.
func (i *LocalRunnerInvoker) Run(ctx context.Context, req ExecutionRequest) (ExecutionResult, error) {
	submission := req.Submission
	runCtx := ctx
	cancel := func() {}
	if i.matchTimeout > 0 {
		runCtx, cancel = context.WithTimeout(ctx, i.matchTimeout)
	}
	defer cancel()

	var descriptor registry.GameDescriptor
	var err error
	if submission.GameArtifactID != "" {
		descriptor, err = i.registry.LookupArtifact(runCtx, submission.GameArtifactID)
	} else {
		descriptor, err = i.registry.LookupVersion(runCtx, submission.Game.GameID, submission.Game.GameVersion)
	}
	if err != nil {
		return ExecutionResult{}, err
	}

	players, sessions, err := i.loadPlayersAndSessions(runCtx, submission)
	if err != nil {
		return ExecutionResult{}, err
	}
	defer closeSessions(sessions)

	master, err := descriptor.BuildSession(registry.BuildSpec{
		Context:     runCtx,
		GameVersion: submission.Game.GameVersion,
		Ruleset:     submission.Game.RulesetVersion,
		Players:     clonePlayers(players),
	})
	if err != nil {
		return ExecutionResult{}, err
	}

	options := []match.RunnerOption{}
	if i.publicStates != nil {
		options = append(options, match.WithObserver(NewPublicStatePublisher(i.publicStates, submission.MatchID, submission.RunID)))
	}
	record, runErr := match.NewRunnerWithOptions(submission.MatchID, players, master, sessions, options...).Run(runCtx)
	record.GameArtifactID = descriptor.ArtifactID
	return ExecutionResult{
		Record:       record,
		PlayerStderr: snapshotPlayerStderr(sessions),
	}, runErr
}

func (i *LocalRunnerInvoker) loadPlayersAndSessions(ctx context.Context, submission MatchSubmission) ([]game.Player, map[string]match.PlayerSession, error) {
	meta := catalog.GameMetadata{
		GameID:         submission.Game.GameID,
		GameVersion:    submission.Game.GameVersion,
		RulesetVersion: submission.Game.RulesetVersion,
	}
	players := make([]game.Player, 0, len(submission.Players))
	sessions := make(map[string]match.PlayerSession, len(submission.Players))
	for _, submitted := range submission.Players {
		if submitted.ArtifactID != "" {
			if i.bundles == nil {
				closeSessions(sessions)
				return nil, nil, fmt.Errorf("service: %s artifact bundle store is not configured", submitted.PlayerID)
			}
			bundleBytes, err := i.bundles.Read(ctx, submitted.ArtifactID)
			if err != nil {
				closeSessions(sessions)
				return nil, nil, fmt.Errorf("service: %s bundle read failed: %w", submitted.PlayerID, err)
			}
			bundle, err := artifactbundle.Read(bundleBytes)
			if err != nil {
				closeSessions(sessions)
				return nil, nil, fmt.Errorf("service: %s bundle invalid: %w", submitted.PlayerID, err)
			}
			dir, err := os.MkdirTemp("", "ai-arena-ai-")
			if err != nil {
				closeSessions(sessions)
				return nil, nil, err
			}
			module, err := i.bundles.Materialize(ctx, submitted.ArtifactID, dir)
			if err != nil {
				_ = os.RemoveAll(dir)
				closeSessions(sessions)
				return nil, nil, fmt.Errorf("service: %s bundle materialize failed: %w", submitted.PlayerID, err)
			}
			cfg := runtime.Config{
				Kind:             runtime.KindWASMWASI,
				ModulePath:       module,
				Dir:              dir,
				Args:             append([]string(nil), bundle.Manifest.Runtime.Args...),
				MemoryLimitPages: bundle.Manifest.Runtime.MemoryLimitPages,
				StderrLimitBytes: i.stderrLimitBytes,
			}
			adapter, err := startMaterializedWASM(ctx, cfg)
			if err != nil {
				_ = os.RemoveAll(dir)
				closeSessions(sessions)
				return nil, nil, err
			}
			players = append(players, game.Player{PlayerID: submitted.PlayerID, AIID: submitted.ArtifactID})
			sessions[submitted.PlayerID] = &materializedPlayerSession{PlayerSession: session.New(adapter), dir: dir}
			continue
		}
		loaded, adapter, err := i.startLocalPlayer(ctx, meta, submitted.ArtifactRef)
		if err != nil {
			closeSessions(sessions)
			return nil, nil, fmt.Errorf("service: %s runtime start failed: %w", submitted.PlayerID, err)
		}
		players = append(players, game.Player{
			PlayerID: submitted.PlayerID,
			AIID:     loaded.AIID,
		})
		sessions[submitted.PlayerID] = session.New(adapter)
	}
	return players, sessions, nil
}

func startMaterializedWASM(ctx context.Context, cfg runtime.Config) (*runtime.Adapter, error) {
	root, err := openArtifactRoot(cfg.Dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	cfg.ModulePath, err = artifactRelativePath(root.Name(), cfg.ModulePath)
	if err != nil {
		return nil, err
	}
	return runtime.StartInRoot(ctx, cfg, root)
}

func (i *LocalRunnerInvoker) startLocalPlayer(ctx context.Context, meta catalog.GameMetadata, artifactRef string) (catalog.LoadedEntry, *runtime.Adapter, error) {
	root, err := openArtifactRoot(i.baseDir)
	if err != nil {
		return catalog.LoadedEntry{}, nil, err
	}
	defer root.Close()
	loaded, err := loadRegisteredArtifact(root, meta, artifactRef)
	if err != nil {
		return catalog.LoadedEntry{}, nil, err
	}
	cfg := loaded.Runtime
	cfg.Dir = root.Name()
	cfg.StderrLimitBytes = i.stderrLimitBytes
	if cfg.Kind == runtime.KindWASMWASI {
		adapter, err := runtime.StartInRoot(ctx, cfg, root)
		return loaded, adapter, err
	}
	adapter, err := runtime.Start(ctx, cfg)
	return loaded, adapter, err
}

type materializedPlayerSession struct {
	match.PlayerSession
	dir string
}

func (s *materializedPlayerSession) Close(ctx context.Context) error {
	closeErr := s.PlayerSession.Close(ctx)
	removeErr := os.RemoveAll(s.dir)
	if closeErr != nil {
		return closeErr
	}
	return removeErr
}

// LocalTerminalPersister writes standard artifacts plus per-player stderr logs under output_dir.
type LocalTerminalPersister struct{}

// Persist writes terminal artifacts under submission.output_dir/run_id.
func (LocalTerminalPersister) Persist(_ context.Context, submission MatchSubmission, result ExecutionResult) (TerminalArtifacts, error) {
	layout := artifacts.NewLayout(submission.OutputDir, submission.RunID)
	if err := artifacts.EnsureLayout(layout); err != nil {
		return TerminalArtifacts{}, err
	}
	if err := artifacts.WriteStandardArtifacts(layout, result.Record); err != nil {
		return TerminalArtifacts{}, err
	}
	if err := ensureStructuredLogFile(layout.StructuredLogPath); err != nil {
		return TerminalArtifacts{}, err
	}

	playerStderrPaths := make(map[string]string, len(result.Record.Players))
	for _, player := range result.Record.Players {
		stderr := result.PlayerStderr[player.PlayerID]
		path := filepath.Join(layout.MatchDir, player.PlayerID+"-stderr.log")
		if err := writePlayerStderr(path, stderr); err != nil {
			return TerminalArtifacts{}, err
		}
		playerStderrPaths[player.PlayerID] = path
	}

	terminal := TerminalArtifacts{
		MatchDir:          layout.MatchDir,
		RecordPath:        layout.RecordPath,
		ResultSummaryPath: layout.ResultSummaryPath,
		PlayerStderrPaths: playerStderrPaths,
	}
	if replay := result.Record.PublicReplay; replay != nil && len(replay.Payload) <= maxPublicReplayBytes {
		file, err := artifacts.CreateFileOutput(layout.PublicReplayPath)
		if err != nil {
			return TerminalArtifacts{}, err
		}
		if _, err := file.Write(replay.Payload); err != nil {
			_ = file.Close()
			return TerminalArtifacts{}, fmt.Errorf("write public replay artifact: %w", err)
		}
		if err := file.Close(); err != nil {
			return TerminalArtifacts{}, fmt.Errorf("close public replay artifact: %w", err)
		}
		digest := sha256.Sum256(replay.Payload)
		terminal.PublicReplayPath = layout.PublicReplayPath
		terminal.PublicReplayFormat = replay.Format
		terminal.PublicReplayVersion = replay.Version
		terminal.PublicReplaySize = int64(len(replay.Payload))
		terminal.PublicReplayDigest = hex.EncodeToString(digest[:])
	}
	return terminal, nil
}

func writePlayerStderr(path, stderr string) error {
	file, err := artifacts.CreateFileOutput(path)
	if err != nil {
		return fmt.Errorf("create stderr artifact %s: %w", path, err)
	}
	defer file.Close()
	if _, err := file.WriteString(stderr); err != nil {
		return fmt.Errorf("write stderr artifact %s: %w", path, err)
	}
	return nil
}

func ensureStructuredLogFile(path string) error {
	file, err := artifacts.CreateFileOutput(path)
	if err != nil {
		return fmt.Errorf("create structured log artifact %s: %w", path, err)
	}
	return file.Close()
}

func closeSessions(sessions map[string]match.PlayerSession) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	for _, sess := range sessions {
		_ = sess.Close(ctx)
	}
}

func clonePlayers(players []game.Player) []game.Player {
	return append([]game.Player(nil), players...)
}

func snapshotPlayerStderr(sessions map[string]match.PlayerSession) map[string]string {
	snapshots := make(map[string]string, len(sessions))
	for playerID, sess := range sessions {
		stderr := sess.StderrSnapshot()
		if stderr.Output == "" {
			continue
		}
		snapshots[playerID] = stderr.Output
	}
	return snapshots
}
