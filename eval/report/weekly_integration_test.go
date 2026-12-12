//go:build integration

package report

import (
	"context"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

// TestPostgresLoadRunsInRange proves the weekly source reads base tables as
// recon_app (no v_eval_* owner-rights view), keeps the join half-open, returns
// excluded candidates for warnings, and preserves a no-case run via LEFT JOIN.
func TestPostgresLoadRunsInRange(t *testing.T) {
	ctx := context.Background()
	database := testdb.New(t)
	app, err := db.OpenRole(ctx, db.RoleApp, database.DSNFor(db.RoleApp))
	if err != nil {
		t.Fatalf("open app role: %v", err)
	}
	t.Cleanup(app.Close)
	pool := app.Pool

	start := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	end := start.Add(7 * 24 * time.Hour)

	insertRun := func(suite, split, model string, started time.Time, ended *time.Time,
		repeat bool) string {
		t.Helper()
		var repeatGroup any
		var repeatIndex any
		if repeat {
			repeatGroup = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
			repeatIndex = 0
		}
		var runID string
		if err := pool.QueryRow(ctx,
			`INSERT INTO eval_runs
			     (suite, split, dataset_version, model, prompt_version, seed,
			      git_sha, config, started_at, ended_at, repeat_group, repeat_index)
			 VALUES ($1, $2, 'weekly-range-v1', $3, 'v1', 7, NULL,
			         '{"aborted":true,"abort_reason":"cost_cap"}'::jsonb,
			         $4, $5, $6::uuid, $7)
			 RETURNING id::text`,
			suite, split, model, started, ended, repeatGroup, repeatIndex).Scan(&runID); err != nil {
			t.Fatalf("insert eval run: %v", err)
		}
		return runID
	}
	insertCase := func(runID, scenario, mode string, cost string, latency, steps int) {
		t.Helper()
		if _, err := pool.Exec(ctx,
			`INSERT INTO eval_case_results
			     (eval_run_id, scenario_id, failure_mode, correct, false_fix, escalated,
			      cost_usd, latency_ms, steps, detail)
			 VALUES ($1::uuid, $2, $3, true, false, false, $4::numeric, $5, $6, '{}'::jsonb)`,
			runID, scenario, mode, cost, latency, steps); err != nil {
			t.Fatalf("insert case result: %v", err)
		}
	}

	ended := start.Add(5 * time.Minute)
	firstID := insertRun("agent", "dev", "model-a", start, &ended, false)
	insertCase(firstID, "s1", "fee_variance", "0.010000", 100, 2)
	insertCase(firstID, "s2", "duplicate_charge", "0.020000", 200, 3)

	secondID := insertRun("e2e", "test", "model-b", start.Add(time.Minute), &ended, false)
	noCasesID := insertRun("agent", "injection", "model-a", start.Add(2*time.Minute), &ended, false)
	repeatID := insertRun("agent", "dev", "model-a", start.Add(3*time.Minute), &ended, true)
	insertCase(repeatID, "s3", "fee_variance", "1.000000", 300, 4)
	incompleteID := insertRun("agent", "dev", "model-a", start.Add(4*time.Minute), nil, false)

	// Out of range: before start (by 1ns) and exactly at end.
	endedFor := func(started time.Time) *time.Time {
		value := started.Add(5 * time.Minute)
		return &value
	}
	beforeID := insertRun("agent", "dev", "model-a", start.Add(-time.Nanosecond),
		endedFor(start.Add(-time.Nanosecond)), false)
	atEndID := insertRun("agent", "dev", "model-a", end, endedFor(end), false)

	built, err := NewPostgresSource(pool).LoadRunsInRange(ctx, start, end)
	if err != nil {
		t.Fatalf("LoadRunsInRange: %v", err)
	}
	if len(built) != 5 {
		t.Fatalf("runs = %d, want 5 (incomplete and repeat candidates included)", len(built))
	}
	wantOrder := []string{firstID, secondID, noCasesID, repeatID, incompleteID}
	for index, want := range wantOrder {
		if built[index].Run.ID != want {
			t.Fatalf("runs[%d] = %s, want %s (started_at order)", index,
				built[index].Run.ID, want)
		}
	}
	byID := make(map[string]RunWithCases, len(built))
	for _, run := range built {
		byID[run.Run.ID] = run
	}
	for _, id := range []string{firstID, secondID, noCasesID, repeatID, incompleteID} {
		if _, ok := byID[id]; !ok {
			t.Fatalf("run %s missing from range result", id)
		}
	}
	for _, id := range []string{beforeID, atEndID} {
		if _, ok := byID[id]; ok {
			t.Fatalf("out-of-range run %s returned", id)
		}
	}
	if got := byID[firstID]; len(got.Cases) != 2 {
		t.Fatalf("first run cases = %+v", got.Cases)
	}
	var firstCase *CaseRow
	for index := range byID[firstID].Cases {
		if byID[firstID].Cases[index].ScenarioID == "s1" {
			firstCase = &byID[firstID].Cases[index]
		}
	}
	if firstCase == nil {
		t.Fatalf("scenario s1 missing from cases: %+v", byID[firstID].Cases)
	}
	if firstCase.CostUSD != "0.010000" || firstCase.LatencyMS != 100 ||
		firstCase.Steps != 2 || firstCase.FailureMode != "fee_variance" {
		t.Fatalf("first case = %+v", *firstCase)
	}
	if got := byID[noCasesID]; len(got.Cases) != 0 {
		t.Fatalf("no-case run cases = %+v", got.Cases)
	}
	if got := byID[repeatID].Run.RepeatGroup; got == "" {
		t.Fatal("repeat group not scanned")
	}
	if got := byID[incompleteID].Run.EndedAt; got != nil {
		t.Fatalf("incomplete ended_at = %v, want nil", got)
	}
	if !byID[firstID].Run.Aborted || byID[firstID].Run.AbortReason != "cost_cap" {
		t.Fatalf("config not parsed: %+v", byID[firstID].Run)
	}

	// The app role can read the base-table join but not the owner-rights view.
	if _, err := pool.Exec(ctx, `SELECT count(*) FROM v_eval_accuracy`); err == nil {
		t.Fatal("recon_app unexpectedly read v_eval_accuracy")
	}
}
