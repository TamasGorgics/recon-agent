package reports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/db"
)

// SQLSource reads the report inputs from Postgres through one read-only
// REPEATABLE READ transaction, so every section sees the same database instant.
type SQLSource struct {
	db db.Beginner
}

// NewSQLSource validates the transaction beginner and builds the source. The
// production value is the recon_app pool; no new database role is required.
func NewSQLSource(beginner db.Beginner) (*SQLSource, error) {
	if beginner == nil {
		return nil, fmt.Errorf("%w: database beginner is required", ErrInvalidReport)
	}
	return &SQLSource{db: beginner}, nil
}

// Snapshot implements Source.
func (s *SQLSource) Snapshot(ctx context.Context, req SnapshotRequest) (Inputs, error) {
	if req.BusinessDate.IsZero() {
		return Inputs{}, fmt.Errorf("%w: business date is required", ErrInvalidReport)
	}
	integrityDate := req.IntegrityDate
	if integrityDate.IsZero() {
		integrityDate = req.BusinessDate
	}
	var inputs Inputs
	err := db.WithTx(ctx, s.db, pgx.TxOptions{
		AccessMode: pgx.ReadOnly,
		IsoLevel:   pgx.RepeatableRead,
	}, func(ctx context.Context, tx pgx.Tx) error {
		if err := loadMatchRuns(ctx, tx, req.BusinessDate, &inputs); err != nil {
			return err
		}
		if err := loadBreaks(ctx, tx, req.BusinessDate, &inputs); err != nil {
			return err
		}
		if err := loadProposals(ctx, tx, req.BusinessDate, &inputs); err != nil {
			return err
		}
		if err := loadPending(ctx, tx, &inputs); err != nil {
			return err
		}
		if err := loadEscalatedCases(ctx, tx, &inputs); err != nil {
			return err
		}
		if err := loadApplyFailedProposals(ctx, tx, &inputs); err != nil {
			return err
		}
		return loadIntegrity(ctx, tx, integrityDate, &inputs)
	})
	if err != nil {
		return Inputs{}, fmt.Errorf("reports: load snapshot: %w", err)
	}
	return inputs, nil
}

