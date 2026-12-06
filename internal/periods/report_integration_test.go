//go:build integration

package periods

import (
	"context"
	"errors"
	"testing"
	"time"
)

// covers: FIN-56, FIN-57
func TestReportLiveOpenPeriodDoesNotMutate(t *testing.T) {
	f := newFixture(t)
	scopeID := seedCleanTieout(t, f)
	seedPassedIntegrity(t, f)
	breakID := f.insertBreak(scopeID, "amount_mismatch", "open", "USD", -1_000)

	report, err := f.svc.Report(context.Background(), f.period.ID)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if report.Period.ID != f.period.ID || report.Period.Status != "open" {
		t.Fatalf("report period = %+v, want open %s", report.Period, f.period.ID)
	}
	if report.Period.ClosedAt != nil || report.Period.ClosedBy != nil {
		t.Fatalf("open report has closed fields: %+v", report.Period)
	}
	if !report.GeneratedAt.Equal(f.clk.Now()) {
		t.Fatalf("generated_at = %v, want injected clock %v", report.GeneratedAt, f.clk.Now())
	}
	if len(report.Scopes) != 1 || report.Scopes[0].ScopeID != scopeID {
		t.Fatalf("scopes = %+v, want scope %s", report.Scopes, scopeID)
	}
	if report.Scopes[0].CoverageStatus != CoverageTiedOut {
		t.Fatalf("coverage = %q, want %q", report.Scopes[0].CoverageStatus, CoverageTiedOut)
	}
	if len(report.OpenItems) != 1 || report.OpenItems[0].BreakID != breakID {
		t.Fatalf("open items = %+v, want break %s", report.OpenItems, breakID)
	}
	if report.Integrity.Status != "passed" || report.Integrity.RunDate != "2026-05-31" {
		t.Fatalf("integrity = %+v, want passed at 2026-05-31", report.Integrity)
	}
	if len(report.History) != 0 {
		t.Fatalf("history = %+v, want empty before close/reopen", report.History)
	}

	var status string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status FROM periods WHERE id = $1::uuid`, f.period.ID).Scan(&status); err != nil {
		t.Fatalf("read period status: %v", err)
	}
	if status != "open" {
		t.Fatalf("Report mutated the period status to %q", status)
	}
	if got := countPeriodAudit(t, f); got != 0 {
		t.Fatalf("Report wrote %d period audit rows, want 0", got)
	}
}

// covers: FIN-56, FIN-57
func TestReportLiveRecomputeCoverage(t *testing.T) {
	f := newFixture(t)
	accountID := f.insertAccount("report_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	// A statement closing above the (empty) ledger balance creates a negative
	// unexplained difference; the owned break covers its absolute value.
	f.insertStatement(scopeID, "USD", "2026-05-31", 500)

	breakID := f.insertBreak(scopeID, "amount_mismatch", "in_case", "USD", -500)
	caseID := f.insertCase("escalated", "USD")
	f.linkCaseBreak(caseID, breakID)

	report, err := f.svc.Report(context.Background(), f.period.ID)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if len(report.Scopes) != 1 || report.Scopes[0].UnexplainedMinor != -500 {
		t.Fatalf("scopes = %+v, want unexplained -500", report.Scopes)
	}
	if report.Scopes[0].CaseCoverageMinor != 500 ||
		report.Scopes[0].CoverageStatus != CoverageCovered {
		t.Fatalf("coverage = %+v, want case-covered", report.Scopes[0])
	}
	// A missing integrity run blocks Close but must not block a live report.
	if report.Integrity != (ReportIntegrity{}) {
		t.Fatalf("integrity = %+v, want empty when no run exists", report.Integrity)
	}

	if _, err := f.db.Pool.Exec(context.Background(),
		`UPDATE cases SET status = 'resolved', resolved_at = $2 WHERE id = $1::uuid`,
		caseID, f.clk.Now()); err != nil {
		t.Fatalf("resolve case: %v", err)
	}
	report, err = f.svc.Report(context.Background(), f.period.ID)
	if err != nil {
		t.Fatalf("Report after resolve: %v", err)
	}
	if report.Scopes[0].CaseCoverageMinor != 0 ||
		report.Scopes[0].CoverageStatus != CoverageUncovered {
		t.Fatalf("coverage after resolve = %+v, want uncovered", report.Scopes[0])
	}
}

// covers: FIN-56, FIN-57
func TestReportUnknownPeriod(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.Report(context.Background(), "00000000-0000-4000-8000-000000000000")
	if !errors.Is(err, ErrPeriodNotFound) {
		t.Fatalf("Report unknown error = %v, want ErrPeriodNotFound", err)
	}
}

// covers: FIN-56, FIN-57
func TestReportNotEndedPeriodIsReadable(t *testing.T) {
	f := newFixture(t)
	future := f.insertPeriod("2026-07-01", "2026-07-31", "open")

	report, err := f.svc.Report(context.Background(), future.ID)
	if err != nil {
		t.Fatalf("Report not-ended period: %v (report must not apply the close gate)", err)
	}
	if report.Period.ID != future.ID || report.Period.Status != "open" {
		t.Fatalf("report period = %+v, want open %s", report.Period, future.ID)
	}
	if len(report.Scopes) != 0 || len(report.OpenItems) != 0 || len(report.History) != 0 {
		t.Fatalf("empty period report = %+v, want empty collections", report)
	}
	if !report.GeneratedAt.Equal(f.clk.Now()) {
		t.Fatalf("generated_at = %v, want %v", report.GeneratedAt, f.clk.Now())
	}
}

// covers: FIN-56, FIN-57
func TestReportClosedPeriodIncludesCloseHistory(t *testing.T) {
	f := newFixture(t)
	seedCleanTieout(t, f)
	seedPassedIntegrity(t, f)
	closed, err := f.svc.Close(context.Background(), f.period.ID, closeActor())
	if err != nil {
		t.Fatalf("Close: %v", err)
	}

	reported, err := f.svc.Report(context.Background(), f.period.ID)
	if err != nil {
		t.Fatalf("Report closed period: %v", err)
	}
	if reported.Period.Status != "closed" {
		t.Fatalf("period status = %q, want closed", reported.Period.Status)
	}
	if reported.Period.ClosedAt == nil || !reported.Period.ClosedAt.Equal(*closed.Period.ClosedAt) {
		t.Fatalf("closed_at = %v, want %v", reported.Period.ClosedAt, closed.Period.ClosedAt)
	}
	if reported.Period.ClosedBy == nil || *reported.Period.ClosedBy != "user-1" {
		t.Fatalf("closed_by = %v, want user-1", reported.Period.ClosedBy)
	}
	if len(reported.History) != 1 || reported.History[0].Action != "period.close" {
		t.Fatalf("history = %+v, want the period.close event", reported.History)
	}
	if reported.Integrity.Status != "passed" || len(reported.Scopes) != 1 {
		t.Fatalf("closed report = %+v, want the live checks recomputed", reported)
	}
	if !reported.GeneratedAt.Equal(f.clk.Now()) {
		t.Fatalf("generated_at = %v, want %v", reported.GeneratedAt, f.clk.Now())
	}
}

// covers: FIN-56, FIN-57
func TestListPeriodsOrderLimitAndTieOutSummary(t *testing.T) {
	f := newFixture(t)
	scopeID := seedCleanTieout(t, f)
	later := f.insertPeriod("2026-06-01", "2026-06-30", "open")

	periods, err := f.svc.List(context.Background(), 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	// The migration seeds one broad open period (2020-2030); the fixture and
	// this test add the two narrow periods under assertion. Order is
	// start_date DESC, so the seeded period is last.
	if len(periods) != 3 {
		t.Fatalf("periods = %d, want 3:\n%+v", len(periods), periods)
	}
	if periods[0].ID != later.ID || periods[1].ID != f.period.ID {
		t.Fatalf("period order = %s, %s; want start_date DESC", periods[0].ID, periods[1].ID)
	}
	if periods[2].StartDate != "2020-01-01" || periods[2].Status != "open" {
		t.Fatalf("seeded broad period = %+v, want the 2020 open period last", periods[2])
	}
	if got := periods[0].StartDate; got != "2026-06-01" {
		t.Fatalf("later start_date = %q, want 2026-06-01", got)
	}
	if periods[0].Status != "open" || periods[0].ClosedAt != nil || periods[0].ClosedBy != nil {
		t.Fatalf("later period summary = %+v, want open with null closed fields", periods[0])
	}
	if len(periods[0].TieOutSummary) != 1 ||
		periods[0].TieOutSummary[0].AsOfDate != "2026-05-31" {
		t.Fatalf("later period summary = %+v, want the latest statement at or before the period end", periods[0].TieOutSummary)
	}
	if len(periods[2].TieOutSummary) != 1 ||
		periods[2].TieOutSummary[0].AsOfDate != "2026-05-31" {
		t.Fatalf("seeded period summary = %+v, want the latest statement at or before the period end", periods[2].TieOutSummary)
	}
	if len(periods[1].TieOutSummary) != 1 {
		t.Fatalf("fixture period summary = %+v, want one tie-out row", periods[1].TieOutSummary)
	}
	summary := periods[1].TieOutSummary[0]
	if summary.ScopeID != scopeID || summary.Currency != "USD" ||
		summary.AsOfDate != "2026-05-31" || summary.UnexplainedMinor != 0 {
		t.Fatalf("tie-out summary = %+v", summary)
	}

	limited, err := f.svc.List(context.Background(), 1)
	if err != nil {
		t.Fatalf("List limit 1: %v", err)
	}
	if len(limited) != 1 || limited[0].ID != later.ID {
		t.Fatalf("limited periods = %+v, want only %s", limited, later.ID)
	}
}

// covers: FIN-56, FIN-57
func TestReportGeneratedAtUsesInjectedClock(t *testing.T) {
	f := newFixture(t)
	f.clk.Set(time.Date(2026, time.June, 20, 18, 45, 0, 0, time.UTC))

	report, err := f.svc.Report(context.Background(), f.period.ID)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	want := time.Date(2026, time.June, 20, 18, 45, 0, 0, time.UTC)
	if !report.GeneratedAt.Equal(want) {
		t.Fatalf("generated_at = %v, want %v", report.GeneratedAt, want)
	}
}
