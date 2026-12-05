//go:build integration

package periods

import (
	"context"
	"errors"
	"testing"
	"time"
)

// covers: FIN-56, FIN-57
func TestLoadPeriodUnknown(t *testing.T) {
	f := newFixture(t)
	_, err := loadPeriod(context.Background(), f.db.Pool,
		"00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, ErrPeriodNotFound) {
		t.Fatalf("load unknown period error = %v, want ErrPeriodNotFound", err)
	}
}

// covers: FIN-56, FIN-57
func TestLoadPeriodOpenAndClosed(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	open, err := loadPeriod(ctx, f.db.Pool, f.period.ID)
	if err != nil {
		t.Fatalf("load open period: %v", err)
	}
	if open.Status != "open" {
		t.Fatalf("open period status = %q, want open", open.Status)
	}
	if open.ClosedAt != nil || open.ClosedBy != nil {
		t.Fatalf("open period closed fields = %v/%v, want nil", open.ClosedAt, open.ClosedBy)
	}
	if got := open.StartDate.Format(dateLayout); got != "2026-05-01" {
		t.Fatalf("open period start = %s, want 2026-05-01", got)
	}
	if got := open.EndDate.Format(dateLayout); got != "2026-05-31" {
		t.Fatalf("open period end = %s, want 2026-05-31", got)
	}

	closed := f.insertPeriod("2026-04-01", "2026-04-30", "closed")
	tx, err := f.db.Pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	locked, err := loadPeriodForUpdate(ctx, tx, closed.ID)
	if err != nil {
		t.Fatalf("load closed period for update: %v", err)
	}
	if locked.Status != "closed" {
		t.Fatalf("closed period status = %q, want closed", locked.Status)
	}
	if locked.ClosedAt == nil || locked.ClosedAt.IsZero() {
		t.Fatal("closed period closed_at is nil")
	}
	if locked.ClosedBy == nil || *locked.ClosedBy != "fixture" {
		t.Fatalf("closed period closed_by = %v, want fixture", locked.ClosedBy)
	}
}

// covers: FIN-56, FIN-57
func TestEnsureEndedGate(t *testing.T) {
	f := newFixture(t)

	for _, tc := range []struct {
		name    string
		endDate string
		wantErr bool
	}{
		{name: "already ended", endDate: "2026-06-14"},
		{name: "ends today", endDate: "2026-06-15"},
		{name: "ends tomorrow", endDate: "2026-06-16", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			period := Period{ID: "p1", EndDate: mustDate(t, tc.endDate)}
			err := f.svc.ensureEnded(period)
			if tc.wantErr {
				if !errors.Is(err, ErrPeriodNotEnded) {
					t.Fatalf("ensureEnded = %v, want ErrPeriodNotEnded", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ensureEnded = %v, want nil", err)
			}
		})
	}

	// The gate compares UTC calendar dates: 00:30+02:00 is still the previous
	// UTC day, so a period ending on that UTC day has not ended.
	f.clk.Set(mustTime(t, "2026-06-16T00:30:00+02:00"))
	err := f.svc.ensureEnded(Period{ID: "p1", EndDate: mustDate(t, "2026-06-16")})
	if !errors.Is(err, ErrPeriodNotEnded) {
		t.Fatalf("ensureEnded at 22:30Z = %v, want ErrPeriodNotEnded", err)
	}
	if f.clk.Now().UTC().Format(dateLayout) != "2026-06-15" {
		t.Fatalf("test clock UTC date = %s, want 2026-06-15",
			f.clk.Now().UTC().Format(dateLayout))
	}
}

// covers: FIN-56, FIN-57
func TestEnsureEndedRequiresClock(t *testing.T) {
	svc := &Service{}
	err := svc.ensureEnded(Period{ID: "p1", EndDate: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)})
	if err == nil {
		t.Fatal("ensureEnded without a clock = nil, want an error")
	}
}