func loadMatchRuns(ctx context.Context, tx pgx.Tx, date Date, inputs *Inputs) error {
	rows, err := tx.Query(ctx, `
		SELECT mr.id::text, mr.scope_id::text, mr.started_at,
		       COALESCE((CASE WHEN jsonb_typeof(mr.stats->'ledger_candidates') = 'number'
		                      THEN (mr.stats->>'ledger_candidates')::bigint END), 0),
		       COALESCE((CASE WHEN jsonb_typeof(mr.stats->'external_candidates') = 'number'
		                      THEN (mr.stats->>'external_candidates')::bigint END), 0),
		       COALESCE((CASE WHEN jsonb_typeof(mr.stats->'matched') = 'number'
		                      THEN (mr.stats->>'matched')::bigint END), 0),
		       COALESCE((CASE WHEN jsonb_typeof(mr.stats->'unmatched_external') = 'number'
		                      THEN (mr.stats->>'unmatched_external')::bigint END), 0),
		       COALESCE((CASE WHEN jsonb_typeof(mr.stats->'unmatched_ledger') = 'number'
		                      THEN (mr.stats->>'unmatched_ledger')::bigint END), 0)
		  FROM match_runs mr
		 WHERE mr.status = 'succeeded'
		   -- UTC-anchored bounds: the day is a UTC calendar day, independent of
		   -- the database session TimeZone.
		   AND mr.started_at >= ($1::date::timestamp AT TIME ZONE 'UTC')
		   AND mr.started_at < (($1::date + 1)::timestamp AT TIME ZONE 'UTC')
		 ORDER BY mr.scope_id, mr.started_at DESC, mr.id DESC`, date.String())
	if err != nil {
		return fmt.Errorf("query match runs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var run MatchRun
		if err := rows.Scan(&run.ID, &run.ScopeID, &run.StartedAt,
			&run.Stats.LedgerCandidates, &run.Stats.ExternalCandidates,
			&run.Stats.Matched, &run.Stats.UnmatchedExternal,
			&run.Stats.UnmatchedLedger); err != nil {
			return fmt.Errorf("scan match run: %w", err)
		}
		run.StartedAt = run.StartedAt.UTC()
		inputs.MatchRuns = append(inputs.MatchRuns, run)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read match runs: %w", err)
	}
	return nil
}

func loadBreaks(ctx context.Context, tx pgx.Tx, date Date, inputs *Inputs) error {
	rows, err := tx.Query(ctx, `
		SELECT b.id::text, b.side, b.status, b.detected_at, b.delta_minor,
		       (SELECT min(v.value_date)
		          FROM (
		                SELECT lt.value_date
		                  FROM unnest(b.ledger_txn_ids) AS txn(id)
		                  JOIN ledger_txns lt ON lt.id = txn.id
		                UNION ALL
		                SELECT er.value_date
		                  FROM jsonb_array_elements(b.external_refs) AS ref
		                  JOIN external_records er
		                    ON er.source = ref->>'source'
		                   AND er.source_record_id = ref->>'source_record_id'
		                 WHERE jsonb_typeof(ref) = 'object'
		               ) AS v) AS min_value_date
		  FROM breaks b
		 WHERE b.status IN ('open', 'in_case')
		    OR (
		         -- UTC-anchored bounds: the day is a UTC calendar day,
		         -- independent of the database session TimeZone.
		         b.detected_at >= ($1::date::timestamp AT TIME ZONE 'UTC')
		         AND b.detected_at < (($1::date + 1)::timestamp AT TIME ZONE 'UTC')
		       )
		 ORDER BY b.id`, date.String())
	if err != nil {
		return fmt.Errorf("query breaks: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var brk Break
		if err := rows.Scan(&brk.ID, &brk.Side, &brk.Status, &brk.DetectedAt,
			&brk.DeltaMinor, &brk.MinValueDate); err != nil {
			return fmt.Errorf("scan break: %w", err)
		}
		brk.DetectedAt = brk.DetectedAt.UTC()
		if brk.MinValueDate != nil {
			utc := brk.MinValueDate.UTC()
			brk.MinValueDate = &utc
		}
		inputs.Breaks = append(inputs.Breaks, brk)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read breaks: %w", err)
	}
	return nil
}

func loadProposals(ctx context.Context, tx pgx.Tx, date Date, inputs *Inputs) error {
	rows, err := tx.Query(ctx, `
		SELECT p.id::text, p.status, p.created_at,
		       ap.applied_at, a.decided_at, COALESCE(a.decision, '')
		  FROM proposals p
		  LEFT JOIN applied_proposals ap ON ap.proposal_id = p.id
		  LEFT JOIN LATERAL (
		        SELECT a.decision, a.decided_at
		          FROM approvals a
		         WHERE a.proposal_id = p.id
		         ORDER BY a.decided_at DESC, a.id DESC
		         LIMIT 1
		  ) a ON true
		 WHERE (
		         -- UTC-anchored bounds: the day is a UTC calendar day,
		         -- independent of the database session TimeZone.
		         ap.applied_at >= ($1::date::timestamp AT TIME ZONE 'UTC')
		         AND ap.applied_at < (($1::date + 1)::timestamp AT TIME ZONE 'UTC')
		       )
		    OR (a.decided_at >= ($1::date::timestamp AT TIME ZONE 'UTC')
		        AND a.decided_at < (($1::date + 1)::timestamp AT TIME ZONE 'UTC'))
		    OR (p.created_at >= ($1::date::timestamp AT TIME ZONE 'UTC')
		        AND p.created_at < (($1::date + 1)::timestamp AT TIME ZONE 'UTC'))
		 ORDER BY p.id`, date.String())
	if err != nil {
		return fmt.Errorf("query proposals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var proposal Proposal
		if err := rows.Scan(&proposal.ID, &proposal.Status, &proposal.CreatedAt,
			&proposal.AppliedAt, &proposal.DecidedAt, &proposal.Decision); err != nil {
			return fmt.Errorf("scan proposal: %w", err)
		}
		proposal.CreatedAt = proposal.CreatedAt.UTC()
		proposal.AppliedAt = utcPointer(proposal.AppliedAt)
		proposal.DecidedAt = utcPointer(proposal.DecidedAt)
		inputs.Proposals = append(inputs.Proposals, proposal)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read proposals: %w", err)
	}
	return nil
}

func loadPending(ctx context.Context, tx pgx.Tx, inputs *Inputs) error {
	rows, err := tx.Query(ctx, `
		SELECT p.id::text, p.case_id::text, p.status,
		       -- Age anchor: latest approval decision when one exists; an
		       -- auto_approved proposal has no approvals row, so its
		       -- created_at is the anchor.
		       COALESCE(a.decided_at, p.created_at) AS since
		  FROM proposals p
		  LEFT JOIN LATERAL (
		        SELECT a.decided_at
		          FROM approvals a
		         WHERE a.proposal_id = p.id
		         ORDER BY a.decided_at DESC, a.id DESC
		         LIMIT 1
		  ) a ON true
		 WHERE p.status IN ('pending_approval', 'approved', 'auto_approved')
		   AND NOT EXISTS (
		        SELECT 1 FROM applied_proposals ap WHERE ap.proposal_id = p.id
		   )
		 ORDER BY since DESC, p.id`)
	if err != nil {
		return fmt.Errorf("query pending approvals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pending PendingApproval
		if err := rows.Scan(&pending.ProposalID, &pending.CaseID, &pending.Status,
			&pending.Since); err != nil {
			return fmt.Errorf("scan pending approval: %w", err)
		}
		pending.Since = pending.Since.UTC()
		inputs.Pending = append(inputs.Pending, pending)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read pending approvals: %w", err)
	}
	return nil
}

func loadEscalatedCases(ctx context.Context, tx pgx.Tx, inputs *Inputs) error {
	rows, err := tx.Query(ctx,
		`SELECT id::text FROM cases WHERE status = 'escalated' ORDER BY id`)
	if err != nil {
		return fmt.Errorf("query escalated cases: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan escalated case: %w", err)
		}
		inputs.EscalatedCases = append(inputs.EscalatedCases, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read escalated cases: %w", err)
	}
	return nil
}

func loadApplyFailedProposals(ctx context.Context, tx pgx.Tx, inputs *Inputs) error {
	rows, err := tx.Query(ctx,
		`SELECT id::text FROM proposals WHERE status = 'apply_failed' ORDER BY id`)
	if err != nil {
		return fmt.Errorf("query apply_failed proposals: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan apply_failed proposal: %w", err)
		}
		inputs.ApplyFailedProposals = append(inputs.ApplyFailedProposals, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read apply_failed proposals: %w", err)
	}
	return nil
}

func loadIntegrity(ctx context.Context, tx pgx.Tx, date Date, inputs *Inputs) error {
	var run IntegrityRun
	var runDate string
	var checks []byte
	err := tx.QueryRow(ctx, `
		SELECT run_date::text, status, check_count, failure_count, checks
		  FROM integrity_runs
		 WHERE run_date = $1::date
		 ORDER BY started_at DESC, id DESC
		 LIMIT 1`, date.String()).
		Scan(&runDate, &run.Status, &run.CheckCount, &run.FailureCount, &checks)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("query integrity run: %w", err)
	}
	parsedDate, err := ParseDate(runDate)
	if err != nil {
		return fmt.Errorf("parse integrity run_date: %w", err)
	}
	run.RunDate = parsedDate
	if err := json.Unmarshal(checks, &run.Checks); err != nil {
		return fmt.Errorf("decode integrity checks: %w", err)
	}
	inputs.Integrity = &run
	return nil
}

func utcPointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}
