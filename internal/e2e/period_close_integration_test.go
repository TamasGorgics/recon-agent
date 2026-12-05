//go:build integration

// covers: FIN-56, FIN-57

package e2e_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/ledger"
	"github.com/TamasGorgics/recon-agent/internal/periods"
)

const (
	// periodCloseStart/End is the narrow period the e2e closes. It predates the
	// fake clock's today (2026-06-15) so close is allowed, and it is more
	// specific than the seeded 2020-2030 period so Resolve selects it.
	periodCloseStart     = "2026-05-01"
	periodCloseEnd       = "2026-05-31"
	periodCloseValueDate = "2026-05-15"
	// periodCloseAdminID is the human admin recorded on period.close.
	periodCloseAdminID = "e2e-period-close-admin"
	// periodCloseDriftMinor is the late adjustment amount. It is posted to the
	// scope clearing account, so the live report for the closed period drifts
	// by exactly this amount (R1 in the spec: no snapshot).
	periodCloseDriftMinor = 500
)

// periodCloseFlow extends the shared e2e flow with a close-ready May period, a
// second current open period (the seeded 2020-2030 row), the real period/ledger
// services, and the account ids the assertions need.
type periodCloseFlow struct {
	*flow
	periodSvc *periods.Service
	ledgerSvc *ledger.Service
	closedID  string
	openID    string
	clearing  string
	fees      string
	suspense  string
}

