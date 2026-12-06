//go:build integration

package periods

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

const fixtureNow = "2026-06-15T12:00:00Z"

// fixture is one isolated database plus the narrow May period every close-check
// test evaluates. Tests add only the scopes, statements, breaks, cases, and
// ledger rows their assertion needs.
type fixture struct {
	t      *testing.T
	db     *testdb.DB
	svc    *Service
	clk    *clock.Fake
	period Period
	seq    int64
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	d := testdb.New(t)
	clk := clock.NewFake(mustTime(t, fixtureNow))
	svc := NewService(d.Pool, clk, config.DefaultLedgerConfig())
	f := &fixture{t: t, db: d, svc: svc, clk: clk}
	f.period = f.insertPeriod("2026-05-01", "2026-05-31", "open")
	return f
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time %q: %v", value, err)
	}
	return parsed
}

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation(dateLayout, value, time.UTC)
	if err != nil {
		t.Fatalf("parse date %q: %v", value, err)
	}
	return parsed
}

func (f *fixture) next() int64 {
	f.seq++
	return f.seq
}

func (f *fixture) insertPeriod(start, end, status string) Period {
	f.t.Helper()
	var closedAt any
	var closedBy any
	if status == "closed" {
		closed := mustDate(f.t, end).Add(24 * time.Hour)
		closedAt = closed
		closedBy = "fixture"
	}
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO periods (start_date, end_date, status, closed_at, closed_by)
		 VALUES ($1::date, $2::date, $3, $4, $5)
		 RETURNING id::text`,
		start, end, status, closedAt, closedBy).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert period %s..%s: %v", start, end, err)
	}
	period, err := loadPeriod(context.Background(), f.db.Pool, id)
	if err != nil {
		f.t.Fatalf("load inserted period: %v", err)
	}
	return period
}

func (f *fixture) insertAccount(code, accountType, currency string) string {
	f.t.Helper()
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO accounts (code, name, type, currency)
		 VALUES ($1, $1, $2, $3)
		 RETURNING id::text`,
		code, accountType, currency).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert account %s/%s: %v", code, currency, err)
	}
	return id
}

func (f *fixture) insertScope(accountID, currency string) string {
	f.t.Helper()
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO reconciliation_scopes (ledger_account_id, source, currency)
		 VALUES ($1::uuid, $2, $3)
		 RETURNING id::text`,
		accountID, fmt.Sprintf("source_%d", f.next()), currency).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert scope: %v", err)
	}
	return id
}

func (f *fixture) insertBatch(currency string) string {
	f.t.Helper()
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO settlement_batches (source, declared_total_minor, currency, file_hash)
		 VALUES ($1, 0, $2, $3)
		 RETURNING id::text`,
		fmt.Sprintf("batch_%d", f.next()), currency, fmt.Sprintf("hash_%d", f.next())).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert batch: %v", err)
	}
	return id
}

func (f *fixture) insertStatement(scopeID, currency, asOf string, closingMinor int64) {
	f.t.Helper()
	batchID := f.insertBatch(currency)
	if _, err := f.db.Pool.Exec(context.Background(),
		`INSERT INTO statement_balances
		     (scope_id, as_of_date, opening_minor, closing_minor, currency, batch_id)
		 VALUES ($1::uuid, $2::date, 0, $3, $4, $5::uuid)`,
		scopeID, asOf, closingMinor, currency, batchID); err != nil {
		f.t.Fatalf("insert statement %s at %s: %v", scopeID, asOf, err)
	}
}

