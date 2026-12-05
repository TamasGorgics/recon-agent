package periods

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/db"
)

// Bounds for Service.List and the future GET /v1/periods handler (spec §7).
const (
	DefaultListLimit = 50
	MaxListLimit     = 200
)

// PeriodSummary is one row of `recon periods list` and the GET /v1/periods
// response. TieOutSummary is a bounded per-scope summary, not a report
// substitute: it carries only the latest statement at or before the period end
// and the unexplained difference. Scopes without a statement are omitted.
type PeriodSummary struct {
	ID            string               `json:"id"`
	StartDate     string               `json:"start_date"`
	EndDate       string               `json:"end_date"`
	Status        string               `json:"status"`
	ClosedAt      *time.Time           `json:"closed_at"`
	ClosedBy      *string              `json:"closed_by"`
	TieOutSummary []TieOutScopeSummary `json:"tie_out_summary"`
}

// TieOutScopeSummary is one scope's latest tie-out as of the period end.
type TieOutScopeSummary struct {
	ScopeID          string `json:"scope_id"`
	Currency         string `json:"currency"`
	AsOfDate         string `json:"as_of_date"`
	UnexplainedMinor int64  `json:"unexplained_minor"`
}

// List returns periods ordered by start_date DESC (id DESC for a stable tie),
// capped at limit. A non-positive limit uses DefaultListLimit and an oversized
// limit is clamped to MaxListLimit. Each row carries the live tie-out summary
// for the latest statement at or before its end date; the call is read-only.
func (s *Service) List(ctx context.Context, limit int) ([]PeriodSummary, error) {
	if s == nil || s.DB == nil {
		return nil, errors.New("periods: list requires a database")
	}
	if limit <= 0 {
		limit = DefaultListLimit
	}
	if limit > MaxListLimit {
		limit = MaxListLimit
	}

	summaries := make([]PeriodSummary, 0, limit)
	err := db.WithTx(ctx, s.DB,
		pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly},
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx,
				`SELECT `+periodSelectColumns+`
				   FROM periods
				  ORDER BY start_date DESC, id DESC
				  LIMIT $1`, limit)
			if err != nil {
				return fmt.Errorf("periods: list periods: %w", err)
			}

			var periods []Period
			for rows.Next() {
				var (
					period   Period
					closedAt *time.Time
					closedBy *string
				)
				if err := rows.Scan(&period.ID, &period.StartDate, &period.EndDate,
					&period.Status, &closedAt, &closedBy); err != nil {
					rows.Close()
					return fmt.Errorf("periods: scan period: %w", err)
				}
				period.StartDate = period.StartDate.UTC()
				period.EndDate = period.EndDate.UTC()
				if closedAt != nil {
					utc := closedAt.UTC()
					period.ClosedAt = &utc
				}
				period.ClosedBy = closedBy
				periods = append(periods, period)
			}
			if err := rows.Err(); err != nil {
				rows.Close()
				return fmt.Errorf("periods: list periods: %w", err)
			}
			rows.Close()

			for _, period := range periods {
				facts, _, err := checkTieout(ctx, tx, period)
				if err != nil {
					return err
				}
				summary := PeriodSummary{
					ID:            period.ID,
					StartDate:     period.StartDate.UTC().Format(dateLayout),
					EndDate:       period.EndDate.UTC().Format(dateLayout),
					Status:        period.Status,
					TieOutSummary: []TieOutScopeSummary{},
				}
				if period.ClosedAt != nil {
					closedAt := period.ClosedAt.UTC()
					summary.ClosedAt = &closedAt
				}
				if period.ClosedBy != nil {
					closedBy := *period.ClosedBy
					summary.ClosedBy = &closedBy
				}
				for _, fact := range facts {
					if fact.AsOfDate == nil {
						continue
					}
					summary.TieOutSummary = append(summary.TieOutSummary, TieOutScopeSummary{
						ScopeID:          fact.ScopeID,
						Currency:         fact.Currency,
						AsOfDate:         fact.AsOfDate.UTC().Format(dateLayout),
						UnexplainedMinor: fact.Unexplained,
					})
				}
				summaries = append(summaries, summary)
			}
			return nil
		})
	if err != nil {
		return nil, err
	}
	return summaries, nil
}
