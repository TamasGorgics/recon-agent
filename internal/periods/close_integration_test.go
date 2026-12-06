//go:build integration

package periods

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/db"
)

func closeActor() Actor {
	return Actor{Type: "human", ID: "user-1", Role: "admin"}
}

// seedCleanTieout inserts one tied-out scope: an asset account matching the
// scope currency and a zero closing statement at the period end.
func seedCleanTieout(t *testing.T, f *fixture) string {
	t.Helper()
	accountID := f.insertAccount("close_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	f.insertStatement(scopeID, "USD", "2026-05-31", 0)
	return scopeID
}

func seedPassedIntegrity(t *testing.T, f *fixture) {
	t.Helper()
	f.insertIntegrityRun("2026-05-31", "passed", f.clk.Now())
}

func countPeriodAudit(t *testing.T, f *fixture) int {
	t.Helper()
	var count int
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT count(*) FROM audit_log WHERE entity_type = 'period' AND entity_id = $1`,
		f.period.ID).Scan(&count); err != nil {
		t.Fatalf("count period audit rows: %v", err)
	}
	return count
}

func requireCloseBlocked(t *testing.T, err error, wantCodes ...string) *CloseError {
	t.Helper()
	var closeErr *CloseError
	if !errors.As(err, &closeErr) {
		t.Fatalf("close error = %v, want *CloseError", err)
	}
	got := make([]string, len(closeErr.Blockers))
	for i, blocker := range closeErr.Blockers {
		got[i] = blocker.Code
	}
	if !slices.Equal(got, wantCodes) {
		t.Fatalf("blocker codes = %v, want %v", got, wantCodes)
	}
	return closeErr
}

// assertCloseRefused checks the shared refusal invariant: the expected blocker
// codes, the period still open, and no period audit row.
func assertCloseRefused(t *testing.T, f *fixture, err error, wantCodes ...string) *CloseError {
	t.Helper()
	closeErr := requireCloseBlocked(t, err, wantCodes...)

	var status string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status FROM periods WHERE id = $1::uuid`, f.period.ID).Scan(&status); err != nil {
		t.Fatalf("read period status: %v", err)
	}
	if status != "open" {
		t.Fatalf("period status after refused close = %q, want open", status)
	}
	if got := countPeriodAudit(t, f); got != 0 {
		t.Fatalf("period audit rows after refused close = %d, want 0", got)
	}
	return closeErr
}

func requireReportScope(t *testing.T, report Report, scopeID string) ReportScope {
	t.Helper()
	for _, scope := range report.Scopes {
		if scope.ScopeID == scopeID {
			return scope
		}
	}
	t.Fatalf("report scopes = %+v, want scope %s", report.Scopes, scopeID)
	return ReportScope{}
}

