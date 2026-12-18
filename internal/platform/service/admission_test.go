package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yoskeoka/ai-arena/internal/platform/contract"
	"github.com/yoskeoka/ai-arena/internal/platform/game"
	"github.com/yoskeoka/ai-arena/internal/platform/gamemaster"
	"github.com/yoskeoka/ai-arena/internal/platform/match"
	"github.com/yoskeoka/ai-arena/internal/platform/registry"
)

func TestDefaultAdmissionValidatorUsesExactGameArtifact(t *testing.T) {
	reg := newAdmissionTestRegistry(t, registry.DescriptorRecord{
		RegistryKey: registry.RegistryKey{GameID: "admitted-game", GameVersionMajor: 2},
		GameID:      "admitted-game",
		GameVersion: "2.1.0",
		ArtifactID:  "sha256:game",
		BuildMode:   registry.BuildModeInProcess,
		BuilderID:   "test-builder",
		BuildConstraints: registry.BuildConstraints{
			SupportedRulesets: []string{"regular"},
		},
	})
	dryRun := &recordingDryRunChecker{}
	validator, err := NewDefaultAdmissionValidator(reg, dryRun)
	if err != nil {
		t.Fatalf("NewDefaultAdmissionValidator: %v", err)
	}

	if err := validator.Validate(context.Background(), admissionTestSubmission("sha256:game")); err != nil {
		t.Fatalf("Validate(valid): %v", err)
	}
	if dryRun.calls != 1 {
		t.Fatalf("dry-run calls = %d, want 1", dryRun.calls)
	}
}

func TestDefaultAdmissionValidatorRejectsArtifactMismatchBeforeQueue(t *testing.T) {
	reg := newAdmissionTestRegistry(t, registry.DescriptorRecord{
		RegistryKey: registry.RegistryKey{GameID: "admitted-game", GameVersionMajor: 2},
		GameID:      "admitted-game",
		GameVersion: "2.1.0",
		ArtifactID:  "sha256:game",
		BuildMode:   registry.BuildModeInProcess,
		BuilderID:   "test-builder",
		BuildConstraints: registry.BuildConstraints{
			SupportedRulesets: []string{"regular"},
		},
	})
	dryRun := &recordingDryRunChecker{}
	validator, err := NewDefaultAdmissionValidator(reg, dryRun)
	if err != nil {
		t.Fatalf("NewDefaultAdmissionValidator: %v", err)
	}
	queue := NewInMemoryQueueStore()
	commands, err := NewCommandService(queue, validator)
	if err != nil {
		t.Fatalf("NewCommandService: %v", err)
	}

	cases := []struct {
		name    string
		mutate  func(*MatchSubmission)
		message string
	}{
		{
			name:    "unknown artifact does not fall back to version lookup",
			mutate:  func(submission *MatchSubmission) { submission.GameArtifactID = "sha256:missing" },
			message: `registry: unsupported artifact "sha256:missing"`,
		},
		{
			name:    "game id mismatch",
			mutate:  func(submission *MatchSubmission) { submission.Game.GameID = "other-game" },
			message: "does not match game",
		},
		{
			name:    "exact version mismatch",
			mutate:  func(submission *MatchSubmission) { submission.Game.GameVersion = "2.2.0" },
			message: "does not match game",
		},
		{
			name:    "ruleset mismatch",
			mutate:  func(submission *MatchSubmission) { submission.Game.RulesetVersion = "blitz" },
			message: "is not supported",
		},
	}
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			submission := admissionTestSubmission("sha256:game")
			submission.RunID = fmt.Sprintf("run-rejected-%d", index)
			tc.mutate(&submission)
			if _, err := commands.Submit(context.Background(), submission); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("Submit() error = %v, want message containing %q", err, tc.message)
			}
			records, err := queue.List(context.Background())
			if err != nil {
				t.Fatalf("queue.List(): %v", err)
			}
			if len(records) != 0 {
				t.Fatalf("queue records = %+v, want no record", records)
			}
		})
	}
	if dryRun.calls != 0 {
		t.Fatalf("dry-run calls = %d, want 0 for rejected submissions", dryRun.calls)
	}
}

type recordingDryRunChecker struct{ calls int }

