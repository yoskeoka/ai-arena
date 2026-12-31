// Command arena-service runs and administers the arena service.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/yoskeoka/ai-arena/internal/platform/registry"
	"github.com/yoskeoka/ai-arena/internal/platform/service"
)

// Version is set for release builds with -ldflags.
var Version string

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	return runWithFactory(args, stdout, stderr, newCLIApp)
}

type cliAppFactory func(baseDir string, matchTimeout time.Duration, postgresDSN string, artifactRuntime artifactRuntimeConfig) (*cliApp, error)

func runWithFactory(args []string, stdout, stderr io.Writer, factory cliAppFactory) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: %s", usageFor(""))
	}

	subcommand := args[0]
	if usageFor(subcommand) == usageFor("") {
		return fmt.Errorf("usage: %s", usageFor(""))
	}

	fs := flag.NewFlagSet("arena-service "+subcommand, flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		submissionPath         string
		runID                  string
		deprecatedSubmissionID string
		artifactKind           string
		baseDir                string
		workerID               string
		listenAddr             string
		pollInterval           time.Duration
		matchTimeout           time.Duration
		postgresDSN            string
		gameID                 string
		gameVersion            string
		rulesetVersion         string
		rankingFrom            string
		rankingUntil           string
		inviteRole             string
		inviteTTL              time.Duration
		batchScopeID           string
		batchLabel             string
		batchBotIDs            string
		batchPath              string
		batchID                string
	)
	fs.StringVar(&submissionPath, "submission", "", "submission JSON path or - for stdin")
	fs.StringVar(&runID, "run-id", "", "run id for get/read")
	fs.StringVar(&deprecatedSubmissionID, "submission-id", "", "deprecated alias for --run-id")
	fs.StringVar(&artifactKind, "artifact", "", "artifact selector for read")
	fs.StringVar(&baseDir, "base-dir", "", "base directory for resolving local artifact refs and output_dir")
	fs.StringVar(&workerID, "worker-id", "cli-worker", "worker identifier for run-once")
	fs.StringVar(&listenAddr, "listen-addr", ":8080", "listen address for serve")
	fs.DurationVar(&pollInterval, "worker-poll-interval", 2*time.Second, "poll interval for serve worker loop")
	fs.DurationVar(&matchTimeout, "match-timeout", 0, "match timeout for run-once")
	fs.StringVar(&postgresDSN, "postgres-dsn", "", "PostgreSQL DSN for durable queue storage")
	fs.StringVar(&gameID, "game-id", "", "ranking scope game id")
	fs.StringVar(&gameVersion, "game-version", "", "ranking scope game version")
	fs.StringVar(&rulesetVersion, "ruleset-version", "", "ranking scope ruleset version")
	if subcommand == "ranking-facts-recompute" {
		fs.StringVar(&rankingFrom, "from", "", "inclusive completion time in RFC 3339")
		fs.StringVar(&rankingUntil, "until", "", "exclusive completion time in RFC 3339")
	}
	if subcommand == "reversi-batch-prepare" {
		fs.StringVar(&batchScopeID, "scope-id", "", "registered Reversi scope ID")
		fs.StringVar(&batchLabel, "label", "", "execution label")
		fs.StringVar(&batchBotIDs, "bot-ids", "", "comma-separated roster of 2 to 4 bot IDs")
	}
	if subcommand == "reversi-batch-submit" {
		fs.StringVar(&batchPath, "batch", "", "saved batch JSON path")
		fs.StringVar(&batchID, "batch-id", "", "confirmed batch ID")
	}
	fs.StringVar(&inviteRole, "role", "operator", "signup invite role")
	fs.DurationVar(&inviteTTL, "ttl", 24*time.Hour, "signup invite lifetime")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if baseDir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		baseDir = cwd
	}
	baseDir = filepath.Clean(baseDir)
	if postgresDSN == "" {
		postgresDSN = strings.TrimSpace(os.Getenv("ARENA_SERVICE_POSTGRES_DSN"))
	}
	if (subcommand == "reversi-batch-prepare" || subcommand == "reversi-batch-submit") && postgresDSN == "" {
		return fmt.Errorf("service: Reversi batches require PostgreSQL (--postgres-dsn or ARENA_SERVICE_POSTGRES_DSN)")
	}
	artifactRuntime, err := loadArtifactRuntimeFromEnv()
	if err != nil {
		return err
	}

	app, err := factory(baseDir, matchTimeout, postgresDSN, artifactRuntime)
	if err != nil {
		return err
	}
	defer app.close()

	if subcommand == "serve" {
		serveCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return app.serve(serveCtx, listenAddr, workerID, pollInterval, stderr)
	}
	if subcommand == "signup-invite-create" {
		return createSignupInvite(stdout, postgresDSN, inviteRole, inviteTTL)
	}

	switch subcommand {
	case "reversi-batch-prepare":
		batch, err := app.requests.PrepareReversiBatch(context.Background(), batchScopeID, gameVersion, batchLabel, strings.Split(batchBotIDs, ","))
		if err != nil {
			return err
		}
		if err := encodeJSON(stdout, batch); err != nil {
			return err
		}
		_, err = fmt.Fprintln(stderr, batch.ID())
		return err
	case "reversi-batch-submit":
		batch, err := loadReversiBatch(batchPath)
		if err != nil {
			return err
		}
		result, err := app.requests.SubmitReversiBatch(context.Background(), batch, batchID)
		if result.BatchID != "" {
			return errors.Join(err, encodeJSON(stdout, result))
		}
		return err
	case "list":
		return app.list(context.Background(), stdout)
	case "get":
		runID = resolveRunIDFlag(runID, deprecatedSubmissionID)
		if runID == "" {
			return fmt.Errorf("--run-id is required")
		}
		return app.get(context.Background(), runID, stdout)
	case "read":
		runID = resolveRunIDFlag(runID, deprecatedSubmissionID)
		if runID == "" {
			return fmt.Errorf("--run-id is required")
		}
		if artifactKind == "" {
			return fmt.Errorf("--artifact is required")
		}
		return app.read(context.Background(), runID, artifactKind, stdout)
	case "ranking-get":
		return app.rankingGet(context.Background(), rankingScopeFromFlags(gameID, gameVersion, rulesetVersion), stdout)
	case "ranking-recompute":
		return app.rankingRecompute(context.Background(), rankingScopeFromFlags(gameID, gameVersion, rulesetVersion), stdout)
	case "ranking-verify":
		return app.rankingVerify(context.Background(), rankingScopeFromFlags(gameID, gameVersion, rulesetVersion), stdout)
	case "ranking-facts-recompute", "ranking-facts-backfill", "ranking-facts-verify":
		return app.rankingFacts(context.Background(), subcommand, rankingScopeFromFlags(gameID, gameVersion, rulesetVersion), rankingFrom, rankingUntil, stdout)
	}

	if submissionPath == "" {
		return fmt.Errorf("--submission is required")
	}
	submission, err := loadSubmission(submissionPath, os.Stdin)
	if err != nil {
		return err
	}
	resolveOutputDir(baseDir, artifactRuntime.usesOpaqueOutputDir(), &submission)

	var record service.QueueRecord
	switch subcommand {
	case "submit":
		record, err = app.commands.Submit(context.Background(), submission)
	case "run-once":
		record, err = app.runOnce(context.Background(), submission, workerID)
	case "submit-cancel":
		record, err = app.submitCancel(context.Background(), submission)
	default:
		return fmt.Errorf("unsupported subcommand %q", subcommand)
	}
	if err != nil {
		if subcommand == "run-once" && record.Submission.RunID != "" {
			if encodeErr := encodeRecord(stdout, record); encodeErr != nil {
				return encodeErr
			}
		}
		return err
	}
	return encodeRecord(stdout, record)
}

