//go:build integration

package periods

import (
	"context"
	"errors"
	"testing"
	"time"
)

// closeForReopen seeds a clean close so the tests start from a closed period
// with exactly one period.close audit row.
func closeForReopen(t *testing.T, f *fixture) {
	t.Helper()
	seedCleanTieout(t, f)
	seedPassedIntegrity(t, f)
	if _, err := f.svc.Close(context.Background(), f.period.ID, closeActor()); err != nil {
		t.Fatalf("seed Close: %v", err)
	}
}

func readPeriodClosedFields(t *testing.T, f *fixture) (status string, closedAtNull, closedByNull bool) {
	t.Helper()
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status, closed_at IS NULL, closed_by IS NULL
		   FROM periods WHERE id = $1::uuid`, f.period.ID).
		Scan(&status, &closedAtNull, &closedByNull); err != nil {
		t.Fatalf("read period closed fields: %v", err)
	}
	return status, closedAtNull, closedByNull
}

// covers: FIN-56, FIN-57
func TestReopenAdminSuccess(t *testing.T) {
	f := newFixture(t)
	closeForReopen(t, f)
	closedAt := f.clk.Now()
	f.clk.Advance(time.Hour)
	reopenedAt := f.clk.Now()

	report, err := f.svc.Reopen(context.Background(), f.period.ID, closeActor(), "  fix cutoff  ")
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}

	if report.Period.ID != f.period.ID || report.Period.Status != "open" {
		t.Fatalf("report period = %+v, want id %s open", report.Period, f.period.ID)
	}
	if report.Period.ClosedAt != nil || report.Period.ClosedBy != nil {
		t.Fatalf("report closed fields = %v/%v, want nil/nil",
			report.Period.ClosedAt, report.Period.ClosedBy)
	}
	if !report.GeneratedAt.Equal(reopenedAt) {
		t.Fatalf("report generated_at = %v, want %v", report.GeneratedAt, reopenedAt)
	}

	status, closedAtNull, closedByNull := readPeriodClosedFields(t, f)
	if status != "open" || !closedAtNull || !closedByNull {
		t.Fatalf("stored period = %s (closed_at null=%v, closed_by null=%v), want open/null/null",
			status, closedAtNull, closedByNull)
	}

	var (
		action, actorType, actorID, beforeStatus, afterStatus, reason string
	)
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT action, actor_type, actor_id, before->>'status', after->>'status',
		        COALESCE(after->>'reason', '')
		   FROM audit_log
		  WHERE entity_type = 'period' AND entity_id = $1 AND action = 'period.reopen'`,
		f.period.ID).Scan(&action, &actorType, &actorID, &beforeStatus, &afterStatus, &reason); err != nil {
		t.Fatalf("read period.reopen audit: %v", err)
	}
	if action != "period.reopen" || actorType != "human" || actorID != "user-1" {
		t.Fatalf("audit action/actor = %s/%s/%s, want period.reopen/human/user-1",
			action, actorType, actorID)
	}
	if beforeStatus != "closed" || afterStatus != "open" {
		t.Fatalf("audit statuses = %s -> %s, want closed -> open", beforeStatus, afterStatus)
	}
	if reason != "fix cutoff" {
		t.Fatalf("audit reason = %q, want trimmed %q", reason, "fix cutoff")
	}
	if got := countPeriodAudit(t, f); got != 2 {
		t.Fatalf("period audit rows = %d, want 2 (close + reopen)", got)
	}

	if len(report.History) != 2 {
		t.Fatalf("report history = %+v, want close + reopen", report.History)
	}
	closeEvent, reopenEvent := report.History[0], report.History[1]
	if closeEvent.Action != "period.close" || reopenEvent.Action != "period.reopen" {
		t.Fatalf("history actions = %s, %s, want period.close, period.reopen",
			closeEvent.Action, reopenEvent.Action)
	}
	if !closeEvent.At.Equal(closedAt) || !reopenEvent.At.Equal(reopenedAt) {
		t.Fatalf("history times = %v, %v, want %v, %v",
			closeEvent.At, reopenEvent.At, closedAt, reopenedAt)
	}
	if reopenEvent.ActorType != "human" || reopenEvent.ActorID != "user-1" || reopenEvent.Reason != "fix cutoff" {
		t.Fatalf("reopen history event = %+v, want human/user-1 with trimmed reason", reopenEvent)
	}
}

// covers: FIN-56, FIN-57
func TestReopenNonAdminDenied(t *testing.T) {
	f := newFixture(t)
	closeForReopen(t, f)

	viewer := Actor{Type: "human", ID: "user-1", Role: "viewer"}
	_, err := f.svc.Reopen(context.Background(), f.period.ID, viewer, "fix cutoff")
	if !errors.Is(err, ErrAdminRequired) {
		t.Fatalf("Reopen as viewer error = %v, want ErrAdminRequired", err)
	}
	if status, closedAtNull, closedByNull := readPeriodClosedFields(t, f); status != "closed" || closedAtNull || closedByNull {
		t.Fatalf("stored period = %s (closed_at null=%v, closed_by null=%v), want closed/non-null/non-null",
			status, closedAtNull, closedByNull)
	}
	if got := countPeriodAudit(t, f); got != 1 {
		t.Fatalf("period audit rows after denied reopen = %d, want 1", got)
	}
}

