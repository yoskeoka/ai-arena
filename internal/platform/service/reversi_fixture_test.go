package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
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

func fixtureCompact(t *testing.T, raw []byte) []byte {
	var b bytes.Buffer
	fixtureCheck(t, json.Compact(&b, raw))
	return b.Bytes()
}
