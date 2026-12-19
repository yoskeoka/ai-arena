//go:build reversicapture

package service

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yoskeoka/ai-arena/internal/platform/game"
	"github.com/yoskeoka/ai-arena/internal/platform/registry"
)

type captureStore struct {
	*InMemoryPublicStateStore
	last game.ExportedSnapshot
}

func (s *captureStore) Publish(ctx context.Context, m, r string, x game.ExportedSnapshot) (PublicState, error) {
	s.last = cloneExportedSnapshot(x)
	return s.InMemoryPublicStateStore.Publish(ctx, m, r, x)
}

type captureTerminal struct{ payload []byte }

func (c *captureTerminal) Persist(ctx context.Context, sub MatchSubmission, res ExecutionResult) (TerminalArtifacts, error) {
	if p := res.Record.PublicReplay; p != nil {
		c.payload = bytes.Clone(p.Payload)
	}
	return (LocalTerminalPersister{}).Persist(ctx, sub, res)
}
func TestCaptureReversi(t *testing.T) {
	dir := os.Getenv("CAPTURE_DIR")
	if dir == "" {
		t.Fatal("use make capture-reversi-fixture")
	}
	bundles := newFilesystemTestBundleStore(t)
	gameBytes, err := os.ReadFile(filepath.Join(dir, "game.zip"))
	fixtureCheck(t, err)
	aiBytes, err := os.ReadFile(filepath.Join(dir, "ai.zip"))
	fixtureCheck(t, err)
	ctx := context.Background()
	reg, err := registry.NewWASIOverlay(bundles)
	if err != nil {
		t.Fatal(err)
	}
	admission, err := NewArtifactAdmissionService(bundles, reg)
	if err != nil {
		t.Fatal(err)
	}
	gameRelease, err := admission.RegisterGameBundle(ctx, gameBytes)
	fixtureCheck(t, err)
	general, err := NewGeneralSubmissionService(repoRoot(t), reg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	general.WithBundleStore(bundles)
	game, err := general.RegisterGame(ctx, GameRegistrationRequest{ArtifactID: gameRelease.ArtifactID, RulesetVersion: "standard"})
	if err != nil {
		t.Fatalf("RegisterGame() error = %v", err)
	}
	ai1, err := general.RegisterAIBundle(ctx, AISubmissionRequest{AISubmissionID: "ai-1", GameRegistrationID: game.RegistrationID, DisplayName: "Reference 1"}, aiBytes)
	if err != nil {
		t.Fatalf("RegisterAIBundle(ai1) error = %v", err)
	}
	ai2, err := general.RegisterAIBundle(ctx, AISubmissionRequest{AISubmissionID: "ai-2", GameRegistrationID: game.RegistrationID, DisplayName: "Reference 2"}, aiBytes)
	if err != nil {
		t.Fatalf("RegisterAIBundle(ai2) error = %v", err)
	}
	queue := NewInMemoryQueueStore()
	dryRun, err := NewLocalDryRunChecker(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	dryRun.WithBundleStore(bundles)
	validator, err := NewDefaultAdmissionValidator(reg, dryRun)
	if err != nil {
		t.Fatal(err)
	}
	commands, err := NewCommandService(queue, validator)
	if err != nil {
		t.Fatal(err)
	}
	requests, err := NewMatchRequestService(general, commands, queue, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, queued, err := requests.Create(ctx, MatchRequestCreateRequest{
		RequestID:          "request-1",
		GameRegistrationID: game.RegistrationID,
		MatchID:            "reversi-standard",
		OutputDir:          t.TempDir(),
		Participants: []MatchRequestParticipant{
			{PlayerID: "p1", AISubmissionID: ai1.AISubmissionID},
			{PlayerID: "p2", AISubmissionID: ai2.AISubmissionID},
		},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	invoker, err := NewLocalRunnerInvoker(repoRoot(t), reg, 0)
	fixtureCheck(t, err)
	states := &captureStore{InMemoryPublicStateStore: NewInMemoryPublicStateStore()}
	terminal := &captureTerminal{}
	invoker.WithBundleStore(bundles)
	invoker.WithPublicStateStore(states)
	worker, err := NewWorker(queue, invoker, terminal)
	fixtureCheck(t, err)
	done, err := worker.ProcessNext(ctx, "worker")
	fixtureCheck(t, err)
	if done.State != StateCompleted {
		t.Fatalf("run failed: %+v", done.Terminal)
	}
	sub := queued.Submission
	get := fixtureGET(t, queue, states, sub.MatchID)
	detail, state, replay := get(""), get("/state"), get("/replay")
	d := fixtureDecode[PublicMatchDetail](t, detail)
	s := fixtureDecode[PublicStateResponse](t, state)
	r := fixtureDecode[PublicReplayResponse](t, replay)
	checkStoredReplay(t, done.Terminal.PublicReplayPath, terminal.payload, d.Replay)
	if !fixtureJSONEqual(t, detail, get("")) || d.MatchID != sub.MatchID || s.MatchID != sub.MatchID || d.SelectedRunID != sub.RunID || s.SelectedRunID != sub.RunID ||
		d.Replay.Format != r.Format || d.Replay.Version != r.Version || !fixtureJSONEqual(t, terminal.payload, r.Payload) || s.Turn != states.last.Turn || len(s.PublicState) == 0 || !fixtureJSONEqual(t, s.PublicState, states.last.PublicState) {
		t.Fatal("public response differs from captured run")
	}
	for name, b := range map[string][]byte{"detail": detail, "state": state, "replay": replay} {
		fixtureCheck(t, os.WriteFile(filepath.Join(dir, "public", name+".json"), b, 0600))
	}
}
