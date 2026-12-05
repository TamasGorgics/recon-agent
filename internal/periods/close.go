package periods

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/db"
)

// Close evaluates every FIN-57 close check and, when they all pass, closes the
// period and appends the period.close audit event in one transaction. The
// caller's actor must be human and admin; roles are enforced at the service
// boundary as well as by API middleware.
//
// Ordering is fixed: the transaction-scoped advisory lock first, then the
// period row FOR UPDATE. Ledger posting resolves its period under the same
// advisory lock, so a value-dated posting either commits before the close
// checks run or observes the closed period and redirects to the open period.
// Every check runs before any write, and blockers are returned in the frozen
// check order via *CloseError. A refusal leaves the period open and writes no
// audit row.
func (s *Service) Close(ctx context.Context, periodID string, actor Actor) (Report, error) {
	auditActor, err := actor.adminAuditActor()
	if err != nil {
		return Report{}, err
	}
	if s == nil || s.DB == nil {
		return Report{}, errors.New("periods: close requires a database")
	}
	if s.Clock == nil {
		return Report{}, errors.New("periods: close requires a clock")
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
			if period.Status == "closed" {
				return fmt.Errorf("%w: %s", ErrPeriodClosed, period.ID)
			}
			if err := s.ensureEnded(period); err != nil {
				return err
			}

			now := s.Clock.Now().UTC()
			facts, integrity, err := s.runChecks(ctx, tx, period)
			if err != nil {
				return err
			}

			tag, err := tx.Exec(ctx,
				`UPDATE periods
				    SET status = 'closed', closed_at = $2, closed_by = $3
				  WHERE id = $1::uuid AND status = 'open'`,
				period.ID, now, actor.ID)
			if err != nil {
				return fmt.Errorf("periods: close period %s: %w", period.ID, err)
			}
			if tag.RowsAffected() != 1 {
				return fmt.Errorf("periods: close period %s: updated %d rows, want 1",
					period.ID, tag.RowsAffected())
			}

			if _, err := audit.Append(ctx, tx, audit.Entry{
				Actor:      auditActor,
				Action:     "period.close",
				EntityType: "period",
				EntityID:   period.ID,
				Before:     map[string]any{"status": "open"},
				After:      map[string]any{"status": "closed"},
				Timestamp:  now,
			}); err != nil {
				return fmt.Errorf("periods: append period.close audit: %w", err)
			}

			closed, err := loadPeriod(ctx, tx, period.ID)
			if err != nil {
				return err
			}
			// Re-check the proposal set after the status change: a proposal
			// committed while the checks ran must still abort the close.
			proposalBlockers, err := s.checkProposals(ctx, tx, closed)
			if err != nil {
				return err
			}
			if len(proposalBlockers) > 0 {
				return newCloseError(proposalBlockers)
			}

			openItems, err := loadOpenItems(ctx, tx)
			if err != nil {
				return err
			}
			history, err := loadPeriodHistory(ctx, tx, closed.ID)
			if err != nil {
				return err
			}

			report = buildReport(closed, facts, facts, integrity, openItems, history)
			report.GeneratedAt = now
			return nil
		})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

// runChecks evaluates every close check in the frozen order and returns the
// scope facts for the report. It does not mutate the period. Tie-out facts are
// provisional until coverage runs: FIN-57 accepts a covered difference, so
// tie_out_unexplained is derived from the finalized facts, not emitted by
// checkTieout (§4.1, §4.6). A check error is returned immediately: an
// untrustworthy check must not become a vacuous pass.
func (s *Service) runChecks(ctx context.Context, tx pgx.Tx, period Period) ([]scopeFacts, integrityFacts, error) {
	facts, blockers, err := checkTieout(ctx, tx, period)
	if err != nil {
		return nil, integrityFacts{}, err
	}
	coverageBlockers, err := s.checkCoverage(ctx, tx, period, facts)
	if err != nil {
		return nil, integrityFacts{}, err
	}
	blockers = append(blockers, tieOutUnexplainedBlockers(facts)...)
	blockers = append(blockers, coverageBlockers...)

	integrity, integrityBlockers, err := checkIntegrity(ctx, tx, period)
	if err != nil {
		return nil, integrityFacts{}, err
	}
	blockers = append(blockers, integrityBlockers...)

	proposalBlockers, err := s.checkProposals(ctx, tx, period)
	if err != nil {
		return nil, integrityFacts{}, err
	}
	blockers = append(blockers, proposalBlockers...)

	if len(blockers) > 0 {
		return nil, integrity, newCloseError(blockers)
	}
	return facts, integrity, nil
}