func (c *recordingDryRunChecker) Check(context.Context, MatchSubmission) error {
	c.calls++
	return nil
}

func admissionTestSubmission(artifactID string) MatchSubmission {
	return MatchSubmission{
		RunID:          "run-admission",
		MatchID:        "match-admission",
		GameArtifactID: artifactID,
		Game: contract.GameMetadata{
			GameID:         "admitted-game",
			GameVersion:    "2.1.0",
			RulesetVersion: "regular",
		},
		Players:      []SubmittedPlayer{{PlayerID: "p1", ArtifactRef: "local-ai"}},
		OutputDir:    "matches",
		AttemptCount: 1,
		RunKind:      RunKindInitial,
	}
}

func newAdmissionTestRegistry(t *testing.T, records ...registry.DescriptorRecord) *registry.Registry {
	t.Helper()
	store, err := registry.NewInMemoryStore(records...)
	if err != nil {
		t.Fatalf("NewInMemoryStore: %v", err)
	}
	resolver, err := registry.NewStaticResolver(map[string]registry.DescriptorBuilder{
		"test-builder": {
			BuildMode: registry.BuildModeInProcess,
			BuildConstraints: registry.BuildConstraints{
				SupportedRulesets: []string{"regular"},
			},
			BuildSession: func(registry.BuildSpec) (gamemaster.Session, error) { return nil, nil },
			BuildSessionFromSnapshot: func(registry.BuildSpec, game.Snapshot) (gamemaster.Session, error) {
				return nil, nil
			},
			SnapshotFromHistory: func(registry.BuildSpec, []match.Event, int) (game.Snapshot, error) {
				return game.Snapshot{}, nil
			},
		},
	})
	if err != nil {
		t.Fatalf("NewStaticResolver: %v", err)
	}
	reg, err := registry.New(store, resolver)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return reg
}

type admissionDescriptorSource struct {
	*registry.InMemoryStore
	artifactReads int
}

func (s *admissionDescriptorSource) LookupArtifact(ctx context.Context, artifactID string) (registry.DescriptorRecord, error) {
	s.artifactReads++
	return s.InMemoryStore.LookupArtifact(ctx, artifactID)
}

func (s *admissionDescriptorSource) Register(_ context.Context, record registry.DescriptorRecord) error {
	return s.InMemoryStore.Register(record)
}

type failingGameMaterializer struct {
	calls int
	err   error
}

func (m *failingGameMaterializer) Materialize(context.Context, string, string) (string, error) {
	m.calls++
	return "", m.err
}