// assertCoveredCloseSucceeds checks the FIN-57 covered branch: close succeeds,
// the period is closed, exactly one period.close audit row exists, and the
// report marks the scope covered. Success proves the gate collected no blocker,
// so no tie_out_unexplained or coverage blocker remains.
func assertCoveredCloseSucceeds(t *testing.T, f *fixture, scopeID string) Report {
	t.Helper()
	report, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
	if err != nil {
		t.Fatalf("Close with covered unexplained scope: %v", err)
	}
	if report.Period.ID != f.period.ID || report.Period.Status != "closed" {
		t.Fatalf("report period = %+v, want id %s closed", report.Period, f.period.ID)
	}

	var status string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status FROM periods WHERE id = $1::uuid`, f.period.ID).Scan(&status); err != nil {
		t.Fatalf("read period status: %v", err)
	}
	if status != "closed" {
		t.Fatalf("period status = %q, want closed", status)
	}
	if got := countPeriodAudit(t, f); got != 1 {
		t.Fatalf("period audit rows = %d, want 1", got)
	}
	if scope := requireReportScope(t, report, scopeID); scope.CoverageStatus != CoverageCovered {
		t.Fatalf("report coverage status = %q, want %q", scope.CoverageStatus, CoverageCovered)
	}
	return report
}

// covers: FIN-56, FIN-57
func TestCloseClean(t *testing.T) {
	f := newFixture(t)
	scopeID := seedCleanTieout(t, f)
	seedPassedIntegrity(t, f)
	before := f.clk.Now()

	report, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
	if err != nil {
		t.Fatalf("Close: %v", err)
	}

	if report.Period.ID != f.period.ID || report.Period.Status != "closed" {
		t.Fatalf("report period = %+v, want id %s closed", report.Period, f.period.ID)
	}
	if report.Period.ClosedAt == nil || !report.Period.ClosedAt.Equal(before) {
		t.Fatalf("report closed_at = %v, want %v", report.Period.ClosedAt, before)
	}
	if report.Period.ClosedBy == nil || *report.Period.ClosedBy != "user-1" {
		t.Fatalf("report closed_by = %v, want user-1", report.Period.ClosedBy)
	}
	if !report.GeneratedAt.Equal(before) {
		t.Fatalf("report generated_at = %v, want %v", report.GeneratedAt, before)
	}
	if len(report.Scopes) != 1 || report.Scopes[0].ScopeID != scopeID {
		t.Fatalf("report scopes = %+v, want scope %s", report.Scopes, scopeID)
	}
	if report.Scopes[0].CoverageStatus != CoverageTiedOut {
		t.Fatalf("report coverage = %q, want %q", report.Scopes[0].CoverageStatus, CoverageTiedOut)
	}
	if len(report.OpenItems) != 0 {
		t.Fatalf("report open items = %+v, want none", report.OpenItems)
	}
	if report.Integrity.Status != "passed" || report.Integrity.RunDate != "2026-05-31" {
		t.Fatalf("report integrity = %+v, want passed at 2026-05-31", report.Integrity)
	}
	if len(report.History) != 1 {
		t.Fatalf("report history = %+v, want one event", report.History)
	}
	event := report.History[0]
	if event.Action != "period.close" || event.ActorType != "human" || event.ActorID != "user-1" {
		t.Fatalf("report history event = %+v, want human user-1 period.close", event)
	}
	if !event.At.Equal(before) || event.Reason != "" {
		t.Fatalf("report history at/reason = %v/%q, want %v/empty", event.At, event.Reason, before)
	}

	var (
		status   string
		closedAt time.Time
		closedBy string
	)
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status, closed_at, closed_by FROM periods WHERE id = $1::uuid`,
		f.period.ID).Scan(&status, &closedAt, &closedBy); err != nil {
		t.Fatalf("read closed period: %v", err)
	}
	if status != "closed" || !closedAt.Equal(before) || closedBy != "user-1" {
		t.Fatalf("stored period = %s/%v/%s, want closed/%v/user-1", status, closedAt, closedBy, before)
	}

	var (
		action, actorType, actorID, entityType, entityID, beforeStatus, afterStatus string
	)
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT action, actor_type, actor_id, entity_type, entity_id,
		        before->>'status', after->>'status'
		   FROM audit_log
		  WHERE entity_type = 'period' AND entity_id = $1`,
		f.period.ID).Scan(&action, &actorType, &actorID, &entityType, &entityID,
		&beforeStatus, &afterStatus); err != nil {
		t.Fatalf("read period.close audit: %v", err)
	}
	if action != "period.close" || actorType != "human" || actorID != "user-1" {
		t.Fatalf("audit action/actor = %s/%s/%s, want period.close/human/user-1",
			action, actorType, actorID)
	}
	if entityType != "period" || entityID != f.period.ID {
		t.Fatalf("audit entity = %s/%s, want period/%s", entityType, entityID, f.period.ID)
	}
	if beforeStatus != "open" || afterStatus != "closed" {
		t.Fatalf("audit statuses = %s -> %s, want open -> closed", beforeStatus, afterStatus)
	}
	if got := countPeriodAudit(t, f); got != 1 {
		t.Fatalf("period audit rows = %d, want 1", got)
	}
}

// covers: FIN-56, FIN-57
func TestCloseAlreadyClosed(t *testing.T) {
	f := newFixture(t)
	seedCleanTieout(t, f)
	seedPassedIntegrity(t, f)

	if _, err := f.svc.Close(context.Background(), f.period.ID, closeActor()); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if _, err := f.svc.Close(context.Background(), f.period.ID, closeActor()); !errors.Is(err, ErrPeriodClosed) {
		t.Fatalf("second Close error = %v, want ErrPeriodClosed", err)
	}
	if got := countPeriodAudit(t, f); got != 1 {
		t.Fatalf("period audit rows after double close = %d, want 1", got)
	}
}

// covers: FIN-56, FIN-57
func TestClosePeriodNotFound(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.Close(context.Background(),
		"00000000-0000-4000-8000-000000000000", closeActor())
	if !errors.Is(err, ErrPeriodNotFound) {
		t.Fatalf("Close unknown period error = %v, want ErrPeriodNotFound", err)
	}
}

// covers: FIN-56, FIN-57
func TestClosePeriodNotEnded(t *testing.T) {
	f := newFixture(t)
	period := f.insertPeriod("2026-06-01", "2026-06-30", "open")

	_, err := f.svc.Close(context.Background(), period.ID, closeActor())
	if !errors.Is(err, ErrPeriodNotEnded) {
		t.Fatalf("Close future period error = %v, want ErrPeriodNotEnded", err)
	}

	var status string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status FROM periods WHERE id = $1::uuid`, period.ID).Scan(&status); err != nil {
		t.Fatalf("read future period: %v", err)
	}
	if status != "open" {
		t.Fatalf("future period status = %q, want open", status)
	}
	if got := countPeriodAudit(t, f); got != 0 {
		t.Fatalf("period audit rows after not-ended close = %d, want 0", got)
	}
}

