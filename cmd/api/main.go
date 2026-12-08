// Command api runs the reconciliation HTTP API. It opens only the recon_app
// role pool, serves the fifteen documented routes, and shuts down gracefully on
// SIGINT/SIGTERM. The daily-report and case-file PDF paths require a local
// Chrome/Chromium; HTML is independent of it.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/api"
	"github.com/TamasGorgics/recon-agent/internal/api/webhook"
	"github.com/TamasGorgics/recon-agent/internal/approval"
	"github.com/TamasGorgics/recon-agent/internal/approval/slack"
	"github.com/TamasGorgics/recon-agent/internal/approval/state"
	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/bizdays"
	"github.com/TamasGorgics/recon-agent/internal/casefile"
	"github.com/TamasGorgics/recon-agent/internal/cases"
	caselifecycle "github.com/TamasGorgics/recon-agent/internal/cases/lifecycle"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/ingest"
	"github.com/TamasGorgics/recon-agent/internal/limits"
	"github.com/TamasGorgics/recon-agent/internal/match"
	"github.com/TamasGorgics/recon-agent/internal/metrics"
	"github.com/TamasGorgics/recon-agent/internal/periods"
	"github.com/TamasGorgics/recon-agent/internal/policy"
	"github.com/TamasGorgics/recon-agent/internal/policy/verify"
	"github.com/TamasGorgics/recon-agent/internal/reports"
	"github.com/TamasGorgics/recon-agent/internal/telemetry"
)

// Phoenix link configuration. Both values are non-secret and optional; the
// defaults point at the local compose Phoenix UI. Invalid values are handled
// by casefile.BuildPhoenixURL, which omits the link instead of failing a render.
const (
	envPhoenixUIURL   = "PHOENIX_UI_URL"
	envPhoenixProject = "PHOENIX_PROJECT"
)

// phoenixConfigFromEnv reads the optional Phoenix UI link configuration with
// the documented defaults. It never treats the values as secrets and performs
// no request.
func phoenixConfigFromEnv() casefile.PhoenixConfig {
	base := strings.TrimSpace(os.Getenv(envPhoenixUIURL))
	if base == "" {
		base = casefile.DefaultPhoenixBaseURL
	}
	project := strings.TrimSpace(os.Getenv(envPhoenixProject))
	if project == "" {
		project = casefile.DefaultPhoenixProject
	}
	return casefile.PhoenixConfig{BaseURL: base, Project: project}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "api: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateAPIRuntime(); err != nil {
		return err
	}
	logger, err := buildLogger(cfg.Log.Level)
	if err != nil {
		return err
	}

	return runWithTelemetry(ctx, logger, func(ctx context.Context, provider *telemetry.Provider) error {
		return serveAPI(ctx, cfg, logger, provider)
	})
}