func (f *fixture) insertMatchRun(scopeID string) string {
	f.t.Helper()
	var id string
	now := f.clk.Now()
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO match_runs (scope_id, started_at, finished_at, status, stats, config_hash)
		 VALUES ($1::uuid, $2, $2, 'succeeded', '{}'::jsonb, $3)
		 RETURNING id::text`,
		scopeID, now, fmt.Sprintf("fixture_%d", f.next())).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert match run: %v", err)
	}
	return id
}

type fixtureBreakRef struct {
	Source         string `json:"source"`
	SourceRecordID string `json:"source_record_id"`
}

func (f *fixture) insertBreak(scopeID, side, status, currency string, deltaMinor int64) string {
	f.t.Helper()
	return f.insertBreakWithRefs(scopeID, side, status, currency, deltaMinor,
		[]fixtureBreakRef{{SourceRecordID: "fixture"}})
}

// insertBreakWithExternalRef attaches exactly one canonical external ref to the
// break so the proposal value-date check can resolve it.
func (f *fixture) insertBreakWithExternalRef(scopeID, side, status, currency string, deltaMinor int64, source, recordID string) string {
	f.t.Helper()
	return f.insertBreakWithRefs(scopeID, side, status, currency, deltaMinor,
		[]fixtureBreakRef{{Source: source, SourceRecordID: recordID}})
}

func (f *fixture) insertBreakWithRefs(scopeID, side, status, currency string, deltaMinor int64, refs []fixtureBreakRef) string {
	f.t.Helper()
	matchRunID := f.insertMatchRun(scopeID)
	externalRefs, err := json.Marshal(refs)
	if err != nil {
		f.t.Fatalf("marshal break external refs: %v", err)
	}
	var id string
	err = f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO breaks
		     (signature, scope_id, match_run_id, side, external_refs, delta_minor,
		      currency, status, detected_at)
		 VALUES ($1, $2::uuid, $3::uuid, $4, $5::jsonb,
		         $6, $7, $8, $9)
		 RETURNING id::text`,
		fmt.Sprintf("%064x", f.next()), scopeID, matchRunID, side, externalRefs,
		deltaMinor, currency, status, f.clk.Now()).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert break: %v", err)
	}
	return id
}

func (f *fixture) insertExternalRecord(source, recordID, valueDate, currency string) string {
	f.t.Helper()
	batchID := f.insertBatch(currency)
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO external_records
		     (source, source_record_id, kind, amount_minor, currency, fee_minor,
		      occurred_at, value_date, batch_id, raw, raw_hash)
		 VALUES ($1, $2, 'charge', 100, $3, 0, $4, $5::date, $6::uuid,
		         '{}'::jsonb, $7)
		 RETURNING id::text`,
		source, recordID, currency, f.clk.Now(), valueDate, batchID,
		fmt.Sprintf("%064x", f.next())).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert external record %s/%s: %v", source, recordID, err)
	}
	return id
}

func (f *fixture) insertAgentRun(caseID string) string {
	f.t.Helper()
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at)
		 VALUES ($1::uuid, 'fixture', 'v1', $2)
		 RETURNING id::text`,
		caseID, f.clk.Now()).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert agent run: %v", err)
	}
	return id
}

func (f *fixture) insertProposal(caseID, proposalType, status string, evidence []string) string {
	f.t.Helper()
	runID := f.insertAgentRun(caseID)
	if evidence == nil {
		evidence = []string{}
	}
	encoded, err := json.Marshal(evidence)
	if err != nil {
		f.t.Fatalf("marshal proposal evidence: %v", err)
	}
	var id string
	err = f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO proposals
		     (case_id, agent_run_id, type, payload, rationale, evidence, confidence,
		      status, state_hash, idempotency_key, created_at)
		 VALUES ($1::uuid, $2::uuid, $3, '{}'::jsonb, 'fixture', $4::jsonb, 0.9000,
		         $5, 'state-hash', $6, $7)
		 RETURNING id::text`,
		caseID, runID, proposalType, encoded, status,
		fmt.Sprintf("fixture-proposal-%d", f.next()), f.clk.Now()).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert proposal: %v", err)
	}
	return id
}

func (f *fixture) insertIntegrityRun(runDate, status string, startedAt time.Time) string {
	f.t.Helper()
	failureCount := 0
	if status != "passed" {
		failureCount = 1
	}
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO integrity_runs
		     (run_date, started_at, finished_at, status, check_count,
		      failure_count, checks, triggered_by)
		 VALUES ($1::date, $2, $3, $4, 1, $5,
		         '[{"name":"ledger_balance","status":"passed","checked":1,"skipped":0,"problem_count":0,"truncated":false,"problems":[]}]'::jsonb,
		         'manual')
		 RETURNING id::text`,
		runDate, startedAt, startedAt.Add(time.Minute), status, failureCount).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert integrity run: %v", err)
	}
	return id
}

