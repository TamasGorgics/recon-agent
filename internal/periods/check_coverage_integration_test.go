//go:build integration

package periods

import (
	"context"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/config"
)

func newCoverageScope(t *testing.T) (*fixture, scopeFacts) {
	t.Helper()
	f := newFixture(t)
	accountID := f.insertAccount("psp_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	return f, coverageFact(t, scopeID, accountID, "USD", 5000)
}

func runCoverage(t *testing.T, f *fixture, facts []scopeFacts) []Blocker {
	t.Helper()
	blockers, err := f.svc.checkCoverage(context.Background(), f.db.Pool, f.period, facts)
	if err != nil {
		t.Fatalf("checkCoverage: %v", err)
	}
	return blockers
}

// covers: FIN-56, FIN-57
func TestCheckCoverageCase(t *testing.T) {
	tests := []struct {
		name         string
		caseStatus   string
		breakStatus  string
		side         string
		deltas       []int64
		wantCoverage int64
		wantCovered  bool
	}{
		{
			name: "escalated amount mismatch covers", caseStatus: "escalated",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{5000},
			wantCoverage: 5000, wantCovered: true,
		},
		{
			name: "waiting_info duplicate covers", caseStatus: "waiting_info",
			breakStatus: "in_case", side: "duplicate", deltas: []int64{5000},
			wantCoverage: 5000, wantCovered: true,
		},
		{
			name: "owned break deltas aggregate", caseStatus: "escalated",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{3000, 2000},
			wantCoverage: 5000, wantCovered: true,
		},
		{
			name: "coverage above unexplained covers", caseStatus: "waiting_info",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{6000},
			wantCoverage: 6000, wantCovered: true,
		},
		{
			name: "open case does not cover", caseStatus: "open",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{5000},
		},
		{
			name: "in_agent case does not cover", caseStatus: "in_agent",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{5000},
		},
		{
			name: "proposal_pending case does not cover", caseStatus: "proposal_pending",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{5000},
		},
		{
			name: "resolved case does not cover", caseStatus: "resolved",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{5000},
		},
		{
			name: "ledger_only side does not cover", caseStatus: "escalated",
			breakStatus: "in_case", side: "ledger_only", deltas: []int64{5000},
		},
		{
			name: "external_only side does not cover", caseStatus: "escalated",
			breakStatus: "in_case", side: "external_only", deltas: []int64{5000},
		},
		{
			name: "break not in case does not cover", caseStatus: "escalated",
			breakStatus: "open", side: "amount_mismatch", deltas: []int64{5000},
		},
		{
			name: "delta below unexplained does not cover", caseStatus: "escalated",
			breakStatus: "in_case", side: "amount_mismatch", deltas: []int64{4000},
			wantCoverage: 4000,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, fact := newCoverageScope(t)
			for _, delta := range tc.deltas {
				breakID := f.insertBreak(fact.ScopeID, tc.side, tc.breakStatus, fact.Currency, delta)
				caseID := f.insertCase(tc.caseStatus, fact.Currency)
				f.linkCaseBreak(caseID, breakID)
			}

			facts := []scopeFacts{fact}
			blockers := runCoverage(t, f, facts)
			if got := facts[0].CaseCoverage; got != tc.wantCoverage {
				t.Fatalf("case coverage = %d, want %d", got, tc.wantCoverage)
			}
			if tc.wantCovered {
				if len(blockers) != 0 {
					t.Fatalf("blockers = %+v, want none", blockers)
				}
				if facts[0].CoverageStatus != CoverageCovered {
					t.Fatalf("coverage status = %q, want %q", facts[0].CoverageStatus, CoverageCovered)
				}
				return
			}
			if facts[0].CoverageStatus != CoverageUncovered {
				t.Fatalf("coverage status = %q, want %q", facts[0].CoverageStatus, CoverageUncovered)
			}
			blocker, ok := findBlocker(blockers, BlockerCaseNotCovering, fact.ScopeID)
			if !ok {
				t.Fatalf("blockers = %+v, want case_not_covering", blockers)
			}
			if blocker.Details["unexplained_minor"] != int64(5000) ||
				blocker.Details["case_coverage_minor"] != tc.wantCoverage {
				t.Fatalf("case blocker details = %+v", blocker.Details)
			}
		})
	}
}