// serveAPI owns the database/server lifecycle. Telemetry shutdown is handled
// by runWithTelemetry after this function returns, so HTTP is drained first.
func serveAPI(ctx context.Context, cfg config.Config, logger *slog.Logger, telemetryProvider *telemetry.Provider) error {
	app, err := db.OpenRole(ctx, db.RoleApp, cfg.Database.AppURL)
	if err != nil {
		return fmt.Errorf("open recon_app pool: %w", err)
	}
	defer app.Close()

	clk := clock.Real{}
	// One process registry is created before the instrumented services so the
	// matcher, case service, and /metrics endpoint share the same counters.
	processMetrics, err := metrics.New(metrics.Options{
		Component:        "api",
		GoCollector:      true,
		ProcessCollector: true,
		Queryer:          app.Pool,
		GatherTimeout:    cfg.Metrics.GatherTimeout,
		Logger:           logger,
	})
	if err != nil {
		return fmt.Errorf("build metrics registry: %w", err)
	}
	matchObserver := metrics.NewMatchObserver(processMetrics)
	caseObserver := metrics.NewCasesObserver(processMetrics, "api")
	limitsObserver := metrics.NewLimitsObserver(processMetrics)
	approvalObserver := metrics.NewApprovalObserver(processMetrics)
	ingestActor, err := audit.SystemActor("ingest")
	if err != nil {
		return err
	}
	ingester, err := ingest.New(ingest.Options{
		DB:      app.Pool,
		Clock:   clk,
		Actor:   ingestActor,
		Sources: cfg.Ingest,
	})
	if err != nil {
		return fmt.Errorf("build ingester: %w", err)
	}
	matchActor, err := audit.SystemActor("matcher")
	if err != nil {
		return err
	}
	calendars, err := bizdays.NewSources(cfg.Ingest)
	if err != nil {
		return fmt.Errorf("build source calendars: %w", err)
	}
	lifecycleService, err := caselifecycle.NewService(caselifecycle.Options{
		DB:                               app.Pool,
		Clock:                            clk,
		Sources:                          calendars,
		MissingSettlementSLABusinessDays: cfg.Cases.MissingSettlementSLABusinessDays,
	})
	if err != nil {
		return fmt.Errorf("build case lifecycle service: %w", err)
	}
	matcher, err := match.New(match.Options{
		DB:        app.Pool,
		Clock:     clk,
		Actor:     matchActor,
		Config:    cfg.Match,
		LateMatch: lifecycleService.ReconcileLateMatchHook,
		Observer:  matchObserver,
	})
	if err != nil {
		return fmt.Errorf("build matcher: %w", err)
	}
	caseActor, err := audit.SystemActor("cases")
	if err != nil {
		return err
	}
	caseService, err := cases.NewService(app.Pool, clk, caseActor,
		cases.WithCaseTouchedHook(lifecycleService.OnIngestTouchedCase),
		cases.WithObserver(caseObserver))
	if err != nil {
		return fmt.Errorf("build case service: %w", err)
	}

	loadedPolicy, err := policy.LoadFile(cfg.Policy.File)
	if err != nil {
		return fmt.Errorf("load policy: %w", err)
	}
	policyEngine, err := policy.NewEngine(loadedPolicy, policy.Options{
		CustomerFundsAccounts: cfg.Ledger.CustomerFundsAccounts,
	})
	if err != nil {
		return fmt.Errorf("build policy engine: %w", err)
	}
	verificationService, err := verify.NewService(app.Pool, verify.OptionsFromConfig(cfg.Verifier))
	if err != nil {
		return fmt.Errorf("build verifier: %w", err)
	}
	limitService, err := limits.NewService(limits.Options{
		Pool:     app.Pool,
		Clock:    clk,
		Config:   cfg.AutoApplyLimits,
		Observer: limitsObserver,
	})
	if err != nil {
		return fmt.Errorf("build limits service: %w", err)
	}
	stateService, err := state.NewService(app.Pool, clk)
	if err != nil {
		return fmt.Errorf("build proposal state service: %w", err)
	}
	approvalService, err := approval.NewService(approval.Options{
		Pool:              app.Pool,
		Clock:             clk,
		State:             stateService,
		Verifier:          approval.VerifierAdapter{Service: verificationService},
		Limits:            limitService,
		Policy:            approval.Policy{Engine: policyEngine, Loaded: loadedPolicy},
		OnProposalClosed:  lifecycleService.OnProposalClosed,
		InfoRequestedHook: lifecycleService.RequestInfo,
		Telemetry:         telemetryProvider,
		Observer:          approvalObserver,
	})
	if err != nil {
		return fmt.Errorf("build approval service: %w", err)
	}

	slackClient, err := slack.NewClient(slack.ClientOptions{
		BotToken: cfg.Slack.BotToken,
		Clock:    clk,
	})
	if err != nil {
		return fmt.Errorf("build slack client: %w", err)
	}
	interactions, err := slack.NewInteractionHandler(slack.InteractionOptions{
		DB:        app.Pool,
		Queryer:   app.Pool,
		Decisions: approvalService,
		Client:    slackClient,
		Clock:     clk,
		Logger:    logger,
	})
	if err != nil {
		return fmt.Errorf("build slack interaction handler: %w", err)
	}
	// One verifier for the process: the replay cache is intentionally shared
	// across concurrent Slack callbacks. X-Slack-Retry-Num exempts a Slack
	// retry from the replay marker only; HMAC and timestamp are always
	// checked.
	signatureVerifier, err := webhook.New(webhook.Options{
		Secret:             []byte(cfg.Slack.SigningSecret),
		SignatureHeader:    "X-Slack-Signature",
		TimestampHeader:    "X-Slack-Request-Timestamp",
		Tolerance:          5 * time.Minute,
		MaxBodyBytes:       1 << 20,
		Replay:             webhook.NewMemoryReplayCache(0),
		ReplayExemptHeader: "X-Slack-Retry-Num",
		Clock:              clk,
		Logger:             logger,
	})
	if err != nil {
		return fmt.Errorf("build slack signature verifier: %w", err)
	}

	store := api.NewPostgresStore(app.Pool)
	// The report source opens its own read-only REPEATABLE READ transaction per
	// request. The PDF renderer discovers Chrome lazily so an environment
	// without a browser still serves HTML and every other route.
	reportSource, err := reports.NewSQLSource(app.Pool)
	if err != nil {
		return fmt.Errorf("build report source: %w", err)
	}
	reportService, err := reports.NewService(reports.ServiceOptions{
		Source: reportSource,
		PDF:    &reports.ChromePDF{},
		Clock:  clk,
	})
	if err != nil {
		return fmt.Errorf("build report service: %w", err)
	}
	// Period close/reopen and the period list use the app-role pool; the
	// service owns its transactions and takes the shared period advisory lock.
	periodService := periods.NewService(app.Pool, clk, cfg.Ledger)
	handler, err := api.New(api.Options{
		Config:     cfg.API,
		Keys:       cfg.API.Keys,
		Logger:     logger,
		Clock:      clk,
		Ingest:     ingester,
		Matcher:    matcher,
		Cases:      caseService,
		CaseReader: store,
		CaseFile:   store,
		// One PDF adapter for the process: Chrome discovery stays lazy, so an
		// environment without a browser still serves every HTML route and
		// returns the gated 500 only for format=pdf.
		CaseFilePDF:     &reports.ChromePDF{},
		CaseFilePhoenix: phoenixConfigFromEnv(),
		Proposals:       store,
		Switches:        api.NewSwitchWriter(app.Pool, clk),
		Decisions:       approvalService,
		Reports:         reportService,
		Periods:         periodService,
		Metrics:         processMetrics,
		UI:              cfg.UI,
		UIStore:         store,

		SignatureAuth:     signatureVerifier.Middleware,
		SlackInteractions: interactions,
	})
	if err != nil {
		return fmt.Errorf("build api: %w", err)
	}

	server := &http.Server{
		Addr:              cfg.API.Addr,
		Handler:           handler.Handler(),
		ReadHeaderTimeout: cfg.API.ReadHeaderTimeout,
		ReadTimeout:       cfg.API.ReadTimeout,
		WriteTimeout:      cfg.API.WriteTimeout,
		IdleTimeout:       cfg.API.IdleTimeout,
		MaxHeaderBytes:    cfg.API.MaxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.ListenAndServe()
	}()
	logger.Info("api listening",
		"addr", cfg.API.Addr,
		"viewer_keys", countKeys(cfg.API.Keys, config.RoleViewer),
		"approver_keys", countKeys(cfg.API.Keys, config.RoleApprover),
		"admin_keys", countKeys(cfg.API.Keys, config.RoleAdmin),
	)

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.API.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

func buildLogger(levelText string) (*slog.Logger, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(levelText)); err != nil {
		return nil, fmt.Errorf("invalid log level %q", levelText)
	}
	return telemetry.NewLogger(os.Stdout, level), nil
}

func countKeys(keys []config.APIKey, role config.Role) int {
	count := 0
	for _, key := range keys {
		if key.Role == role {
			count++
		}
	}
	return count
}
