package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/yoskeoka/ai-arena/artifactbundle"
	"github.com/yoskeoka/ai-arena/internal/platform/catalog"
	"github.com/yoskeoka/ai-arena/internal/platform/contract"
)

// ReversiBatch is the versioned, frozen input to one fixed competition.
type ReversiBatch struct {
	Version        int                   `json:"version"`
	ScopeID        string                `json:"scope_id"`
	Label          string                `json:"label"`
	Game           contract.GameMetadata `json:"game"`
	GameArtifactID string                `json:"game_artifact_id"`
	Bots           []ReversiBatchBot     `json:"bots"`
	Matches        []ReversiBatchMatch   `json:"matches"`
}

// ReversiBatchBot identifies a frozen roster entry.
type ReversiBatchBot struct {
	BotID      string `json:"bot_id"`
	Name       string `json:"name"`
	RevisionID string `json:"revision_id"`
	ArtifactID string `json:"artifact_id"`
}

// ReversiBatchMatch identifies the black and white seats in fixture order.
type ReversiBatchMatch struct {
	Black string `json:"black"`
	White string `json:"white"`
}

// ReversiBatchRun identifies the initial run for one logical match.
type ReversiBatchRun struct {
	MatchID string `json:"match_id"`
	RunID   string `json:"run_id"`
}

// ReversiBatchResult reports which initial runs are present after submission.
type ReversiBatchResult struct {
	BatchID      string            `json:"batch_id"`
	Registered   []ReversiBatchRun `json:"registered"`
	Unregistered []ReversiBatchRun `json:"unregistered"`
}

// ID computes the confirmation ID over the typed, versioned batch contents.
func (b ReversiBatch) ID() string {
	data, _ := json.Marshal(b)
	return fmt.Sprintf("reversi-batch-%x", sha256.Sum256(data))
}

// PrepareReversiBatch resolves the active game release and eligible bot revisions without writing to the queue.
func (s *MatchRequestService) PrepareReversiBatch(ctx context.Context, scopeID, version, label string, botIDs []string) (ReversiBatch, error) {
	scopeID, version, label = strings.TrimSpace(scopeID), strings.TrimSpace(version), strings.TrimSpace(label)
	if scopeID == "" || version == "" || label == "" || len(botIDs) < 2 || len(botIDs) > 4 {
		return ReversiBatch{}, fmt.Errorf("service: scope, exact game version, label and 2 to 4 bot IDs are required")
	}
	ids := slices.Clone(botIDs)
	for i := range ids {
		ids[i] = strings.TrimSpace(ids[i])
	}
	slices.Sort(ids)
	if ids[0] == "" || len(slices.Compact(slices.Clone(ids))) != len(ids) {
		return ReversiBatch{}, fmt.Errorf("service: bot IDs must be nonempty and distinct")
	}
	game, err := s.general.GetGame(ctx, scopeID)
	if err != nil {
		return ReversiBatch{}, err
	}
	if game.Game.GameVersion != version || game.PlayerCount != 2 || !isFixedReversiScope(game.Game) || gameArtifactID(game) == "" {
		return ReversiBatch{}, fmt.Errorf("service: scope %q must have a two-player Standard or XOT Large release at exact version %q", scopeID, version)
	}
	if s.bots == nil {
		return ReversiBatch{}, fmt.Errorf("service: bot ownership is required")
	}
	eligible, err := s.bots.ResolveEligible(ctx, scopeID, ids)
	if err != nil {
		return ReversiBatch{}, err
	}
	batch := ReversiBatch{Version: 1, ScopeID: scopeID, Label: label, Game: game.Game, GameArtifactID: gameArtifactID(game)}
	for _, bot := range eligible {
		batch.Bots = append(batch.Bots, ReversiBatchBot{bot.BotID, bot.BotName, bot.ActiveRevisionID, bot.ArtifactID})
	}
	batch.Matches = reversiRoundRobin(batch.Bots)
	return batch, batch.validate()
}

