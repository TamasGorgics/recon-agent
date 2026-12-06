package periods

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/tieout"
)

// Coverage statuses exposed by the close report.
const (
	CoverageTiedOut   = "tied_out"
	CoverageCovered   = "covered"
	CoverageUncovered = "uncovered"
)

// scopeFacts is the per-scope evidence every close check and the report share.
// Amounts are integer minor units; Unexplained is signed exactly as
// tieout.Result.Unexplained.
type scopeFacts struct {
	ScopeID          string
	LedgerAccountID  string
	Currency         string
	AsOfDate         *time.Time
	LedgerBalance    int64
	LedgerOnly       int64
	StatementClosing int64
	ExternalOnly     int64
	Unexplained      int64
	CaseCoverage     int64
	SuspenseCoverage int64
	CoverageStatus   string
}

// checkTieout evaluates every reconciliation scope at its latest statement at
// or before the period end. Unlike the integrity job it never skips a scope: a
// missing statement is a tie_out_missing blocker. A non-zero unexplained amount
// is only provisionally uncovered here: FIN-57 lets case or suspense coverage
// satisfy the scope, so the tie_out_unexplained blocker is derived from the
// finalized facts by the close aggregation after coverage runs (§4.6). A
// compute failure is returned as an error because it means the close cannot
// make a trustworthy decision; it is not represented as vacuous coverage.
func checkTieout(ctx context.Context, q checkQueryer, period Period) ([]scopeFacts, []Blocker, error) {
	endDate := period.EndDate.UTC().Format(dateLayout)
	rows, err := q.Query(ctx,
		`SELECT id::text, ledger_account_id::text, currency
		   FROM reconciliation_scopes
		  ORDER BY id`)
	if err != nil {
		return nil, nil, fmt.Errorf("periods: list reconciliation scopes: %w", err)
	}

	type scopeRow struct {
		id              string
		ledgerAccountID string
		currency        string
	}
	var scopes []scopeRow
	for rows.Next() {
		var scope scopeRow
		if err := rows.Scan(&scope.id, &scope.ledgerAccountID, &scope.currency); err != nil {
			rows.Close()
			return nil, nil, fmt.Errorf("periods: scan reconciliation scope: %w", err)
		}
		scopes = append(scopes, scope)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, nil, fmt.Errorf("periods: list reconciliation scopes: %w", err)
	}
	rows.Close()

	facts := make([]scopeFacts, 0, len(scopes))
	var blockers []Blocker
	for _, scope := range scopes {
		var asOfText string
		err := q.QueryRow(ctx,
			`SELECT as_of_date::text
			   FROM statement_balances
			  WHERE scope_id = $1::uuid
			    AND as_of_date <= $2::date
			  ORDER BY as_of_date DESC
			  LIMIT 1`, scope.id, endDate).Scan(&asOfText)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			facts = append(facts, scopeFacts{
				ScopeID:         scope.id,
				LedgerAccountID: scope.ledgerAccountID,
				Currency:        scope.currency,
				CoverageStatus:  CoverageUncovered,
			})
			blockers = append(blockers, Blocker{
				Code:     BlockerTieOutMissing,
				ScopeID:  scope.id,
				Currency: scope.currency,
				Message:  fmt.Sprintf("scope %s has no statement balance at or before %s", scope.id, endDate),
				Details:  map[string]any{"end_date": endDate},
			})
			continue
		case err != nil:
			return nil, nil, fmt.Errorf("periods: latest statement for scope %s: %w", scope.id, err)
		}

		asOf, err := time.ParseInLocation(dateLayout, asOfText, time.UTC)
		if err != nil {
			return nil, nil, fmt.Errorf("periods: statement date %q for scope %s: %w", asOfText, scope.id, err)
		}
		result, err := tieout.Compute(ctx, q, scope.id, asOf)
		if err != nil {
			return nil, nil, fmt.Errorf("periods: tie-out scope %s as of %s: %w", scope.id, asOfText, err)
		}

		fact := scopeFacts{
			ScopeID:          scope.id,
			LedgerAccountID:  scope.ledgerAccountID,
			Currency:         scope.currency,
			AsOfDate:         &asOf,
			LedgerBalance:    result.LedgerBalance.AmountMinor(),
			LedgerOnly:       result.LedgerOnly.AmountMinor(),
			StatementClosing: result.StatementClosing.AmountMinor(),
			ExternalOnly:     result.ExternalOnly.AmountMinor(),
			Unexplained:      result.Unexplained.AmountMinor(),
			CoverageStatus:   CoverageTiedOut,
		}
		if !result.Unexplained.IsZero() {
			// Provisional only: coverage (§4.2–§4.3) decides the final outcome.
			fact.CoverageStatus = CoverageUncovered
		}
		facts = append(facts, fact)
	}
	return facts, blockers, nil
}

// tieOutUnexplainedBlockers derives the FIN-57 tie-out blocker after coverage
// has finalized every scope's outcome. A scope whose difference is covered by an
// owned case or suspense item satisfies the close gate and contributes nothing;
// only a scope that is still uncovered gets tie_out_unexplained (§4.6). Close
// sorts the combined blocker list deterministically afterwards.
func tieOutUnexplainedBlockers(facts []scopeFacts) []Blocker {
	var blockers []Blocker
	for _, fact := range facts {
		if fact.Unexplained == 0 || fact.CoverageStatus != CoverageUncovered || fact.AsOfDate == nil {
			continue
		}
		blockers = append(blockers, Blocker{
			Code:     BlockerTieOutUnexplained,
			ScopeID:  fact.ScopeID,
			Currency: fact.Currency,
			Message: fmt.Sprintf("scope %s is not tied out as of %s: unexplained %d minor units",
				fact.ScopeID, fact.AsOfDate.UTC().Format(dateLayout), fact.Unexplained),
			Details: map[string]any{
				"as_of":                   fact.AsOfDate.UTC().Format(dateLayout),
				"unexplained_minor":       fact.Unexplained,
				"ledger_balance_minor":    fact.LedgerBalance,
				"ledger_only_minor":       fact.LedgerOnly,
				"statement_closing_minor": fact.StatementClosing,
				"external_only_minor":     fact.ExternalOnly,
			},
		})
	}
	return blockers
}
