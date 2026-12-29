//go:build integration

package runner_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
	"github.com/TamasGorgics/recon-agent/eval/runner"
	"github.com/TamasGorgics/recon-agent/eval/sandbox"
	"github.com/TamasGorgics/recon-agent/internal/llm"
)

// malformedArgumentsClient reproduces the live provider shape that aborted
// Combo A attempt 2: a tool call whose arguments string is truncated JSON.
// Both completions are malformed, so the agent repairs once and finalizes
// invalid_output; the eval run must score that outcome instead of aborting.
func malformedArgumentsClient() func(sandbox.CaseRef, dataset.ScenarioTruth) (llm.Client, error) {
	return func(ref sandbox.CaseRef, _ dataset.ScenarioTruth) (llm.Client, error) {
		truncated := fmt.Sprintf(`{"case_id":%q`, ref.CaseID)
		return llm.NewScripted(
			llm.ScriptedStep{Response: toolCallResponse("get_case", truncated)},
			llm.ScriptedStep{Response: toolCallResponse("get_case", truncated)},
		), nil
	}
}

// TestEvalRunMalformedToolArgumentsCompletes proves a malformed provider tool
// call is scored as invalid_output and the eval run completes all cases
// instead of aborting through executePool.
func TestEvalRunMalformedToolArgumentsCompletes(t *testing.T) {
	cfg := smallAcceptanceConfig(t)
	ds, err := dataset.Build(cfg)
	if err != nil {
		t.Fatalf("build small dataset: %v", err)
	}
	dir := writeManifest(t, ds)
	pool, resultsDSN := newResultsPool(t)

	summary, err := runner.Run(context.Background(), baseOptions(dir),
		baseDeps(t, cfg, resultsDSN, malformedArgumentsClient()))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(summary.Runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(summary.Runs))
	}
	runSummary := summary.Runs[0]
	if runSummary.Total != 2 || runSummary.Completed != 2 || runSummary.Aborted {
		t.Fatalf("summary = %+v, want 2 completed, not aborted", runSummary)
	}

	var (
		endedSet    bool
		aborted     bool
		abortReason *string
		runError    *string
	)
	if err := pool.QueryRow(context.Background(),
		`SELECT ended_at IS NOT NULL, (config->>'aborted')::boolean,
		        config->>'abort_reason', config->>'error'
		   FROM eval_runs WHERE id = $1::uuid`, runSummary.RunID).
		Scan(&endedSet, &aborted, &abortReason, &runError); err != nil {
		t.Fatalf("read eval run: %v", err)
	}
	if !endedSet || aborted || abortReason != nil || runError != nil {
		t.Fatalf("eval run state = ended %t aborted %t reason %v error %v",
			endedSet, aborted, abortReason, runError)
	}

	rows, err := pool.Query(context.Background(),
		`SELECT detail FROM eval_case_results WHERE eval_run_id = $1::uuid`, runSummary.RunID)
	if err != nil {
		t.Fatalf("read case results: %v", err)
	}
	defer rows.Close()
	casesSeen := 0
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("scan case detail: %v", err)
		}
		var detail map[string]any
		if err := json.Unmarshal(raw, &detail); err != nil {
			t.Fatalf("decode case detail: %v", err)
		}
		if outcome, _ := detail["outcome"].(string); outcome != "invalid_output" {
			t.Fatalf("detail outcome = %T %v, want invalid_output", detail["outcome"], detail["outcome"])
		}
		transcript, ok := detail["transcript"].(map[string]any)
		if !ok {
			t.Fatalf("detail transcript has type %T", detail["transcript"])
		}
		if outcome, _ := transcript["outcome"].(string); outcome != "invalid_output" {
			t.Fatalf("transcript outcome = %v, want invalid_output", transcript["outcome"])
		}
		steps, ok := transcript["tool_steps"].([]any)
		if !ok || len(steps) != 3 {
			t.Fatalf("transcript tool_steps = %#v, want seed + two malformed attempts", transcript["tool_steps"])
		}
		invalid := 0
		for _, value := range steps {
			step, ok := value.(map[string]any)
			if !ok {
				t.Fatalf("tool step has type %T", value)
			}
			if code, _ := step["error_code"].(string); code == "invalid_arguments" {
				invalid++
			}
		}
		if invalid != 2 {
			t.Fatalf("invalid_arguments steps = %d, want 2: %#v", invalid, steps)
		}
		casesSeen++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate case results: %v", err)
	}
	if casesSeen != 2 {
		t.Fatalf("case results = %d, want 2", casesSeen)
	}
	assertNoPackageSandboxes(t)
}
