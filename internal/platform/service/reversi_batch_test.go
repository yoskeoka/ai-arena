package service

import (
	"context"
	"slices"
	"testing"

	"github.com/yoskeoka/ai-arena/internal/platform/contract"
)

func TestReversiBatchFixtures(t *testing.T) {
	batch := ReversiBatch{
		Version: 1, ScopeID: "reversi-v1-standard", Label: "round-one", GameArtifactID: "game-digest",
		Game: contract.GameMetadata{GameID: "reversi", GameVersion: "1.2.0", RulesetVersion: "standard"},
		Bots: []ReversiBatchBot{
			{"a", "A", "revision-a", "digest-a"}, {"b", "B", "revision-b", "digest-b"},
			{"c", "C", "revision-c", "digest-c"}, {"d", "D", "revision-d", "digest-d"},
		},
	}
	for _, test := range []struct{ bots, matches int }{{3, 6}, {4, 12}} {
		candidate := batch
		candidate.Bots = batch.Bots[:test.bots]
		candidate.Matches = reversiRoundRobin(candidate.Bots)
		if err := candidate.validate(); err != nil {
			t.Fatal(err)
		}
		if len(candidate.Matches) != test.matches {
			t.Fatalf("got %d matches, want %d", len(candidate.Matches), test.matches)
		}
		for _, a := range candidate.Bots {
			for _, b := range candidate.Bots {
				if a != b && !slices.Contains(candidate.Matches, ReversiBatchMatch{a.BotID, b.BotID}) {
					t.Fatalf("missing black %q vs white %q", a.BotID, b.BotID)
				}
			}
		}
	}
	batch.Matches = reversiRoundRobin(batch.Bots)
	id := batch.ID()
	batch.Label = "round-two"
	if id == batch.ID() {
		t.Fatal("a different execution label must change the ID")
	}
	batch.Matches[0] = batch.Matches[1]
	if err := batch.validate(); err == nil {
		t.Fatal("duplicate fixture was accepted")
	}
}

func TestReversiBatchRunComparisonIgnoresLifecycleAndOfficial(t *testing.T) {
	ctx := context.Background()
	queue := NewInMemoryQueueStore()
	requests := MatchRequestService{queue: queue}
	submission := MatchSubmission{RunID: "run", MatchID: "match", GameArtifactID: "digest", RunKind: RunKindInitial, AttemptCount: 1}
	_, err := queue.Enqueue(ctx, submission)
	if err != nil {
		t.Fatal(err)
	}
	record, err := queue.Claim(ctx, "worker")
	if err != nil {
		t.Fatal(err)
	}
	record.Submission.Official = true
	for _, state := range []LifecycleState{StateRunning, StatePersisting, StateCompleted} {
		record.State = state
		if err := queue.Update(ctx, record); err != nil {
			t.Fatal(err)
		}
	}
	if present, err := requests.checkReversiBatchRun(ctx, submission); err != nil || !present {
		t.Fatalf("completed official run differs from the original input: %v, %v", present, err)
	}
	submission.GameArtifactID = "changed"
	if _, err := requests.checkReversiBatchRun(ctx, submission); err == nil {
		t.Fatal("different game digest was accepted")
	}
}