// covers: FIN-56, FIN-57
func TestCloseBlocksTieOutMissing(t *testing.T) {
	f := newFixture(t)
	accountID := f.insertAccount("close_clearing", "asset", "USD")
	f.insertScope(accountID, "USD")
	seedPassedIntegrity(t, f)

	_, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
	assertCloseRefused(t, f, err, BlockerTieOutMissing)
}

// covers: FIN-56, FIN-57
func TestCloseBlocksTieOutUnexplained(t *testing.T) {
	f := newFixture(t)
	accountID := f.insertAccount("close_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	f.insertStatement(scopeID, "USD", "2026-05-31", -5000)
	seedPassedIntegrity(t, f)

	// No covering case and no suspense item: the non-zero difference stays
	// uncovered, so close must refuse with the tie-out blocker and the failing
	// coverage blockers.
	_, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
	closeErr := assertCloseRefused(t, f, err,
		BlockerTieOutUnexplained, BlockerCaseNotCovering, BlockerSuspenseNotCovering)

	blocker, ok := findBlocker(closeErr.Blockers, BlockerTieOutUnexplained, scopeID)
	if !ok {
		t.Fatalf("blockers = %+v, want tie_out_unexplained for scope %s", closeErr.Blockers, scopeID)
	}
	wantDetails := map[string]any{
		"as_of":                   "2026-05-31",
		"unexplained_minor":       int64(5000),
		"ledger_balance_minor":    int64(0),
		"ledger_only_minor":       int64(0),
		"statement_closing_minor": int64(-5000),
		"external_only_minor":     int64(0),
	}
	for key, want := range wantDetails {
		if got := blocker.Details[key]; got != want {
			t.Errorf("blocker details[%q] = %v, want %v", key, got, want)
		}
	}
}

// covers: FIN-56, FIN-57
func TestCloseAllowsCoveredUnexplainedCase(t *testing.T) {
	for _, caseStatus := range []string{"escalated", "waiting_info"} {
		t.Run(caseStatus, func(t *testing.T) {
			f := newFixture(t)
			accountID := f.insertAccount("close_clearing", "asset", "USD")
			scopeID := f.insertScope(accountID, "USD")
			f.insertStatement(scopeID, "USD", "2026-05-31", -5000)

			breakID := f.insertBreak(scopeID, "amount_mismatch", "in_case", "USD", 5000)
			caseID := f.insertCase(caseStatus, "USD")
			f.linkCaseBreak(caseID, breakID)
			seedPassedIntegrity(t, f)

			report := assertCoveredCloseSucceeds(t, f, scopeID)
			scope := requireReportScope(t, report, scopeID)
			if scope.CaseCoverageMinor != 5000 {
				t.Fatalf("case coverage = %d, want 5000", scope.CaseCoverageMinor)
			}
			if scope.UnexplainedMinor != 5000 {
				t.Fatalf("unexplained = %d, want 5000", scope.UnexplainedMinor)
			}
		})
	}
}

// covers: FIN-56, FIN-57
func TestCloseAllowsCoveredUnexplainedSuspense(t *testing.T) {
	f := newFixture(t)
	accountID := f.insertAccount("close_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	f.insertStatement(scopeID, "USD", "2026-05-31", -5000)

	suspenseID := f.insertAccount("suspense", "liability", "USD")
	f.insertLedgerTxn(f.period.ID, nil, "USD",
		ledgerEntrySpec{AccountID: suspenseID, Direction: "debit", AmountMinor: 5000},
		ledgerEntrySpec{AccountID: accountID, Direction: "credit", AmountMinor: 5000},
	)
	seedPassedIntegrity(t, f)

	report := assertCoveredCloseSucceeds(t, f, scopeID)
	scope := requireReportScope(t, report, scopeID)
	if scope.SuspenseCoverageMinor != 5000 {
		t.Fatalf("suspense coverage = %d, want 5000", scope.SuspenseCoverageMinor)
	}
	if scope.UnexplainedMinor != 5000 {
		t.Fatalf("unexplained = %d, want 5000", scope.UnexplainedMinor)
	}
}

// covers: FIN-56, FIN-57
func TestCloseBlocksUncoveredScope(t *testing.T) {
	t.Run("case and suspense", func(t *testing.T) {
		f := newFixture(t)
		accountID := f.insertAccount("close_clearing", "asset", "USD")
		scopeID := f.insertScope(accountID, "USD")
		f.insertStatement(scopeID, "USD", "2026-05-31", -5000)
		seedPassedIntegrity(t, f)

		_, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
		assertCloseRefused(t, f, err,
			BlockerTieOutUnexplained, BlockerCaseNotCovering, BlockerSuspenseNotCovering)
	})

	t.Run("case only when suspense disabled", func(t *testing.T) {
		f := newFixture(t)
		f.svc.Config.PeriodCloseSuspenseAccounts = nil
		accountID := f.insertAccount("close_clearing", "asset", "USD")
		scopeID := f.insertScope(accountID, "USD")
		f.insertStatement(scopeID, "USD", "2026-05-31", -5000)
		seedPassedIntegrity(t, f)

		_, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
		assertCloseRefused(t, f, err, BlockerTieOutUnexplained, BlockerCaseNotCovering)
	})
}

// covers: FIN-56, FIN-57
func TestCloseBlocksIntegrity(t *testing.T) {
	tests := []struct {
		name string
		seed func(*testing.T, *fixture)
		want string
	}{
		{
			name: "missing",
			seed: func(*testing.T, *fixture) {},
			want: BlockerIntegrityMissing,
		},
		{
			name: "failed",
			seed: func(t *testing.T, f *fixture) {
				f.insertIntegrityRun("2026-05-31", "failed", f.clk.Now())
			},
			want: BlockerIntegrityFailed,
		},
		{
			name: "stale",
			seed: func(t *testing.T, f *fixture) {
				f.insertIntegrityRun("2026-05-30", "passed", f.clk.Now())
			},
			want: BlockerIntegrityStale,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			seedCleanTieout(t, f)
			tc.seed(t, f)

			_, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
			assertCloseRefused(t, f, err, tc.want)
		})
	}
}

// covers: FIN-56, FIN-57
func TestCloseBlocksActiveProposal(t *testing.T) {
	for _, status := range []string{"pending_approval", "approved"} {
		t.Run(status, func(t *testing.T) {
			f := newFixture(t)
			scopeID := seedCleanTieout(t, f)
			seedPassedIntegrity(t, f)

			// The external record's source differs from the scope source, so it
			// selects the proposal value date without becoming a tie-out item.
			breakID := f.insertBreakWithExternalRef(scopeID, "amount_mismatch", "open",
				"USD", 0, "psp", "record-"+status)
			f.insertExternalRecord("psp", "record-"+status, "2026-05-15", "USD")
			caseID := f.insertCase("open", "USD")
			f.linkCaseBreak(caseID, breakID)
			f.insertProposal(caseID, "adjustment", status, nil)

			_, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
			assertCloseRefused(t, f, err, BlockerProposalActive)
		})
	}
}

// covers: FIN-56, FIN-57
func TestCloseAggregatesAllBlockersDeterministically(t *testing.T) {
	f := newFixture(t)

	// Scope A has no statement and owns the targeting proposal.
	accountA := f.insertAccount("close_clearing_a", "asset", "USD")
	scopeA := f.insertScope(accountA, "USD")
	breakID := f.insertBreakWithExternalRef(scopeA, "amount_mismatch", "open",
		"USD", 0, "psp", "aggregate-record")
	f.insertExternalRecord("psp", "aggregate-record", "2026-05-15", "USD")
	caseID := f.insertCase("open", "USD")
	f.linkCaseBreak(caseID, breakID)
	f.insertProposal(caseID, "write_off", "pending_approval", nil)

	// Scope B has an unexplained 5000 covered by nothing.
	accountB := f.insertAccount("close_clearing_b", "asset", "USD")
	scopeB := f.insertScope(accountB, "USD")
	f.insertStatement(scopeB, "USD", "2026-05-31", -5000)

	// Interleave scope IDs to prove the tie-out blockers sort by scope id.
	tieoutCodes := []string{BlockerTieOutMissing, BlockerTieOutUnexplained}
	if scopeB < scopeA {
		tieoutCodes = []string{BlockerTieOutUnexplained, BlockerTieOutMissing}
	}
	want := append([]string{}, tieoutCodes...)
	want = append(want, BlockerCaseNotCovering, BlockerSuspenseNotCovering,
		BlockerIntegrityMissing, BlockerProposalActive)

	_, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
	first := assertCloseRefused(t, f, err, want...)

	// A second refusal on the same state must serialize identically.
	_, err = f.svc.Close(context.Background(), f.period.ID, closeActor())
	second := requireCloseBlocked(t, err, want...)
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal first CloseError: %v", err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal second CloseError: %v", err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("refusal JSON is not deterministic:\n%s\n%s", firstJSON, secondJSON)
	}
}

