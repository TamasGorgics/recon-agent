package report

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
)

// PostgresSource reads durable eval rows. It is read-only; reports never write
// eval_runs or eval_case_results.
type PostgresSource struct {
	pool *pgxpool.Pool
}

// NewPostgresSource wraps an open results pool. The caller owns the pool.
func NewPostgresSource(pool *pgxpool.Pool) *PostgresSource {
	return &PostgresSource{pool: pool}
}

// LoadRun loads one eval_runs row by UUID.
func (s *PostgresSource) LoadRun(ctx context.Context, runID string) (RunRow, error) {
	row := s.pool.QueryRow(ctx, runSelect+` WHERE id = $1::uuid`, runID)
	run, err := scanRun(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return RunRow{}, fmt.Errorf("eval run %s not found", runID)
	}
	if err != nil {
		return RunRow{}, err
	}
	return run, nil
}

// LoadRepeatGroup loads every run in a repeat group ordered by repeat_index.
func (s *PostgresSource) LoadRepeatGroup(ctx context.Context, groupID string) ([]RunRow, error) {
	rows, err := s.pool.Query(ctx,
		runSelect+` WHERE repeat_group = $1::uuid ORDER BY repeat_index ASC, id ASC`, groupID)
	if err != nil {
		return nil, fmt.Errorf("query repeat group %s: %w", groupID, err)
	}
	defer rows.Close()
	runs := make([]RunRow, 0, 3)
	for rows.Next() {
		run, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate repeat group %s: %w", groupID, err)
	}
	if len(runs) == 0 {
		return nil, fmt.Errorf("repeat group %s not found", groupID)
	}
	return runs, nil
}

// LoadCaseResults loads every case result for the run IDs in deterministic
// order. detail is decoded into a map so score.Aggregate can see JSON booleans
// exactly as the scorer wrote them.
func (s *PostgresSource) LoadCaseResults(ctx context.Context, runIDs []string) ([]CaseRow, error) {
	if len(runIDs) == 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx,
		`SELECT eval_run_id::text, scenario_id, failure_mode, correct, false_fix, escalated,
		        tier_expected, tier_actual, confidence::text, cost_usd::text,
		        latency_ms, steps, detail::text
		   FROM eval_case_results
		  WHERE eval_run_id = ANY($1::uuid[])
		  ORDER BY eval_run_id, scenario_id`, runIDs)
	if err != nil {
		return nil, fmt.Errorf("query case results: %w", err)
	}
	defer rows.Close()
	out := make([]CaseRow, 0, len(runIDs)*30)
	for rows.Next() {
		var (
			row        CaseRow
			confidence *string
			detailText string
		)
		if err := rows.Scan(&row.RunID, &row.ScenarioID, &row.FailureMode, &row.Correct,
			&row.FalseFix, &row.Escalated, &row.TierExpected, &row.TierActual,
			&confidence, &row.CostUSD, &row.LatencyMS, &row.Steps, &detailText); err != nil {
			return nil, fmt.Errorf("scan case result: %w", err)
		}
		if confidence != nil {
			parsed, err := decimal.NewFromString(*confidence)
			if err != nil {
				return nil, fmt.Errorf("run %s scenario %s confidence %q: %w",
					row.RunID, row.ScenarioID, *confidence, err)
			}
			row.Confidence = &parsed
		}
		if err := json.Unmarshal([]byte(detailText), &row.Detail); err != nil {
			return nil, fmt.Errorf("run %s scenario %s detail is not a JSON object: %w",
				row.RunID, row.ScenarioID, err)
		}
		if row.Detail == nil {
			row.Detail = map[string]any{}
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate case results: %w", err)
	}
	return out, nil
}

const runSelect = `SELECT id::text, suite, split, dataset_version, model, prompt_version, seed,
	       COALESCE(git_sha, ''), config::text, started_at, ended_at,
	       COALESCE(repeat_group::text, ''), repeat_index
	  FROM eval_runs`

type scanRow interface {
	Scan(dest ...any) error
}

