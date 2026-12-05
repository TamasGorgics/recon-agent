package periods

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/db"
)

// Reopen returns a closed period to open, clearing its closed fields and
// appending the period.reopen audit event in the same transaction. The caller
// must be a human with the admin role and supply a non-blank reason (stored
// trimmed in the audit after payload).
//
// Reopen takes the same fixed advisory lock as Close and Resolve, then locks
// the period row FOR UPDATE. It refuses an unknown period, a period that is
// already open, and any period that has a later closed period
// (later_period_closed), so reopening cannot make a later close decision
// inconsistent. A middle period may reopen when no later period is closed.
// Close checks are not re-run: reopen only reverses the lock state and records
// why. The returned live report includes the period's open items and audit
// history, including the new period.reopen event; without check facts it has
// no scopes or integrity run.
func (s *Service) Reopen(ctx context.Context, periodID string, actor Actor, reason string) (Report, error) {
	auditActor, err := actor.adminAuditActor()
	if err != nil {
		return Report{}, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Report{}, ErrInvalidReason
	}
	if s == nil || s.DB == nil {
		return Report{}, errors.New("periods: reopen requires a database")
	}
	if s.Clock == nil {
		return Report{}, errors.New("periods: reopen requires a clock")
	}

	var report Report
	err = db.WithTx(ctx, s.DB, pgx.TxOptions{IsoLevel: pgx.ReadCommitted},
		func(ctx context.Context, tx pgx.Tx) error {
			if err := acquirePeriodLock(ctx, tx); err != nil {
				return err
			}

			period, err := loadPeriodForUpdate(ctx, tx, periodID)
			if err != nil {
				return err
			}
			if period.Status != "closed" {
				return fmt.Errorf("%w: %s", ErrPeriodNotClosed, period.ID)
			}

			blockers, err := laterClosedPeriodBlockers(ctx, tx, period)
			if err != nil {
				return err
			}
			if len(blockers) > 0 {
				return newCloseError(blockers)
			}

			now := s.Clock.Now().UTC()
			tag, err := tx.Exec(ctx,
				`UPDATE periods
				    SET status = 'open', closed_at = NULL, closed_by = NULL
				  WHERE id = $1::uuid AND status = 'closed'`,
				period.ID)
			if err != nil {
				return fmt.Errorf("periods: reopen period %s: %w", period.ID, err)
			}
			if tag.RowsAffected() != 1 {
				return fmt.Errorf("periods: reopen period %s: updated %d rows, want 1",
					period.ID, tag.RowsAffected())
			}

			if _, err := audit.Append(ctx, tx, audit.Entry{
				Actor:      auditActor,
				Action:     "period.reopen",
				EntityType: "period",
				EntityID:   period.ID,
				Before:     map[string]any{"status": "closed"},
				After:      map[string]any{"status": "open", "reason": reason},
				Timestamp:  now,
			}); err != nil {
				return fmt.Errorf("periods: append period.reopen audit: %w", err)
			}

			reopened, err := loadPeriod(ctx, tx, period.ID)
			if err != nil {
				return err
			}
			openItems, err := loadOpenItems(ctx, tx)
			if err != nil {
				return err
			}
			history, err := loadPeriodHistory(ctx, tx, reopened.ID)
			if err != nil {
				return err
			}

			// Reopen does not rerun the close checks, so the report carries no
			// scope or integrity facts; the period header, open items, and
			// history are read live in this transaction.
			report = buildReport(reopened, nil, nil, integrityFacts{}, openItems, history)
			report.GeneratedAt = now
			return nil
		})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

// laterClosedPeriodBlockers returns one later_period_closed blocker per period
// that starts after period and is still closed. Close and Reopen share the
// advisory lock, so this set cannot change between the check and the update.
func laterClosedPeriodBlockers(ctx context.Context, q checkQueryer, period Period) ([]Blocker, error) {
	rows, err := q.Query(ctx,
		`SELECT id::text, start_date, end_date
		   FROM periods
		  WHERE start_date > $1::date AND status = 'closed'
		  ORDER BY start_date, id`, period.StartDate.UTC().Format(dateLayout))
	if err != nil {
		return nil, fmt.Errorf("periods: list later closed periods: %w", err)
	}
	defer rows.Close()

	var blockers []Blocker
	for rows.Next() {
		var (
			id                 string
			startDate, endDate time.Time
		)
		if err := rows.Scan(&id, &startDate, &endDate); err != nil {
			return nil, fmt.Errorf("periods: scan later closed period: %w", err)
		}
		start := startDate.UTC().Format(dateLayout)
		end := endDate.UTC().Format(dateLayout)
		blockers = append(blockers, Blocker{
			Code:    BlockerLaterPeriodClosed,
			Message: fmt.Sprintf("period %s is closed (%s to %s)", id, start, end),
			Details: map[string]any{
				"period_id":  id,
				"start_date": start,
				"end_date":   end,
			},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("periods: list later closed periods: %w", err)
	}
	return blockers, nil
}
