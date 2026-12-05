package periods

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// integrityFacts is the selected completed integrity run for the close report.
// All fields are zero when no run exists; RunDate is a UTC date at midnight.
type integrityFacts struct {
	RunID   string
	Status  string
	RunDate *time.Time
}

// checkIntegrity selects the latest completed integrity_runs row by
// started_at DESC, id DESC and blocks a close when it is missing, failed, or
// stale (run_date earlier than the period's inclusive end_date). A run on the
// exact end_date is fresh. The selected row is returned for the report even
// when it blocks.
func checkIntegrity(ctx context.Context, q checkQueryer, period Period) (integrityFacts, []Blocker, error) {
	endDate := period.EndDate.UTC().Format(dateLayout)

	var (
		facts   integrityFacts
		runDate time.Time
	)
	err := q.QueryRow(ctx,
		`SELECT id::text, status, run_date
		   FROM integrity_runs
		  ORDER BY started_at DESC, id DESC
		  LIMIT 1`).Scan(&facts.RunID, &facts.Status, &runDate)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return facts, []Blocker{{
			Code:    BlockerIntegrityMissing,
			Message: fmt.Sprintf("no completed integrity run exists for period %s", period.ID),
			Details: map[string]any{"end_date": endDate},
		}}, nil
	case err != nil:
		return integrityFacts{}, nil, fmt.Errorf("periods: latest integrity run: %w", err)
	}

	normalized := time.Date(runDate.UTC().Year(), runDate.UTC().Month(), runDate.UTC().Day(),
		0, 0, 0, 0, time.UTC)
	facts.RunDate = &normalized
	runDateText := normalized.Format(dateLayout)

	var blockers []Blocker
	if facts.Status != "passed" {
		blockers = append(blockers, Blocker{
			Code:    BlockerIntegrityFailed,
			Message: fmt.Sprintf("latest integrity run %s has status %s", facts.RunID, facts.Status),
			Details: map[string]any{
				"run_id":   facts.RunID,
				"status":   facts.Status,
				"run_date": runDateText,
			},
		})
	}
	if runDateText < endDate {
		blockers = append(blockers, Blocker{
			Code: BlockerIntegrityStale,
			Message: fmt.Sprintf("latest integrity run %s ran %s, before period end %s",
				facts.RunID, runDateText, endDate),
			Details: map[string]any{
				"run_id":   facts.RunID,
				"status":   facts.Status,
				"run_date": runDateText,
				"end_date": endDate,
			},
		})
	}
	return facts, blockers, nil
}
