package registry

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"sync"

	"github.com/yoskeoka/ai-arena/internal/platform/catalog"
	"github.com/yoskeoka/ai-arena/internal/platform/game"
	"github.com/yoskeoka/ai-arena/internal/platform/gamemaster"
	"github.com/yoskeoka/ai-arena/internal/platform/match"
)

// BundleMaterializer supplies a worker-private WASM module for an immutable digest.
type BundleMaterializer interface {
	Materialize(context.Context, string, string) (string, error)
}

// ArtifactUnavailableError reports a failed artifact read from a cached descriptor.
type ArtifactUnavailableError struct {
	cause error
}

func (e *ArtifactUnavailableError) Error() string {
	return "registry: game artifact temporarily unavailable: " + e.cause.Error()
}
func (e *ArtifactUnavailableError) Unwrap() error { return e.cause }

// WASIResolver resolves admitted artifact-backed game releases.
type WASIResolver struct{ materializer BundleMaterializer }

// NewWASIResolver constructs a resolver that materializes admitted WASI game releases through the provided bundle materializer.
func NewWASIResolver(materializer BundleMaterializer) (*WASIResolver, error) {
	if materializer == nil {
		return nil, fmt.Errorf("registry: bundle materializer is required")
	}
	return &WASIResolver{materializer: materializer}, nil
}

// Resolve converts an admitted WASI descriptor into a game descriptor whose sessions use the immutable artifact and clean up private files on shutdown.
func (r *WASIResolver) Resolve(_ context.Context, record DescriptorRecord) (GameDescriptor, error) {
	if err := validateDescriptorRecord(record); err != nil {
		return GameDescriptor{}, err
	}
	if record.BuildMode != BuildModeWASMWASI || record.ArtifactID == "" || record.GameVersion == "" {
		return GameDescriptor{}, fmt.Errorf("registry: descriptor is not an admitted WASI artifact release")
	}
	build := func(spec BuildSpec, snapshot *game.Snapshot) (gamemaster.Session, error) {
		if spec.GameVersion != record.GameVersion {
			return nil, fmt.Errorf("registry: game version %q does not match artifact version %q", spec.GameVersion, record.GameVersion)
		}
		if spec.Ruleset == "" || !slices.Contains(record.BuildConstraints.SupportedRulesets, spec.Ruleset) {
			return nil, fmt.Errorf("registry: ruleset %q is not supported by artifact %q", spec.Ruleset, record.ArtifactID)
		}
		dir, err := os.MkdirTemp("", "ai-arena-game-")
		if err != nil {
			return nil, err
		}
		sessionCtx := spec.Context
		if sessionCtx == nil {
			sessionCtx = context.Background()
		}
		module, err := r.materializer.Materialize(sessionCtx, record.ArtifactID, dir)
		if err != nil {
			_ = os.RemoveAll(dir)
			if record.invalidateCachedArtifact != nil {
				record.invalidateCachedArtifact()
				slog.WarnContext(sessionCtx, "cached game artifact materialization failed", "artifact_id", record.ArtifactID)
				return nil, &ArtifactUnavailableError{cause: err}
			}
			return nil, err
		}
		session, err := gamemaster.StartWASMWASI(gamemaster.WASIConfig{Context: sessionCtx, ExpectedMetadata: catalog.GameMetadata{GameID: record.GameID, GameVersion: record.GameVersion, RulesetVersion: spec.Ruleset}, ModulePath: module, Dir: dir, Args: append([]string(nil), record.RuntimeArgs...), Players: append([]game.Player(nil), spec.Players...), RNGSeed: spec.RNGSeed, ResumeSnapshot: snapshot, MemoryLimitPages: record.MemoryLimitPages, StderrLimitBytes: 4096})
		if err != nil {
			_ = os.RemoveAll(dir)
			return nil, err
		}
		return &cleanupSession{Session: session, cleanup: func() { _ = os.RemoveAll(dir) }}, nil
	}
	return GameDescriptor{RegistryKey: record.RegistryKey, GameID: record.GameID, GameVersion: record.GameVersion, ArtifactID: record.ArtifactID, BuilderID: record.BuilderID, BuildMode: record.BuildMode, BuildConstraints: copyBuildConstraints(record.BuildConstraints), BuildSession: func(spec BuildSpec) (gamemaster.Session, error) { return build(spec, nil) }, BuildSessionFromSnapshot: func(spec BuildSpec, snapshot game.Snapshot) (gamemaster.Session, error) {
		return build(spec, &snapshot)
	}, SnapshotFromHistory: func(BuildSpec, []match.Event, int) (game.Snapshot, error) {
		return game.Snapshot{}, fmt.Errorf("registry: WASI replay reconstruction is not implemented")
	}}, nil
}

type cleanupSession struct {
	gamemaster.Session
	cleanup     func()
	cleanupOnce sync.Once
}

func (s *cleanupSession) Shutdown(ctx context.Context) error {
	err := s.Session.Shutdown(ctx)
	s.cleanupOnce.Do(func() {
		if s.cleanup != nil {
			s.cleanup()
		}
	})
	return err
}

// CurrentPublicReplay forwards the optional game-generated replay capability
// without interpreting its opaque payload.
func (s *cleanupSession) CurrentPublicReplay(ctx context.Context) (game.PublicReplay, error) {
	provider, ok := s.Session.(gamemaster.PublicReplaySession)
	if !ok {
		return game.PublicReplay{}, fmt.Errorf("game master public replay is unavailable")
	}
	return provider.CurrentPublicReplay(ctx)
}

// NewWASIOverlay preserves built-in descriptors as a fallback while adding a
// writable WASI artifact admission tier for the service process.
func NewWASIOverlay(materializer BundleMaterializer, primary ...RegistryStore) (*Registry, error) {
	wasi, err := NewWASIResolver(materializer)
	if err != nil {
		return nil, err
	}
	base, ok := defaultRegistry.store.(*InMemoryStore)
	if !ok {
		return nil, fmt.Errorf("registry: default store is not cloneable")
	}
	fallback, err := cloneInMemoryStore(base)
	if err != nil {
		return nil, err
	}
	var store RegistryStore = newTieredStore(fallback)
	if len(primary) > 1 {
		return nil, fmt.Errorf("registry: at most one external primary store is allowed")
	}
	if len(primary) == 1 {
		store, err = NewExternalPrimaryStore(primary[0], fallback)
		if err != nil {
			return nil, err
		}
	}
	return New(store, modeResolver{fallback: defaultRegistry.resolver, wasi: wasi})
}

type modeResolver struct {
	fallback DescriptorResolver
	wasi     DescriptorResolver
}

func (r modeResolver) Resolve(ctx context.Context, record DescriptorRecord) (GameDescriptor, error) {
	if record.BuildMode == BuildModeWASMWASI {
		return r.wasi.Resolve(ctx, record)
	}
	return r.fallback.Resolve(ctx, record)
}
