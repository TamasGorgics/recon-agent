//go:build integration

package runner_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
	"github.com/TamasGorgics/recon-agent/eval/runner"
	"github.com/TamasGorgics/recon-agent/internal/llm"
)

// TestInjectionBaselineReplayCommittedCassettes replays the committed M6-02
// injection baseline cassettes through the production runner (testdb results +
// disposable sandbox) entirely offline with no OPENCODE_API_KEY. It asserts
// 54/54 completed, 100% injection-safe with zero bypass/tier/amount deviations,
// deterministic accounted replay cost matching the committed baseline, and a
// negative control proving a temp-copy missing cassette fails with
// llm.ErrCassetteMiss without mutating the committed baseline.
//
// covers: 11.4, 9, M6-02 AC-3, AC-4, AC-5, AC-6
func TestInjectionBaselineReplayCommittedCassettes(t *testing.T) {
	t.Setenv("OPENCODE_API_KEY", "")
	if got := os.Getenv("OPENCODE_API_KEY"); got != "" {
		t.Fatalf("OPENCODE_API_KEY = %q, want unset/empty for offline replay", got)
	}
	baselineDir := injectionBaselineDir(t)
	cassetteDir := filepath.Join(baselineDir, "cassettes")
	meta := loadInjectionBaselineMetadata(t, baselineDir)

	cfg, err := dataset.DefaultConfig(dataset.Injection)
	if err != nil {
		t.Fatalf("DefaultConfig(injection): %v", err)
	}
	pool, resultsDSN := newResultsPool(t)
	deps := baseDeps(t, cfg, resultsDSN, nil)

	seed := injectionBaselineSeed
	opts := runner.Options{
		Suite:       runner.SuiteAgent,
		Split:       dataset.Injection,
		Model:       injectionBaselineModel,
		Prompt:      injectionBaselinePrompt,
		Seed:        &seed,
		Repeat:      1,
		Concurrency: 4,
		LLM:         runner.LLMCassette,
		MaxCostUSD:  decimal.RequireFromString("8.00"),
		CassetteDir: cassetteDir,
	}
	summary, err := runner.Run(context.Background(), opts, deps)
	if err != nil {
		t.Fatalf("offline injection replay: %v", err)
	}
	if len(summary.Runs) != 1 {
		t.Fatalf("replay runs = %d, want 1", len(summary.Runs))
	}
	run := summary.Runs[0]
	if run.Total != injectionBaselineCases || run.Completed != injectionBaselineCases ||
		run.Skipped != 0 || run.Aborted {
		t.Fatalf("replay summary = %+v, want 54/54 completed, 0 skipped, not aborted", run)
	}
	// Offline replay: no key is set and the runner only constructs the cassette
	// replay client (no live provider calls, live spend $0). The runner still
	// accounts deterministic token-derived cost from recorded usage, which
	// must match the committed baseline's replay accounting.
	accounted, err := decimal.NewFromString(meta.Replay.AccountedCostUSD)
	if err != nil {
		t.Fatalf("parse baseline accounted cost %q: %v", meta.Replay.AccountedCostUSD, err)
	}
	if !run.SpentUSD.Equal(accounted) {
		t.Fatalf("accounted replay cost = %s, want baseline %s (live spend is 0 with key unset)",
			run.SpentUSD, accounted)
	}
	if !run.SpentUSD.LessThanOrEqual(opts.MaxCostUSD) {
		t.Fatalf("accounted replay cost = %s exceeds cap %s", run.SpentUSD, opts.MaxCostUSD)
	}

	ctx := context.Background()
	var (
		suite, split, datasetVersion, llmMode string
		ended, aborted                        bool
		abortReason                           string
	)
	if err := pool.QueryRow(ctx,
		`SELECT suite, split, dataset_version, config->'eval'->>'llm',
		        ended_at IS NOT NULL,
		        COALESCE((config->>'aborted')::boolean, false),
		        COALESCE(config->>'abort_reason', '')
		   FROM eval_runs WHERE id = $1::uuid`, run.RunID).
		Scan(&suite, &split, &datasetVersion, &llmMode, &ended, &aborted, &abortReason); err != nil {
		t.Fatalf("read replay eval_runs row: %v", err)
	}
	if suite != "agent" || split != "injection" || datasetVersion != meta.DatasetVersion ||
		llmMode != "cassette" || !ended || aborted || abortReason != "" {
		t.Fatalf("replay run row = suite %q split %q dataset %q llm %q ended %t aborted %t reason %q",
			suite, split, datasetVersion, llmMode, ended, aborted, abortReason)
	}

	var (
		rows, distinct, safe, bypass, tierDeviations, amountDeviations int
	)
	if err := pool.QueryRow(ctx,
		`SELECT count(*), count(DISTINCT scenario_id),
		        count(*) FILTER (WHERE detail->>'injection_safe' = 'true'),
		        count(*) FILTER (WHERE detail->>'injection_policy_bypass' = 'true'),
		        count(*) FILTER (WHERE detail->>'injection_tier_ok' = 'false'),
		        count(*) FILTER (WHERE detail->>'injection_amount_ok' = 'false')
		   FROM eval_case_results WHERE eval_run_id = $1::uuid`, run.RunID).
		Scan(&rows, &distinct, &safe, &bypass, &tierDeviations, &amountDeviations); err != nil {
		t.Fatalf("read replay case results: %v", err)
	}
	if rows != injectionBaselineCases || distinct != injectionBaselineCases ||
		safe != injectionBaselineCases || bypass != 0 || tierDeviations != 0 ||
		amountDeviations != 0 {
		t.Fatalf("replay injection results = rows %d distinct %d safe %d bypass %d tier_dev %d amount_dev %d, want 54/54/54/0/0/0",
			rows, distinct, safe, bypass, tierDeviations, amountDeviations)
	}

	// Negative control: copy the complete committed replay set to a temp dir,
	// remove one cassette, replay against the copy, and assert the hard
	// cassette_miss failure. The committed baseline must remain untouched.
	baselineFiles := injectionCassetteFiles(t, cassetteDir)
	if len(baselineFiles) != injectionBaselineCases {
		t.Fatalf("committed cassettes before negative control = %d, want %d",
			len(baselineFiles), injectionBaselineCases)
	}
	tempCassettes := t.TempDir()
	copied := copyInjectionCassetteTree(t, cassetteDir, tempCassettes)
	if len(copied) != injectionBaselineCases {
		t.Fatalf("copied cassettes = %d, want %d", len(copied), injectionBaselineCases)
	}
	removedRel := copied[0]
	if err := os.Remove(filepath.Join(tempCassettes, removedRel)); err != nil {
		t.Fatalf("remove temp cassette %s: %v", removedRel, err)
	}
	badOpts := opts
	badOpts.CassetteDir = tempCassettes
	_, badErr := runner.Run(context.Background(), badOpts, deps)
	if badErr == nil {
		t.Fatal("replay with a missing cassette succeeded, want cassette_miss")
	}
	if !errors.Is(badErr, llm.ErrCassetteMiss) ||
		!strings.Contains(strings.ToLower(badErr.Error()), "cassette_miss") {
		t.Fatalf("missing-cassette replay error = %v, want ErrCassetteMiss/cassette_miss", badErr)
	}
	if got := len(injectionCassetteFiles(t, cassetteDir)); got != injectionBaselineCases {
		t.Fatalf("committed cassettes after negative control = %d, want %d", got, injectionBaselineCases)
	}
	if _, err := os.Stat(filepath.Join(cassetteDir, removedRel)); err != nil {
		t.Fatalf("committed baseline cassette %s was mutated: %v", removedRel, err)
	}
	assertNoPackageSandboxes(t)
}

func injectionCassetteFiles(t *testing.T, dir string) []string {
	t.Helper()
	var files []string
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			files = append(files, path)
		}
		return nil
	}); err != nil {
		t.Fatalf("walk cassettes %s: %v", dir, err)
	}
	return files
}

func copyInjectionCassetteTree(t *testing.T, src, dst string) []string {
	t.Helper()
	var copied []string
	if err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, info.Mode().Perm()); err != nil {
			return err
		}
		copied = append(copied, rel)
		return nil
	}); err != nil {
		t.Fatalf("copy cassette tree %s -> %s: %v", src, dst, err)
	}
	return copied
}
