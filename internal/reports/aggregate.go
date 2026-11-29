package reports

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/integrity"
)

// BuildOptions selects the report date and injected clock.
type BuildOptions struct {
	// BusinessDate drives totals, causes, aging, actions, and pending
	// approvals.
	BusinessDate Date
	// IntegrityDate selects the integrity_runs row. Zero means BusinessDate.
	IntegrityDate Date
	// Clock supplies generated-at, future-date rejection, and pending ages.
	// Nil defaults to clock.Real.
	Clock clock.Clock
}

// Build reads one source snapshot and assembles the deterministic report.
// Every query happens before any section is assembled, so a source error
// yields no partial report.
func Build(ctx context.Context, source Source, opts BuildOptions) (Report, error) {
	if source == nil {
		return Report{}, fmt.Errorf("%w: source is required", ErrInvalidReport)
	}
	if opts.BusinessDate.IsZero() {
		return Report{}, fmt.Errorf("%w: business date is required", ErrInvalidReport)
	}
	clk := opts.Clock
	if clk == nil {
		clk = clock.Real{}
	}
	now := clk.Now().UTC()
	today := NewDate(now)
	if opts.BusinessDate.After(today.Time) {
		return Report{}, fmt.Errorf("%w: %s is after %s",
			ErrFutureDate, opts.BusinessDate, today)
	}
	integrityDate := opts.IntegrityDate
	if integrityDate.IsZero() {
		integrityDate = opts.BusinessDate
	}

	inputs, err := source.Snapshot(ctx, SnapshotRequest{
		BusinessDate:  opts.BusinessDate,
		IntegrityDate: integrityDate,
	})
	if err != nil {
		return Report{}, fmt.Errorf("reports: read snapshot: %w", err)
	}
	return assemble(opts.BusinessDate, integrityDate, now, inputs), nil
}

// assemble is pure and deterministic: equal inputs (in any row order) produce
// equal reports.
func assemble(businessDate, integrityDate Date, now time.Time, inputs Inputs) Report {
	report := Report{
		Version:       Version,
		BusinessDate:  businessDate,
		IntegrityDate: integrityDate,
		GeneratedAt:   now.UTC(),
	}
	applyMatchTotals(&report, inputs.MatchRuns)
	report.Causes, report.CauseTotal = assembleCauses(businessDate, inputs.Breaks)
	report.Aging = assembleAging(businessDate, inputs.Breaks)
	report.AgentActions = assembleAgentActions(businessDate, inputs.Proposals)
	report.PendingApprovals = assemblePending(now, inputs.Pending)
	report.Integrity, report.Tieout = assembleIntegrity(inputs.Integrity)
	report.Exceptions = assembleExceptions(businessDate, now, inputs, report)
	return report
}

// applyMatchTotals selects the latest succeeded run per scope, sums its stats,
// and derives integer-basis-point match rate.
func applyMatchTotals(report *Report, runs []MatchRun) {
	runs = append([]MatchRun(nil), runs...)
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].ScopeID != runs[j].ScopeID {
			return runs[i].ScopeID < runs[j].ScopeID
		}
		if !runs[i].StartedAt.Equal(runs[j].StartedAt) {
			return runs[i].StartedAt.After(runs[j].StartedAt)
		}
		return runs[i].ID > runs[j].ID
	})

	selected := make(map[string]MatchRun, len(runs))
	for _, run := range runs {
		if _, ok := selected[run.ScopeID]; ok {
			continue
		}
		selected[run.ScopeID] = run
	}
	scopes := make([]string, 0, len(selected))
	for scope := range selected {
		scopes = append(scopes, scope)
	}
	sort.Strings(scopes)

	var totals Totals
	for _, scope := range scopes {
		stats := selected[scope].Stats
		totals.LedgerCandidates += stats.LedgerCandidates
		totals.ExternalCandidates += stats.ExternalCandidates
		totals.Matched += stats.Matched
		totals.UnmatchedExternal += stats.UnmatchedExternal
		totals.UnmatchedLedger += stats.UnmatchedLedger
	}
	report.Totals = totals

	rate := MatchRate{Matched: totals.Matched, Denominator: totals.ExternalCandidates}
	if rate.Denominator > 0 {
		bps := rateBPS(rate.Matched, rate.Denominator)
		rate.BPS = &bps
	}
	report.MatchRate = rate
}

// rateBPS converts a ratio to integer basis points with half-up rounding,
// clamped to the documented 0..10000 range.
func rateBPS(numerator, denominator int64) int64 {
	if denominator <= 0 {
		return 0
	}
	bps := (numerator*10000 + denominator/2) / denominator
	if bps < 0 {
		return 0
	}
	if bps > 10000 {
		return 10000
	}
	return bps
}