// newPeriodCloseFlow clones one isolated database, seeds a tied-out closed
// candidate with a passing integrity run, and constructs the production
// services. The adjustment ledger allowlist includes the scope clearing account
// so the late adjustment can move the closed period's live tie-out.
func newPeriodCloseFlow(t *testing.T) *periodCloseFlow {
	t.Helper()
	f := newFlow(t)
	p := &periodCloseFlow{flow: f}

	cfg := config.DefaultLedgerConfig()
	cfg.AdjustmentAccounts = append(cfg.AdjustmentAccounts, "psp_clearing_usd")
	p.ledgerSvc = ledger.NewService(f.clock, cfg)
	p.periodSvc = periods.NewService(f.app, f.clock, config.DefaultLedgerConfig())

	ctx := context.Background()
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO periods (start_date, end_date, status)
		 VALUES ($1::date, $2::date, 'open')
		 RETURNING id::text`, periodCloseStart, periodCloseEnd).Scan(&p.closedID); err != nil {
		t.Fatalf("insert close-candidate period: %v", err)
	}
	if err := f.db.Pool.QueryRow(ctx,
		`SELECT id::text
		   FROM periods
		  WHERE status = 'open'
		    AND start_date <= $1::date AND end_date >= $1::date
		  ORDER BY start_date DESC, end_date ASC
		  LIMIT 1`,
		f.clock.Now().UTC().Format("2006-01-02")).Scan(&p.openID); err != nil {
		t.Fatalf("find current open period: %v", err)
	}
	if p.openID == p.closedID {
		t.Fatalf("current open period = close candidate %s, want the seeded wide period", p.closedID)
	}
	p.clearing = p.accountID(ctx, "psp_clearing_usd")
	p.fees = p.accountID(ctx, "fees_expense")
	p.suspense = p.accountID(ctx, "suspense")

	// The scope's latest statement at or before the closed period end is a
	// zero-balance statement, so a clean close ties out before the late
	// adjustment touches the clearing account.
	if _, err := f.db.Pool.Exec(ctx,
		`INSERT INTO statement_balances
		     (scope_id, as_of_date, opening_minor, closing_minor, currency, batch_id)
		 VALUES ($1::uuid, $2::date, 0, 0, 'USD', $3::uuid)`,
		f.scopeID, periodCloseEnd, f.batchID); err != nil {
		t.Fatalf("insert closed-period statement: %v", err)
	}
	now := f.clock.Now()
	if _, err := f.db.Pool.Exec(ctx,
		`INSERT INTO integrity_runs
		     (run_date, started_at, finished_at, status, check_count,
		      failure_count, checks, triggered_by)
		 VALUES ($1::date, $2, $3, 'passed', 1, 0,
		         '[{"name":"ledger_balance","status":"passed","checked":1,"skipped":0,"problem_count":0,"truncated":false,"problems":[]}]'::jsonb,
		         'manual')`,
		periodCloseEnd, now, now.Add(time.Minute)); err != nil {
		t.Fatalf("insert passed integrity run: %v", err)
	}
	return p
}

func (f *periodCloseFlow) accountID(ctx context.Context, code string) string {
	f.t.Helper()
	var id string
	if err := f.db.Pool.QueryRow(ctx,
		`SELECT id::text FROM accounts WHERE code = $1`, code).Scan(&id); err != nil {
		f.t.Fatalf("read account id %s: %v", code, err)
	}
	return id
}

// closeCandidate closes the seeded May period through the production service
// and returns the §6.1 report it produced.
func (f *periodCloseFlow) closeCandidate(t *testing.T) periods.Report {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	report, err := f.periodSvc.Close(ctx, f.closedID, periods.Actor{
		Type: "human",
		ID:   periodCloseAdminID,
		Role: "admin",
	})
	if err != nil {
		t.Fatalf("Close(%s): %v", f.closedID, err)
	}
	return report
}

// adjustmentRequest builds the real ledger posting for a value date inside the
// eventually closed period. fees_expense and suspense are on the default
// adjustment allowlist; psp_clearing_usd is added by newPeriodCloseFlow.
func (f *periodCloseFlow) adjustmentRequest(t *testing.T, key, valueDate,
	debitAccountID, creditAccountID string, amountMinor int64) ledger.PostRequest {
	t.Helper()
	actor, err := audit.SystemActor("e2e-period-close")
	if err != nil {
		t.Fatalf("system actor: %v", err)
	}
	return ledger.PostRequest{
		IdempotencyKey: key,
		Kind:           ledger.KindAdjustment,
		ValueDate:      mustParseTime(t, valueDate+"T00:00:00Z"),
		Description:    "e2e late adjustment for a closed period",
		Actor:          actor,
		Lines: []ledger.Line{
			{AccountID: debitAccountID, Direction: ledger.Debit, AmountMinor: amountMinor, Currency: "USD"},
			{AccountID: creditAccountID, Direction: ledger.Credit, AmountMinor: amountMinor, Currency: "USD"},
		},
	}
}

// postAdjustment posts through db.WithTx, matching the production posting
// boundary: ledger.Post receives the caller's transaction so the period
// advisory lock spans Resolve and the entry insert.
func (f *periodCloseFlow) postAdjustment(t *testing.T, req ledger.PostRequest) (ledger.Result, error) {
	t.Helper()
	var result ledger.Result
	err := db.WithTx(context.Background(), f.exec, pgx.TxOptions{},
		func(ctx context.Context, tx pgx.Tx) error {
			var postErr error
			result, postErr = f.ledgerSvc.Post(ctx, tx, req)
			return postErr
		})
	return result, err
}

func (f *periodCloseFlow) periodStatus(t *testing.T) string {
	t.Helper()
	var status string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status FROM periods WHERE id = $1::uuid`, f.closedID).Scan(&status); err != nil {
		t.Fatalf("read period status: %v", err)
	}
	return status
}

// waitForCloseWaitingOnPeriodLock blocks until the Close goroutine has queued
// on the fixed period advisory lock. It polls pg_locks for an ungranted
// advisory request in this isolated database. The wait is a synchronization
// barrier, not a timing sleep: the caller only proceeds once Postgres reports
// the close is actually blocked.
func waitForCloseWaitingOnPeriodLock(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiters int
		err := pool.QueryRow(ctx,
			`SELECT count(*)
			   FROM pg_locks l
			   JOIN pg_stat_activity a ON a.pid = l.pid
			  WHERE l.locktype = 'advisory'
			    AND NOT l.granted
			    AND a.datname = current_database()
			    AND a.query LIKE '%pg_advisory_xact_lock%'`).Scan(&waiters)
		if err != nil {
			t.Fatalf("poll period lock waiters: %v", err)
		}
		if waiters > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("Close did not block on the period advisory lock")
		}
		time.Sleep(time.Millisecond)
	}
}