// covers: FIN-56, FIN-57
func TestCheckCoverageSuspenseCovers(t *testing.T) {
	f, fact := newCoverageScope(t)
	suspenseID := f.insertAccount("suspense", "liability", "USD")
	f.insertLedgerTxn(f.period.ID, nil, "USD",
		ledgerEntrySpec{AccountID: suspenseID, Direction: "debit", AmountMinor: 5000},
		ledgerEntrySpec{AccountID: fact.LedgerAccountID, Direction: "credit", AmountMinor: 5000},
	)

	facts := []scopeFacts{fact}
	blockers := runCoverage(t, f, facts)
	if len(blockers) != 0 {
		t.Fatalf("blockers = %+v, want none", blockers)
	}
	if facts[0].SuspenseCoverage != 5000 {
		t.Fatalf("suspense coverage = %d, want 5000", facts[0].SuspenseCoverage)
	}
	if facts[0].CoverageStatus != CoverageCovered {
		t.Fatalf("coverage status = %q, want %q", facts[0].CoverageStatus, CoverageCovered)
	}
}

// covers: FIN-56, FIN-57
func TestCheckCoverageSuspenseAdjustsClosedPeriod(t *testing.T) {
	f, fact := newCoverageScope(t)
	suspenseID := f.insertAccount("suspense", "liability", "USD")
	current := f.insertPeriod("2026-06-01", "2026-06-30", "open")
	adjusts := f.period.ID
	f.insertLedgerTxn(current.ID, &adjusts, "USD",
		ledgerEntrySpec{AccountID: suspenseID, Direction: "debit", AmountMinor: 2500},
		ledgerEntrySpec{AccountID: fact.LedgerAccountID, Direction: "credit", AmountMinor: 2500},
		ledgerEntrySpec{AccountID: suspenseID, Direction: "debit", AmountMinor: 2500},
		ledgerEntrySpec{AccountID: fact.LedgerAccountID, Direction: "credit", AmountMinor: 2500},
	)

	facts := []scopeFacts{fact}
	blockers := runCoverage(t, f, facts)
	if len(blockers) != 0 {
		t.Fatalf("blockers = %+v, want none", blockers)
	}
	if facts[0].SuspenseCoverage != 5000 {
		t.Fatalf("suspense coverage = %d, want 5000", facts[0].SuspenseCoverage)
	}
}

// covers: FIN-56, FIN-57
func TestCheckCoverageSuspenseRejectsWrongEvidence(t *testing.T) {
	t.Run("wrong currency", func(t *testing.T) {
		f, fact := newCoverageScope(t)
		eurSuspense := f.insertAccount("suspense", "liability", "EUR")
		eurClearing := f.insertAccount("psp_clearing_eur", "asset", "EUR")
		f.insertLedgerTxn(f.period.ID, nil, "EUR",
			ledgerEntrySpec{AccountID: eurSuspense, Direction: "debit", AmountMinor: 5000},
			ledgerEntrySpec{AccountID: eurClearing, Direction: "credit", AmountMinor: 5000},
		)

		facts := []scopeFacts{fact}
		blockers := runCoverage(t, f, facts)
		if facts[0].SuspenseCoverage != 0 {
			t.Fatalf("suspense coverage = %d, want 0", facts[0].SuspenseCoverage)
		}
		if _, ok := findBlocker(blockers, BlockerSuspenseNotCovering, fact.ScopeID); !ok {
			t.Fatalf("blockers = %+v, want suspense_not_covering", blockers)
		}
	})

	t.Run("fee account does not count", func(t *testing.T) {
		f, fact := newCoverageScope(t)
		feeAccount := f.insertAccount("fees_expense", "expense", "USD")
		f.insertLedgerTxn(f.period.ID, nil, "USD",
			ledgerEntrySpec{AccountID: feeAccount, Direction: "debit", AmountMinor: 5000},
			ledgerEntrySpec{AccountID: fact.LedgerAccountID, Direction: "credit", AmountMinor: 5000},
		)

		facts := []scopeFacts{fact}
		blockers := runCoverage(t, f, facts)
		if facts[0].SuspenseCoverage != 0 {
			t.Fatalf("suspense coverage = %d, want 0", facts[0].SuspenseCoverage)
		}
		if _, ok := findBlocker(blockers, BlockerSuspenseNotCovering, fact.ScopeID); !ok {
			t.Fatalf("blockers = %+v, want suspense_not_covering", blockers)
		}
	})

	t.Run("transaction touches another scope", func(t *testing.T) {
		f, fact := newCoverageScope(t)
		otherAccount := f.insertAccount("psp_clearing_other", "asset", "USD")
		otherScope := f.insertScope(otherAccount, "USD")
		suspenseAccount := f.insertAccount("suspense", "liability", "USD")
		f.insertLedgerTxn(f.period.ID, nil, "USD",
			ledgerEntrySpec{AccountID: suspenseAccount, Direction: "debit", AmountMinor: 5000},
			ledgerEntrySpec{AccountID: otherAccount, Direction: "credit", AmountMinor: 5000},
		)

		facts := []scopeFacts{fact}
		blockers := runCoverage(t, f, facts)
		if facts[0].SuspenseCoverage != 0 {
			t.Fatalf("suspense coverage for unrelated scope = %d, want 0", facts[0].SuspenseCoverage)
		}
		if _, ok := findBlocker(blockers, BlockerSuspenseNotCovering, fact.ScopeID); !ok {
			t.Fatalf("blockers = %+v, want suspense_not_covering", blockers)
		}

		// The same transaction does cover its own scope.
		otherFact := coverageFact(t, otherScope, otherAccount, "USD", 5000)
		otherFacts := []scopeFacts{otherFact}
		if otherBlockers := runCoverage(t, f, otherFacts); len(otherBlockers) != 0 {
			t.Fatalf("other scope blockers = %+v, want none", otherBlockers)
		}
		if otherFacts[0].SuspenseCoverage != 5000 {
			t.Fatalf("other scope suspense coverage = %d, want 5000", otherFacts[0].SuspenseCoverage)
		}
	})

	t.Run("transaction does not touch scope account", func(t *testing.T) {
		f, fact := newCoverageScope(t)
		suspenseAccount := f.insertAccount("suspense", "liability", "USD")
		feeAccount := f.insertAccount("fees_expense", "expense", "USD")
		f.insertLedgerTxn(f.period.ID, nil, "USD",
			ledgerEntrySpec{AccountID: suspenseAccount, Direction: "debit", AmountMinor: 5000},
			ledgerEntrySpec{AccountID: feeAccount, Direction: "credit", AmountMinor: 5000},
		)

		facts := []scopeFacts{fact}
		blockers := runCoverage(t, f, facts)
		if facts[0].SuspenseCoverage != 0 {
			t.Fatalf("suspense coverage = %d, want 0", facts[0].SuspenseCoverage)
		}
		if _, ok := findBlocker(blockers, BlockerSuspenseNotCovering, fact.ScopeID); !ok {
			t.Fatalf("blockers = %+v, want suspense_not_covering", blockers)
		}
	})
}