// assembleCauses returns exactly the four frozen sides in display order and
// their exact total row.
func assembleCauses(businessDate Date, breaks []Break) ([]CauseRow, CauseRow) {
	rows := make([]CauseRow, len(BreakSides))
	index := make(map[string]int, len(BreakSides))
	for i, side := range BreakSides {
		rows[i].Side = side
		index[side] = i
	}
	for _, brk := range breaks {
		i, known := index[brk.Side]
		if !known {
			continue
		}
		if NewDate(brk.DetectedAt).Equal(businessDate.Time) {
			rows[i].Detected++
		}
		switch brk.Status {
		case "open":
			rows[i].Open++
		case "in_case":
			rows[i].InCase++
		}
	}
	total := CauseRow{Side: "total"}
	for _, row := range rows {
		total.Detected += row.Detected
		total.Open += row.Open
		total.InCase += row.InCase
	}
	return rows, total
}

// assembleAging buckets open/in_case breaks by their linked-row minimum
// value_date relative to the business date. A nil or future minimum is
// "unknown", never "0-1".
func assembleAging(businessDate Date, breaks []Break) AgingSection {
	buckets := make([]AgingBucket, len(AgingBucketLabels))
	for i, label := range AgingBucketLabels {
		buckets[i].Label = label
	}
	index := make(map[string]int, len(AgingBucketLabels))
	for i, label := range AgingBucketLabels {
		index[label] = i
	}

	for _, brk := range breaks {
		if brk.Status != "open" && brk.Status != "in_case" {
			continue
		}
		label := agingBucket(businessDate, brk.MinValueDate)
		i := index[label]
		buckets[i].Count++
		buckets[i].AmountMinor += brk.DeltaMinor
	}

	total := AgingBucket{Label: "total"}
	for _, bucket := range buckets {
		total.Count += bucket.Count
		total.AmountMinor += bucket.AmountMinor
	}
	return AgingSection{Buckets: buckets, Total: total}
}

// agingBucket maps a linked-row minimum value_date to its age bucket.
func agingBucket(businessDate Date, minValueDate *time.Time) string {
	if minValueDate == nil {
		return "unknown"
	}
	minDate := NewDate(*minValueDate)
	if minDate.After(businessDate.Time) {
		return "unknown"
	}
	age := int(businessDate.Time.Sub(minDate.Time).Hours() / 24)
	switch {
	case age <= 1:
		return "0-1"
	case age <= 3:
		return "2-3"
	case age <= 7:
		return "4-7"
	default:
		return ">7"
	}
}

// assembleAgentActions partitions proposals with precedence
// applied-on-D -> decision-on-D -> created-on-D so each proposal counts at
// most once.
func assembleAgentActions(businessDate Date, proposals []Proposal) AgentActions {
	var actions AgentActions
	for _, proposal := range proposals {
		appliedOnDate := onDate(proposal.AppliedAt, businessDate)
		decidedOnDate := onDate(proposal.DecidedAt, businessDate)
		createdOnDate := NewDate(proposal.CreatedAt).Equal(businessDate.Time)
		hasApproval := proposal.Decision != ""

		switch {
		case appliedOnDate && hasApproval:
			actions.HumanApproved++
		case appliedOnDate:
			actions.AutoApplied++
		case decidedOnDate && proposal.Decision == "approved":
			actions.HumanApproved++
		case decidedOnDate && proposal.Decision == "rejected" && proposal.AppliedAt == nil:
			actions.Rejected++
		case createdOnDate && !hasApproval && proposal.AppliedAt == nil &&
			nonTerminalProposalStatus(proposal.Status):
			actions.Proposed++
		}
	}
	return actions
}

func onDate(value *time.Time, businessDate Date) bool {
	return value != nil && NewDate(*value).Equal(businessDate.Time)
}

func nonTerminalProposalStatus(status string) bool {
	switch status {
	case "applied", "apply_failed", "rejected", "expired", "superseded":
		return false
	default:
		return true
	}
}

// assemblePending buckets the as-of-render pending snapshot by age against the
// injected clock. Buckets are [0,24h), [24h,48h), and >=48h.
func assemblePending(now time.Time, pending []PendingApproval) PendingApprovals {
	rows := append([]PendingApproval(nil), pending...)
	sort.Slice(rows, func(i, j int) bool {
		if !rows[i].Since.Equal(rows[j].Since) {
			return rows[i].Since.Before(rows[j].Since)
		}
		return rows[i].ProposalID < rows[j].ProposalID
	})

	buckets := make([]PendingBucket, len(PendingBucketLabels))
	for i, label := range PendingBucketLabels {
		buckets[i].Label = label
	}
	section := PendingApprovals{
		Count:   int64(len(rows)),
		Buckets: buckets,
	}
	if len(rows) == 0 {
		return section
	}

	oldest := rows[0].Since
	detail := make([]PendingApprovalRow, 0, len(rows))
	for _, row := range rows {
		age := now.Sub(row.Since)
		if age < 0 {
			age = 0
		}
		switch {
		case age < 24*time.Hour:
			section.Buckets[0].Count++
		case age < 48*time.Hour:
			section.Buckets[1].Count++
		default:
			section.Buckets[2].Count++
		}
		detail = append(detail, PendingApprovalRow{
			ProposalID: row.ProposalID,
			CaseID:     row.CaseID,
			Status:     row.Status,
			AgeHours:   int64(age / time.Hour),
		})
	}
	// Newest first for display: oldest age first.
	sort.Slice(detail, func(i, j int) bool {
		if detail[i].AgeHours != detail[j].AgeHours {
			return detail[i].AgeHours > detail[j].AgeHours
		}
		return detail[i].ProposalID < detail[j].ProposalID
	})
	if len(detail) > MaxListItems {
		section.Truncated = len(detail) - MaxListItems
		detail = detail[:MaxListItems]
	}
	section.Rows = detail
	oldestHours := int64(now.Sub(oldest).Hours())
	if oldestHours < 0 {
		oldestHours = 0
	}
	section.OldestAgeHours = &oldestHours
	return section
}

