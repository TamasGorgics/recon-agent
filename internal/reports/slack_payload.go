package reports

import "fmt"

// TopicDailyReport is the outbox topic for the daily Slack summary. The
// producer, the cmd/outbox topic list, and the Slack handler share this
// constant.
const TopicDailyReport = "report.daily"

// SlackCause is one bounded top-cause row in the Slack payload.
type SlackCause struct {
	Side     string `json:"side"`
	Detected int64  `json:"detected"`
}

// SlackTotals is the bounded totals block of the Slack payload.
type SlackTotals struct {
	LedgerCandidates   int64 `json:"ledger_candidates"`
	ExternalCandidates int64 `json:"external_candidates"`
	Matched            int64 `json:"matched"`
	UnmatchedExternal  int64 `json:"unmatched_external"`
	UnmatchedLedger    int64 `json:"unmatched_ledger"`
}

// DailyReportPayload is the bounded report.daily outbox contract. It carries
// counts, a basis-point rate, at most four frozen sides, aging totals, and the
// integrity status; it never carries memos, PANs, or free text.
type DailyReportPayload struct {
	Date             string       `json:"date"`
	Totals           SlackTotals  `json:"totals"`
	MatchRateBPS     *int64       `json:"match_rate_bps"`
	TopCauses        []SlackCause `json:"top_causes"`
	AgingTotal       int64        `json:"aging_total"`
	AgingAmountMinor int64        `json:"aging_amount_minor"`
	IntegrityStatus  string       `json:"integrity_status"`
}

// NewDailyReportPayload projects a report onto the bounded Slack contract.
// Causes are ordered by detected count and then the frozen side order, and at
// most three non-zero sides are kept.
func NewDailyReportPayload(report Report) DailyReportPayload {
	payload := DailyReportPayload{
		Date: report.BusinessDate.String(),
		Totals: SlackTotals{
			LedgerCandidates:   report.Totals.LedgerCandidates,
			ExternalCandidates: report.Totals.ExternalCandidates,
			Matched:            report.Totals.Matched,
			UnmatchedExternal:  report.Totals.UnmatchedExternal,
			UnmatchedLedger:    report.Totals.UnmatchedLedger,
		},
		AgingTotal:       report.Aging.Total.Count,
		AgingAmountMinor: report.Aging.Total.AmountMinor,
		IntegrityStatus:  report.Integrity.Status,
	}
	if report.MatchRate.BPS != nil {
		bps := *report.MatchRate.BPS
		payload.MatchRateBPS = &bps
	}
	order := make(map[string]int, len(BreakSides))
	for i, side := range BreakSides {
		order[side] = i
	}
	causes := make([]SlackCause, 0, len(report.Causes))
	for _, cause := range report.Causes {
		if cause.Detected == 0 {
			continue
		}
		causes = append(causes, SlackCause{Side: cause.Side, Detected: cause.Detected})
	}
	for i := 1; i < len(causes); i++ {
		for j := i; j > 0; j-- {
			left, right := causes[j-1], causes[j]
			if left.Detected > right.Detected ||
				(left.Detected == right.Detected && order[left.Side] <= order[right.Side]) {
				break
			}
			causes[j-1], causes[j] = causes[j], causes[j-1]
		}
	}
	if len(causes) > 3 {
		causes = causes[:3]
	}
	if causes == nil {
		causes = []SlackCause{}
	}
	payload.TopCauses = causes
	return payload
}

// Validate checks the decoded wire contract. It rejects unknown/duplicate
// sides, negative counts, out-of-range basis points, and unknown integrity
// status, so a foreign payload is retried/dead-lettered instead of rendered.
// AgingAmountMinor is deliberately not a count: it is the signed net-minor sum
// of breaks.delta_minor and may be negative.
func (p DailyReportPayload) Validate() error {
	if _, err := ParseDate(p.Date); err != nil {
		return fmt.Errorf("date: %w", err)
	}
	counts := []int64{
		p.Totals.LedgerCandidates, p.Totals.ExternalCandidates, p.Totals.Matched,
		p.Totals.UnmatchedExternal, p.Totals.UnmatchedLedger,
		p.AgingTotal,
	}
	for _, count := range counts {
		if count < 0 {
			return fmt.Errorf("counts must be non-negative")
		}
	}
	if p.MatchRateBPS != nil && (*p.MatchRateBPS < 0 || *p.MatchRateBPS > 10000) {
		return fmt.Errorf("match_rate_bps %d is out of range", *p.MatchRateBPS)
	}
	sides := make(map[string]bool, len(BreakSides))
	for _, side := range BreakSides {
		sides[side] = true
	}
	seen := make(map[string]bool, len(p.TopCauses))
	if len(p.TopCauses) > len(BreakSides) {
		return fmt.Errorf("top_causes exceeds the frozen side set")
	}
	for _, cause := range p.TopCauses {
		if !sides[cause.Side] {
			return fmt.Errorf("top_causes side %q is not a frozen break side", cause.Side)
		}
		if seen[cause.Side] {
			return fmt.Errorf("top_causes side %q is duplicated", cause.Side)
		}
		seen[cause.Side] = true
		if cause.Detected < 0 {
			return fmt.Errorf("top_causes count is negative")
		}
	}
	switch p.IntegrityStatus {
	case "passed", "failed", "missing":
	default:
		return fmt.Errorf("integrity_status %q is not passed, failed, or missing", p.IntegrityStatus)
	}
	return nil
}
