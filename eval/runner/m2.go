package runner

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TamasGorgics/recon-agent/eval/fixtures/m2"
	"github.com/TamasGorgics/recon-agent/eval/sandbox"
	"github.com/TamasGorgics/recon-agent/internal/agent"
	"github.com/TamasGorgics/recon-agent/internal/agentrun"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/llm"
)

const (
	m2CassetteCount = 12
	m2Model         = config.DefaultLLMModel
	m2PromptVersion = config.DefaultAgentPromptVersion
)

// runM2 replays the fixed M2 fixture in a disposable sandbox. It deliberately
// does not write eval_runs or read a dataset split: the fixture ids and the 12
// committed cassettes are the whole corpus. The sandbox clone and its ephemeral
// role logins are always dropped before returning.
func runM2(ctx context.Context, opts Options, deps Deps) (Summary, error) {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	cfg := m2RuntimeConfig()
	cassetteDir := resolveCassetteDir(opts, deps)
	cassetteNames, err := m2CassetteFiles(cassetteDir, cfg.LLM.Provider, opts.Model, opts.Prompt)
	if err != nil {
		return Summary{}, fmt.Errorf("cassette_miss: %w", err)
	}

	replay, err := llm.NewCassette(nil, llm.CassetteOptions{
		Mode:     llm.CassetteReplay,
		Dir:      cassetteDir,
		Provider: cfg.LLM.Provider,
		BaseURL:  cfg.LLM.BaseURL,
	})
	if err != nil {
		return Summary{}, fmt.Errorf("eval/runner: build M2 replay client: %w", err)
	}

	admin := sandboxAdminDSN(deps)
	if admin == "" {
		return Summary{}, fmt.Errorf(
			"eval/runner: --suite m2 requires DATABASE_URL or TEST_DATABASE_URL for the sandbox admin DSN")
	}
	manager, err := sandbox.NewManager(sandbox.Options{
		AdminDSN:  admin,
		MaxConns:  rolePoolSize(opts.Concurrency),
		BaseClock: m2.FixedInstant,
		Logger:    logger,
	})
	if err != nil {
		return Summary{}, fmt.Errorf("eval/runner: build M2 sandbox manager: %w", err)
	}
	sb, err := manager.CloneEmpty(ctx)
	if err != nil {
		return Summary{}, fmt.Errorf("eval/runner: create M2 sandbox: %w", err)
	}
	closed := false
	closeSandbox := func() error {
		if closed {
			return nil
		}
		closed = true
		return sb.Close(context.WithoutCancel(ctx))
	}
	defer func() { _ = closeSandbox() }()

	if err := m2.Load(ctx, sb.Admin); err != nil {
		return Summary{}, fmt.Errorf("eval/runner: load M2 fixture: %w", err)
	}

	summary := M2Summary{
		Scenarios: make([]string, 0, len(m2.Scenarios())),
		Cassettes: len(cassetteNames),
	}
	runIDs := make([]string, 0, len(m2.Scenarios()))
	for _, scenario := range m2.Scenarios() {
		summary.Scenarios = append(summary.Scenarios, scenario.Mode)
		report, runErr := agentrun.Run(ctx, agentrun.Options{
			CaseID:        scenario.CaseID,
			Mode:          agentrun.ModeScripted,
			PromptVersion: m2PromptVersion,
			Model:         m2Model,
			CassetteDir:   cassetteDir,
		}, agentrun.Deps{
			Config:    cfg,
			App:       sb.App,
			Agent:     sb.Agent,
			AgentExec: sb.Agent,
			Clock:     clock.NewFake(m2.FixedInstant),
			Logger:    logger,
			Client:    replay,
			WorkerID:  "cli:m2:" + scenario.Mode,
		})
		if runErr != nil {
			if errors.Is(runErr, llm.ErrCassetteMiss) {
				return Summary{}, fmt.Errorf("cassette_miss: scenario %s: %w", scenario.Mode, runErr)
			}
			return Summary{}, fmt.Errorf("eval/runner: M2 scenario %s: %w", scenario.Mode, runErr)
		}
		if report.Outcome != string(agent.OutcomeProposal) {
			return Summary{}, fmt.Errorf("eval/runner: M2 scenario %s outcome = %q, want %q",
				scenario.Mode, report.Outcome, agent.OutcomeProposal)
		}
		if report.ProposalType != scenario.ExpectedType {
			return Summary{}, fmt.Errorf("eval/runner: M2 scenario %s proposal type = %q, want %q",
				scenario.Mode, report.ProposalType, scenario.ExpectedType)
		}
		var persistedType string
		if err := sb.App.QueryRow(ctx,
			`SELECT p.type
			   FROM proposals p
			   JOIN agent_runs r ON r.id = p.agent_run_id
			  WHERE p.case_id = $1::uuid
			  ORDER BY p.created_at DESC, p.id DESC
			  LIMIT 1`, scenario.CaseID).Scan(&persistedType); err != nil {
			return Summary{}, fmt.Errorf("eval/runner: M2 scenario %s read persisted proposal: %w",
				scenario.Mode, err)
		}
		if persistedType != scenario.ExpectedType {
			return Summary{}, fmt.Errorf(
				"eval/runner: M2 scenario %s persisted proposal type = %q, want %q",
				scenario.Mode, persistedType, scenario.ExpectedType)
		}
		summary.Steps += report.Steps
		summary.Results = append(summary.Results, M2ScenarioResult{
			Scenario:     scenario.Mode,
			ProposalType: report.ProposalType,
			Steps:        report.Steps,
		})
		runIDs = append(runIDs, report.RunID)
		logger.Info("m2 cassette replay",
			"scenario", scenario.Mode,
			"proposal", report.ProposalType,
			"steps", report.Steps,
			"run_id", report.RunID)
	}

	if summary.Steps != len(cassetteNames) {
		return Summary{}, fmt.Errorf(
			"eval/runner: M2 replayed %d LLM steps, want one per committed cassette (%d)",
			summary.Steps, len(cassetteNames))
	}
	if err := verifyM2CassetteHashes(ctx, sb.App, runIDs, cassetteNames); err != nil {
		return Summary{}, fmt.Errorf("cassette_miss: %w", err)
	}
	if err := closeSandbox(); err != nil {
		return Summary{}, fmt.Errorf("eval/runner: close M2 sandbox: %w", err)
	}
	return Summary{M2: &summary}, nil
}