func scanRun(row scanRow) (RunRow, error) {
	var (
		run        RunRow
		split      string
		configText string
	)
	if err := row.Scan(&run.ID, &run.Suite, &split, &run.DatasetVersion, &run.Model,
		&run.PromptVersion, &run.Seed, &run.GitSHA, &configText, &run.StartedAt,
		&run.EndedAt, &run.RepeatGroup, &run.RepeatIndex); err != nil {
		return RunRow{}, err
	}
	run.Split = dataset.Split(strings.TrimSpace(split))
	if !run.Split.Valid() {
		return RunRow{}, fmt.Errorf("eval run %s has unknown split %q", run.ID, split)
	}
	config, err := parseRunConfig(configText)
	if err != nil {
		return RunRow{}, fmt.Errorf("eval run %s config: %w", run.ID, err)
	}
	run.Aborted = config.aborted
	run.AbortReason = config.abortReason
	run.CostCapUSD = config.costCap
	return run, nil
}

type runConfigView struct {
	aborted     bool
	abortReason string
	costCap     *string
}

// parseRunConfig reads only the whitelisted run-status keys. Arbitrary config
// content (pricing snapshots, storage paths, DSN-like values) is never copied
// into a report model.
func parseRunConfig(text string) (runConfigView, error) {
	if strings.TrimSpace(text) == "" {
		return runConfigView{}, nil
	}
	var document struct {
		Aborted     bool            `json:"aborted"`
		AbortReason json.RawMessage `json:"abort_reason"`
		CostCap     json.RawMessage `json:"cost_cap"`
	}
	if err := json.Unmarshal([]byte(text), &document); err != nil {
		return runConfigView{}, fmt.Errorf("decode JSON: %w", err)
	}
	view := runConfigView{aborted: document.Aborted}
	if reason, ok := rawString(document.AbortReason); ok {
		view.abortReason = reason
	}
	if cap, ok := rawString(document.CostCap); ok {
		parsed, err := decimal.NewFromString(cap)
		if err != nil {
			return runConfigView{}, fmt.Errorf("cost_cap %q is not a decimal", cap)
		}
		if parsed.IsNegative() {
			return runConfigView{}, fmt.Errorf("cost_cap %q is negative", cap)
		}
		formatted := parsed.StringFixed(6)
		view.costCap = &formatted
	}
	return view, nil
}

func rawString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", false
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text, true
	}
	var number json.Number
	if err := json.Unmarshal(raw, &number); err == nil {
		return number.String(), true
	}
	return "", false
}