// covers: FIN-56, FIN-57
func TestPeriodCloseE2ELateAdjustment(t *testing.T) {
	ctx := context.Background()
	f := newPeriodCloseFlow(t)

	// AC-1/AC-12: the clean close writes the audited history the report
	// returns, before any late adjustment exists.
	closeReport := f.closeCandidate(t)
	if closeReport.Period.ID != f.closedID || closeReport.Period.Status != "closed" {
		t.Fatalf("close report period = %+v, want %s closed", closeReport.Period, f.closedID)
	}
	if closeReport.Period.ClosedAt == nil || closeReport.Period.ClosedBy == nil ||
		*closeReport.Period.ClosedBy != periodCloseAdminID {
		t.Fatalf("close report closed fields = %v/%v, want set/%s",
			closeReport.Period.ClosedAt, closeReport.Period.ClosedBy, periodCloseAdminID)
	}
	requireSinglePeriodEvent(t, closeReport, "period.close")
	if len(closeReport.Scopes) != 1 {
		t.Fatalf("close report scopes = %+v, want one", closeReport.Scopes)
	}
	if closeReport.Scopes[0].UnexplainedMinor != 0 ||
		closeReport.Scopes[0].CoverageStatus != periods.CoverageTiedOut {
		t.Fatalf("clean close scope = %+v, want tied_out with zero unexplained", closeReport.Scopes[0])
	}
	if got := f.periodStatus(t); got != "closed" {
		t.Fatalf("stored period status = %q, want closed", got)
	}
	closedAt := *closeReport.Period.ClosedAt

	// FIN-56: a direct entry insert into the closed period is rejected by the
	// ledger_validate_entry trigger, even for the app role.
	tx, err := f.app.Begin(ctx)
	if err != nil {
		t.Fatalf("begin direct closed-period insert: %v", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	const directKey = "e2e-direct-closed-period"
	var directTxnID string
	if err := tx.QueryRow(ctx,
		`INSERT INTO ledger_txns
		     (value_date, kind, idempotency_key, request_hash, description, period_id)
		 VALUES ($1::date, 'charge', $2, 'direct-closed-hash', '', $3::uuid)
		 RETURNING id::text`,
		periodCloseValueDate, directKey, f.closedID).Scan(&directTxnID); err != nil {
		t.Fatalf("insert direct closed-period txn: %v", err)
	}
	_, entryErr := tx.Exec(ctx,
		`INSERT INTO ledger_entries (txn_id, account_id, direction, amount_minor, currency)
		 VALUES ($1::uuid, $2::uuid, 'debit', 100, 'USD')`, directTxnID, f.clearing)
	var pgErr *pgconn.PgError
	if !errors.As(entryErr, &pgErr) {
		t.Fatalf("direct closed-period entry error = %v, want a Postgres error", entryErr)
	}
	if pgErr.Code != "23514" || !strings.Contains(pgErr.Message, "cannot post to closed period") {
		t.Fatalf("direct closed-period entry error = %s %q, want SQLSTATE 23514 and the period trigger message",
			pgErr.Code, pgErr.Message)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("rollback direct closed-period insert: %v", err)
	}
	if got := f.count(ctx, `SELECT count(*) FROM ledger_txns WHERE idempotency_key = $1`, directKey); got != 0 {
		t.Fatalf("direct closed-period txns committed = %d, want 0", got)
	}

	// AC-12: the late adjustment is value-dated inside the closed period but
	// posts in the current open period with adjusts_period_id = closed.
	lateReq := f.adjustmentRequest(t, "e2e-late-adjustment", periodCloseValueDate,
		f.clearing, f.fees, periodCloseDriftMinor)
	late, err := f.postAdjustment(t, lateReq)
	if err != nil {
		t.Fatalf("late adjustment Post: %v", err)
	}
	if late.Replayed {
		t.Fatal("late adjustment replayed, want a fresh posting")
	}
	if late.PeriodID != f.openID {
		t.Fatalf("late adjustment period = %s, want current open %s", late.PeriodID, f.openID)
	}
	if late.AdjustsPeriodID == nil || *late.AdjustsPeriodID != f.closedID {
		t.Fatalf("late adjustment adjusts period = %v, want closed period %s",
			late.AdjustsPeriodID, f.closedID)
	}
	var (
		storedPeriod  string
		storedAdjusts string
		storedValue   time.Time
	)
	if err := f.db.Pool.QueryRow(ctx,
		`SELECT period_id::text, COALESCE(adjusts_period_id::text, ''), value_date
		   FROM ledger_txns WHERE id = $1::uuid`, late.ID).
		Scan(&storedPeriod, &storedAdjusts, &storedValue); err != nil {
		t.Fatalf("read stored late adjustment: %v", err)
	}
	if storedPeriod != f.openID || storedAdjusts != f.closedID {
		t.Fatalf("stored late adjustment = %s/%s, want open %s adjusts closed %s",
			storedPeriod, storedAdjusts, f.openID, f.closedID)
	}
	if got := storedValue.UTC().Format("2006-01-02"); got != periodCloseValueDate {
		t.Fatalf("stored late adjustment value date = %s, want %s", got, periodCloseValueDate)
	}
	if got := f.periodStatus(t); got != "closed" {
		t.Fatalf("period status after late adjustment = %q, want closed", got)
	}

	// R1/live recompute: the closed period is not modified, but its report is
	// live. The late entry is not claimed by a match leg, so it lands in the
	// report's ledger balance and ledger-only open item; the persisted close
	// decision and its audit history stay unchanged.
	drift, err := f.periodSvc.Report(ctx, f.closedID)
	if err != nil {
		t.Fatalf("Report(closed period) after late adjustment: %v", err)
	}
	if drift.Period.Status != "closed" || drift.Period.ClosedAt == nil ||
		!drift.Period.ClosedAt.Equal(closedAt) {
		t.Fatalf("drifted report period = %+v, want unchanged closed fields", drift.Period)
	}
	if len(drift.Scopes) != 1 {
		t.Fatalf("drifted report scopes = %+v, want one", drift.Scopes)
	}
	if drift.Scopes[0].LedgerBalanceMinor != periodCloseDriftMinor {
		t.Fatalf("drifted ledger balance = %d, want %d (live report recomputes the late entry)",
			drift.Scopes[0].LedgerBalanceMinor, periodCloseDriftMinor)
	}
	if drift.Scopes[0].LedgerOnlyMinor != periodCloseDriftMinor {
		t.Fatalf("drifted ledger-only = %d, want %d (the unmatched late entry is an open item)",
			drift.Scopes[0].LedgerOnlyMinor, periodCloseDriftMinor)
	}
	if drift.Scopes[0].UnexplainedMinor != 0 ||
		drift.Scopes[0].CoverageStatus != periods.CoverageTiedOut {
		t.Fatalf("drifted scope = %+v, want a tied-out scope whose live components moved", drift.Scopes[0])
	}
	if drift.Scopes[0].LedgerBalanceMinor == closeReport.Scopes[0].LedgerBalanceMinor {
		t.Fatalf("close-report ledger balance %d did not drift from the live recompute",
			closeReport.Scopes[0].LedgerBalanceMinor)
	}
	requireSinglePeriodEvent(t, drift, "period.close")

	// The late adjustment is ledger evidence, not period history: the closed
	// period's audit history still has only the close event.
	var periodAuditRows int
	if err := f.db.Pool.QueryRow(ctx,
		`SELECT count(*) FROM audit_log WHERE entity_type = 'period' AND entity_id = $1`,
		f.closedID).Scan(&periodAuditRows); err != nil {
		t.Fatalf("count period audit rows: %v", err)
	}
	if periodAuditRows != 1 {
		t.Fatalf("period audit rows after late adjustment = %d, want 1", periodAuditRows)
	}
}

// covers: FIN-56, FIN-57
func TestPeriodCloseE2EConcurrency(t *testing.T) {
	t.Run("posting commits before close", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		f := newPeriodCloseFlow(t)

		// The posting transaction resolves the still-open May period under the
		// advisory lock, then pauses while Close attempts to acquire the same
		// lock. Close must block until this posting commits.
		tx, err := f.exec.Begin(ctx)
		if err != nil {
			t.Fatalf("begin posting transaction: %v", err)
		}
		defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
		selection, err := periods.Resolve(ctx, tx,
			mustParseTime(t, periodCloseValueDate+"T00:00:00Z"), f.clock.Now())
		if err != nil {
			t.Fatalf("Resolve in posting transaction: %v", err)
		}
		if selection.PeriodID != f.closedID || selection.AdjustsPeriodID != nil {
			t.Fatalf("posting selection = %+v, want open close-candidate %s", selection, f.closedID)
		}

		closeDone := make(chan error, 1)
		go func() {
			_, closeErr := f.periodSvc.Close(ctx, f.closedID, periods.Actor{
				Type: "human", ID: periodCloseAdminID, Role: "admin",
			})
			closeDone <- closeErr
		}()
		waitForCloseWaitingOnPeriodLock(t, ctx, f.db.Pool)

		// Still holding the advisory lock, post through the real ledger service.
		// Its own Resolve re-enters the transaction-scoped lock; Close cannot
		// flip the period between selection and the entry insert.
		late, postErr := f.ledgerSvc.Post(ctx, tx, f.adjustmentRequest(t,
			"e2e-concurrent-post-wins", periodCloseValueDate, f.fees, f.suspense, 100))
		if postErr != nil {
			t.Fatalf("concurrent Post while Close waits: %v", postErr)
		}
		if late.PeriodID != f.closedID || late.AdjustsPeriodID != nil {
			t.Fatalf("concurrent Post period = %s adjusts %v, want open %s",
				late.PeriodID, late.AdjustsPeriodID, f.closedID)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit posting transaction: %v", err)
		}
		if closeErr := <-closeDone; closeErr != nil {
			t.Fatalf("Close after posting commit: %v", closeErr)
		}
		if got := f.periodStatus(t); got != "closed" {
			t.Fatalf("period status = %q, want closed", got)
		}
		if got := f.count(ctx,
			`SELECT count(*) FROM ledger_entries e JOIN ledger_txns t ON t.id = e.txn_id
			  WHERE t.period_id = $1::uuid`, f.closedID); got != 2 {
			t.Fatalf("closed-period entries after serialized posting = %d, want 2", got)
		}
	})

	t.Run("close commits before posting", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		f := newPeriodCloseFlow(t)

		// Hold the period lock, queue Close behind it, then release. Close wins
		// the serialization, so the later value-dated adjustment must redirect
		// to the current open period and never touch the closed period.
		tx, err := f.app.Begin(ctx)
		if err != nil {
			t.Fatalf("begin barrier transaction: %v", err)
		}
		if _, err := periods.Resolve(ctx, tx,
			mustParseTime(t, periodCloseValueDate+"T00:00:00Z"), f.clock.Now()); err != nil {
			t.Fatalf("Resolve barrier: %v", err)
		}
		closeDone := make(chan error, 1)
		go func() {
			_, closeErr := f.periodSvc.Close(ctx, f.closedID, periods.Actor{
				Type: "human", ID: periodCloseAdminID, Role: "admin",
			})
			closeDone <- closeErr
		}()
		waitForCloseWaitingOnPeriodLock(t, ctx, f.db.Pool)
		if err := tx.Rollback(ctx); err != nil {
			t.Fatalf("release barrier transaction: %v", err)
		}
		if closeErr := <-closeDone; closeErr != nil {
			t.Fatalf("Close after barrier release: %v", closeErr)
		}

		late, err := f.postAdjustment(t, f.adjustmentRequest(t,
			"e2e-concurrent-close-wins", periodCloseValueDate, f.fees, f.suspense, 100))
		if err != nil {
			t.Fatalf("Post after close won the lock: %v", err)
		}
		if late.PeriodID != f.openID {
			t.Fatalf("redirected adjustment period = %s, want current open %s", late.PeriodID, f.openID)
		}
		if late.AdjustsPeriodID == nil || *late.AdjustsPeriodID != f.closedID {
			t.Fatalf("redirected adjustment adjusts period = %v, want %s",
				late.AdjustsPeriodID, f.closedID)
		}
		if got := f.count(ctx,
			`SELECT count(*) FROM ledger_txns WHERE period_id = $1::uuid`, f.closedID); got != 0 {
			t.Fatalf("closed-period txns after redirect = %d, want 0", got)
		}
	})

	t.Run("simultaneous post and close", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		f := newPeriodCloseFlow(t)

		start := make(chan struct{})
		var (
			wg       sync.WaitGroup
			postRes  ledger.Result
			postErr  error
			closeErr error
		)
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			postRes, postErr = f.postAdjustment(t, f.adjustmentRequest(t,
				"e2e-simultaneous-post", periodCloseValueDate, f.fees, f.suspense, 100))
		}()
		go func() {
			defer wg.Done()
			<-start
			_, closeErr = f.periodSvc.Close(ctx, f.closedID, periods.Actor{
				Type: "human", ID: periodCloseAdminID, Role: "admin",
			})
		}()
		close(start)
		wg.Wait()

		if postErr != nil {
			t.Fatalf("simultaneous Post: %v", postErr)
		}
		if closeErr != nil {
			t.Fatalf("simultaneous Close: %v", closeErr)
		}
		if got := f.periodStatus(t); got != "closed" {
			t.Fatalf("period status after race = %q, want closed", got)
		}

		// Either serialization is valid. If the posting won the lock it must
		// have committed into the then-open period (adjusts NULL); if Close won,
		// the posting must have redirected to the open period with
		// adjusts_period_id = closed. There is no third outcome in which an
		// entry lands in the closed period.
		switch postRes.PeriodID {
		case f.closedID:
			if postRes.AdjustsPeriodID != nil {
				t.Fatalf("posting-won period = %s adjusts %v, want no adjustment link",
					postRes.PeriodID, postRes.AdjustsPeriodID)
			}
			if got := f.count(ctx,
				`SELECT count(*) FROM ledger_entries e JOIN ledger_txns t ON t.id = e.txn_id
				  WHERE t.period_id = $1::uuid`, f.closedID); got != 2 {
				t.Fatalf("posting-won entries in closed period = %d, want 2", got)
			}
		case f.openID:
			if postRes.AdjustsPeriodID == nil || *postRes.AdjustsPeriodID != f.closedID {
				t.Fatalf("close-won posting adjusts = %v, want %s", postRes.AdjustsPeriodID, f.closedID)
			}
			if got := f.count(ctx,
				`SELECT count(*) FROM ledger_txns WHERE period_id = $1::uuid`, f.closedID); got != 0 {
				t.Fatalf("close-won txns in closed period = %d, want 0", got)
			}
		default:
			t.Fatalf("simultaneous posting period = %s, want closed %s or open %s",
				postRes.PeriodID, f.closedID, f.openID)
		}
	})
}

// requireSinglePeriodEvent asserts the report history is exactly one event with
// the given action (the closed period's audited history).
func requireSinglePeriodEvent(t *testing.T, report periods.Report, action string) {
	t.Helper()
	if len(report.History) != 1 {
		t.Fatalf("report history = %+v, want one %s event", report.History, action)
	}
	event := report.History[0]
	if event.Action != action {
		t.Fatalf("report history action = %q, want %q", event.Action, action)
	}
	if event.ActorType != "human" || event.ActorID != periodCloseAdminID {
		t.Fatalf("report history actor = %s:%s, want human:%s",
			event.ActorType, event.ActorID, periodCloseAdminID)
	}
}
