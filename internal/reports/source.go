package reports

import (
	"context"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/integrity"
)

// SnapshotRequest selects one report. BusinessDate drives every dated section;
// IntegrityDate selects the integrity_runs row. They differ only for the
// scheduled run, where sections cover D-1 but integrity covers the delivery
// day D.
type SnapshotRequest struct {
	BusinessDate  Date
	IntegrityDate Date
}

// Source reads one consistent report input snapshot. The SQL implementation
// runs every query in a single read-only REPEATABLE READ transaction; tests
// use a fixture.
type Source interface {
	Snapshot(ctx context.Context, req SnapshotRequest) (Inputs, error)
}

// Inputs is the raw, unsorted report input. Aggregation and sorting happen in
// Build so the model is deterministic regardless of source row order.
type Inputs struct {
	// MatchRuns contains succeeded runs whose started_at falls on BusinessDate.
	// Build selects the latest run per scope.
	MatchRuns []MatchRun
	// Breaks contains every open/in_case break plus every break detected on
	// BusinessDate.
	Breaks []Break
	// Proposals contains proposals with a created, decision, or applied
	// timestamp on BusinessDate.
	Proposals []Proposal
	// Pending is the as-of-render pending approval snapshot.
	Pending []PendingApproval
	// EscalatedCases lists current escalated case ids (bounded internal refs).
	EscalatedCases []string
	// ApplyFailedProposals lists current apply_failed proposal ids.
	ApplyFailedProposals []string
	// Integrity is the selected integrity run, or nil when none exists.
	Integrity *IntegrityRun
}

// MatchRun is one succeeded match run with its stats JSONB decoded.
type MatchRun struct {
	ID        string
	ScopeID   string
	StartedAt time.Time
	Stats     MatchStats
}

// MatchStats are the count fields the report reads from match_runs.stats.
// Money fields do not exist there and are never invented.
type MatchStats struct {
	LedgerCandidates   int64
	ExternalCandidates int64
	Matched            int64
	UnmatchedExternal  int64
	UnmatchedLedger    int64
}

// Break is one break row reduced to the report inputs. MinValueDate is the
// min(value_date) over linked ledger_txns and external_records, or nil when no
// linked row resolves.
type Break struct {
	ID           string
	Side         string
	Status       string
	DetectedAt   time.Time
	DeltaMinor   int64
	MinValueDate *time.Time
}

// Proposal is one proposal joined with its applied row and latest approval
// decision. Rationale is deliberately never rendered; it exists so redaction
// tests can prove that untrusted text cannot reach output.
type Proposal struct {
	ID        string
	Status    string
	CreatedAt time.Time
	AppliedAt *time.Time
	DecidedAt *time.Time
	Decision  string
	Rationale string
}

// PendingApproval is one pending_approval or approved-not-applied proposal.
// Since is the age reference (the approval decision time when present,
// otherwise the proposal creation time).
type PendingApproval struct {
	ProposalID string
	CaseID     string
	Status     string
	Since      time.Time
}

// IntegrityRun is the selected integrity_runs row. Checks decodes the frozen
// checks JSONB array into the existing integrity.CheckResult shape.
type IntegrityRun struct {
	RunDate      Date
	Status       string
	CheckCount   int
	FailureCount int
	Checks       []integrity.CheckResult
}
