//go:build integration

package demo_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

const (
	m2TagBatchOne = "8f0e5a8e-7a0f-4f7e-9e37-2f9a7f3f0a01"
	m2TagBatchTwo = "8f0e5a8e-7a0f-4f7e-9e37-2f9a7f3f0a02"
)

// tagM2EvalRowsSince mirrors the scripts/demo.sh post-replay tagging step:
// one pre-replay baseline, one batch UUID, suite='m2' rows at/after the
// baseline, and case results joined through eval_run_id. It is duplicated here
// because the production step is psql orchestration inside demo-setup; the
// test pins the predicate the script must preserve.
func tagM2EvalRowsSince(ctx context.Context, tx pgx.Tx, baseline time.Time, batchID string) error {
	if _, err := tx.Exec(ctx,
		`WITH new_m2_runs AS (
		     SELECT id
		       FROM eval_runs
		      WHERE suite = 'm2'
		        AND started_at >= $1
		 )
		 INSERT INTO demo_metadata (table_name, row_key, layer, batch_id)
		 SELECT 'eval_runs', id::text, 'quality', $2::uuid
		   FROM new_m2_runs
		 ON CONFLICT (table_name, row_key) DO NOTHING`, baseline, batchID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx,
		`WITH new_m2_runs AS (
		     SELECT id
		       FROM eval_runs
		      WHERE suite = 'm2'
		        AND started_at >= $1
		 )
		 INSERT INTO demo_metadata (table_name, row_key, layer, batch_id)
		 SELECT 'eval_case_results', result.id::text, 'quality', $2::uuid
		   FROM eval_case_results AS result
		   JOIN new_m2_runs AS run ON run.id = result.eval_run_id
		 ON CONFLICT (table_name, row_key) DO NOTHING`, baseline, batchID)
	return err
}

func insertEvalRun(t *testing.T, ctx context.Context, tx pgx.Tx, suite string, started time.Time) string {
	t.Helper()
	var id string
	if err := tx.QueryRow(ctx,
		`INSERT INTO eval_runs
		     (suite, split, dataset_version, model, prompt_version, seed, started_at)
		 VALUES ($1, 'test', 'm5-12-tagging', 'demo-model', 'demo-prompt-v1', 1, $2)
		 RETURNING id::text`, suite, started).Scan(&id); err != nil {
		t.Fatalf("insert %s eval run: %v", suite, err)
	}
	return id
}

func insertEvalCaseResult(t *testing.T, ctx context.Context, tx pgx.Tx, runID, scenario string) string {
	t.Helper()
	var id string
	if err := tx.QueryRow(ctx,
		`INSERT INTO eval_case_results
		     (eval_run_id, scenario_id, failure_mode, correct, false_fix, escalated)
		 VALUES ($1::uuid, $2, 'tagging', true, false, false)
		 RETURNING id::text`, runID, scenario).Scan(&id); err != nil {
		t.Fatalf("insert eval case result: %v", err)
	}
	return id
}