func isFixedReversiScope(game contract.GameMetadata) bool {
	return game.GameID == "reversi" && (game.RulesetVersion == "standard" || game.RulesetVersion == "standard-xot-large")
}

func reversiRoundRobin(bots []ReversiBatchBot) []ReversiBatchMatch {
	var matches []ReversiBatchMatch
	for i, black := range bots {
		for _, white := range bots[i+1:] {
			matches = append(matches, ReversiBatchMatch{black.BotID, white.BotID}, ReversiBatchMatch{white.BotID, black.BotID})
		}
	}
	return matches
}

func (b ReversiBatch) validate() error {
	if b.Version != 1 || strings.TrimSpace(b.ScopeID) == "" || strings.TrimSpace(b.Label) == "" ||
		!isFixedReversiScope(b.Game) || b.GameArtifactID == "" || len(b.Bots) < 2 || len(b.Bots) > 4 {
		return fmt.Errorf("service: invalid Reversi batch header or roster size")
	}
	if err := catalog.ValidateMetadata(catalog.GameMetadata(b.Game)); err != nil {
		return err
	}
	previous := ""
	for _, bot := range b.Bots {
		if strings.TrimSpace(bot.BotID) != bot.BotID || bot.BotID <= previous || strings.TrimSpace(bot.Name) == "" || bot.RevisionID == "" || bot.ArtifactID == "" {
			return fmt.Errorf("service: invalid Reversi batch roster entry %q", bot.BotID)
		}
		previous = bot.BotID
	}
	if !slices.Equal(b.Matches, reversiRoundRobin(b.Bots)) {
		return fmt.Errorf("service: fixtures do not match the required color-swapped round robin")
	}
	return nil
}

// SubmitReversiBatch checks the complete batch before it writes any runs and resumes by initial run ID.
func (s *MatchRequestService) SubmitReversiBatch(ctx context.Context, batch ReversiBatch, confirmedID string) (ReversiBatchResult, error) {
	if err := batch.validate(); err != nil {
		return ReversiBatchResult{}, err
	}
	id := batch.ID()
	if id != confirmedID {
		return ReversiBatchResult{}, fmt.Errorf("service: confirmed batch ID does not match the saved contents")
	}
	if err := s.validateReversiBundles(ctx, batch); err != nil {
		return ReversiBatchResult{}, err
	}

	submissions := batch.submissions(id)
	result := ReversiBatchResult{BatchID: id, Registered: []ReversiBatchRun{}, Unregistered: []ReversiBatchRun{}}
	present := make([]bool, len(submissions))
	var failure error
	for i, submission := range submissions {
		exists, err := s.checkReversiBatchRun(ctx, submission)
		present[i] = exists
		failure = errors.Join(failure, err)
	}
	if failure == nil {
		for i, submission := range submissions {
			if !present[i] {
				if err := s.commands.validator.Validate(ctx, submission); err != nil {
					failure = err
					break
				}
			}
		}
	}
	if failure == nil {
		for i, submission := range submissions {
			if present[i] {
				continue
			}
			if _, err := s.queue.Enqueue(ctx, submission); err != nil {
				present[i], failure = s.checkReversiBatchRun(ctx, submission)
				if !present[i] {
					failure = errors.Join(err, failure)
					break
				}
			}
			present[i] = true
		}
	}
	for i, submission := range submissions {
		run := ReversiBatchRun{submission.MatchID, submission.RunID}
		if present[i] {
			result.Registered = append(result.Registered, run)
		} else {
			result.Unregistered = append(result.Unregistered, run)
		}
	}
	return result, failure
}