func loadReversiBatch(path string) (service.ReversiBatch, error) {
	var batch service.ReversiBatch
	if path == "" {
		return batch, fmt.Errorf("--batch is required")
	}
	// #nosec G304 -- the operator explicitly chooses the local batch file.
	file, err := os.Open(path)
	if err != nil {
		return batch, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&batch); err != nil {
		return batch, fmt.Errorf("decode Reversi batch: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return batch, fmt.Errorf("expected one Reversi batch JSON document")
	}
	return batch, nil
}

func usageFor(subcommand string) string {
	switch subcommand {
	case "run-once":
		return "arena-service run-once --submission <path-or-> [--base-dir <dir>] [--worker-id <id>] [--match-timeout <duration>] [--postgres-dsn <dsn>]"
	case "submit-cancel":
		return "arena-service submit-cancel --submission <path-or-> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "submit":
		return "arena-service submit --submission <path-or-> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "list":
		return "arena-service list [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "get":
		return "arena-service get --run-id <id> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "read":
		return "arena-service read --run-id <id> --artifact <result-summary|record|snapshot|history|exported-snapshot|stderr:<player-id>> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "serve":
		return "arena-service serve [--listen-addr <addr>] [--worker-id <id>] [--worker-poll-interval <duration>] [--base-dir <dir>] [--match-timeout <duration>] [--postgres-dsn <dsn>]"
	case "ranking-get":
		return "arena-service ranking-get --game-id <id> --game-version <version> --ruleset-version <version> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "ranking-recompute":
		return "arena-service ranking-recompute --game-id <id> --game-version <version> --ruleset-version <version> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "ranking-verify":
		return "arena-service ranking-verify --game-id <id> --game-version <version> --ruleset-version <version> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "ranking-facts-recompute":
		return "arena-service ranking-facts-recompute --game-id <id> --game-version <version> --ruleset-version <version> [--from <RFC3339> --until <RFC3339>] [--postgres-dsn <dsn>]"
	case "ranking-facts-backfill", "ranking-facts-verify":
		return "arena-service " + subcommand + " --game-id <id> --game-version <version> --ruleset-version <version> [--base-dir <dir>] [--postgres-dsn <dsn>]"
	case "reversi-batch-prepare":
		return "arena-service reversi-batch-prepare --scope-id <id> --game-version <version> --label <label> --bot-ids <id,id,...>"
	case "reversi-batch-submit":
		return "arena-service reversi-batch-submit --batch <path> --batch-id <id>"
	case "signup-invite-create":
		return "arena-service signup-invite-create [--role <participant|developer|operator>] [--ttl <duration>] [--postgres-dsn <dsn>]"
	default:
		return "arena-service <submit|run-once|submit-cancel|list|get|read|serve|ranking-get|ranking-recompute|ranking-verify|ranking-facts-recompute|ranking-facts-backfill|ranking-facts-verify|signup-invite-create|reversi-batch-prepare|reversi-batch-submit> ..."
	}
}

type cliApp struct {
	commands          *service.CommandService
	queries           *service.QueryService
	general           *service.GeneralSubmissionService
	requests          *service.MatchRequestService
	queue             service.QueueStore
	reader            service.ArtifactReader
	rankings          *service.RankingService
	artifactAccess    service.ArtifactAccessIssuer
	persister         service.TerminalPersister
	auth              *service.AuthService
	artifactAdmission *service.ArtifactAdmissionService
	bundles           service.BundleStore
	botOwnership      service.BotOwnershipStore
	publicStates      service.PublicStateStore
	registry          *registry.Registry
	baseDir           string
	timeout           time.Duration
	closeFn           func()
}

type artifactRuntimeConfig struct {
	backend         string
	bucket          string
	endpoint        string
	accessKeyID     string
	secretAccessKey string
}

func (c artifactRuntimeConfig) usesOpaqueOutputDir() bool {
	return c.backend == "r2"
}

type artifactRuntime struct {
	reader         service.ArtifactReader
	artifactAccess service.ArtifactAccessIssuer
	persister      service.TerminalPersister
	rankingStore   service.RankingSnapshotStore
	bundles        service.BundleStore
}

const descriptorCacheSizeEnv = "ARENA_SERVICE_GAME_REGISTRY_CACHE_SIZE"

func descriptorCacheSize() (int, error) {
	raw, ok := os.LookupEnv(descriptorCacheSizeEnv)
	if !ok {
		return 100, nil
	}
	if size, err := strconv.Atoi(raw); err == nil && raw[0] >= '0' && raw[0] <= '9' {
		return size, nil
	}
	return 0, fmt.Errorf("%s must be a non-negative decimal integer within the int range", descriptorCacheSizeEnv)
}

func newCLIApp(baseDir string, matchTimeout time.Duration, postgresDSN string, artifactRuntime artifactRuntimeConfig) (*cliApp, error) {
	cacheSize, err := descriptorCacheSize()
	if err != nil {
		return nil, err
	}
	runtime, err := newArtifactRuntime(context.Background(), baseDir, artifactRuntime)
	if err != nil {
		return nil, err
	}
	var descriptorStore *service.PostgresDescriptorStore
	if strings.TrimSpace(postgresDSN) != "" {
		descriptorStore, err = service.NewPostgresDescriptorStore(context.Background(), postgresDSN)
		if err != nil {
			return nil, err
		}
	}
	closeDescriptor := descriptorStore != nil
	defer func() {
		if closeDescriptor {
			descriptorStore.Close()
		}
	}()
	var admissionRegistry *registry.Registry
	if descriptorStore != nil {
		admissionRegistry, err = registry.NewWASIOverlay(runtime.bundles, registry.NewCachedDescriptorStore(descriptorStore, cacheSize, nil))
	} else {
		admissionRegistry, err = registry.NewWASIOverlay(runtime.bundles)
	}
	if err != nil {
		return nil, err
	}
	dryRun, err := service.NewLocalDryRunChecker(baseDir)
	if err != nil {
		return nil, err
	}
	dryRun.WithBundleStore(runtime.bundles)
	validator, err := service.NewDefaultAdmissionValidator(admissionRegistry, dryRun)
	if err != nil {
		return nil, err
	}
	store, closeFn, err := newQueueStore(postgresDSN)
	if err != nil {
		return nil, err
	}
	closeQueue := true
	defer func() {
		if closeQueue {
			closeFn()
		}
	}()
	auth, authCloseFn, err := newAuthService(postgresDSN)
	if err != nil {
		return nil, err
	}
	closeAuth := true
	defer func() {
		if closeAuth {
			authCloseFn()
		}
	}()
	commands, err := service.NewCommandService(store, validator)
	if err != nil {
		return nil, err
	}
	publicStates := service.PublicStateStore(service.NewInMemoryPublicStateStore())
	var closePublicStates func()
	closePublicStatesOnFailure := false
	defer func() {
		if closePublicStatesOnFailure && closePublicStates != nil {
			closePublicStates()
		}
	}()
	if strings.TrimSpace(postgresDSN) != "" {
		postgresPublicStates, stateErr := service.NewPostgresPublicStateStore(context.Background(), postgresDSN)
		if stateErr != nil {
			return nil, stateErr
		}
		publicStates = postgresPublicStates
		closePublicStates = postgresPublicStates.Close
		closePublicStatesOnFailure = true
	}
	artifactAdmission, err := service.NewArtifactAdmissionService(runtime.bundles, admissionRegistry)
	if err != nil {
		return nil, err
	}
	queries, err := service.NewQueryService(store, runtime.reader)
	if err != nil {
		return nil, err
	}
	var gameStore service.GameRegistrationStore
	if strings.TrimSpace(postgresDSN) != "" {
		postgresGames, err := service.NewPostgresGameRegistrationStore(context.Background(), postgresDSN)
		if err != nil {
			return nil, err
		}
		gameStore = postgresGames
		previousClose := closeFn
		closeFn = func() { postgresGames.Close(); previousClose() }
	}
	general, err := service.NewGeneralSubmissionService(baseDir, admissionRegistry, gameStore, nil)
	if err != nil {
		return nil, err
	}
	general.WithBundleStore(runtime.bundles)
	botOwnership := service.BotOwnershipStore(service.NewInMemoryBotOwnershipStore())
	if strings.TrimSpace(postgresDSN) != "" {
		postgresBots, err := service.NewPostgresBotOwnershipStore(context.Background(), postgresDSN)
		if err != nil {
			return nil, err
		}
		botOwnership = postgresBots
		previousClose := closeFn
		closeFn = func() { postgresBots.Close(); previousClose() }
	}
	requests, err := service.NewMatchRequestService(general, commands, store, nil)
	if err != nil {
		return nil, err
	}
	requests.WithBotOwnership(botOwnership)
	rankings, err := service.NewRankingService(runtime.rankingStore, store, runtime.reader)
	if err != nil {
		return nil, err
	}
	closeQueue = false
	closeAuth = false
	closePublicStatesOnFailure = false
	previousClose := closeFn
	closeFn = func() {
		if closePublicStates != nil {
			closePublicStates()
		}
		closeDescriptor = false
		if descriptorStore != nil {
			descriptorStore.Close()
		}
		previousClose()
	}
	closeDescriptor = false
	return &cliApp{
		commands:          commands,
		queries:           queries,
		general:           general,
		requests:          requests,
		queue:             store,
		reader:            runtime.reader,
		rankings:          rankings,
		artifactAccess:    runtime.artifactAccess,
		persister:         runtime.persister,
		auth:              auth,
		artifactAdmission: artifactAdmission,
		bundles:           runtime.bundles,
		botOwnership:      botOwnership,
		publicStates:      publicStates,
		registry:          admissionRegistry,
		baseDir:           baseDir,
		timeout:           matchTimeout,
		closeFn: func() {
			authCloseFn()
			closeFn()
		},
	}, nil
}

func newQueueStore(postgresDSN string) (service.QueueStore, func(), error) {
	if strings.TrimSpace(postgresDSN) == "" {
		return service.NewInMemoryQueueStore(), func() {}, nil
	}

	store, err := service.NewPostgresQueueStore(context.Background(), postgresDSN)
	if err != nil {
		return nil, nil, err
	}
	return store, store.Close, nil
}

func newAuthService(postgresDSN string) (*service.AuthService, func(), error) {
	clientID := strings.TrimSpace(os.Getenv("ARENA_GITHUB_OAUTH_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("ARENA_GITHUB_OAUTH_CLIENT_SECRET"))
	if clientID == "" && clientSecret == "" {
		return nil, func() {}, nil
	}
	if clientID == "" || clientSecret == "" {
		return nil, nil, fmt.Errorf("ARENA_GITHUB_OAUTH_CLIENT_ID and ARENA_GITHUB_OAUTH_CLIENT_SECRET must be set together")
	}
	if strings.TrimSpace(postgresDSN) == "" {
		return nil, nil, fmt.Errorf("ARENA_SERVICE_POSTGRES_DSN is required when GitHub OAuth is enabled")
	}
	store, err := service.NewPostgresAuthStore(context.Background(), postgresDSN)
	if err != nil {
		return nil, nil, err
	}
	cfg := service.AuthConfig{
		GitHubClientID:       clientID,
		GitHubClientSecret:   clientSecret,
		AllowedReturnOrigins: splitCSV(os.Getenv("ARENA_AUTH_ALLOWED_RETURN_ORIGINS")),
		CookieSigningSecret:  strings.TrimSpace(os.Getenv("ARENA_AUTH_COOKIE_SIGNING_SECRET")),
		LoopbackHTTPOrigin:   strings.TrimSpace(os.Getenv("ARENA_AUTH_LOOPBACK_HTTP_ORIGIN")),
	}
	if os.Getenv("ARENA_AUTH_LOCAL_OIDC_ENABLED") == "1" {
		issuer := strings.TrimSpace(os.Getenv("ARENA_AUTH_LOCAL_OIDC_ISSUER"))
		localProvider, localErr := service.NewLocalOIDCAuthProvider(context.Background(), service.LocalOIDCAuthProviderConfig{
			Issuer: issuer, ClientID: strings.TrimSpace(os.Getenv("ARENA_AUTH_LOCAL_OIDC_CLIENT_ID")), ClientSecret: strings.TrimSpace(os.Getenv("ARENA_AUTH_LOCAL_OIDC_CLIENT_SECRET")),
		})
		if localErr != nil {
			store.Close()
			return nil, nil, localErr
		}
		cfg.LocalOIDC = localProvider
	}
	provider, err := githubAuthProviderFromEnv(clientID, clientSecret)
	if err != nil {
		store.Close()
		return nil, nil, err
	}
	auth, err := service.NewAuthService(cfg, store, provider)
	if err != nil {
		store.Close()
		return nil, nil, err
	}
	return auth, store.Close, nil
}

func githubAuthProviderFromEnv(clientID string, clientSecret string) (service.OAuthIdentityProvider, error) {
	return service.NewGitHubAuthProvider(service.GitHubAuthProviderConfig{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		OAuthBaseURL: os.Getenv("ARENA_AUTH_GITHUB_PROVIDER_OAUTH_BASE_URL"),
		APIBaseURL:   os.Getenv("ARENA_AUTH_GITHUB_PROVIDER_API_BASE_URL"),
	})
}

func (a *cliApp) close() {
	if a == nil || a.closeFn == nil {
		return
	}
	a.closeFn()
}

func (a *cliApp) runOnce(ctx context.Context, submission service.MatchSubmission, workerID string) (service.QueueRecord, error) {
	if _, err := a.commands.Submit(ctx, submission); err != nil {
		return service.QueueRecord{}, err
	}
	worker, err := a.newWorker()
	if err != nil {
		return service.QueueRecord{}, err
	}
	record, err := worker.ProcessNext(ctx, workerID)
	if err != nil {
		return record, err
	}
	return record, nil
}

func (a *cliApp) submitCancel(ctx context.Context, submission service.MatchSubmission) (service.QueueRecord, error) {
	record, err := a.commands.Submit(ctx, submission)
	if err != nil {
		return service.QueueRecord{}, err
	}
	return a.commands.Cancel(ctx, record.Submission.RunID)
}

func (a *cliApp) list(ctx context.Context, stdout io.Writer) error {
	items, err := a.queries.List(ctx)
	if err != nil {
		return err
	}
	return encodeJSON(stdout, items)
}

func (a *cliApp) get(ctx context.Context, runID string, stdout io.Writer) error {
	detail, err := a.queries.Get(ctx, runID)
	if err != nil {
		return err
	}
	return encodeJSON(stdout, detail)
}

func (a *cliApp) read(ctx context.Context, runID string, artifactKind string, stdout io.Writer) error {
	detail, err := a.queries.Get(ctx, runID)
	if err != nil {
		return err
	}
	path, err := selectArtifactPath(detail, artifactKind)
	if err != nil {
		return err
	}
	data, err := a.reader.Read(ctx, path)
	if err != nil {
		return err
	}
	_, err = stdout.Write(data)
	return err
}

func (a *cliApp) newWorker() (*service.Worker, error) {
	invoker, err := service.NewLocalRunnerInvoker(a.baseDir, a.registry, a.timeout)
	if err != nil {
		return nil, err
	}
	invoker.WithBundleStore(a.bundles)
	invoker.WithPublicStateStore(a.publicStates)
	return service.NewWorker(a.queue, invoker, a.persister, a.rankings)
}

func (a *cliApp) rankingGet(ctx context.Context, scope service.RankingScope, stdout io.Writer) error {
	snapshot, err := a.rankings.Get(ctx, scope)
	if err != nil {
		return err
	}
	return encodeJSON(stdout, snapshot)
}

func (a *cliApp) rankingRecompute(ctx context.Context, scope service.RankingScope, stdout io.Writer) error {
	snapshot, err := a.rankings.Recompute(ctx, scope)
	if err != nil {
		return err
	}
	return encodeJSON(stdout, snapshot)
}

func (a *cliApp) rankingVerify(ctx context.Context, scope service.RankingScope, stdout io.Writer) error {
	verification, err := a.rankings.Verify(ctx, scope)
	if err != nil {
		return err
	}
	return encodeJSON(stdout, verification)
}

func (a *cliApp) rankingFacts(ctx context.Context, command string, scope service.RankingScope, fromFlag, untilFlag string, stdout io.Writer) error {
	switch command {
	case "ranking-facts-backfill":
		count, err := a.rankings.BackfillFacts(ctx, scope)
		if err != nil {
			return err
		}
		return encodeJSON(stdout, struct {
			BackfilledRuns int `json:"backfilled_runs"`
		}{BackfilledRuns: count})
	case "ranking-facts-verify":
		verification, err := a.rankings.VerifyFacts(ctx, scope)
		if err != nil {
			return err
		}
		return encodeJSON(stdout, verification)
	default:
		var from, until time.Time
		if fromFlag != "" || untilFlag != "" {
			var err error
			from, err = time.Parse(time.RFC3339, fromFlag)
			if err != nil || from.IsZero() {
				return fmt.Errorf("--from requires a valid RFC 3339 completion time")
			}
			until, err = time.Parse(time.RFC3339, untilFlag)
			if err != nil || until.IsZero() {
				return fmt.Errorf("--until requires a valid RFC 3339 completion time")
			}
		}
		snapshot, err := a.rankings.RecomputeFacts(ctx, scope, from, until)
		if err != nil {
			return err
		}
		return encodeJSON(stdout, snapshot)
	}
}

func (a *cliApp) serve(ctx context.Context, listenAddr string, workerID string, pollInterval time.Duration, stderr io.Writer) error {
	if err := a.auth.ValidateListenAddress(listenAddr); err != nil {
		return err
	}
	worker, err := a.newWorker()
	if err != nil {
		return err
	}
	logger := log.New(stderr, "arena-service: ", log.LstdFlags)
	loop, err := service.NewWorkerLoop(worker, workerID, pollInterval, func(err error) {
		logger.Printf("worker loop error: %v", err)
	})
	if err != nil {
		return err
	}
	api, err := service.NewOperatorAPI(a.commands, a.queries, a.general, a.requests, a.artifactAccess, a.auth, a.rankings)
	if err != nil {
		return err
	}
	api.WithVersion(Version)
	api.WithArtifactAdmission(a.artifactAdmission)
	api.WithBotOwnership(a.botOwnership)
	api.WithWorkerReadiness(loop.Ready)
	publicQueries, err := service.NewPublicQueryService(a.queue, a.publicStates, a.reader)
	if err != nil {
		return err
	}
	publicAPI, err := service.NewPublicAPI(publicQueries)
	if err != nil {
		return err
	}
	root := http.NewServeMux()
	root.Handle("/api/v1-alpha/public/", publicAPI.Handler())
	root.Handle("/", api.Handler())
	server := &http.Server{
		Addr:              listenAddr,
		Handler:           root,
		ReadHeaderTimeout: 5 * time.Second,
	}

	loopErrCh := make(chan error, 1)
	go func() {
		loopErrCh <- loop.Run(ctx)
	}()

	serverErrCh := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			serverErrCh <- err
			return
		}
		serverErrCh <- nil
	}()

	select {
	case err := <-loopErrCh:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		return err
	case err := <-serverErrCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return <-loopErrCh
}

func encodeRecord(stdout io.Writer, record service.QueueRecord) error {
	return encodeJSON(stdout, record)
}

func encodeJSON(stdout io.Writer, value any) error {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func resolveOutputDir(baseDir string, opaque bool, submission *service.MatchSubmission) {
	if submission == nil || submission.OutputDir == "" {
		return
	}
	if opaque {
		return
	}
	parsed, err := url.Parse(submission.OutputDir)
	if err == nil && parsed.Scheme != "" {
		return
	}
	if filepath.IsAbs(submission.OutputDir) {
		submission.OutputDir = filepath.Clean(submission.OutputDir)
		return
	}
	submission.OutputDir = filepath.Join(baseDir, filepath.Clean(submission.OutputDir))
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}

func createSignupInvite(stdout io.Writer, postgresDSN string, role string, ttl time.Duration) error {
	if strings.TrimSpace(postgresDSN) == "" {
		return fmt.Errorf("--postgres-dsn or ARENA_SERVICE_POSTGRES_DSN is required")
	}
	if ttl <= 0 {
		return fmt.Errorf("--ttl must be greater than zero")
	}
	store, err := service.NewPostgresAuthStore(context.Background(), postgresDSN)
	if err != nil {
		return err
	}
	defer store.Close()
	record, err := store.CreateSignupInvite(context.Background(), role, time.Now().UTC().Add(ttl))
	if err != nil {
		return err
	}
	return encodeJSON(stdout, record)
}

func resolveRunIDFlag(runID string, deprecatedSubmissionID string) string {
	if strings.TrimSpace(runID) != "" {
		return strings.TrimSpace(runID)
	}
	return strings.TrimSpace(deprecatedSubmissionID)
}

func loadArtifactRuntimeFromEnv() (artifactRuntimeConfig, error) {
	cfg := artifactRuntimeConfig{
		backend:         strings.TrimSpace(os.Getenv("ARENA_SERVICE_ARTIFACT_BACKEND")),
		bucket:          strings.TrimSpace(os.Getenv("ARENA_SERVICE_ARTIFACT_R2_BUCKET")),
		endpoint:        strings.TrimSpace(os.Getenv("ARENA_SERVICE_ARTIFACT_R2_S3_ENDPOINT")),
		accessKeyID:     strings.TrimSpace(os.Getenv("ARENA_SERVICE_ARTIFACT_R2_ACCESS_KEY_ID")),
		secretAccessKey: strings.TrimSpace(os.Getenv("ARENA_SERVICE_ARTIFACT_R2_SECRET_ACCESS_KEY")),
	}
	if cfg.backend == "" {
		cfg.backend = "filesystem"
	}
	switch cfg.backend {
	case "filesystem":
		return cfg, nil
	case "r2":
		if cfg.bucket == "" || cfg.endpoint == "" || cfg.accessKeyID == "" || cfg.secretAccessKey == "" {
			return artifactRuntimeConfig{}, fmt.Errorf("ARENA_SERVICE_ARTIFACT_R2_BUCKET, ARENA_SERVICE_ARTIFACT_R2_S3_ENDPOINT, ARENA_SERVICE_ARTIFACT_R2_ACCESS_KEY_ID, and ARENA_SERVICE_ARTIFACT_R2_SECRET_ACCESS_KEY are required when ARENA_SERVICE_ARTIFACT_BACKEND=r2")
		}
		return cfg, nil
	default:
		return artifactRuntimeConfig{}, fmt.Errorf("unsupported ARENA_SERVICE_ARTIFACT_BACKEND %q", cfg.backend)
	}
}

func newArtifactRuntime(ctx context.Context, baseDir string, cfg artifactRuntimeConfig) (artifactRuntime, error) {
	switch cfg.backend {
	case "", "filesystem":
		bundles, err := service.NewFilesystemBundleStore(filepath.Join(baseDir, "artifact-bundles"))
		if err != nil {
			return artifactRuntime{}, err
		}
		reader := service.NewDefaultArtifactReader(nil)
		rankingStore, err := service.NewLocalRankingSnapshotStore(baseDir)
		if err != nil {
			return artifactRuntime{}, err
		}
		return artifactRuntime{
			reader:         reader,
			artifactAccess: service.DirectArtifactAccessIssuer{},
			persister:      service.LocalTerminalPersister{},
			rankingStore:   rankingStore,
			bundles:        bundles,
		}, nil
	case "r2":
		store, err := service.NewS3ArtifactStore(ctx, service.S3ArtifactConfig{
			Bucket:          cfg.bucket,
			Endpoint:        cfg.endpoint,
			AccessKeyID:     cfg.accessKeyID,
			SecretAccessKey: cfg.secretAccessKey,
		})
		if err != nil {
			return artifactRuntime{}, err
		}
		persister, err := service.NewS3TerminalPersister(store)
		if err != nil {
			return artifactRuntime{}, err
		}
		rankingStore, err := service.NewS3RankingSnapshotStore(store)
		if err != nil {
			return artifactRuntime{}, err
		}
		reader := service.NewDefaultArtifactReader(store)
		bundles, err := service.NewS3BundleStore(store)
		if err != nil {
			return artifactRuntime{}, err
		}
		return artifactRuntime{
			reader:         reader,
			artifactAccess: service.NewS3ArtifactAccessIssuer(store),
			persister:      persister,
			rankingStore:   rankingStore,
			bundles:        bundles,
		}, nil
	default:
		return artifactRuntime{}, fmt.Errorf("unsupported artifact backend %q", cfg.backend)
	}
}

func loadSubmission(path string, stdin io.Reader) (service.MatchSubmission, error) {
	var reader io.Reader
	switch path {
	case "-":
		reader = stdin
	default:
		// #nosec G304 -- the operator explicitly chooses the local submission file.
		file, err := os.Open(path)
		if err != nil {
			return service.MatchSubmission{}, err
		}
		defer file.Close()
		reader = file
	}

	var submission service.MatchSubmission
	dec := json.NewDecoder(reader)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&submission); err != nil {
		return service.MatchSubmission{}, fmt.Errorf("decode submission: %w", err)
	}
	if submission.RunKind == "" {
		submission.RunKind = service.RunKindInitial
	}
	return submission, nil
}

func rankingScopeFromFlags(gameID, gameVersion, rulesetVersion string) service.RankingScope {
	return service.RankingScope{
		GameID:         gameID,
		GameVersion:    gameVersion,
		RulesetVersion: rulesetVersion,
	}
}

func selectArtifactPath(detail service.MatchDetail, artifactKind string) (string, error) {
	switch {
	case artifactKind == "result-summary":
		if detail.ResultSummaryPath == "" {
			return "", fmt.Errorf("artifact result-summary is not available")
		}
		return detail.ResultSummaryPath, nil
	case artifactKind == "record":
		if detail.RecordPath == "" {
			return "", fmt.Errorf("artifact record is not available")
		}
		return detail.RecordPath, nil
	case artifactKind == "snapshot":
		if detail.ReplayInputs == nil || detail.ReplayInputs.SnapshotPath == "" {
			return "", fmt.Errorf("artifact snapshot is not available")
		}
		return detail.ReplayInputs.SnapshotPath, nil
	case artifactKind == "history":
		if detail.ReplayInputs == nil || detail.ReplayInputs.HistoryPath == "" {
			return "", fmt.Errorf("artifact history is not available")
		}
		return detail.ReplayInputs.HistoryPath, nil
	case artifactKind == "exported-snapshot":
		if detail.ReplayInputs == nil || detail.ReplayInputs.ExportedSnapshotPath == "" {
			return "", fmt.Errorf("artifact exported-snapshot is not available")
		}
		return detail.ReplayInputs.ExportedSnapshotPath, nil
	case strings.HasPrefix(artifactKind, "stderr:"):
		playerID := strings.TrimPrefix(artifactKind, "stderr:")
		if playerID == "" {
			return "", fmt.Errorf("artifact stderr requires a player id")
		}
		path := detail.PlayerStderrPaths[playerID]
		if path == "" {
			return "", fmt.Errorf("artifact stderr for player %q is not available", playerID)
		}
		return path, nil
	default:
		return "", fmt.Errorf("unsupported artifact %q", artifactKind)
	}
}
