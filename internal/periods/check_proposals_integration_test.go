//go:build integration

package periods

import (
	"context"
	"testing"
)

func seedTargetingProposal(t *testing.T, f *fixture, proposalType, status, externalValueDate string) (string, string) {
	t.Helper()
	accountID := f.insertAccount("psp_clearing", "asset", "USD")
	scopeID := f.insertScope(accountID, "USD")
	f.insertExternalRecord("psp_a", "rec-1", externalValueDate, "USD")
	breakID := f.insertBreakWithExternalRef(scopeID, "amount_mismatch", "in_case", "USD", 5000, "psp_a", "rec-1")
	caseID := f.insertCase("escalated", "USD")
	f.linkCaseBreak(caseID, breakID)
	proposalID := f.insertProposal(caseID, proposalType, status, nil)
	return proposalID, caseID
}

// covers: FIN-56, FIN-57
func TestCheckProposalsBlocksPendingAndApprovedTargets(t *testing.T) {
	tests := []struct {
		name         string
		proposalType string
		status       string
	}{
		{name: "pending adjustment", proposalType: "adjustment", status: "pending_approval"},
		{name: "approved write off", proposalType: "write_off", status: "approved"},
		{name: "approved duplicate", proposalType: "duplicate", status: "approved"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			proposalID, _ := seedTargetingProposal(t, f, tc.proposalType, tc.status, "2026-05-10")

			blockers, err := f.svc.checkProposals(context.Background(), f.db.Pool, f.period)
			if err != nil {
				t.Fatalf("checkProposals: %v", err)
			}
			blocker, ok := findBlocker(blockers, BlockerProposalActive, "")
			if !ok {
				t.Fatalf("blockers = %+v, want proposal_active", blockers)
			}
			wantDetails := map[string]any{
				"proposal_id": proposalID,
				"type":        tc.proposalType,
				"status":      tc.status,
				"value_date":  "2026-05-10",
			}
			for key, want := range wantDetails {
				if got := blocker.Details[key]; got != want {
					t.Errorf("details[%q] = %v, want %v", key, got, want)
				}
			}
		})
	}
}

// covers: FIN-56, FIN-57
func TestCheckProposalsNonTargetingDoNotBlock(t *testing.T) {
	tests := []struct {
		name         string
		proposalType string
		status       string
	}{
		{name: "link never targets a posting period", proposalType: "link", status: "pending_approval"},
		{name: "request info never targets a posting period", proposalType: "request_info", status: "approved"},
		{name: "applied adjustment", proposalType: "adjustment", status: "applied"},
		{name: "rejected adjustment", proposalType: "adjustment", status: "rejected"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			seedTargetingProposal(t, f, tc.proposalType, tc.status, "2026-05-10")

			blockers, err := f.svc.checkProposals(context.Background(), f.db.Pool, f.period)
			if err != nil {
				t.Fatalf("checkProposals: %v", err)
			}
			if len(blockers) != 0 {
				t.Fatalf("blockers = %+v, want none", blockers)
			}
		})
	}
}

// covers: FIN-56, FIN-57
func TestCheckProposalsOtherPeriodDoesNotBlock(t *testing.T) {
	f := newFixture(t)
	f.insertPeriod("2026-04-01", "2026-04-30", "open")
	seedTargetingProposal(t, f, "adjustment", "pending_approval", "2026-04-10")

	blockers, err := f.svc.checkProposals(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkProposals: %v", err)
	}
	if len(blockers) != 0 {
		t.Fatalf("blockers = %+v, want none for a proposal targeting April", blockers)
	}
}