// assembleIntegrity selects the decoded row and derives the tieout section.
func assembleIntegrity(run *IntegrityRun) (IntegritySection, TieoutSection) {
	if run == nil {
		return IntegritySection{Status: "missing"}, TieoutSection{Status: "missing"}
	}
	checks := append([]integrity.CheckResult(nil), run.Checks...)
	order := make(map[integrity.CheckName]int, len(integrity.CheckOrder))
	for i, name := range integrity.CheckOrder {
		order[name] = i
	}
	sort.SliceStable(checks, func(i, j int) bool {
		left, leftKnown := order[checks[i].Name]
		right, rightKnown := order[checks[j].Name]
		switch {
		case leftKnown && rightKnown:
			return left < right
		case leftKnown != rightKnown:
			return leftKnown
		default:
			return checks[i].Name < checks[j].Name
		}
	})

	section := IntegritySection{
		Status:       run.Status,
		RunDate:      run.RunDate,
		CheckCount:   run.CheckCount,
		FailureCount: run.FailureCount,
		Checks:       checks,
	}
	tieout := TieoutSection{Status: "missing"}
	for _, check := range checks {
		if check.Name != integrity.CheckTieout {
			continue
		}
		tieout = TieoutSection{
			Status:       string(check.Status),
			Checked:      check.Checked,
			Skipped:      check.Skipped,
			ProblemCount: check.ProblemCount,
		}
		switch {
		case check.Checked == 0:
			tieout.CoverageNote = "checked=0 coverage"
		case check.Skipped > 0:
			tieout.CoverageNote = fmt.Sprintf("skipped=%d", check.Skipped)
		}
		break
	}
	return section, tieout
}

// assembleExceptions derives only the bounded label set, sorts it by label
// order then internal reference, and caps the detail list.
func assembleExceptions(businessDate Date, now time.Time, inputs Inputs, report Report) ExceptionsSection {
	items := make([]Exception, 0)
	for _, caseID := range inputs.EscalatedCases {
		items = append(items, Exception{Label: ExceptionEscalatedCase, Ref: caseID})
	}
	for _, proposalID := range inputs.ApplyFailedProposals {
		items = append(items, Exception{Label: ExceptionApplyFailed, Ref: proposalID})
	}
	for _, brk := range inputs.Breaks {
		if brk.Status != "open" && brk.Status != "in_case" {
			continue
		}
		if agingBucket(businessDate, brk.MinValueDate) == ">7" {
			items = append(items, Exception{Label: ExceptionBreakOlderThan7, Ref: brk.ID})
		}
	}
	for _, pending := range inputs.Pending {
		age := now.Sub(pending.Since)
		if age >= 48*time.Hour {
			items = append(items, Exception{Label: ExceptionPendingOver48h, Ref: pending.ProposalID})
		}
	}
	if inputs.Integrity == nil {
		items = append(items, Exception{Label: ExceptionMissingIntegrity})
	} else {
		if inputs.Integrity.Status == string(integrity.StatusFailed) {
			items = append(items, Exception{Label: ExceptionIntegrityFailure})
		}
		for _, check := range inputs.Integrity.Checks {
			if check.Name != integrity.CheckTieout {
				continue
			}
			if check.Skipped > 0 {
				items = append(items, Exception{Label: ExceptionTieoutSkipped})
			}
			if check.Checked == 0 {
				items = append(items, Exception{Label: ExceptionTieoutZeroCoverage})
			}
			break
		}
	}

	labelOrder := make(map[string]int, len(ExceptionLabels))
	for i, label := range ExceptionLabels {
		labelOrder[label] = i
	}
	sort.Slice(items, func(i, j int) bool {
		left, leftKnown := labelOrder[items[i].Label]
		right, rightKnown := labelOrder[items[j].Label]
		switch {
		case leftKnown && rightKnown && left != right:
			return left < right
		case leftKnown != rightKnown:
			return leftKnown
		}
		if items[i].Label != items[j].Label {
			return items[i].Label < items[j].Label
		}
		return items[i].Ref < items[j].Ref
	})

	section := ExceptionsSection{Total: len(items)}
	if len(items) > MaxListItems {
		section.Truncated = len(items) - MaxListItems
		items = items[:MaxListItems]
	}
	if items == nil {
		items = []Exception{}
	}
	section.Items = items
	return section
}