// LoadRunsInRange loads every candidate run whose started_at is in the
// half-open range [start, end) plus its case results. The query reads the base
// eval tables as the caller's role (recon_app has SELECT) and deliberately does
// not use the M5-05 v_eval_* owner-rights views. Incomplete and repeat-group
// runs are returned so weekly aggregation can count and warn about them; a run
// with no case rows comes back with an empty Cases slice via LEFT JOIN.
func (s *PostgresSource) LoadRunsInRange(ctx context.Context, start, end time.Time) ([]RunWithCases, error) {
	if s == nil {
		return nil, errors.New("eval/report: weekly source is required")
	}
	if !start.Before(end) {
		return nil, fmt.Errorf("eval/report: weekly range start %s must be before end %s",
			start.UTC().Format(time.RFC3339Nano), end.UTC().Format(time.RFC3339Nano))
	}
	if s.pool == nil {
		return nil, errors.New("eval/report: weekly source pool is required")
	}
	rows, err := s.pool.Query(ctx, weeklyRunRangeSelect, start, end)
	if err != nil {
		return nil, fmt.Errorf("query weekly eval runs: %w", err)
	}
	defer rows.Close()

	joined := make([]weeklyJoinedRow, 0, 64)
	for rows.Next() {
		candidate, scanErr := scanWeeklyJoinedRow(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		joined = append(joined, candidate)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate weekly eval runs: %w", err)
	}
	return assembleWeeklyRuns(joined)
}

const weeklyRunRangeSelect = `SELECT r.id::text, r.suite, r.split, r.dataset_version, r.model,
	       r.prompt_version, r.seed, COALESCE(r.git_sha, ''), r.config::text,
	       r.started_at, r.ended_at, COALESCE(r.repeat_group::text, ''), r.repeat_index,
	       c.scenario_id, c.failure_mode, c.correct, c.false_fix, c.escalated,
	       c.cost_usd::text, c.latency_ms, c.steps
	  FROM eval_runs r
	  LEFT JOIN eval_case_results c ON c.eval_run_id = r.id
	 WHERE r.started_at >= $1 AND r.started_at < $2
	 ORDER BY r.started_at ASC, r.id ASC, c.id ASC`

type weeklyJoinedRow struct {
	run     RunRow
	caseRow *CaseRow
}

func scanWeeklyJoinedRow(row scanRow) (weeklyJoinedRow, error) {
	var (
		candidate                         weeklyJoinedRow
		split, configText                 string
		scenarioID, failureMode, costText *string
		correct, falseFix, escalated      *bool
		latencyMS, steps                  *int
	)
	if err := row.Scan(&candidate.run.ID, &candidate.run.Suite, &split,
		&candidate.run.DatasetVersion, &candidate.run.Model, &candidate.run.PromptVersion,
		&candidate.run.Seed, &candidate.run.GitSHA, &configText,
		&candidate.run.StartedAt, &candidate.run.EndedAt, &candidate.run.RepeatGroup,
		&candidate.run.RepeatIndex, &scenarioID, &failureMode, &correct, &falseFix,
		&escalated, &costText, &latencyMS, &steps); err != nil {
		return weeklyJoinedRow{}, fmt.Errorf("scan weekly eval run: %w", err)
	}
	candidate.run.Split = dataset.Split(strings.TrimSpace(split))
	if !candidate.run.Split.Valid() {
		return weeklyJoinedRow{}, fmt.Errorf("eval run %s has unknown split %q",
			candidate.run.ID, split)
	}
	config, err := parseRunConfig(configText)
	if err != nil {
		return weeklyJoinedRow{}, fmt.Errorf("eval run %s config: %w", candidate.run.ID, err)
	}
	candidate.run.Aborted = config.aborted
	candidate.run.AbortReason = config.abortReason
	candidate.run.CostCapUSD = config.costCap
	if scenarioID == nil {
		return candidate, nil
	}
	if failureMode == nil || correct == nil || falseFix == nil || escalated == nil ||
		costText == nil || latencyMS == nil || steps == nil {
		return weeklyJoinedRow{}, fmt.Errorf(
			"eval run %s case %s has incomplete result columns", candidate.run.ID, *scenarioID)
	}
	candidate.caseRow = &CaseRow{
		RunID:       candidate.run.ID,
		ScenarioID:  *scenarioID,
		FailureMode: *failureMode,
		Correct:     *correct,
		FalseFix:    *falseFix,
		Escalated:   *escalated,
		CostUSD:     *costText,
		LatencyMS:   *latencyMS,
		Steps:       *steps,
	}
	return candidate, nil
}

// assembleWeeklyRuns groups joined rows by run while preserving first-seen
// order. The SQL query already orders rows, but grouping here keeps the source
// honest if a future query changes its ORDER BY.
func assembleWeeklyRuns(rows []weeklyJoinedRow) ([]RunWithCases, error) {
	runs := make([]RunWithCases, 0)
	index := make(map[string]int, len(rows))
	for _, row := range rows {
		position, ok := index[row.run.ID]
		if !ok {
			position = len(runs)
			index[row.run.ID] = position
			runs = append(runs, RunWithCases{Run: row.run})
		}
		if row.caseRow == nil {
			continue
		}
		if row.caseRow.RunID != row.run.ID {
			return nil, fmt.Errorf("case %s run id %q does not match run %s",
				row.caseRow.ScenarioID, row.caseRow.RunID, row.run.ID)
		}
		runs[position].Cases = append(runs[position].Cases, *row.caseRow)
	}
	return runs, nil
}