func TestAdmissionCacheInvalidatesAfterSessionMaterializationFailure(t *testing.T) {
	ctx := context.Background()
	const artifactID = "sha256:admitted-game"
	record := registry.DescriptorRecord{
		RegistryKey: registry.RegistryKey{GameID: "admitted-game", GameVersionMajor: 2},
		GameID:      "admitted-game", GameVersion: "2.1.0", ArtifactID: artifactID,
		BuildMode: registry.BuildModeWASMWASI, BuilderID: "artifact/" + artifactID,
		BuildConstraints: registry.BuildConstraints{SupportedRulesets: []string{"regular"}},
	}
	store, err := registry.NewInMemoryStore(record)
	if err != nil {
		t.Fatal(err)
	}
	source := &admissionDescriptorSource{InMemoryStore: store}
	materializer := &failingGameMaterializer{err: errors.New("storage failure")}
	reg, err := registry.NewWASIOverlay(materializer, registry.NewCachedDescriptorStore(source, 1, nil))
	if err != nil {
		t.Fatal(err)
	}
	validator, err := NewDefaultAdmissionValidator(reg, &recordingDryRunChecker{})
	if err != nil {
		t.Fatal(err)
	}
	submission := admissionTestSubmission(artifactID)
	if err := validator.Validate(ctx, submission); err != nil {
		t.Fatal(err)
	}
	descriptor, err := reg.LookupArtifact(ctx, artifactID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = descriptor.BuildSession(registry.BuildSpec{Context: ctx, GameVersion: record.GameVersion, Ruleset: "regular"})
	var unavailable *registry.ArtifactUnavailableError
	if !errors.As(err, &unavailable) || !errors.Is(err, materializer.err) {
		t.Fatalf("BuildSession returned %v, want typed unavailability with storage cause", err)
	}
	if materializer.calls != 1 || source.artifactReads != 1 {
		t.Fatalf("failed build should not retry: materializations = %d, durable reads = %d", materializer.calls, source.artifactReads)
	}
	if err := validator.Validate(ctx, submission); err != nil {
		t.Fatal(err)
	}
	if source.artifactReads != 2 {
		t.Fatalf("durable reads after failure = %d, want 2", source.artifactReads)
	}
}

func writeWASMSidecar(t *testing.T, entry, module string) {
	t.Helper()
	data := fmt.Appendf(nil, `{"ai_id":"fixture","protocol":{"game_id":"janken","game_version":"2.1.0","ruleset_version":"regular"},"runtime":{"kind":"wasm-wasi","module":%q}}`, module)
	if err := os.WriteFile(entry+".arena.json", data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRegistrationAndAdmissionConstrainLocalArtifacts(t *testing.T) {
	ctx := context.Background()
	base, outside := t.TempDir(), t.TempDir()
	for _, path := range []string{filepath.Join(base, "module.wasm"), filepath.Join(base, "fallback"), filepath.Join(outside, "outside.wasm")} {
		if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeWASMSidecar(t, filepath.Join(base, "bot"), "module.wasm")
	writeWASMSidecar(t, filepath.Join(base, "bad-runtime"), filepath.Join(outside, "outside.wasm"))
	writeWASMSidecar(t, filepath.Join(outside, "other"), "outside.wasm")
	if err := os.Symlink(filepath.Join(outside, "other.arena.json"), filepath.Join(base, "bad-sidecar.arena.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "outside.wasm"), filepath.Join(base, "bad-entry")); err != nil {
		t.Fatal(err)
	}
	absolute := filepath.Join(base, "bot")
	checker, err := NewLocalDryRunChecker(base)
	if err != nil {
		t.Fatal(err)
	}
	registration, err := NewGeneralSubmissionService(base, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	game, err := registration.RegisterGame(ctx, GameRegistrationRequest{Game: testSubmission(absolute).Game})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		ref  string
		want bool
	}{
		{"relative sidecar", "bot", true},
		{"absolute sidecar", absolute, true},
		{"file URL", (&url.URL{Scheme: "file", Host: "localhost", Path: absolute}).String(), true},
		{"no sidecar fallback", "fallback", true},
		{"outside path", filepath.Join(outside, "outside.wasm"), false},
		{"outside sidecar", "bad-sidecar", false},
		{"outside runtime", "bad-runtime", false},
		{"outside entry", "bad-entry", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checker.Check(ctx, testSubmission(tc.ref)); (err == nil) != tc.want {
				t.Errorf("admission: %v", err)
			}
			_, err := registration.RegisterAI(ctx, AISubmissionRequest{GameRegistrationID: game.RegistrationID, ArtifactRef: tc.ref})
			if (err == nil) != tc.want {
				t.Errorf("registration: %v", err)
			}
		})
	}
}

func TestGoRunChecksEveryLocalSourceFile(t *testing.T) {
	base, outside := t.TempDir(), t.TempDir()
	outsideFile := filepath.Join(outside, "outside.go")
	for _, name := range []string{filepath.Join(base, "main.go"), filepath.Join(base, "helper.go"), outsideFile} {
		if err := os.WriteFile(name, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outsideFile, filepath.Join(base, "linked.go")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, tc := range []struct {
		name string
		args []string
		ok   bool
	}{
		{"in-root sources", []string{"-tags", "fixture", "main.go", "helper.go"}, true},
		{"extra source outside root", []string{"main.go", outsideFile}, false},
		{"extra source links outside", []string{"main.go", "linked.go"}, false},
		{"application arguments", []string{"main.go", "--input", outsideFile}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			command := append([]string{"go", "run"}, tc.args...)
			if err := ensureCommandStartable(root, command); (err == nil) != tc.ok {
				t.Errorf("ensureCommandStartable(%q) = %v, want success %t", command, err, tc.ok)
			}
		})
	}
}
