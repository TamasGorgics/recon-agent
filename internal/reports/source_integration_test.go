//go:build integration

package reports_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/reports"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

// TestMain makes the migration template current before any test clones it.
func TestMain(m *testing.M) {
	ctx := context.Background()
	adminDSN := os.Getenv("TEST_DATABASE_URL")
	if adminDSN == "" {
		fmt.Fprintln(os.Stderr, "reports: TEST_DATABASE_URL is required for integration tests")
		os.Exit(1)
	}
	if _, err := testdb.EnsureTemplate(ctx, testdb.Options{AdminDSN: adminDSN}); err != nil {
		fmt.Fprintf(os.Stderr, "reports: ensure template: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

var integrationNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

// sourceFixture seeds the minimum rows the report source reads and exposes the
// production recon_app pool the source runs against.
type sourceFixture struct {
	db         *testdb.DB
	app        *pgxpool.Pool
	scopeID    string
	matchRunID string
}

func newSourceFixture(t *testing.T) *sourceFixture {
	t.Helper()
	database := testdb.NewWithOptions(t, testdb.Options{MaxConns: 8})
	ctx := context.Background()

	rolePool, err := db.OpenRole(ctx, db.RoleApp, database.DSNFor(db.RoleApp))
	if err != nil {
		t.Fatalf("open recon_app pool: %v", err)
	}
	t.Cleanup(rolePool.Close)

	var accountID string
	if err := database.Pool.QueryRow(ctx,
		`INSERT INTO accounts (code, name, type, currency, status)
		 VALUES ('reports_clearing_usd', 'reports clearing', 'asset', 'USD', 'active')
		 RETURNING id::text`).Scan(&accountID); err != nil {
		t.Fatalf("insert account: %v", err)
	}
	f := &sourceFixture{db: database, app: rolePool.Pool}
	if err := database.Pool.QueryRow(ctx,
		`INSERT INTO reconciliation_scopes (ledger_account_id, source, currency)
		 VALUES ($1::uuid, 'psp_a', 'USD') RETURNING id::text`,
		accountID).Scan(&f.scopeID); err != nil {
		t.Fatalf("insert scope: %v", err)
	}
	f.matchRunID = f.insertMatchRun(t, integrationNow, "succeeded",
		`{"ledger_candidates": 10, "external_candidates": 8, "matched": 6,
		  "unmatched_external": 2, "unmatched_ledger": 4}`)
	return f
}

func (f *sourceFixture) source(t *testing.T) *reports.SQLSource {
	t.Helper()
	source, err := reports.NewSQLSource(f.app)
	if err != nil {
		t.Fatalf("NewSQLSource: %v", err)
	}
	return source
}

func (f *sourceFixture) insertMatchRun(t *testing.T, startedAt time.Time, status, stats string) string {
	t.Helper()
	var id string
	if err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO match_runs (scope_id, started_at, finished_at, status, stats, config_hash)
		 VALUES ($1::uuid, $2, $2, $3, $4::jsonb, 'reports-integration')
		 RETURNING id::text`,
		f.scopeID, startedAt, status, stats).Scan(&id); err != nil {
		t.Fatalf("insert match run: %v", err)
	}
	return id
}

func (f *sourceFixture) insertBreak(t *testing.T, label string, detectedAt time.Time, side, status string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(label))
	var id string
	if err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO breaks
		     (signature, scope_id, match_run_id, side, external_refs,
		      delta_minor, currency, status, detected_at)
		 VALUES ($1, $2::uuid, $3::uuid, $4,
		         '[{"source":"psp_a","source_record_id":"boundary"}]'::jsonb,
		         100, 'USD', $5, $6)
		 RETURNING id::text`,
		fmt.Sprintf("%x", sum[:]), f.scopeID, f.matchRunID, side, status, detectedAt).
		Scan(&id); err != nil {
		t.Fatalf("insert break %q: %v", label, err)
	}
	return id
}

func (f *sourceFixture) insertProposal(t *testing.T, label string, createdAt time.Time) string {
	t.Helper()
	return f.insertProposalWithStatus(t, label, createdAt, "proposed")
}

func (f *sourceFixture) insertProposalWithStatus(t *testing.T, label string, createdAt time.Time, status string) string {
	t.Helper()
	ctx := context.Background()
	var caseID string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO cases (value_minor, currency, status, created_at)
		 VALUES (100, 'USD', 'open', $1)
		 RETURNING id::text`, createdAt).Scan(&caseID); err != nil {
		t.Fatalf("insert proposal case %q: %v", label, err)
	}
	var agentRunID string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at)
		 VALUES ($1::uuid, 'reports-model', 'reports-v1', $2)
		 RETURNING id::text`, caseID, createdAt).Scan(&agentRunID); err != nil {
		t.Fatalf("insert proposal agent run %q: %v", label, err)
	}
	var id string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO proposals
		     (case_id, agent_run_id, type, payload, rationale, confidence,
		      status, state_hash, idempotency_key, created_at)
		 VALUES ($1::uuid, $2::uuid, 'link', '{"seeded":true}'::jsonb,
		         'reports seed', 0.9000, $3, 'reports-state-hash', $4, $5)
		 RETURNING id::text`,
		caseID, agentRunID, status, "reports-"+label, createdAt).Scan(&id); err != nil {
		t.Fatalf("insert proposal %q: %v", label, err)
	}
	return id
}

func (f *sourceFixture) insertAppliedProposal(t *testing.T, proposalID string, appliedAt time.Time) {
	t.Helper()
	if _, err := f.db.Pool.Exec(context.Background(),
		`INSERT INTO applied_proposals (proposal_id, applied_at, executor_run_id)
		 VALUES ($1::uuid, $2, 'reports-integration')`, proposalID, appliedAt); err != nil {
		t.Fatalf("insert applied proposal %s: %v", proposalID, err)
	}
}

func (f *sourceFixture) insertIntegrityRun(
	t *testing.T,
	id, runDate string,
	startedAt time.Time,
	status string,
	failureCount int,
) {
	t.Helper()
	checkStatus := status
	problemCount := 0
	problems := "[]"
	if failureCount > 0 {
		problemCount = 1
		problems = `[{"code":"check_error","entity":"check","id":"fixture","detail":"fixture failure"}]`
	}
	checks := fmt.Sprintf(
		`[{"name":"ledger_balance","status":%q,"checked":1,"skipped":0,
		   "problem_count":%d,"truncated":false,"problems":%s}]`,
		checkStatus, problemCount, problems)
	if _, err := f.db.Pool.Exec(context.Background(),
		`INSERT INTO integrity_runs
		     (id, run_date, started_at, finished_at, status, check_count,
		      failure_count, checks, triggered_by)
		 VALUES ($1::uuid, $2::date, $3, $3, $4, 1, $5, $6::jsonb, 'schedule')`,
		id, runDate, startedAt, status, failureCount, checks); err != nil {
		t.Fatalf("insert integrity run %q: %v", id, err)
	}
}

// TestSnapshotMidnightBoundaries proves every date window is a UTC calendar
// day: rows at exactly 00:00:00.000000 are inside and rows at the previous or
// next midnight are outside.
func TestSnapshotMidnightBoundaries(t *testing.T) {
	f := newSourceFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	insideEarly := f.insertBreak(t, "inside-early", time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		reports.SideLedgerOnly, "resolved")
	insideLate := f.insertBreak(t, "inside-late", time.Date(2026, 6, 15, 23, 59, 59, 999999000, time.UTC),
		reports.SideExternalOnly, "resolved")
	f.insertBreak(t, "before", time.Date(2026, 6, 14, 23, 59, 59, 999999000, time.UTC),
		reports.SideDuplicate, "resolved")
	f.insertBreak(t, "after", time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
		reports.SideAmountMismatch, "resolved")

	f.insertMatchRun(t, time.Date(2026, 6, 14, 23, 59, 59, 0, time.UTC), "succeeded", `{"matched": 1}`)
	f.insertMatchRun(t, time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), "succeeded", `{"matched": 2}`)
	f.insertMatchRun(t, time.Date(2026, 6, 15, 23, 59, 59, 999999000, time.UTC), "succeeded", `{"matched": 3}`)
	f.insertMatchRun(t, time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC), "succeeded", `{"matched": 4}`)
	f.insertMatchRun(t, time.Date(2026, 6, 15, 6, 0, 0, 0, time.UTC), "failed", `{"matched": 99}`)

	inputs, err := f.source(t).Snapshot(ctx, reports.SnapshotRequest{
		BusinessDate: reports.NewDate(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}

	gotBreaks := make(map[string]bool, len(inputs.Breaks))
	for _, brk := range inputs.Breaks {
		gotBreaks[brk.ID] = true
	}
	if len(inputs.Breaks) != 2 || !gotBreaks[insideEarly] || !gotBreaks[insideLate] {
		t.Fatalf("snapshot breaks = %v, want exactly the two detected on 2026-06-15", gotBreaks)
	}
	// Three succeeded runs fall inside the window: the fixture's default run at
	// noon plus the two boundary rows inserted above.
	if len(inputs.MatchRuns) != 3 {
		t.Fatalf("snapshot match runs = %d, want the three succeeded runs on 2026-06-15", len(inputs.MatchRuns))
	}
	for _, run := range inputs.MatchRuns {
		if reports.NewDate(run.StartedAt).String() != "2026-06-15" {
			t.Fatalf("succeeded run started_at = %s, want 2026-06-15", run.StartedAt)
		}
		// The failed run at 06:00 carries matched=99 and must stay excluded.
		if run.Stats.Matched == 99 {
			t.Fatalf("snapshot included failed match run %s", run.ID)
		}
	}
}

// TestSnapshotDayWindowIsUTCAnchored proves the match-run, break, and proposal
// day windows are UTC calendar days, not session-TimeZone days. America/New_York
// is UTC-4 in June, so a session-local $1::date cast would move the boundary four
// hours: the 00:30 UTC rows would drop and the previous day's 23:30 UTC rows
// would be admitted.
func TestSnapshotDayWindowIsUTCAnchored(t *testing.T) {
	f := newSourceFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	insideBreak := f.insertBreak(t, "utc-day-inside", time.Date(2026, 6, 15, 0, 30, 0, 0, time.UTC),
		reports.SideLedgerOnly, "resolved")
	beforeBreak := f.insertBreak(t, "utc-day-before", time.Date(2026, 6, 14, 23, 30, 0, 0, time.UTC),
		reports.SideDuplicate, "resolved")
	insideRun := f.insertMatchRun(t, time.Date(2026, 6, 15, 0, 30, 0, 0, time.UTC), "succeeded", `{"matched": 11}`)
	beforeRun := f.insertMatchRun(t, time.Date(2026, 6, 14, 23, 30, 0, 0, time.UTC), "succeeded", `{"matched": 12}`)
	insideProposal := f.insertProposal(t, "utc-day-inside", time.Date(2026, 6, 15, 0, 30, 0, 0, time.UTC))
	beforeProposal := f.insertProposal(t, "utc-day-before", time.Date(2026, 6, 14, 23, 30, 0, 0, time.UTC))

	businessDate := reports.NewDate(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))
	snapshotInZone := func(zone string) reports.Inputs {
		t.Helper()
		var set bool
		source, err := reports.NewSQLSource(hookBeginner{
			inner: f.app,
			before: func(ctx context.Context, tx pgx.Tx, _ string) {
				if set {
					return
				}
				set = true
				if _, err := tx.Exec(ctx, fmt.Sprintf("SET LOCAL TIME ZONE '%s'", zone)); err != nil {
					t.Fatalf("set session time zone %s: %v", zone, err)
				}
				var got string
				if err := tx.QueryRow(ctx, "SHOW timezone").Scan(&got); err != nil {
					t.Fatalf("read session time zone: %v", err)
				}
				if got != zone {
					t.Fatalf("session time zone = %q, want %q", got, zone)
				}
			},
		})
		if err != nil {
			t.Fatalf("NewSQLSource: %v", err)
		}
		inputs, err := source.Snapshot(ctx, reports.SnapshotRequest{BusinessDate: businessDate})
		if err != nil {
			t.Fatalf("Snapshot in %s: %v", zone, err)
		}
		return inputs
	}

	utcInputs := snapshotInZone("UTC")
	nyInputs := snapshotInZone("America/New_York")

	sectionIDs := func(inputs reports.Inputs) (runs, breaks, proposals []string) {
		for _, run := range inputs.MatchRuns {
			runs = append(runs, run.ID)
		}
		for _, brk := range inputs.Breaks {
			breaks = append(breaks, brk.ID)
		}
		for _, proposal := range inputs.Proposals {
			proposals = append(proposals, proposal.ID)
		}
		return runs, breaks, proposals
	}
	utcRuns, utcBreaks, utcProposals := sectionIDs(utcInputs)
	nyRuns, nyBreaks, nyProposals := sectionIDs(nyInputs)

	// Pin the UTC baseline itself so the comparison cannot pass on two equally
	// wrong windows: the fixture's noon run plus the 00:30 rows are in, the
	// 23:30 previous-day rows are out.
	if len(utcRuns) != 2 || !slices.Contains(utcRuns, f.matchRunID) ||
		!slices.Contains(utcRuns, insideRun) || slices.Contains(utcRuns, beforeRun) {
		t.Fatalf("UTC baseline match runs = %v, want the fixture run and %s, not %s", utcRuns, insideRun, beforeRun)
	}
	if len(utcBreaks) != 1 || utcBreaks[0] != insideBreak {
		t.Fatalf("UTC baseline breaks = %v, want only %s (not %s)", utcBreaks, insideBreak, beforeBreak)
	}
	if len(utcProposals) != 1 || utcProposals[0] != insideProposal {
		t.Fatalf("UTC baseline proposals = %v, want only %s (not %s)", utcProposals, insideProposal, beforeProposal)
	}

	for _, section := range []struct {
		name string
		utc  []string
		ny   []string
	}{
		{"match runs", utcRuns, nyRuns},
		{"breaks", utcBreaks, nyBreaks},
		{"proposals", utcProposals, nyProposals},
	} {
		if !slices.Equal(section.utc, section.ny) {
			t.Errorf("%s under America/New_York = %v, want the UTC-session result %v", section.name, section.ny, section.utc)
		}
	}
}

// TestSnapshotPendingIncludesAutoApprovedWithoutAppliedRow proves the pending
// snapshot includes approved-not-applied auto_approved proposals (age anchored
// at created_at because they have no approvals row) while the applied_proposals
// guard still excludes an already-applied row.
func TestSnapshotPendingIncludesAutoApprovedWithoutAppliedRow(t *testing.T) {
	f := newSourceFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	createdAt := time.Date(2026, 6, 12, 10, 0, 0, 0, time.UTC)
	pendingID := f.insertProposalWithStatus(t, "auto-approved-pending", createdAt, "auto_approved")
	appliedID := f.insertProposalWithStatus(t, "auto-approved-applied", createdAt.Add(time.Hour), "auto_approved")
	f.insertAppliedProposal(t, appliedID, integrationNow)

	inputs, err := f.source(t).Snapshot(ctx, reports.SnapshotRequest{
		BusinessDate: reports.NewDate(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if len(inputs.Pending) != 1 {
		t.Fatalf("pending rows = %+v, want exactly the auto_approved row without an applied row", inputs.Pending)
	}
	pending := inputs.Pending[0]
	if pending.ProposalID != pendingID {
		t.Fatalf("pending proposal = %q, want %q", pending.ProposalID, pendingID)
	}
	if pending.Status != "auto_approved" {
		t.Fatalf("pending status = %q, want auto_approved", pending.Status)
	}
	if !pending.Since.Equal(createdAt) {
		t.Fatalf("pending since = %s, want created_at %s", pending.Since, createdAt)
	}
	for _, row := range inputs.Pending {
		if row.ProposalID == appliedID {
			t.Fatalf("applied auto_approved proposal %s was included in pending", appliedID)
		}
	}
}

// TestSnapshotLatestIntegrityTieBreak pins ORDER BY started_at DESC, id DESC:
// the later run_date row wins over a newer id, and for identical started_at the
// greater id wins.
func TestSnapshotLatestIntegrityTieBreak(t *testing.T) {
	f := newSourceFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	source := f.source(t)

	runDate := "2026-06-15"
	f.insertIntegrityRun(t, "00000000-0000-4000-8000-000000000001", runDate,
		time.Date(2026, 6, 15, 2, 0, 0, 0, time.UTC), "passed", 0)
	f.insertIntegrityRun(t, "00000000-0000-4000-8000-000000000000", runDate,
		time.Date(2026, 6, 15, 3, 0, 0, 0, time.UTC), "failed", 1)

	inputs, err := source.Snapshot(ctx, reports.SnapshotRequest{
		BusinessDate: reports.NewDate(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if inputs.Integrity == nil || inputs.Integrity.Status != "failed" {
		t.Fatalf("selected integrity run = %+v, want the later started_at row", inputs.Integrity)
	}

	// Identical started_at: the greater id (000...004) must win even though it
	// sorts after the lower id insertion order.
	tieDate := "2026-06-16"
	startedAt := time.Date(2026, 6, 16, 2, 0, 0, 0, time.UTC)
	f.insertIntegrityRun(t, "00000000-0000-4000-8000-000000000003", tieDate, startedAt, "passed", 0)
	f.insertIntegrityRun(t, "00000000-0000-4000-8000-000000000004", tieDate, startedAt, "failed", 1)

	inputs, err = source.Snapshot(ctx, reports.SnapshotRequest{
		BusinessDate:  reports.NewDate(time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC)),
		IntegrityDate: reports.NewDate(time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("Snapshot tie-break: %v", err)
	}
	if inputs.Integrity == nil || inputs.Integrity.Status != "failed" {
		t.Fatalf("tie-break integrity run = %+v, want id ...004", inputs.Integrity)
	}
}

// hookBeginner wraps the production beginner and calls before immediately
// before a matching query, so a test can interleave a concurrent commit between
// the source's first and second statement or adjust the transaction session.
type hookBeginner struct {
	inner  db.Beginner
	before func(ctx context.Context, tx pgx.Tx, sql string)
}

func (h hookBeginner) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := h.inner.Begin(ctx)
	return h.wrap(tx, err)
}

func (h hookBeginner) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	tx, err := h.inner.BeginTx(ctx, opts)
	return h.wrap(tx, err)
}

func (h hookBeginner) wrap(tx pgx.Tx, err error) (pgx.Tx, error) {
	if err != nil {
		return nil, err
	}
	return &hookTx{Tx: tx, before: h.before}, nil
}

type hookTx struct {
	pgx.Tx
	before func(ctx context.Context, tx pgx.Tx, sql string)
}

func (t *hookTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if t.before != nil {
		t.before(ctx, t.Tx, sql)
	}
	return t.Tx.Query(ctx, sql, args...)
}

func (t *hookTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if t.before != nil {
		t.before(ctx, t.Tx, sql)
	}
	return t.Tx.QueryRow(ctx, sql, args...)
}

// TestSnapshotIsolationHidesConcurrentCommit proves the second query runs in
// the same REPEATABLE READ snapshot as the first: a break committed after the
// first statement has executed is not visible to the breaks query.
func TestSnapshotIsolationHidesConcurrentCommit(t *testing.T) {
	f := newSourceFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	existing := f.insertBreak(t, "existing", integrationNow, reports.SideLedgerOnly, "open")

	reachedBreakQuery := make(chan struct{})
	release := make(chan struct{})
	var signalled bool
	beginner := hookBeginner{
		inner: f.app,
		before: func(_ context.Context, _ pgx.Tx, sql string) {
			if signalled || !strings.Contains(sql, "FROM breaks b") {
				return
			}
			signalled = true
			close(reachedBreakQuery)
			select {
			case <-release:
			case <-ctx.Done():
			}
		},
	}
	source, err := reports.NewSQLSource(beginner)
	if err != nil {
		t.Fatalf("NewSQLSource: %v", err)
	}

	type result struct {
		inputs reports.Inputs
		err    error
	}
	done := make(chan result, 1)
	go func() {
		inputs, err := source.Snapshot(ctx, reports.SnapshotRequest{
			BusinessDate: reports.NewDate(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)),
		})
		done <- result{inputs: inputs, err: err}
	}()

	select {
	case <-reachedBreakQuery:
	case <-ctx.Done():
		t.Fatal("snapshot never reached the breaks query")
	}
	// Commit a new open break after the first statement has already taken the
	// REPEATABLE READ snapshot.
	late := f.insertBreak(t, "late-commit", integrationNow, reports.SideExternalOnly, "open")
	close(release)

	select {
	case got := <-done:
		if got.err != nil {
			t.Fatalf("Snapshot: %v", got.err)
		}
		if len(got.inputs.Breaks) != 1 || got.inputs.Breaks[0].ID != existing {
			t.Fatalf("snapshot breaks = %+v, want only the pre-transaction break", got.inputs.Breaks)
		}
		for _, brk := range got.inputs.Breaks {
			if brk.ID == late {
				t.Fatal("REPEATABLE READ snapshot observed a commit made after its first statement")
			}
		}
	case <-ctx.Done():
		t.Fatal("snapshot did not complete after the concurrent commit")
	}
}

// TestBuildRejectsFutureDateBeforeQuerying proves the business-date guard runs
// on the real SQL source path without reading any rows.
func TestBuildRejectsFutureDateBeforeQuerying(t *testing.T) {
	f := newSourceFixture(t)
	source := f.source(t)
	future := reports.NewDate(time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC))
	_, err := reports.Build(context.Background(), source, reports.BuildOptions{
		BusinessDate: future,
		Clock:        clock.NewFake(integrationNow),
	})
	if !errors.Is(err, reports.ErrFutureDate) {
		t.Fatalf("Build future date error = %v, want ErrFutureDate", err)
	}
}