// covers: FIN-56, FIN-57
func TestReopenBlankReasonDenied(t *testing.T) {
	f := newFixture(t)
	closeForReopen(t, f)

	for _, reason := range []string{"", "   ", "\t\n"} {
		if _, err := f.svc.Reopen(context.Background(), f.period.ID, closeActor(), reason); !errors.Is(err, ErrInvalidReason) {
			t.Fatalf("Reopen with reason %q error = %v, want ErrInvalidReason", reason, err)
		}
	}
	if status, closedAtNull, closedByNull := readPeriodClosedFields(t, f); status != "closed" || closedAtNull || closedByNull {
		t.Fatalf("stored period = %s (closed_at null=%v, closed_by null=%v), want closed/non-null/non-null",
			status, closedAtNull, closedByNull)
	}
	if got := countPeriodAudit(t, f); got != 1 {
		t.Fatalf("period audit rows after blank-reason reopen = %d, want 1", got)
	}
}

// covers: FIN-56, FIN-57
func TestReopenAlreadyOpen(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.Reopen(context.Background(), f.period.ID, closeActor(), "fix cutoff")
	if !errors.Is(err, ErrPeriodNotClosed) {
		t.Fatalf("Reopen open period error = %v, want ErrPeriodNotClosed", err)
	}
	if status, _, _ := readPeriodClosedFields(t, f); status != "open" {
		t.Fatalf("period status = %q, want open", status)
	}
	if got := countPeriodAudit(t, f); got != 0 {
		t.Fatalf("period audit rows = %d, want 0", got)
	}
}

// covers: FIN-56, FIN-57
func TestReopenBlocksLaterClosedPeriod(t *testing.T) {
	f := newFixture(t)
	closeForReopen(t, f)
	later := f.insertPeriod("2026-06-01", "2026-06-30", "closed")

	_, err := f.svc.Reopen(context.Background(), f.period.ID, closeActor(), "fix cutoff")
	closeErr := requireCloseBlocked(t, err, BlockerLaterPeriodClosed)
	blocker := closeErr.Blockers[0]
	if blocker.Details["period_id"] != later.ID ||
		blocker.Details["start_date"] != "2026-06-01" ||
		blocker.Details["end_date"] != "2026-06-30" {
		t.Fatalf("later_period_closed details = %+v, want later period %s", blocker.Details, later.ID)
	}

	if status, closedAtNull, closedByNull := readPeriodClosedFields(t, f); status != "closed" || closedAtNull || closedByNull {
		t.Fatalf("stored period = %s (closed_at null=%v, closed_by null=%v), want closed/non-null/non-null",
			status, closedAtNull, closedByNull)
	}
	if got := countPeriodAudit(t, f); got != 1 {
		t.Fatalf("period audit rows after blocked reopen = %d, want 1", got)
	}
}

// covers: FIN-56, FIN-57
func TestReopenMiddlePeriodAllowed(t *testing.T) {
	f := newFixture(t)
	// An earlier closed period must not block, and a later open period is fine.
	f.insertPeriod("2026-04-01", "2026-04-30", "closed")
	later := f.insertPeriod("2026-06-01", "2026-06-30", "open")
	closeForReopen(t, f)

	report, err := f.svc.Reopen(context.Background(), f.period.ID, closeActor(), "fix cutoff")
	if err != nil {
		t.Fatalf("Reopen middle period: %v", err)
	}
	if report.Period.Status != "open" {
		t.Fatalf("report period status = %q, want open", report.Period.Status)
	}
	if status, _, _ := readPeriodClosedFields(t, f); status != "open" {
		t.Fatalf("period status = %q, want open", status)
	}
	var laterStatus string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status FROM periods WHERE id = $1::uuid`, later.ID).Scan(&laterStatus); err != nil {
		t.Fatalf("read later period: %v", err)
	}
	if laterStatus != "open" {
		t.Fatalf("later period status = %q, want open", laterStatus)
	}
}

// covers: FIN-56, FIN-57
func TestReopenHistoryOrderAfterCloseAndReopen(t *testing.T) {
	f := newFixture(t)
	closeForReopen(t, f)
	closedAt := f.clk.Now()
	f.clk.Advance(2 * time.Hour)
	reopenedAt := f.clk.Now()

	report, err := f.svc.Reopen(context.Background(), f.period.ID, closeActor(), "history order")
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	if len(report.History) != 2 {
		t.Fatalf("history = %+v, want exactly two events", report.History)
	}
	first, second := report.History[0], report.History[1]
	if first.Seq >= second.Seq {
		t.Fatalf("history seq order = %d, %d, want ascending", first.Seq, second.Seq)
	}
	if first.Action != "period.close" || second.Action != "period.reopen" {
		t.Fatalf("history actions = %s, %s, want period.close then period.reopen",
			first.Action, second.Action)
	}
	if !first.At.Equal(closedAt) || !second.At.Equal(reopenedAt) {
		t.Fatalf("history times = %v, %v, want %v, %v", first.At, second.At, closedAt, reopenedAt)
	}
	if second.Reason != "history order" || first.Reason != "" {
		t.Fatalf("history reasons = %q, %q, want empty then %q",
			first.Reason, second.Reason, "history order")
	}
}