// covers: FIN-56, FIN-57
func TestCheckCoverageSuspenseConfig(t *testing.T) {
	t.Run("empty list disables suspense coverage", func(t *testing.T) {
		f, fact := newCoverageScope(t)
		suspenseID := f.insertAccount("suspense", "liability", "USD")
		f.insertLedgerTxn(f.period.ID, nil, "USD",
			ledgerEntrySpec{AccountID: suspenseID, Direction: "debit", AmountMinor: 5000},
			ledgerEntrySpec{AccountID: fact.LedgerAccountID, Direction: "credit", AmountMinor: 5000},
		)
		svc := NewService(f.db.Pool, f.clk, config.LedgerConfig{PeriodCloseSuspenseAccounts: []string{}})

		facts := []scopeFacts{fact}
		blockers, err := svc.checkCoverage(context.Background(), f.db.Pool, f.period, facts)
		if err != nil {
			t.Fatalf("checkCoverage: %v", err)
		}
		if facts[0].SuspenseCoverage != 0 {
			t.Fatalf("suspense coverage = %d, want 0 when disabled", facts[0].SuspenseCoverage)
		}
		if _, ok := findBlocker(blockers, BlockerCaseNotCovering, fact.ScopeID); !ok {
			t.Fatalf("blockers = %+v, want case_not_covering", blockers)
		}
		if _, ok := findBlocker(blockers, BlockerSuspenseNotCovering, fact.ScopeID); ok {
			t.Fatalf("blockers = %+v, want no suspense blocker when disabled", blockers)
		}
	})

	t.Run("configured code overrides the default", func(t *testing.T) {
		f, fact := newCoverageScope(t)
		override := f.insertAccount("suspense_override", "liability", "USD")
		f.insertLedgerTxn(f.period.ID, nil, "USD",
			ledgerEntrySpec{AccountID: override, Direction: "debit", AmountMinor: 5000},
			ledgerEntrySpec{AccountID: fact.LedgerAccountID, Direction: "credit", AmountMinor: 5000},
		)
		svc := NewService(f.db.Pool, f.clk, config.LedgerConfig{
			PeriodCloseSuspenseAccounts: []string{" suspense_override ", "", "  "},
		})

		facts := []scopeFacts{fact}
		blockers, err := svc.checkCoverage(context.Background(), f.db.Pool, f.period, facts)
		if err != nil {
			t.Fatalf("checkCoverage: %v", err)
		}
		if len(blockers) != 0 {
			t.Fatalf("blockers = %+v, want none", blockers)
		}
		if facts[0].SuspenseCoverage != 5000 {
			t.Fatalf("suspense coverage = %d, want 5000", facts[0].SuspenseCoverage)
		}
	})
}
