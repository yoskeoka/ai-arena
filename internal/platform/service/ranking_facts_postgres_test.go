package service

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yoskeoka/ai-arena/internal/platform/game"
)

func TestPostgresRankingFactLifecycle(t *testing.T) {
	ctx := context.Background()
	queue := newTestPostgresQueueStore(t, ctx, postgresTestDSN(t), true)
	dir := t.TempDir()
	snapshots, err := NewLocalRankingSnapshotStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	rankings, err := NewRankingService(snapshots, queue)
	if err != nil {
		t.Fatal(err)
	}
	commands, err := NewRunCommandService(&CommandService{}, queue, rankings)
	if err != nil {
		t.Fatal(err)
	}

	firstTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	secondTime := firstTime.Add(time.Hour)
	thirdTime := secondTime.Add(time.Hour)
	initial := processRankingFactRun(t, queue, rankings, dir, "initial", "match", RunKindInitial, 1, firstTime)
	candidate := processRankingFactRun(t, queue, rankings, dir, "rerun", "match", RunKindRerun, 2, secondTime)
	retry := processRankingFactRun(t, queue, rankings, dir, "retry", "another-match", RunKindRetry, 1, thirdTime)
	scope := rankingSubmissionScope(initial.Submission)

	assertRuns := func(from, until time.Time, want ...string) RankingSnapshot {
		t.Helper()
		snapshot, err := rankings.RecomputeFacts(ctx, scope, from, until)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(snapshot.AppliedRunIDs, want) || snapshot.CompletedMatches != len(want) {
			t.Fatalf("applied runs = %v, completed matches = %d, want %v", snapshot.AppliedRunIDs, snapshot.CompletedMatches, want)
		}
		return snapshot
	}
	assertRuns(firstTime, thirdTime, "initial")
	assertRuns(firstTime.Add(time.Nanosecond), thirdTime)
	assertRuns(firstTime, firstTime.Add(time.Nanosecond), "initial")
	assertRuns(secondTime, thirdTime)
	assertRuns(time.Time{}, time.Time{}, "initial", "retry")
	if _, err := rankings.RecomputeFacts(ctx, scope, thirdTime, secondTime); err == nil {
		t.Fatal("reversed ranking window was accepted")
	}

	if ok, err := queue.queries.HasRankingPlacements(ctx, candidate.Submission.RunID); err != nil || !ok {
		t.Fatalf("candidate facts present = %t, err = %v", ok, err)
	}
	// A candidate completed before the migration has no stored facts at promotion time.
	if err := queue.queries.DeleteRankingPlacements(ctx, candidate.Submission.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := commands.Promote(ctx, candidate.Submission.RunID); err != nil {
		t.Fatal(err)
	}
	assertRuns(firstTime, secondTime)
	updated := assertRuns(secondTime, thirdTime, "rerun")
	if updated.Entries[0].BotID != "bot-alpha" || updated.Entries[0].PlacementCounts[2] != 1 {
		t.Fatalf("corrected alpha ranking = %+v", updated.Entries[0])
	}
	assertRuns(time.Time{}, time.Time{}, "rerun", "retry")

	// Historical records can predate both the fact table and the completion timestamp.
	if err := queue.queries.DeleteRankingPlacements(ctx, retry.Submission.RunID); err != nil {
		t.Fatal(err)
	}
	if _, err := queue.pool.Exec(ctx, "UPDATE service_queue_records SET completed_at = NULL WHERE submission_id = $1", retry.Submission.RunID); err != nil {
		t.Fatal(err)
	}
	verification, err := rankings.VerifyFacts(ctx, scope)
	if err != nil || verification.Matches || !slices.Equal(verification.MismatchedRunIDs, []string{"retry"}) {
		t.Fatalf("missing-fact verification = %+v, err = %v", verification, err)
	}
	for range 2 {
		if count, err := rankings.BackfillFacts(ctx, scope); err != nil || count != 2 {
			t.Fatalf("backfill count = %d, err = %v, want 2", count, err)
		}
	}
	assertRuns(secondTime, thirdTime.Add(time.Hour), "rerun")
	allTime := assertRuns(time.Time{}, time.Time{}, "rerun", "retry")
	legacy, err := rankings.Recompute(ctx, scope)
	if err != nil || !rankingSnapshotsEqual(legacy, allTime) {
		t.Fatalf("artifact ranking differs from fact ranking: artifact = %+v, facts = %+v, err = %v", legacy, allTime, err)
	}
	verification, err = rankings.VerifyFacts(ctx, scope)
	if err != nil || !verification.Matches {
		t.Fatalf("backfilled verification = %+v, err = %v", verification, err)
	}

	if _, err := queue.pool.Exec(ctx, "UPDATE service_queue_records SET terminal_json = terminal_json - 'result_summary_path' WHERE submission_id = $1", retry.Submission.RunID); err != nil {
		t.Fatal(err)
	}
	assertRuns(time.Time{}, time.Time{}, "rerun", "retry")
	if _, err := rankings.VerifyFacts(ctx, scope); err == nil {
		t.Fatal("verification unexpectedly accepted a missing summary")
	}
}

func processRankingFactRun(t *testing.T, queue *PostgresQueueStore, rankings *RankingService, dir, runID, matchID string, kind RunKind, alphaPlace int, completedAt time.Time) QueueRecord {
	t.Helper()
	ctx := context.Background()
	submission := rankingTestSubmission(runID, matchID, []SubmittedPlayer{
		{PlayerID: "alpha", ArtifactRef: "artifact://alpha"},
		{PlayerID: "beta", ArtifactRef: "artifact://beta"},
	})
	submission.RunKind = kind
	submission.OutputDir = filepath.Join(dir, runID)
	if _, err := queue.Enqueue(ctx, submission); err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorker(queue, staticRunnerInvoker{result: ExecutionResult{
		Record: rankingTestRecord(submission, []game.Placement{
			{PlayerID: "alpha", Place: alphaPlace}, {PlayerID: "beta", Place: 3 - alphaPlace},
		}),
	}}, LocalTerminalPersister{}, rankings)
	if err != nil {
		t.Fatal(err)
	}
	record, err := worker.ProcessNext(ctx, "ranking-test-worker")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := queue.pool.Exec(ctx, "UPDATE service_queue_records SET completed_at = $1 WHERE submission_id = $2", completedAt, runID); err != nil {
		t.Fatal(err)
	}
	return record
}

func TestPostgresRankingFactWriteRollsBackCompletion(t *testing.T) {
	ctx := context.Background()
	queue := newTestPostgresQueueStore(t, ctx, postgresTestDSN(t), true)
	submission := rankingTestSubmission("initial", "match", []SubmittedPlayer{
		{PlayerID: "alpha"}, {PlayerID: "beta"},
	})
	if _, err := queue.Enqueue(ctx, submission); err != nil {
		t.Fatal(err)
	}
	record, err := queue.Claim(ctx, "ranking-test-worker")
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []LifecycleState{StateRunning, StatePersisting} {
		record.State = state
		if err := queue.Update(ctx, record); err != nil {
			t.Fatal(err)
		}
	}
	record.State = StateCompleted
	record.Submission.Official = true
	record.Terminal = &TerminalArtifacts{MatchStatus: game.StatusCompleted}
	update, err := buildRankingFactUpdate(submission, rankingTestSummary(submission.MatchID, []game.Placement{
		{PlayerID: "alpha", Place: 1}, {PlayerID: "beta", Place: 2},
	}))
	if err != nil {
		t.Fatal(err)
	}
	// Fail the second insert at the database constraint after the first insert has run.
	update.Placements[1].PlayerID = "alpha"
	if err := queue.update(ctx, record, update); err == nil {
		t.Fatal("completion unexpectedly succeeded with a rejected fact")
	}
	loaded, err := queue.Get(ctx, submission.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.State != StatePersisting || loaded.Submission.Official || loaded.CompletedAt != nil {
		t.Fatalf("completion was not rolled back: %+v", loaded)
	}
	if hasFacts, err := queue.queries.HasRankingPlacements(ctx, submission.RunID); err != nil || hasFacts {
		t.Fatalf("facts survived rollback: present = %t, err = %v", hasFacts, err)
	}
	update.Placements[1].PlayerID = "beta"
	if err := queue.update(ctx, record, update); err != nil {
		t.Fatalf("retry completion: %v", err)
	}
}

func TestPostgresWorkerKeepsCompletionWhenRankingInputIsInvalid(t *testing.T) {
	ctx := context.Background()
	queue := newTestPostgresQueueStore(t, ctx, postgresTestDSN(t), true)
	submission := rankingTestSubmission("invalid-placement", "match", []SubmittedPlayer{
		{PlayerID: "alpha", ArtifactRef: "artifact://alpha"},
		{PlayerID: "beta", ArtifactRef: "artifact://beta"},
	})
	submission.OutputDir = t.TempDir()
	if _, err := queue.Enqueue(ctx, submission); err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorker(queue, staticRunnerInvoker{result: ExecutionResult{
		Record: rankingTestRecord(submission, []game.Placement{{PlayerID: "alpha", Place: 0}}),
	}}, LocalTerminalPersister{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := worker.ProcessNext(ctx, "ranking-test-worker"); err == nil {
		t.Fatal("ProcessNext accepted the invalid ranking input")
	}
	record, err := queue.Get(ctx, submission.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if record.State != StateCompleted || record.Terminal == nil || record.CompletedAt == nil {
		t.Fatalf("completed result was lost: %+v", record)
	}
	if hasFacts, err := queue.queries.HasRankingPlacements(ctx, submission.RunID); err != nil || hasFacts {
		t.Fatalf("invalid facts persisted: present = %t, err = %v", hasFacts, err)
	}
	if recovered, err := queue.RecoverExpired(ctx, time.Now().Add(24*time.Hour)); err != nil || recovered != 0 {
		t.Fatalf("completed result was eligible for re-execution: recovered = %d, err = %v", recovered, err)
	}
}
