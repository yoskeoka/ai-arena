package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yoskeoka/ai-arena/internal/platform/artifacts"
	"github.com/yoskeoka/ai-arena/internal/platform/game"
)

// Worker claims queued runs, invokes the runner once, and persists terminal artifacts.
type Worker struct {
	queue     QueueStore
	runner    RunnerInvoker
	persister TerminalPersister
	rankings  RankingUpdater
}

// NewWorker constructs the initial single-record worker orchestration.
func NewWorker(queue QueueStore, runner RunnerInvoker, persister TerminalPersister, rankings ...RankingUpdater) (*Worker, error) {
	if queue == nil {
		return nil, fmt.Errorf("service: queue store is required")
	}
	if runner == nil {
		return nil, fmt.Errorf("service: runner invoker is required")
	}
	if persister == nil {
		return nil, fmt.Errorf("service: terminal persister is required")
	}
	var rankingUpdater RankingUpdater
	if len(rankings) > 0 {
		rankingUpdater = rankings[0]
	}
	return &Worker{
		queue:     queue,
		runner:    runner,
		persister: persister,
		rankings:  rankingUpdater,
	}, nil
}

// ProcessNext claims the next queued run for one worker and drives it to a terminal queue state.
func (w *Worker) ProcessNext(ctx context.Context, workerID string) (QueueRecord, error) {
	record, err := w.queue.Claim(ctx, workerID)
	if err != nil {
		return QueueRecord{}, err
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopHeartbeat := w.heartbeat(runCtx, record.Submission.RunID, workerID, cancel)
	defer stopHeartbeat()

	record.State = StateRunning
	if err := w.queue.Update(ctx, record); err != nil {
		return QueueRecord{}, err
	}

	result, runErr := w.runner.Run(runCtx, ExecutionRequest{Submission: record.Submission})
	if result.Record.MatchID == "" {
		record.State = StateFailed
		if updateErr := w.queue.Update(ctx, record); updateErr != nil {
			return QueueRecord{}, updateErr
		}
		if runErr != nil {
			return cloneQueueRecord(record), runErr
		}
		return cloneQueueRecord(record), fmt.Errorf("service: runner returned no terminal record")
	}
	if result.Record.MatchID != record.Submission.MatchID {
		record.State = StateFailed
		if updateErr := w.queue.Update(ctx, record); updateErr != nil {
			return QueueRecord{}, updateErr
		}
		return cloneQueueRecord(record), fmt.Errorf(
			"service: runner returned mismatched match_id %q for run %q",
			result.Record.MatchID,
			record.Submission.RunID,
		)
	}

	record.State = StatePersisting
	if err := w.queue.Update(ctx, record); err != nil {
		return QueueRecord{}, err
	}

	terminal, err := w.persister.Persist(ctx, record.Submission, result)
	if err != nil {
		record.State = StateFailed
		if updateErr := w.queue.Update(ctx, record); updateErr != nil {
			return QueueRecord{}, updateErr
		}
		return cloneQueueRecord(record), err
	}
	terminal.MatchStatus = result.Record.Status
	terminal.Error = artifacts.TerminalError(result.Record)

	record.State = StateCompleted
	record.Terminal = &terminal
	if result.Record.Status == game.StatusCompleted {
		official, err := w.shouldAutoPromote(ctx, record)
		if err != nil {
			if updateErr := w.queue.Update(ctx, record); updateErr != nil {
				return QueueRecord{}, updateErr
			}
			return cloneQueueRecord(record), err
		}
		record.Submission.Official = official
	}
	summary := summaryFromRecord(result)
	var factErr error
	if store, ok := w.queue.(*PostgresQueueStore); ok && summary.Status == game.StatusCompleted {
		var ranking *rankingUpdate
		ranking, factErr = buildRankingFactUpdate(record.Submission, summary)
		err = store.update(ctx, record, ranking)
	} else {
		err = w.queue.Update(ctx, record)
	}
	if err != nil {
		return QueueRecord{}, err
	}
	if factErr != nil {
		return cloneQueueRecord(record), factErr
	}
	if w.rankings != nil && summary.Status == game.StatusCompleted && record.Submission.Official {
		if err := w.rankings.ApplyCompleted(ctx, record.Submission, summary); err != nil {
			return cloneQueueRecord(record), err
		}
	}
	if runErr != nil {
		return cloneQueueRecord(record), runErr
	}
	return cloneQueueRecord(record), nil
}

func (w *Worker) heartbeat(ctx context.Context, runID, workerID string, cancel context.CancelFunc) func() {
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(workerLeaseDuration / 3)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				if err := w.queue.Heartbeat(ctx, runID, workerID); err != nil {
					cancel()
					return
				}
			}
		}
	}()
	return func() { close(done) }
}

func (w *Worker) shouldAutoPromote(ctx context.Context, record QueueRecord) (bool, error) {
	if record.Submission.RunKind == RunKindRerun {
		return false, nil
	}
	records, err := w.queue.List(ctx)
	if err != nil {
		return false, err
	}
	for _, current := range records {
		if current.Submission.MatchID != record.Submission.MatchID {
			continue
		}
		if current.Submission.RunID == record.Submission.RunID {
			continue
		}
		if current.State == StateCompleted && current.Submission.Official {
			return false, nil
		}
	}
	return true, nil
}