func (b ReversiBatch) submissions(id string) []MatchSubmission {
	bots := make(map[string]ReversiBatchBot, len(b.Bots))
	for _, bot := range b.Bots {
		bots[bot.BotID] = bot
	}
	submissions := make([]MatchSubmission, 0, len(b.Matches))
	for i, fixture := range b.Matches {
		suffix := fmt.Sprintf("%s-%02d", id, i+1)
		players := make([]SubmittedPlayer, 0, 2)
		for seat, bot := range []ReversiBatchBot{bots[fixture.Black], bots[fixture.White]} {
			players = append(players, SubmittedPlayer{
				PlayerID: fmt.Sprintf("p%d", seat+1), BotID: bot.BotID, BotName: bot.Name,
				AISubmissionID: bot.RevisionID, ArtifactID: bot.ArtifactID,
			})
		}
		submissions = append(submissions, MatchSubmission{
			RunID: "run-" + suffix, MatchID: "match-" + suffix, Game: b.Game, GameArtifactID: b.GameArtifactID,
			Players: players, OutputDir: "matches", AttemptCount: 1, RunKind: RunKindInitial,
		})
	}
	return submissions
}

func (s *MatchRequestService) checkReversiBatchRun(ctx context.Context, submission MatchSubmission) (bool, error) {
	record, err := s.queue.Get(ctx, submission.RunID)
	if errors.Is(err, ErrQueueRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	existing := record.Submission
	if existing.RunID != submission.RunID || existing.MatchID != submission.MatchID ||
		existing.Game != submission.Game || existing.GameArtifactID != submission.GameArtifactID ||
		existing.AttemptCount != submission.AttemptCount || existing.RunKind != submission.RunKind ||
		existing.ParentRunID != submission.ParentRunID || existing.OutputDir != submission.OutputDir ||
		!slices.Equal(existing.Players, submission.Players) {
		return false, fmt.Errorf("service: existing initial run %q conflicts with frozen batch inputs", submission.RunID)
	}
	return true, nil
}

func (s *MatchRequestService) validateReversiBundles(ctx context.Context, batch ReversiBatch) error {
	scope, err := s.general.GetGame(ctx, batch.ScopeID)
	if err != nil {
		return err
	}
	major, err := catalog.MajorVersion(batch.Game.GameVersion)
	if err != nil {
		return err
	}
	scopeMajor, err := catalog.MajorVersion(scope.Game.GameVersion)
	if err != nil || major != scopeMajor || scope.Game.GameID != batch.Game.GameID || scope.Game.RulesetVersion != batch.Game.RulesetVersion {
		return fmt.Errorf("service: frozen game metadata does not match scope %q", batch.ScopeID)
	}
	if s.general.bundles == nil {
		return fmt.Errorf("service: bundle storage is required")
	}
	game, err := s.readReversiBundle(ctx, batch.GameArtifactID, "game")
	if err != nil {
		return err
	}
	if game.GameID != batch.Game.GameID || game.GameVersion != batch.Game.GameVersion {
		return fmt.Errorf("service: game bundle does not match the frozen game version")
	}
	foundRuleset := false
	for _, ruleset := range game.Rulesets {
		if ruleset.RulesetVersion == batch.Game.RulesetVersion && ruleset.PlayerCount == 2 {
			foundRuleset = true
			break
		}
	}
	if !foundRuleset {
		return fmt.Errorf("service: game bundle does not declare the frozen two-player ruleset")
	}
	for _, bot := range batch.Bots {
		ai, err := s.readReversiBundle(ctx, bot.ArtifactID, "ai")
		if err != nil {
			return err
		}
		aiMajor, err := catalog.MajorVersion(ai.GameVersion)
		if err != nil || aiMajor != major || ai.GameID != batch.Game.GameID {
			return fmt.Errorf("service: bot %q bundle is incompatible with the frozen game", bot.BotID)
		}
	}
	return nil
}

func (s *MatchRequestService) readReversiBundle(ctx context.Context, digest, kind string) (artifactbundle.Manifest, error) {
	data, err := s.general.bundles.Read(ctx, digest)
	if err != nil {
		return artifactbundle.Manifest{}, err
	}
	bundle, err := artifactbundle.Read(data)
	if err != nil {
		return artifactbundle.Manifest{}, err
	}
	if bundle.Digest != digest || bundle.Manifest.ArtifactKind != kind {
		return artifactbundle.Manifest{}, fmt.Errorf("service: %q is not the expected %s bundle", digest, kind)
	}
	return bundle.Manifest, nil
}
