//go:build integration

package periods

import (
	"context"
	"testing"
)

// covers: FIN-56, FIN-57
func TestCheckTieoutMissingStatementBlocks(t *testing.T) {
	f := newFixture(t)
	accountID := f.insertAccount("psp_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")

	facts, blockers, err := checkTieout(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkTieout: %v", err)
	}
	fact, ok := findFact(facts, scopeID)
	if !ok {
		t.Fatalf("scope %s missing from facts: %+v", scopeID, facts)
	}
	if fact.CoverageStatus != CoverageUncovered {
		t.Fatalf("missing-statement coverage status = %q, want %q", fact.CoverageStatus, CoverageUncovered)
	}
	blocker, ok := findBlocker(blockers, BlockerTieOutMissing, scopeID)
	if !ok {
		t.Fatalf("blockers = %+v, want tie_out_missing for scope %s", blockers, scopeID)
	}
	if blocker.Currency != "USD" {
		t.Errorf("blocker currency = %q, want USD", blocker.Currency)
	}
	if got := blocker.Details["end_date"]; got != "2026-05-31" {
		t.Errorf("blocker end_date = %v, want 2026-05-31", got)
	}
}

// covers: FIN-56, FIN-57
func TestCheckTieoutUnexplainedDefersToCoverage(t *testing.T) {
	f := newFixture(t)
	accountID := f.insertAccount("psp_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	f.insertStatement(scopeID, "USD", "2026-05-31", -5000)

	facts, blockers, err := checkTieout(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkTieout: %v", err)
	}
	fact, ok := findFact(facts, scopeID)
	if !ok {
		t.Fatalf("scope %s missing from facts: %+v", scopeID, facts)
	}
	if fact.Unexplained != 5000 {
		t.Fatalf("unexplained = %d, want 5000", fact.Unexplained)
	}
	if fact.StatementClosing != -5000 {
		t.Fatalf("statement closing = %d, want -5000", fact.StatementClosing)
	}
	// Provisional only: FIN-57 coverage may still satisfy the difference.
	if fact.CoverageStatus != CoverageUncovered {
		t.Fatalf("coverage status = %q, want provisional %q", fact.CoverageStatus, CoverageUncovered)
	}
	if fact.AsOfDate == nil || fact.AsOfDate.Format(dateLayout) != "2026-05-31" {
		t.Fatalf("as-of = %v, want 2026-05-31", fact.AsOfDate)
	}
	if len(blockers) != 0 {
		t.Fatalf("blockers = %+v, want none before coverage is evaluated", blockers)
	}
}

// covers: FIN-56, FIN-57
func TestCheckTieoutCleanAndLatestStatement(t *testing.T) {
	f := newFixture(t)
	accountID := f.insertAccount("psp_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	// The statement at the period end is clean; the later statement must be
	// ignored because close only uses as_of_date <= period.end_date.
	f.insertStatement(scopeID, "USD", "2026-05-10", 0)
	f.insertStatement(scopeID, "USD", "2026-06-05", 999999)

	facts, blockers, err := checkTieout(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkTieout: %v", err)
	}
	if len(blockers) != 0 {
		t.Fatalf("blockers = %+v, want none", blockers)
	}
	fact, ok := findFact(facts, scopeID)
	if !ok {
		t.Fatalf("scope %s missing from facts", scopeID)
	}
	if fact.AsOfDate == nil || fact.AsOfDate.Format(dateLayout) != "2026-05-10" {
		t.Fatalf("as-of = %v, want 2026-05-10", fact.AsOfDate)
	}
	if fact.Unexplained != 0 || fact.CoverageStatus != CoverageTiedOut {
		t.Fatalf("clean fact = unexplained %d status %q, want 0/%s",
			fact.Unexplained, fact.CoverageStatus, CoverageTiedOut)
	}
}

// covers: FIN-56, FIN-57
func TestCheckTieoutAggregatesMultipleScopes(t *testing.T) {
	f := newFixture(t)

	cleanAccount := f.insertAccount("psp_clearing_clean", "asset", "USD")
	cleanScope := f.insertScope(cleanAccount, "USD")
	f.insertStatement(cleanScope, "USD", "2026-05-31", 0)

	missingAccount := f.insertAccount("psp_clearing_missing", "asset", "USD")
	missingScope := f.insertScope(missingAccount, "USD")

	shortAccount := f.insertAccount("psp_clearing_short", "asset", "USD")
	shortScope := f.insertScope(shortAccount, "USD")
	f.insertStatement(shortScope, "USD", "2026-05-31", -2500)

	facts, blockers, err := checkTieout(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkTieout: %v", err)
	}
	if len(facts) != 3 {
		t.Fatalf("facts = %d, want 3", len(facts))
	}
	// Only the missing statement blocks at this layer; the non-zero difference
	// stays provisional until coverage runs.
	if len(blockers) != 1 {
		t.Fatalf("blockers = %+v, want only the missing statement", blockers)
	}
	if _, ok := findBlocker(blockers, BlockerTieOutMissing, missingScope); !ok {
		t.Errorf("missing scope %s has no tie_out_missing blocker", missingScope)
	}
	if _, ok := findBlocker(blockers, BlockerTieOutUnexplained, shortScope); ok {
		t.Errorf("short scope %s has a premature tie_out_unexplained blocker", shortScope)
	}
	if shortFact, ok := findFact(facts, shortScope); !ok {
		t.Errorf("short scope %s missing from facts", shortScope)
	} else if shortFact.Unexplained != 2500 || shortFact.CoverageStatus != CoverageUncovered {
		t.Errorf("short fact = unexplained %d status %q, want 2500/%s",
			shortFact.Unexplained, shortFact.CoverageStatus, CoverageUncovered)
	}
	if _, ok := findBlocker(blockers, BlockerTieOutMissing, cleanScope); ok {
		t.Errorf("clean scope %s has a blocker", cleanScope)
	}
	if _, ok := findBlocker(blockers, BlockerTieOutUnexplained, cleanScope); ok {
		t.Errorf("clean scope %s has a blocker", cleanScope)
	}

	// The close-level error sorts deterministically by frozen check order and
	// then scope id, regardless of the query's UUID order.
	sorted := newCloseError(blockers)
	for i := 1; i < len(sorted.Blockers); i++ {
		if sorted.Blockers[i-1].ScopeID > sorted.Blockers[i].ScopeID {
			t.Fatalf("blockers not sorted by scope: %+v", sorted.Blockers)
		}
	}
}
