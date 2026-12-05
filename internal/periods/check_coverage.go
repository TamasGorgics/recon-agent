package periods

import (
	"context"
	"fmt"
)

// checkCoverage evaluates the two coverage sources for every scope with a
// non-zero unexplained difference. Coverage is an OR: a scope is covered when
// the owned-case amount or the suspense amount reaches ABS(unexplained). The
// report still receives both amounts. When neither source reaches the
// difference the scope adds the failing coverage blockers; a source that on
// its own covers the difference suppresses both, because the close contract is
// "covered by case OR suspense".
func (s *Service) checkCoverage(ctx context.Context, q checkQueryer, period Period, facts []scopeFacts) ([]Blocker, error) {
	var blockers []Blocker
	for i := range facts {
		fact := &facts[i]
		if fact.Unexplained == 0 {
			fact.CoverageStatus = CoverageTiedOut
			continue
		}

		needed := absoluteMinor(fact.Unexplained)
		caseCoverage, err := caseCoverageMinor(ctx, q, fact.ScopeID, fact.Currency)
		if err != nil {
			return nil, err
		}
		var suspenseCoverage int64
		if len(s.Config.PeriodCloseSuspenseAccounts) > 0 {
			suspenseCoverage, err = suspenseCoverageMinor(ctx, q, period.ID,
				fact.LedgerAccountID, fact.Currency, s.Config.PeriodCloseSuspenseAccounts)
			if err != nil {
				return nil, err
			}
		}
		fact.CaseCoverage = caseCoverage
		fact.SuspenseCoverage = suspenseCoverage

		if caseCoverage >= needed || suspenseCoverage >= needed {
			fact.CoverageStatus = CoverageCovered
			continue
		}

		fact.CoverageStatus = CoverageUncovered
		blockers = append(blockers, Blocker{
			Code:     BlockerCaseNotCovering,
			ScopeID:  fact.ScopeID,
			Currency: fact.Currency,
			Message: fmt.Sprintf("scope %s %s case coverage %d is below unexplained %d minor units",
				fact.ScopeID, fact.Currency, caseCoverage, needed),
			Details: map[string]any{
				"unexplained_minor":   needed,
				"case_coverage_minor": caseCoverage,
			},
		})
		if len(s.Config.PeriodCloseSuspenseAccounts) > 0 {
			blockers = append(blockers, Blocker{
				Code:     BlockerSuspenseNotCovering,
				ScopeID:  fact.ScopeID,
				Currency: fact.Currency,
				Message: fmt.Sprintf("scope %s %s suspense coverage %d is below unexplained %d minor units",
					fact.ScopeID, fact.Currency, suspenseCoverage, needed),
				Details: map[string]any{
					"unexplained_minor":       needed,
					"suspense_coverage_minor": suspenseCoverage,
				},
			})
		}
	}
	return blockers, nil
}

// caseCoverageMinor sums absolute break deltas owned by an escalated or
// waiting_info case. Only amount_mismatch and duplicate breaks can survive in
// Unexplained; ledger_only and external_only are already removed and must not
// count. case_breaks.break_id is unique, so a break is counted at most once.
func caseCoverageMinor(ctx context.Context, q checkQueryer, scopeID, currency string) (int64, error) {
	var coverage int64
	err := q.QueryRow(ctx,
		`SELECT COALESCE(SUM(ABS(b.delta_minor)), 0)::bigint
		   FROM breaks b
		   JOIN case_breaks cb ON cb.break_id = b.id
		   JOIN cases c ON c.id = cb.case_id
		  WHERE b.scope_id = $1::uuid
		    AND b.currency = $2
		    AND b.side IN ('amount_mismatch', 'duplicate')
		    AND b.status = 'in_case'
		    AND c.status IN ('escalated', 'waiting_info')`,
		scopeID, currency).Scan(&coverage)
	if err != nil {
		return 0, fmt.Errorf("periods: case coverage for scope %s: %w", scopeID, err)
	}
	return coverage, nil
}

// suspenseCoverageMinor sums ledger entries on the configured suspense account
// codes for transactions posted to the period or adjusting it. The transaction
// must also touch the scope's ledger account, which keeps another scope's
// suspense entry from covering this one. AmountMinor is stored positive;
// ABS(SUM) is the spec's defensive normalization.
func suspenseCoverageMinor(ctx context.Context, q checkQueryer, periodID, scopeLedgerAccountID, currency string, codes []string) (int64, error) {
	var coverage int64
	err := q.QueryRow(ctx,
		`SELECT COALESCE(SUM(e.amount_minor), 0)::bigint
		   FROM ledger_entries e
		   JOIN ledger_txns t ON t.id = e.txn_id
		   JOIN accounts a ON a.id = e.account_id
		  WHERE a.code = ANY($1::text[])
		    AND e.currency = $2
		    AND (t.period_id = $3::uuid OR t.adjusts_period_id = $3::uuid)
		    AND EXISTS (
		        SELECT 1
		          FROM ledger_entries se
		         WHERE se.txn_id = t.id
		           AND se.account_id = $4::uuid
		    )`,
		codes, currency, periodID, scopeLedgerAccountID).Scan(&coverage)
	if err != nil {
		return 0, fmt.Errorf("periods: suspense coverage for period %s: %w", periodID, err)
	}
	return coverage, nil
}

func absoluteMinor(amount int64) int64 {
	if amount < 0 {
		return -amount
	}
	return amount
}