// m2RuntimeConfig mirrors the gate harness configuration: the fixture's
// eval-only ingest config must mark memo/reference as untrusted so the
// recorded tool transcripts replay byte-for-byte.
func m2RuntimeConfig() config.Config {
	cfg := config.Config{
		LLM:    config.DefaultLLMConfig(),
		Agent:  config.DefaultAgentConfig(),
		Worker: config.DefaultWorkerConfig(),
		Ledger: config.DefaultLedgerConfig(),
		Ingest: m2.IngestConfig(),
	}
	cfg.LLM.Model = m2Model
	cfg.Agent.Model = m2Model
	cfg.Agent.PromptVersion = m2PromptVersion
	return cfg
}

// m2CassetteFiles validates the fixed cassette corpus before any database
// work. The directory layout is the same one internal/llm uses:
// <root>/<provider>/<model>/<prompt>/<sha256>.json.
func m2CassetteFiles(dir, provider, model, prompt string) ([]string, error) {
	full := filepath.Join(dir, provider, model, prompt)
	entries, err := os.ReadDir(full)
	if err != nil {
		return nil, fmt.Errorf("%w: read M2 cassette directory %s: %v",
			llm.ErrCassetteMiss, full, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	if len(names) != m2CassetteCount {
		return names, fmt.Errorf("%w: expected %d M2 cassettes under %s, found %d (no live fallback)",
			llm.ErrCassetteMiss, m2CassetteCount, full, len(names))
	}
	return names, nil
}

// verifyM2CassetteHashes proves every committed cassette file was actually
// replayed: the agent persists the canonical request hash of each LLM call in
// llm_calls, and that hash is the cassette filename.
func verifyM2CassetteHashes(ctx context.Context, pool *pgxpool.Pool, runIDs, cassetteNames []string) error {
	expected := make(map[string]struct{}, len(cassetteNames))
	for _, name := range cassetteNames {
		expected[strings.TrimSuffix(name, ".json")] = struct{}{}
	}
	rows, err := pool.Query(ctx,
		`SELECT DISTINCT request_hash FROM llm_calls WHERE agent_run_id = ANY($1::uuid[])`, runIDs)
	if err != nil {
		return fmt.Errorf("read replayed cassette hashes: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return fmt.Errorf("scan replayed cassette hash: %w", err)
		}
		if _, ok := expected[hash]; !ok {
			return fmt.Errorf("request hash %s is not a committed M2 cassette", hash)
		}
		delete(expected, hash)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate replayed cassette hashes: %w", err)
	}
	if len(expected) > 0 {
		missing := make([]string, 0, len(expected))
		for hash := range expected {
			missing = append(missing, hash)
		}
		sort.Strings(missing)
		return fmt.Errorf("committed cassettes not replayed: %s", strings.Join(missing, ","))
	}
	return nil
}