// covers: FIN-56, FIN-57
func TestCheckProposalsCitedLedgerEvidenceDate(t *testing.T) {
	f := newFixture(t)
	debitAccount := f.insertAccount("psp_clearing", "asset", "USD")
	creditAccount := f.insertAccount("fx_gain_loss", "revenue", "USD")
	txnID := f.insertLedgerTxnValueDate("2026-05-12", f.period.ID, nil, "USD",
		ledgerEntrySpec{AccountID: debitAccount, Direction: "debit", AmountMinor: 500},
		ledgerEntrySpec{AccountID: creditAccount, Direction: "credit", AmountMinor: 500},
	)
	caseID := f.insertCase("escalated", "USD")
	proposalID := f.insertProposal(caseID, "adjustment", "pending_approval",
		[]string{"ledger_txn:" + txnID})

	blockers, err := f.svc.checkProposals(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkProposals: %v", err)
	}
	blocker, ok := findBlocker(blockers, BlockerProposalActive, "")
	if !ok {
		t.Fatalf("blockers = %+v, want proposal_active from the cited ledger date", blockers)
	}
	if got := blocker.Details["proposal_id"]; got != proposalID {
		t.Errorf("details proposal_id = %v, want %s", got, proposalID)
	}
	if got := blocker.Details["value_date"]; got != "2026-05-12" {
		t.Errorf("details value_date = %v, want 2026-05-12", got)
	}
}

// covers: FIN-56, FIN-57
func TestCheckProposalsBreakExternalDateWinsOverCitedLedger(t *testing.T) {
	f := newFixture(t)
	// The cited ledger date is earlier, but the executor prefers the break's
	// external value date when one exists.
	debitAccount := f.insertAccount("psp_clearing", "asset", "USD")
	creditAccount := f.insertAccount("fx_gain_loss", "revenue", "USD")
	txnID := f.insertLedgerTxnValueDate("2026-04-01", f.period.ID, nil, "USD",
		ledgerEntrySpec{AccountID: debitAccount, Direction: "debit", AmountMinor: 500},
		ledgerEntrySpec{AccountID: creditAccount, Direction: "credit", AmountMinor: 500},
	)
	scopeID := f.insertScope(debitAccount, "USD")
	f.insertExternalRecord("psp_a", "rec-1", "2026-05-10", "USD")
	breakID := f.insertBreakWithExternalRef(scopeID, "amount_mismatch", "in_case", "USD", 5000, "psp_a", "rec-1")
	caseID := f.insertCase("escalated", "USD")
	f.linkCaseBreak(caseID, breakID)
	f.insertProposal(caseID, "adjustment", "pending_approval",
		[]string{"ledger_txn:" + txnID})

	blockers, err := f.svc.checkProposals(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkProposals: %v", err)
	}
	blocker, ok := findBlocker(blockers, BlockerProposalActive, "")
	if !ok {
		t.Fatalf("blockers = %+v, want proposal_active", blockers)
	}
	if got := blocker.Details["value_date"]; got != "2026-05-10" {
		t.Errorf("value_date = %v, want the break external date 2026-05-10", got)
	}
}

// covers: FIN-56, FIN-57
func TestCheckProposalsClockTodayFallback(t *testing.T) {
	tests := []struct {
		name     string
		evidence []string
	}{
		{name: "no evidence"},
		{name: "cited ledger txn has no date", evidence: []string{
			"ledger_txn:11111111-1111-4111-8111-111111111111",
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.clk.Set(mustTime(t, "2026-05-20T18:00:00Z"))
			caseID := f.insertCase("escalated", "USD")
			proposalID := f.insertProposal(caseID, "adjustment", "pending_approval", tc.evidence)

			blockers, err := f.svc.checkProposals(context.Background(), f.db.Pool, f.period)
			if err != nil {
				t.Fatalf("checkProposals: %v", err)
			}
			blocker, ok := findBlocker(blockers, BlockerProposalActive, "")
			if !ok {
				t.Fatalf("blockers = %+v, want the clock-today fallback to block", blockers)
			}
			if got := blocker.Details["proposal_id"]; got != proposalID {
				t.Errorf("details proposal_id = %v, want %s", got, proposalID)
			}
			if got := blocker.Details["value_date"]; got != "2026-05-20" {
				t.Errorf("details value_date = %v, want 2026-05-20", got)
			}
		})
	}
}

// covers: FIN-56, FIN-57
func TestCheckProposalsClockTodayOutsidePeriodDoesNotBlock(t *testing.T) {
	f := newFixture(t)
	caseID := f.insertCase("escalated", "USD")
	f.insertProposal(caseID, "adjustment", "pending_approval", nil)

	blockers, err := f.svc.checkProposals(context.Background(), f.db.Pool, f.period)
	if err != nil {
		t.Fatalf("checkProposals: %v", err)
	}
	if len(blockers) != 0 {
		t.Fatalf("blockers = %+v, want none for a June fallback outside May", blockers)
	}
}
