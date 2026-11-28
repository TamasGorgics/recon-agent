package reports

import (
	"context"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/integrity"
)

var (
	fixtureNow          = time.Date(2026, 11, 28, 3, 0, 0, 0, time.UTC)
	fixtureBusinessDate = time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	fixtureDate         = NewDate(fixtureBusinessDate)
)

func fixtureIntegrityRun() *IntegrityRun {
	return &IntegrityRun{
		RunDate:      fixtureDate,
		Status:       string(integrity.StatusPassed),
		CheckCount:   5,
		FailureCount: 0,
		Checks: []integrity.CheckResult{
			{Name: integrity.CheckLedgerBalance, Status: integrity.StatusPassed, Checked: 120},
			{Name: integrity.CheckValueConservation, Status: integrity.StatusPassed, Checked: 4},
			{Name: integrity.CheckAppliedProposalTrail, Status: integrity.StatusPassed, Checked: 9},
			{Name: integrity.CheckAuditChain, Status: integrity.StatusPassed, Checked: 300},
			{Name: integrity.CheckTieout, Status: integrity.StatusPassed, Checked: 12},
		},
	}
}

func fixtureInputs() Inputs {
	min := func(value string) *time.Time {
		parsed, _ := ParseDate(value)
		return &parsed.Time
	}
	at := func(value string) *time.Time {
		parsed, _ := time.Parse(time.RFC3339, value)
		return &parsed
	}
	return Inputs{
		MatchRuns: []MatchRun{
			{
				ID: "run-a-old", ScopeID: "scope-a",
				StartedAt: time.Date(2026, 11, 27, 8, 0, 0, 0, time.UTC),
				Stats:     MatchStats{LedgerCandidates: 100, ExternalCandidates: 90, Matched: 70, UnmatchedExternal: 20, UnmatchedLedger: 30},
			},
			{
				ID: "run-a-new", ScopeID: "scope-a",
				StartedAt: time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC),
				Stats:     MatchStats{LedgerCandidates: 100, ExternalCandidates: 90, Matched: 80, UnmatchedExternal: 10, UnmatchedLedger: 20},
			},
			{
				ID: "run-b", ScopeID: "scope-b",
				StartedAt: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC),
				Stats:     MatchStats{LedgerCandidates: 50, ExternalCandidates: 40, Matched: 30, UnmatchedExternal: 10, UnmatchedLedger: 20},
			},
		},
		Breaks: []Break{
			{ID: "break-01", Side: SideLedgerOnly, Status: "open", DetectedAt: time.Date(2026, 11, 27, 5, 0, 0, 0, time.UTC), DeltaMinor: 100, MinValueDate: min("2026-11-27")},
			{ID: "break-02", Side: SideExternalOnly, Status: "in_case", DetectedAt: time.Date(2026, 11, 26, 5, 0, 0, 0, time.UTC), DeltaMinor: 200, MinValueDate: min("2026-11-26")},
			{ID: "break-03", Side: SideAmountMismatch, Status: "open", DetectedAt: time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC), DeltaMinor: 300, MinValueDate: min("2026-11-25")},
			{ID: "break-04", Side: SideDuplicate, Status: "resolved", DetectedAt: time.Date(2026, 11, 27, 7, 0, 0, 0, time.UTC), DeltaMinor: 400, MinValueDate: min("2026-11-24")},
			{ID: "break-05", Side: SideLedgerOnly, Status: "open", DetectedAt: time.Date(2026, 11, 27, 8, 0, 0, 0, time.UTC), DeltaMinor: 500, MinValueDate: min("2026-11-23")},
			{ID: "break-06", Side: SideExternalOnly, Status: "open", DetectedAt: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC), DeltaMinor: 600, MinValueDate: min("2026-11-20")},
			{ID: "break-07", Side: SideAmountMismatch, Status: "in_case", DetectedAt: time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC), DeltaMinor: 700, MinValueDate: min("2026-11-19")},
			{ID: "break-08", Side: SideDuplicate, Status: "open", DetectedAt: time.Date(2026, 11, 26, 11, 0, 0, 0, time.UTC), DeltaMinor: 800, MinValueDate: nil},
			{ID: "break-09", Side: SideLedgerOnly, Status: "open", DetectedAt: time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC), DeltaMinor: 900, MinValueDate: min("2026-11-28")},
			{ID: "break-10", Side: SideExternalOnly, Status: "resolved", DetectedAt: time.Date(2026, 11, 27, 13, 0, 0, 0, time.UTC), DeltaMinor: 1000, MinValueDate: min("2026-11-26")},
		},
		Proposals: []Proposal{
			{ID: "proposal-01", Status: "applied", CreatedAt: time.Date(2026, 11, 27, 1, 0, 0, 0, time.UTC), AppliedAt: at("2026-11-27T02:00:00Z")},
			{ID: "proposal-02", Status: "applied", CreatedAt: time.Date(2026, 11, 26, 1, 0, 0, 0, time.UTC), AppliedAt: at("2026-11-27T02:00:00Z"), DecidedAt: at("2026-11-26T04:00:00Z"), Decision: "approved"},
			{ID: "proposal-03", Status: "approved", CreatedAt: time.Date(2026, 11, 26, 2, 0, 0, 0, time.UTC), DecidedAt: at("2026-11-27T04:00:00Z"), Decision: "approved"},
			{ID: "proposal-04", Status: "rejected", CreatedAt: time.Date(2026, 11, 26, 3, 0, 0, 0, time.UTC), DecidedAt: at("2026-11-27T05:00:00Z"), Decision: "rejected"},
			{ID: "proposal-05", Status: "pending_approval", CreatedAt: time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC)},
			{ID: "proposal-06", Status: "rejected", CreatedAt: time.Date(2026, 11, 26, 7, 0, 0, 0, time.UTC), DecidedAt: at("2026-11-26T08:00:00Z"), Decision: "rejected"},
			{ID: "proposal-07", Status: "applied", CreatedAt: time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC), AppliedAt: at("2026-11-26T10:00:00Z")},
			{ID: "proposal-08", Status: "applied", CreatedAt: time.Date(2026, 11, 26, 11, 0, 0, 0, time.UTC), AppliedAt: at("2026-11-27T12:00:00Z"), DecidedAt: at("2026-11-26T12:00:00Z"), Decision: "rejected"},
			{ID: "proposal-09", Status: "rejected", CreatedAt: time.Date(2026, 11, 27, 13, 0, 0, 0, time.UTC), DecidedAt: at("2026-11-27T14:00:00Z"), Decision: "rejected"},
			{ID: "proposal-10", Status: "proposed", CreatedAt: time.Date(2026, 11, 27, 15, 0, 0, 0, time.UTC), Rationale: "customer memo: card 4111 1111 1111 1111 do not print"},
		},
		Pending: []PendingApproval{
			{ProposalID: "pending-a", CaseID: "case-a", Status: "pending_approval", Since: time.Date(2026, 11, 27, 3, 0, 0, 0, time.UTC)},
			{ProposalID: "pending-b", CaseID: "case-b", Status: "pending_approval", Since: time.Date(2026, 11, 28, 2, 0, 0, 0, time.UTC)},
			{ProposalID: "pending-c", CaseID: "case-c", Status: "approved", Since: time.Date(2026, 11, 26, 3, 0, 0, 0, time.UTC)},
			{ProposalID: "pending-d", CaseID: "case-d", Status: "pending_approval", Since: time.Date(2026, 11, 26, 4, 0, 0, 0, time.UTC)},
		},
		EscalatedCases:       []string{"case-escalated"},
		ApplyFailedProposals: []string{"proposal-apply-failed"},
		Integrity:            fixtureIntegrityRun(),
	}
}

// fixtureSource is the in-memory Source used by model and renderer tests.
type fixtureSource struct {
	inputs Inputs
	err    error
	got    SnapshotRequest
	calls  int
}

func (s *fixtureSource) Snapshot(_ context.Context, req SnapshotRequest) (Inputs, error) {
	s.calls++
	s.got = req
	if s.err != nil {
		return Inputs{}, s.err
	}
	return s.inputs, nil
}

func buildFixture(t *testing.T) Report {
	t.Helper()
	source := &fixtureSource{inputs: fixtureInputs()}
	report, err := Build(context.Background(), source, BuildOptions{
		BusinessDate: fixtureDate,
		Clock:        clock.NewFake(fixtureNow),
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return report
}

func buildReport(t *testing.T, inputs Inputs) Report {
	t.Helper()
	source := &fixtureSource{inputs: inputs}
	report, err := Build(context.Background(), source, BuildOptions{
		BusinessDate: fixtureDate,
		Clock:        clock.NewFake(fixtureNow),
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return report
}
