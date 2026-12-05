//go:build integration

package periods

import (
	"context"
	"testing"
	"time"
)

// covers: FIN-56, FIN-57
func TestCheckIntegrityPassedAtPeriodBoundary(t *testing.T) {
	f := newFixture(t)
	runID := f.insertIntegrityRun("2026-05-31", "passed", f.clk.Now())

	facts, blockers, err := checkIntegrity(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkIntegrity: %v", err)
	}
	if len(blockers) != 0 {
		t.Fatalf("blockers = %+v, want none when run_date == end_date", blockers)
	}
	if facts.RunID != runID {
		t.Errorf("run id = %q, want %q", facts.RunID, runID)
	}
	if facts.Status != "passed" {
		t.Errorf("status = %q, want passed", facts.Status)
	}
	if facts.RunDate == nil || facts.RunDate.Format(dateLayout) != "2026-05-31" {
		t.Errorf("run date = %v, want 2026-05-31", facts.RunDate)
	}
}

// covers: FIN-56, FIN-57
func TestCheckIntegrityMissing(t *testing.T) {
	f := newFixture(t)

	facts, blockers, err := checkIntegrity(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkIntegrity: %v", err)
	}
	if facts.RunID != "" || facts.RunDate != nil {
		t.Fatalf("facts = %+v, want empty when no run exists", facts)
	}
	blocker, ok := findBlocker(blockers, BlockerIntegrityMissing, "")
	if !ok {
		t.Fatalf("blockers = %+v, want integrity_missing", blockers)
	}
	if got := blocker.Details["end_date"]; got != "2026-05-31" {
		t.Errorf("missing details end_date = %v, want 2026-05-31", got)
	}
}

// covers: FIN-56, FIN-57
func TestCheckIntegrityFailed(t *testing.T) {
	f := newFixture(t)
	runID := f.insertIntegrityRun("2026-05-31", "failed", f.clk.Now())

	facts, blockers, err := checkIntegrity(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkIntegrity: %v", err)
	}
	if facts.RunID != runID || facts.Status != "failed" {
		t.Fatalf("facts = %+v, want failed run %s", facts, runID)
	}
	blocker, ok := findBlocker(blockers, BlockerIntegrityFailed, "")
	if !ok {
		t.Fatalf("blockers = %+v, want integrity_failed", blockers)
	}
	if got := blocker.Details["run_id"]; got != runID {
		t.Errorf("failed details run_id = %v, want %s", got, runID)
	}
	if got := blocker.Details["status"]; got != "failed" {
		t.Errorf("failed details status = %v, want failed", got)
	}
	if got := blocker.Details["run_date"]; got != "2026-05-31" {
		t.Errorf("failed details run_date = %v, want 2026-05-31", got)
	}
}

// covers: FIN-56, FIN-57
func TestCheckIntegrityStale(t *testing.T) {
	f := newFixture(t)
	runID := f.insertIntegrityRun("2026-05-30", "passed", f.clk.Now())

	facts, blockers, err := checkIntegrity(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkIntegrity: %v", err)
	}
	if facts.RunID != runID || facts.Status != "passed" {
		t.Fatalf("facts = %+v, want passed run %s", facts, runID)
	}
	blocker, ok := findBlocker(blockers, BlockerIntegrityStale, "")
	if !ok {
		t.Fatalf("blockers = %+v, want integrity_stale", blockers)
	}
	if got := blocker.Details["run_date"]; got != "2026-05-30" {
		t.Errorf("stale details run_date = %v, want 2026-05-30", got)
	}
	if got := blocker.Details["end_date"]; got != "2026-05-31" {
		t.Errorf("stale details end_date = %v, want 2026-05-31", got)
	}
}

// covers: FIN-56, FIN-57
func TestCheckIntegritySelectsLatestRun(t *testing.T) {
	f := newFixture(t)
	base := f.clk.Now()
	// An older passing run must not mask a newer failed one.
	f.insertIntegrityRun("2026-05-31", "passed", base.Add(-time.Hour))
	failedID := f.insertIntegrityRun("2026-05-31", "failed", base)

	facts, blockers, err := checkIntegrity(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkIntegrity: %v", err)
	}
	if facts.RunID != failedID {
		t.Fatalf("selected run = %s, want latest %s", facts.RunID, failedID)
	}
	if _, ok := findBlocker(blockers, BlockerIntegrityFailed, ""); !ok {
		t.Fatalf("blockers = %+v, want integrity_failed from the latest run", blockers)
	}
}
