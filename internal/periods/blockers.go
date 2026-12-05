package periods

import "sort"

// Blocker codes. They are frozen wire values: the API and docs use them
// verbatim, and the report never invents a new spelling.
const (
	BlockerTieOutMissing       = "tie_out_missing"
	BlockerTieOutUnexplained   = "tie_out_unexplained"
	BlockerCaseNotCovering     = "case_not_covering"
	BlockerSuspenseNotCovering = "suspense_not_covering"
	BlockerIntegrityMissing    = "integrity_missing"
	BlockerIntegrityFailed     = "integrity_failed"
	BlockerIntegrityStale      = "integrity_stale"
	BlockerProposalActive      = "proposal_active"
	BlockerLaterPeriodClosed   = "later_period_closed"
	BlockerPeriodNotEnded      = "period_not_ended"
)

// blockerCheckRank is the frozen close-check order from the specification:
// tie-out, case, suspense, integrity, proposals. Codes outside the close
// checks (not-ended, reopen's later-period rule) sort first because they
// short-circuit the remaining checks.
func blockerCheckRank(code string) int {
	switch code {
	case BlockerPeriodNotEnded:
		return -1
	case BlockerTieOutMissing, BlockerTieOutUnexplained:
		return 0
	case BlockerCaseNotCovering:
		return 1
	case BlockerSuspenseNotCovering:
		return 2
	case BlockerIntegrityMissing, BlockerIntegrityFailed, BlockerIntegrityStale:
		return 3
	case BlockerProposalActive:
		return 4
	case BlockerLaterPeriodClosed:
		return 5
	default:
		return 99
	}
}

// sortBlockers orders in place by check, then scope_id, currency, code, and
// message so equal database states always serialize identically.
func sortBlockers(blockers []Blocker) {
	sort.SliceStable(blockers, func(i, j int) bool {
		left, right := blockers[i], blockers[j]
		if lr, rr := blockerCheckRank(left.Code), blockerCheckRank(right.Code); lr != rr {
			return lr < rr
		}
		if left.ScopeID != right.ScopeID {
			return left.ScopeID < right.ScopeID
		}
		if left.Currency != right.Currency {
			return left.Currency < right.Currency
		}
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		return left.Message < right.Message
	})
}

// sortedBlockers returns a sorted copy of blockers.
func sortedBlockers(blockers []Blocker) []Blocker {
	sorted := make([]Blocker, len(blockers))
	copy(sorted, blockers)
	sortBlockers(sorted)
	return sorted
}