// TestM512TagM2EvalRowsOnlyAdoptsPostBaselineM2Rows pins the M5-12 tagging
// contract: only suite='m2' rows started at/after the pre-replay baseline and
// their case results may be marked demo-owned. A re-run with a later baseline
// adopts no earlier row and leaves the original batch id untouched.
func TestM512TagM2EvalRowsOnlyAdoptsPostBaselineM2Rows(t *testing.T) {
	ctx := context.Background()
	d := testdb.New(t)

	wr, err := d.Pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = wr.Rollback(context.WithoutCancel(ctx)) }()

	var baseline time.Time
	if err := wr.QueryRow(ctx, `SELECT now()`).Scan(&baseline); err != nil {
		t.Fatalf("read baseline: %v", err)
	}
	before := baseline.Add(-time.Hour)
	after := baseline.Add(time.Second)

	preM2Run := insertEvalRun(t, ctx, wr, "m2", before)
	preM2Result := insertEvalCaseResult(t, ctx, wr, preM2Run, "pre-m2")
	preAgentRun := insertEvalRun(t, ctx, wr, "agent", before)
	preAgentResult := insertEvalCaseResult(t, ctx, wr, preAgentRun, "pre-agent")
	postAgentRun := insertEvalRun(t, ctx, wr, "agent", after)
	postAgentResult := insertEvalCaseResult(t, ctx, wr, postAgentRun, "post-agent")
	postM2Run := insertEvalRun(t, ctx, wr, "m2", after)
	postM2ResultOne := insertEvalCaseResult(t, ctx, wr, postM2Run, "post-m2-one")
	postM2ResultTwo := insertEvalCaseResult(t, ctx, wr, postM2Run, "post-m2-two")

	if err := tagM2EvalRowsSince(ctx, wr, baseline, m2TagBatchOne); err != nil {
		t.Fatalf("tag M2 rows: %v", err)
	}

	rows, err := wr.Query(ctx,
		`SELECT table_name, row_key, layer, batch_id::text
		   FROM demo_metadata
		  ORDER BY table_name, row_key`)
	if err != nil {
		t.Fatalf("read markers: %v", err)
	}
	defer rows.Close()

	type marker struct{ table, key, layer, batch string }
	var markers []marker
	for rows.Next() {
		var m marker
		if err := rows.Scan(&m.table, &m.key, &m.layer, &m.batch); err != nil {
			t.Fatalf("scan marker: %v", err)
		}
		markers = append(markers, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate markers: %v", err)
	}

	want := map[string]string{
		"eval_runs/" + postM2Run:               m2TagBatchOne,
		"eval_case_results/" + postM2ResultOne: m2TagBatchOne,
		"eval_case_results/" + postM2ResultTwo: m2TagBatchOne,
	}
	for _, m := range markers {
		if m.layer != "quality" {
			t.Errorf("%s/%s layer = %q, want quality", m.table, m.key, m.layer)
		}
		wantBatch, ok := want[m.table+"/"+m.key]
		if !ok {
			t.Errorf("%s/%s was tagged unexpectedly", m.table, m.key)
			continue
		}
		if m.batch != wantBatch {
			t.Errorf("%s/%s batch = %s, want %s", m.table, m.key, m.batch, wantBatch)
		}
		delete(want, m.table+"/"+m.key)
	}
	for key := range want {
		t.Errorf("%s was not tagged", key)
	}
	for _, key := range []string{
		"eval_runs/" + preM2Run,
		"eval_runs/" + preAgentRun,
		"eval_runs/" + postAgentRun,
		"eval_case_results/" + preM2Result,
		"eval_case_results/" + preAgentResult,
		"eval_case_results/" + postAgentResult,
	} {
		var count int
		if err := wr.QueryRow(ctx,
			`SELECT count(*) FROM demo_metadata
			  WHERE table_name || '/' || row_key = $1`, key).Scan(&count); err != nil {
			t.Fatalf("count marker %s: %v", key, err)
		}
		if count != 0 {
			t.Errorf("%s was adopted as demo-owned, want untagged", key)
		}
	}

	// A later re-run has a later baseline; it must adopt nothing from the first
	// run and must not steal the existing markers' batch id.
	later := baseline.Add(2 * time.Hour)
	if err := tagM2EvalRowsSince(ctx, wr, later, m2TagBatchTwo); err != nil {
		t.Fatalf("re-run tagging: %v", err)
	}
	var secondBatch int
	if err := wr.QueryRow(ctx,
		`SELECT count(*) FROM demo_metadata WHERE batch_id = $1::uuid`, m2TagBatchTwo).Scan(&secondBatch); err != nil {
		t.Fatalf("count second batch: %v", err)
	}
	if secondBatch != 0 {
		t.Fatalf("second batch tagged %d row(s), want 0 (no earlier-row adoption)", secondBatch)
	}
	var firstBatch int
	if err := wr.QueryRow(ctx,
		`SELECT count(*) FROM demo_metadata WHERE batch_id = $1::uuid`, m2TagBatchOne).Scan(&firstBatch); err != nil {
		t.Fatalf("count first batch: %v", err)
	}
	if firstBatch != 3 {
		t.Fatalf("first batch markers = %d, want 3", firstBatch)
	}
}