// covers: FIN-56, FIN-57
func TestResolveAcquiresTransactionScopedPeriodLock(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	tx, err := f.db.Pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin Resolve tx: %v", err)
	}
	selection, err := Resolve(ctx, tx, mustDate(t, "2026-05-15"), f.clk.Now())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if selection.PeriodID != f.period.ID || selection.AdjustsPeriodID != nil {
		t.Fatalf("selection = {%s %v}, want {%s nil}",
			selection.PeriodID, selection.AdjustsPeriodID, f.period.ID)
	}

	var acquired bool
	if err := f.db.Pool.QueryRow(ctx,
		`SELECT pg_try_advisory_xact_lock($1)`, periodLockKey).Scan(&acquired); err != nil {
		t.Fatalf("try advisory lock: %v", err)
	}
	if acquired {
		t.Fatal("period advisory lock was not held by the Resolve transaction")
	}

	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("rollback Resolve tx: %v", err)
	}
	if err := f.db.Pool.QueryRow(ctx,
		`SELECT pg_try_advisory_xact_lock($1)`, periodLockKey).Scan(&acquired); err != nil {
		t.Fatalf("try advisory lock after rollback: %v", err)
	}
	if !acquired {
		t.Fatal("period advisory lock still held after transaction rollback")
	}
}

// covers: FIN-56, FIN-57
func TestCloseAndResolveSerializeWithoutDeadlock(t *testing.T) {
	f := newFixture(t)
	seedCleanTieout(t, f)
	seedPassedIntegrity(t, f)
	valueDate := mustDate(t, "2026-05-15")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var (
		wg         sync.WaitGroup
		start      = make(chan struct{})
		closeErr   error
		resolveErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		_, closeErr = f.svc.Close(ctx, f.period.ID, closeActor())
	}()
	go func() {
		defer wg.Done()
		<-start
		resolveErr = db.WithTx(ctx, f.db.Pool, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
			_, err := Resolve(ctx, tx, valueDate, f.clk.Now())
			return err
		})
	}()
	close(start)
	wg.Wait()

	if closeErr != nil {
		t.Fatalf("concurrent Close: %v", closeErr)
	}
	if resolveErr != nil {
		t.Fatalf("concurrent Resolve: %v", resolveErr)
	}
	var status string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status FROM periods WHERE id = $1::uuid`, f.period.ID).Scan(&status); err != nil {
		t.Fatalf("read period after race: %v", err)
	}
	if status != "closed" {
		t.Fatalf("period status after race = %q, want closed", status)
	}
}
