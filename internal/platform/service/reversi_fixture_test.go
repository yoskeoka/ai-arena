package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yoskeoka/ai-arena/internal/platform/game"
	"github.com/yoskeoka/ai-arena/internal/platform/match"
)

func fixtureCheck(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fixtureGET(t *testing.T, q QueueStore, s PublicStateStore, id string) func(string) []byte {
	queries, err := NewPublicQueryService(q, s, NewDefaultArtifactReader(nil))
	fixtureCheck(t, err)
	api, err := NewPublicAPI(queries)
	fixtureCheck(t, err)
	return func(path string) []byte {
		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1-alpha/public/matches/"+id+path, nil)
		req.Header.Set("Origin", "https://viewer.example")
		api.Handler().ServeHTTP(w, req)
		if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		return w.Body.Bytes()
	}
}

func fixtureDecode[T any](t *testing.T, b []byte) T {
	var v T
	fixtureCheck(t, json.Unmarshal(b, &v))
	return v
}

func fixtureQueue(t *testing.T, d PublicMatchDetail, s PublicStateResponse, r PublicReplayResponse) (func(string) []byte, string) {
	ctx := context.Background()
	sub := publicTestSubmission(d.SelectedRunID, d.MatchID)
	sub.OutputDir = t.TempDir()
	sub.Game = d.Game
	sub.Players = []SubmittedPlayer{
		{PlayerID: "p1", BotName: "Reference 1", AISubmissionID: "ai-1", ArtifactRef: "test"},
		{PlayerID: "p2", BotName: "Reference 2", AISubmissionID: "ai-2", ArtifactRef: "test"},
	}
	q := NewInMemoryQueueStore()
	record := QueueRecord{Submission: sub}
	states := NewInMemoryPublicStateStore()
	for range s.StateVersion {
		_, err := states.Publish(ctx, sub.MatchID, sub.RunID, game.ExportedSnapshot{Turn: s.Turn, PublicState: s.PublicState})
		fixtureCheck(t, err)
	}
	terminal, err := (LocalTerminalPersister{}).Persist(ctx, sub, ExecutionResult{Record: match.Record{
		MatchID: sub.MatchID, Game: sub.Game, PublicReplay: &game.PublicReplay{Format: r.Format, Version: r.Version, Payload: r.Payload},
	}})
	fixtureCheck(t, err)
	record.State = StateCompleted
	record.CompletedAt = d.CompletedAt
	record.Terminal = &terminal
	q.records[sub.RunID] = record
	q.all = []string{sub.RunID}
	return fixtureGET(t, q, states, sub.MatchID), terminal.PublicReplayPath
}

func fixtureJSONEqual(t *testing.T, a, b []byte) bool {
	return reflect.DeepEqual(fixtureDecode[any](t, a), fixtureDecode[any](t, b))
}

func checkStoredReplay(t *testing.T, path string, input []byte, meta PublicReplayMetadata) {
	t.Helper()
	stored, err := os.ReadFile(path)
	fixtureCheck(t, err)
	if len(input) == 0 || !bytes.Equal(stored, input) || meta.SizeBytes != int64(len(input)) || meta.Digest != replayDigest(input) {
		t.Fatal("stored replay or metadata differs from persister input")
	}
}

func TestReversiPublicFixture(t *testing.T) {
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(repoRoot(t), "fixtures/public/reversi/v1", name))
		fixtureCheck(t, err)
		return b
	}
	manifest := read("manifest.json")
	if replayDigest(manifest) != "1bdd151ced023720527fcf55a6f970ee080d072f36cc98530e1ee2f9b07f076f" {
		t.Fatal("immutable v1 manifest changed")
	}
	type provenance struct {
		Hashes map[string]string `json:"sha256"`
		Match  string            `json:"match_id"`
		Run    string            `json:"selected_run_id"`
	}
	m := fixtureDecode[provenance](t, manifest)
	detail, state, replay := read("detail.json"), read("state.json"), read("replay.json")
	d := fixtureDecode[PublicMatchDetail](t, detail)
	s := fixtureDecode[PublicStateResponse](t, state)
	r := fixtureDecode[PublicReplayResponse](t, replay)
	if d.MatchID != m.Match || d.SelectedRunID != m.Run || d.LifecycleState != StateCompleted || d.CompletedAt == nil || s.StateVersion != 62 || s.Turn != 62 || s.Availability != "available" || s.RetryAfterMS != 0 {
		t.Fatal("unexpected match or terminal state")
	}
	meta := d.Replay
	if meta.Availability != "available" || r.Availability != "available" || meta.Format != r.Format || meta.Version != r.Version {
		t.Fatal("inconsistent replay metadata")
	}
	// The offline persister receives the fixture's JSON value with its own formatting.
	// Only the capture test has the original game bytes.
	get, path := fixtureQueue(t, d, s, r)
	liveDetail := get("")
	checkStoredReplay(t, path, r.Payload, fixtureDecode[PublicMatchDetail](t, liveDetail).Replay)
	expected := fixtureDecode[map[string]any](t, detail)
	metadata := expected["replay"].(map[string]any)
	metadata["size_bytes"] = len(r.Payload)
	metadata["digest"] = replayDigest(r.Payload)
	expectedDetail, err := json.Marshal(expected)
	fixtureCheck(t, err)
	validFile := func(name string, b []byte) bool { return replayDigest(b) == m.Hashes[name] }
	if !validFile("detail.json", detail) || !validFile("state.json", state) || !validFile("replay.json", replay) {
		t.Fatal("fixture checksum mismatch")
	}
	if !fixtureJSONEqual(t, expectedDetail, liveDetail) || !fixtureJSONEqual(t, state, get("/state")) || !fixtureJSONEqual(t, replay, get("/replay")) {
		t.Fatal("anonymous HTTP differs from v1")
	}
	if !fixtureJSONEqual(t, []byte(`{"a":1, "b":2}`), []byte(`{ "b": 2,"a":1 }`)) {
		t.Fatal("formatting affected JSON comparison")
	}
	other := bytes.Replace(state, []byte(m.Run), []byte("another-run"), 1)
	private := bytes.Replace(detail, []byte("{"), []byte(`{"output_dir":"private",`), 1)
	if fixtureJSONEqual(t, state, other) || fixtureJSONEqual(t, detail, private) || validFile("state.json", detail) {
		t.Fatal("accepted mixed run, private field or substituted file")
	}
	unavailable := func() {
		if fixtureDecode[PublicMatchDetail](t, get("")).Replay.Availability != "replay_unavailable" || fixtureDecode[PublicReplayResponse](t, get("/replay")).Availability != "replay_unavailable" {
			t.Fatal("invalid replay still available")
		}
	}
	corrupt := bytes.Clone(r.Payload)
	corrupt[2] ^= 1
	fixtureCheck(t, os.WriteFile(path, corrupt, 0600))
	unavailable()
	fixtureCheck(t, os.Remove(path))
	unavailable()
}
