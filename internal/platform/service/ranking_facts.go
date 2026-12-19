package service

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/yoskeoka/ai-arena/internal/platform/artifacts"
	"github.com/yoskeoka/ai-arena/internal/platform/game"
	servicepostgressqlc "github.com/yoskeoka/ai-arena/internal/platform/service/postgres/sqlc"
)

// RankingFactVerification identifies official runs whose stored placements differ from their compact summaries.
type RankingFactVerification struct {
	Scope            RankingScope `json:"scope"`
	Matches          bool         `json:"matches"`
	MismatchedRunIDs []string     `json:"mismatched_run_ids"`
}

// RecomputeFacts rebuilds a ranking from Postgres for all time or the half-open interval [from, until).
func (s *RankingService) RecomputeFacts(ctx context.Context, scope RankingScope, from, until time.Time) (RankingSnapshot, error) {
	scope = normalizeRankingScope(scope)
	store, err := s.rankingFactStore(scope)
	if err != nil {
		return RankingSnapshot{}, err
	}
	if !from.IsZero() || !until.IsZero() {
		if from.IsZero() || until.IsZero() || !from.Before(until) {
			return RankingSnapshot{}, fmt.Errorf("service: ranking window requires both bounds with --from earlier than --until")
		}
	}
	updates, err := store.listRankingFacts(ctx, scope, from, until)
	if err != nil {
		return RankingSnapshot{}, err
	}

	snapshot := newRankingSnapshot(scope)
	entries := make(map[string]RankingEntry)
	matchIDs := make(map[string]struct{}, len(updates))
	for _, update := range updates {
		if _, exists := matchIDs[update.MatchID]; exists {
			return RankingSnapshot{}, fmt.Errorf("service: multiple official ranking runs for match %q", update.MatchID)
		}
		matchIDs[update.MatchID] = struct{}{}
		for _, placement := range update.Placements {
			entries[placement.BotID] = applyRankingPlacement(entries[placement.BotID], update, placement)
		}
		snapshot.AppliedRunIDs = append(snapshot.AppliedRunIDs, update.RunID)
		snapshot.AppliedMatchIDs = append(snapshot.AppliedMatchIDs, update.MatchID)
		snapshot.LastAppliedRunID = update.RunID
		snapshot.LastAppliedMatchID = update.MatchID
	}
	for _, entry := range entries {
		snapshot.Entries = append(snapshot.Entries, entry)
	}
	return normalizeRankingSnapshot(snapshot), nil
}

// BackfillFacts replaces the Postgres facts for the current official results in one scope.
func (s *RankingService) BackfillFacts(ctx context.Context, scope RankingScope) (int, error) {
	scope = normalizeRankingScope(scope)
	store, err := s.rankingFactStore(scope)
	if err != nil {
		return 0, err
	}
	count := 0
	err = s.visitRankingFactInputs(ctx, scope, func(update rankingUpdate) error {
		if err := store.saveRankingFacts(ctx, update); err != nil {
			return err
		}
		count++
		return nil
	})
	return count, err
}

// VerifyFacts compares the all-time official Postgres facts with their compact summaries.
func (s *RankingService) VerifyFacts(ctx context.Context, scope RankingScope) (RankingFactVerification, error) {
	scope = normalizeRankingScope(scope)
	store, err := s.rankingFactStore(scope)
	if err != nil {
		return RankingFactVerification{}, err
	}
	stored, err := store.listRankingFacts(ctx, scope, time.Time{}, time.Time{})
	if err != nil {
		return RankingFactVerification{}, err
	}
	storedByRun := make(map[string]rankingUpdate, len(stored))
	for _, update := range stored {
		storedByRun[update.RunID] = update
	}
	result := RankingFactVerification{Scope: scope, MismatchedRunIDs: []string{}}
	err = s.visitRankingFactInputs(ctx, scope, func(update rankingUpdate) error {
		actual := storedByRun[update.RunID]
		if actual.MatchID != update.MatchID || !slices.Equal(actual.Placements, update.Placements) {
			result.MismatchedRunIDs = append(result.MismatchedRunIDs, update.RunID)
		}
		delete(storedByRun, update.RunID)
		return nil
	})
	if err != nil {
		return RankingFactVerification{}, err
	}
	for runID := range storedByRun {
		result.MismatchedRunIDs = append(result.MismatchedRunIDs, runID)
	}
	sort.Strings(result.MismatchedRunIDs)
	result.Matches = len(result.MismatchedRunIDs) == 0
	return result, nil
}

func (s *RankingService) rankingFactStore(scope RankingScope) (*PostgresQueueStore, error) {
	if err := validateRankingScope(scope); err != nil {
		return nil, err
	}
	store, ok := s.queue.(*PostgresQueueStore)
	if !ok {
		return nil, fmt.Errorf("service: ranking facts require a Postgres queue store")
	}
	return store, nil
}

func (s *RankingService) visitRankingFactInputs(ctx context.Context, scope RankingScope, visit func(rankingUpdate) error) error {
	records, err := s.queue.List(ctx)
	if err != nil {
		return err
	}
	matchIDs := make(map[string]struct{})
	for _, record := range records {
		if !record.Submission.Official || rankingSubmissionScope(record.Submission) != scope {
			continue
		}
		update, err := s.readRankingFactInput(ctx, record)
		if err != nil {
			return err
		}
		if update == nil {
			continue
		}
		if _, exists := matchIDs[update.MatchID]; exists {
			return fmt.Errorf("service: multiple official ranking runs for match %q", update.MatchID)
		}
		matchIDs[update.MatchID] = struct{}{}
		if err := visit(*update); err != nil {
			return err
		}
	}
	return nil
}