func (f *fixture) insertCase(status, currency string) string {
	f.t.Helper()
	var resolvedAt any
	if status == "resolved" {
		resolvedAt = f.clk.Now()
	}
	var id string
	err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO cases (status, currency, created_at, resolved_at)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id::text`,
		status, currency, f.clk.Now(), resolvedAt).Scan(&id)
	if err != nil {
		f.t.Fatalf("insert case %s: %v", status, err)
	}
	return id
}

func (f *fixture) linkCaseBreak(caseID, breakID string) {
	f.t.Helper()
	if _, err := f.db.Pool.Exec(context.Background(),
		`INSERT INTO case_breaks (case_id, break_id, created_at)
		 VALUES ($1::uuid, $2::uuid, $3)`,
		caseID, breakID, f.clk.Now()); err != nil {
		f.t.Fatalf("link case/break: %v", err)
	}
}

type ledgerEntrySpec struct {
	AccountID   string
	Direction   string
	AmountMinor int64
}

// insertLedgerTxn inserts a balanced transaction and its entries in one
// transaction so the deferred FIN-10 trigger sees the complete posting.
func (f *fixture) insertLedgerTxn(periodID string, adjustsPeriodID *string, currency string, entries ...ledgerEntrySpec) string {
	f.t.Helper()
	return f.insertLedgerTxnValueDate("2026-05-15", periodID, adjustsPeriodID, currency, entries...)
}

// insertLedgerTxnValueDate is insertLedgerTxn with an explicit value date, used
// by the proposal cited-ledger evidence branch.
func (f *fixture) insertLedgerTxnValueDate(valueDate, periodID string, adjustsPeriodID *string, currency string, entries ...ledgerEntrySpec) string {
	f.t.Helper()
	ctx := context.Background()
	tx, err := f.db.Pool.Begin(ctx)
	if err != nil {
		f.t.Fatalf("begin ledger fixture: %v", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	key := fmt.Sprintf("periods-fixture-%d", f.next())
	var txnID string
	err = tx.QueryRow(ctx,
		`INSERT INTO ledger_txns
		     (value_date, kind, idempotency_key, request_hash, description,
		      period_id, adjusts_period_id)
		 VALUES ($1::date, 'charge', $2, $3, '', $4::uuid, $5::uuid)
		 RETURNING id::text`,
		valueDate, key, "hash_"+key, periodID, adjustsPeriodID).Scan(&txnID)
	if err != nil {
		f.t.Fatalf("insert ledger txn: %v", err)
	}
	for _, entry := range entries {
		if _, err := tx.Exec(ctx,
			`INSERT INTO ledger_entries (txn_id, account_id, direction, amount_minor, currency)
			 VALUES ($1::uuid, $2::uuid, $3, $4, $5)`,
			txnID, entry.AccountID, entry.Direction, entry.AmountMinor, currency); err != nil {
			f.t.Fatalf("insert ledger entry: %v", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		f.t.Fatalf("commit ledger fixture: %v", err)
	}
	return txnID
}

func findBlocker(blockers []Blocker, code, scopeID string) (Blocker, bool) {
	for _, blocker := range blockers {
		if blocker.Code == code && (scopeID == "" || blocker.ScopeID == scopeID) {
			return blocker, true
		}
	}
	return Blocker{}, false
}

func findFact(facts []scopeFacts, scopeID string) (scopeFacts, bool) {
	for _, fact := range facts {
		if fact.ScopeID == scopeID {
			return fact, true
		}
	}
	return scopeFacts{}, false
}

// coverageFact builds the synthetic scope evidence coverage checks consume.
func coverageFact(t *testing.T, scopeID, ledgerAccountID, currency string, unexplained int64) scopeFacts {
	t.Helper()
	asOf := mustDate(t, "2026-05-31")
	return scopeFacts{
		ScopeID:         scopeID,
		LedgerAccountID: ledgerAccountID,
		Currency:        currency,
		AsOfDate:        &asOf,
		Unexplained:     unexplained,
		CoverageStatus:  CoverageUncovered,
	}
}