// adminAuditActor validates the service actor as a human administrator and
// converts it to the typed audit actor. The role is enforced here as well as
// by the API middleware so a direct service caller cannot bypass FIN-57.
func (a Actor) adminAuditActor() (audit.Actor, error) {
	actor, err := a.auditActor()
	if err != nil {
		return audit.Actor{}, err
	}
	if a.Role != "admin" {
		return audit.Actor{}, fmt.Errorf("%w: actor %s has role %q", ErrAdminRequired, a.ID, a.Role)
	}
	return actor, nil
}

// auditActor converts the service actor to the typed audit actor. Close and
// reopen record human actors only; a system or agent actor is a caller bug.
func (a Actor) auditActor() (audit.Actor, error) {
	if a.Type != string(audit.ActorHuman) {
		return audit.Actor{}, fmt.Errorf("periods: actor type %q is not human", a.Type)
	}
	actor, err := audit.HumanActor(a.ID)
	if err != nil {
		return audit.Actor{}, fmt.Errorf("periods: invalid actor: %w", err)
	}
	return actor, nil
}

// loadOpenItems returns unresolved breaks with their owning case, when one is
// linked. The report sorts the rows; this query keeps a stable base order.
func loadOpenItems(ctx context.Context, q checkQueryer) ([]ReportOpenItem, error) {
	rows, err := q.Query(ctx,
		`SELECT b.id::text, b.scope_id::text, b.side, b.delta_minor, b.currency,
		        COALESCE(c.id::text, ''), COALESCE(c.status, '')
		   FROM breaks b
		   LEFT JOIN case_breaks cb ON cb.break_id = b.id
		   LEFT JOIN cases c ON c.id = cb.case_id
		  WHERE b.status IN ('open', 'in_case')
		  ORDER BY b.scope_id, b.id`)
	if err != nil {
		return nil, fmt.Errorf("periods: list open items: %w", err)
	}
	defer rows.Close()

	var items []ReportOpenItem
	for rows.Next() {
		var item ReportOpenItem
		if err := rows.Scan(&item.BreakID, &item.ScopeID, &item.Side,
			&item.DeltaMinor, &item.Currency, &item.CaseID, &item.CaseStatus); err != nil {
			return nil, fmt.Errorf("periods: scan open item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("periods: list open items: %w", err)
	}
	return items, nil
}

// loadPeriodHistory reads the period's audit rows in the caller's transaction,
// so a close report includes the period.close event that has not committed yet.
func loadPeriodHistory(ctx context.Context, q checkQueryer, periodID string) ([]ReportHistory, error) {
	rows, err := q.Query(ctx,
		`SELECT seq, action, actor_type, actor_id, ts, COALESCE(after->>'reason', '')
		   FROM audit_log
		  WHERE entity_type = 'period' AND entity_id = $1
		  ORDER BY seq`, periodID)
	if err != nil {
		return nil, fmt.Errorf("periods: load period history: %w", err)
	}
	defer rows.Close()

	var history []ReportHistory
	for rows.Next() {
		var event ReportHistory
		if err := rows.Scan(&event.Seq, &event.Action, &event.ActorType,
			&event.ActorID, &event.At, &event.Reason); err != nil {
			return nil, fmt.Errorf("periods: scan period history: %w", err)
		}
		history = append(history, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("periods: load period history: %w", err)
	}
	return history, nil
}