func (s *RankingService) prepareRankingFactPromotion(ctx context.Context, runID string) error {
	store, ok := s.queue.(*PostgresQueueStore)
	if !ok {
		return nil
	}
	record, err := store.Get(ctx, runID)
	if err != nil || record.State != StateCompleted {
		return err
	}
	hasFacts, err := store.queries.HasRankingPlacements(ctx, runID)
	if err != nil {
		return fmt.Errorf("service: check ranking facts for run %q: %w", runID, err)
	}
	if hasFacts {
		return nil
	}
	update, err := s.readRankingFactInput(ctx, record)
	if err != nil || update == nil {
		return err
	}
	return store.saveRankingFacts(ctx, *update)
}

func (s *RankingService) readRankingFactInput(ctx context.Context, record QueueRecord) (*rankingUpdate, error) {
	if record.State != StateCompleted || record.Terminal == nil || !hasBotRankingIdentity(record.Submission) {
		return nil, nil
	}
	if status := record.Terminal.MatchStatus; status != "" && status != game.StatusCompleted {
		return nil, nil
	}
	summary, err := readResultSummary(ctx, s.reader, record.Terminal.ResultSummaryPath)
	if err != nil {
		return nil, fmt.Errorf("service: ranking facts for run %q: %w", record.Submission.RunID, err)
	}
	if summary == nil {
		return nil, fmt.Errorf("service: result summary required for ranking facts for run %q", record.Submission.RunID)
	}
	if summary.Status != game.StatusCompleted {
		return nil, nil
	}
	return buildRankingFactUpdate(record.Submission, *summary)
}

func rankingSubmissionScope(submission MatchSubmission) RankingScope {
	return normalizeRankingScope(RankingScope{
		GameID:         submission.Game.GameID,
		GameVersion:    submission.Game.GameVersion,
		RulesetVersion: submission.Game.RulesetVersion,
	})
}

func buildRankingFactUpdate(submission MatchSubmission, summary artifacts.ResultSummary) (*rankingUpdate, error) {
	if !hasBotRankingIdentity(submission) || len(summary.Placements) == 0 {
		return nil, nil
	}
	if summary.MatchID != submission.MatchID || scopeFromSummary(summary) != rankingSubmissionScope(submission) {
		return nil, fmt.Errorf("service: ranking summary match or scope mismatch for run %q", submission.RunID)
	}
	update, err := buildRankingUpdate(submission, summary)
	if err != nil {
		return nil, fmt.Errorf("service: build ranking facts for run %q: %w", submission.RunID, err)
	}
	for index, placement := range update.Placements {
		if placement.Place > math.MaxInt32 || index > math.MaxInt32 {
			return nil, fmt.Errorf("service: ranking placement out of range for run %q", update.RunID)
		}
	}
	return &update, nil
}

func (s *PostgresQueueStore) saveRankingFacts(ctx context.Context, update rankingUpdate) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := s.loadRecordTx(ctx, tx, update.RunID, true); err != nil {
			return err
		}
		return replaceRankingPlacements(ctx, s.queries.WithTx(tx), update)
	})
	if err != nil {
		return fmt.Errorf("service: backfill ranking facts for run %q: %w", update.RunID, err)
	}
	return nil
}

func replaceRankingPlacements(ctx context.Context, queries *servicepostgressqlc.Queries, update rankingUpdate) error {
	if err := queries.DeleteRankingPlacements(ctx, update.RunID); err != nil {
		return fmt.Errorf("service: replace ranking facts for run %q: %w", update.RunID, err)
	}
	for index, placement := range update.Placements {
		place := placement.Place
		if place < 1 || place > math.MaxInt32 || index > math.MaxInt32 {
			return fmt.Errorf("service: ranking placement out of range for run %q", update.RunID)
		}
		err := queries.CreateRankingPlacement(ctx, servicepostgressqlc.CreateRankingPlacementParams{
			RunID: update.RunID, PlayerID: placement.PlayerID, BotID: placement.BotID,
			BotName: placement.BotName, Place: int32(place), PlacementOrder: int32(index),
		})
		if err != nil {
			return fmt.Errorf("service: save ranking placement for run %q: %w", update.RunID, err)
		}
	}
	return nil
}

func (s *PostgresQueueStore) listRankingFacts(ctx context.Context, scope RankingScope, from, until time.Time) ([]rankingUpdate, error) {
	rows, err := s.queries.ListOfficialRankingPlacements(ctx, servicepostgressqlc.ListOfficialRankingPlacementsParams{
		GameID: scope.GameID, GameVersion: scope.GameVersion, RulesetVersion: scope.RulesetVersion,
		WindowStart: rankingWindowBound(from),
		WindowEnd:   rankingWindowBound(until),
	})
	if err != nil {
		return nil, fmt.Errorf("service: list official ranking placements: %w", err)
	}
	var updates []rankingUpdate
	for _, row := range rows {
		if len(updates) == 0 || updates[len(updates)-1].RunID != row.RunID {
			updates = append(updates, rankingUpdate{Scope: scope, MatchID: row.MatchID, RunID: row.RunID, Status: game.StatusCompleted})
		}
		update := &updates[len(updates)-1]
		update.Placements = append(update.Placements, rankingPlacement{
			PlayerID: row.PlayerID, BotID: row.BotID, BotName: row.BotName, Place: int(row.Place),
		})
	}
	return updates, nil
}

func rankingWindowBound(bound time.Time) pgtype.Timestamptz {
	if bound.IsZero() {
		return pgtype.Timestamptz{}
	}
	// Round up so >= and < preserve the requested boundary at PostgreSQL's microsecond precision.
	micros := bound.Truncate(time.Microsecond)
	if micros.Before(bound) {
		micros = micros.Add(time.Microsecond)
	}
	return timestamptzValue(micros)
}
