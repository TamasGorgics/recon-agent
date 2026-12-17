package cases

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/cases/state"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/db"
)

// DefaultMaxAttempts is the spec section 6.5 default poison-case cap.
const DefaultMaxAttempts = 3

// Service creates breaks and cases and owns the case lease state machine. All
// timestamps come from the injected clock; every write joins one transaction.
type Service struct {
	db          db.Beginner
	clock       clock.Clock
	actor       audit.Actor
	maxAttempts int
	caseTouched CaseTouchedHook
	observer    Observer
}

// ServiceOption configures a case service at construction.
type ServiceOption func(*Service) error

// WithMaxAttempts sets the attempt cap used when an expired lease is reclaimed
// (including the inline reclaim in Lease). Reclaim increments attempts once and
// escalates the case attempts_exhausted when the new count reaches the cap. The
// default is DefaultMaxAttempts.
func WithMaxAttempts(maxAttempts int) ServiceOption {
	return func(s *Service) error {
		if maxAttempts < 1 {
			return fmt.Errorf("%w: max attempts must be positive", ErrInvalidRequest)
		}
		s.maxAttempts = maxAttempts
		return nil
	}
}

// NewService validates its dependencies and returns a case service.
func NewService(pool db.Beginner, clk clock.Clock, actor audit.Actor, opts ...ServiceOption) (*Service, error) {
	if pool == nil {
		return nil, fmt.Errorf("%w: nil database", ErrInvalidRequest)
	}
	if clk == nil {
		return nil, fmt.Errorf("%w: nil clock", ErrInvalidRequest)
	}
	if !actor.Valid() {
		return nil, fmt.Errorf("%w: invalid audit actor", ErrInvalidRequest)
	}
	s := &Service{db: pool, clock: clk, actor: actor, maxAttempts: DefaultMaxAttempts}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// TransitionRequest is an optimistic-concurrency case status change. The caller
// passes the version it read; a mismatch is ErrStale and changes nothing.
//
// This is the legacy request shape kept for existing callers; Service.Transition
// adapts it to the internal/cases/state authority. EscalationReason is the
// authority's Reason and is only applied when Status is escalated, where it is
// validated free text (1..500 bytes). The lifecycle services pass the canonical
// state.EscalationAttemptsExhausted/MissingSettlementSLA/Manual constants, while
// the agent loop keeps its model/tool-derived escalation reasons.
type TransitionRequest struct {
	CaseID          string
	ExpectedVersion int
	Status          Status
	// EscalationReason is applied when Status is escalated.
	EscalationReason string
	// ResolutionType is applied when Status is resolved.
	ResolutionType string
}

const caseColumns = `id::text, priority, value_minor, currency, status, version,
	attempts, escalation_reason, created_at, leased_by, lease_expires_at,
	resolved_at, resolution_type`

type caseScanner interface {
	Scan(dest ...any) error
}

func scanCase(row caseScanner) (Case, error) {
	var (
		c          Case
		status     string
		escalation *string
		leasedBy   *string
		expires    *time.Time
		resolved   *time.Time
		resolution *string
	)
	if err := row.Scan(&c.ID, &c.Priority, &c.ValueMinor, &c.Currency, &status,
		&c.Version, &c.Attempts, &escalation, &c.CreatedAt, &leasedBy, &expires,
		&resolved, &resolution); err != nil {
		return Case{}, err
	}
	c.Status = Status(status)
	c.EscalationReason = escalation
	c.LeasedBy = leasedBy
	c.LeaseExpiresAt = expires
	c.ResolvedAt = resolved
	c.ResolutionType = resolution
	return c, nil
}

func (s *Service) loadBreakIDs(ctx context.Context, tx pgx.Tx, caseID string) ([]string, error) {
	rows, err := tx.Query(ctx,
		`SELECT break_id::text FROM case_breaks WHERE case_id = $1::uuid ORDER BY break_id`, caseID)
	if err != nil {
		return nil, fmt.Errorf("cases: load case breaks: %w", err)
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("cases: scan case break: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cases: load case breaks: %w", err)
	}
	return ids, nil
}

func (s *Service) getCaseTx(ctx context.Context, tx pgx.Tx, caseID string) (Case, error) {
	c, err := scanCase(tx.QueryRow(ctx,
		`SELECT `+caseColumns+` FROM cases WHERE id = $1::uuid`, caseID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Case{}, ErrCaseNotFound
	}
	if err != nil {
		return Case{}, fmt.Errorf("cases: get case: %w", err)
	}
	ids, err := s.loadBreakIDs(ctx, tx, caseID)
	if err != nil {
		return Case{}, err
	}
	c.BreakIDs = ids
	return c, nil
}

// Get returns one case and its break IDs.
func (s *Service) Get(ctx context.Context, caseID string) (Case, error) {
	if caseID == "" {
		return Case{}, fmt.Errorf("%w: case id is required", ErrInvalidRequest)
	}
	var result Case
	err := db.WithTx(ctx, s.db, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		c, err := s.getCaseTx(ctx, tx, caseID)
		if err != nil {
			return err
		}
		result = c
		return nil
	})
	return result, err
}

// CreateCase creates one open case from the supplied breaks. It rejects an
// empty set and a break that already belongs to a case.
func (s *Service) CreateCase(ctx context.Context, breakIDs []string) (Case, error) {
	ids := uniqueNonEmpty(breakIDs)
	if len(ids) == 0 {
		s.observeFailure(ErrNoBreaks)
		return Case{}, ErrNoBreaks
	}
	var result Case
	err := db.WithTx(ctx, s.db, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		c, err := s.createCaseTx(ctx, tx, ids, "", "")
		if err != nil {
			return err
		}
		result = c
		return nil
	})
	if err != nil {
		s.observeFailure(err)
		return Case{}, err
	}
	s.observeCase(result)
	return result, nil
}

// createCaseTx validates and inserts one case plus its case_breaks membership.
// The caller owns the transaction; the audit entries join it. A non-empty
// preassignedID pins the case UUID; empty keeps the database default.
func (s *Service) createCaseTx(ctx context.Context, tx pgx.Tx, breakIDs []string,
	group, preassignedID string) (Case, error) {
	ids := uniqueNonEmpty(breakIDs)
	if len(ids) == 0 {
		return Case{}, ErrNoBreaks
	}
	now := s.clock.Now().UTC().Truncate(time.Microsecond)

	breaks, err := s.loadBreaksForUpdate(ctx, tx, ids)
	if err != nil {
		return Case{}, err
	}
	if len(breaks) != len(ids) {
		return Case{}, ErrBreakNotFound
	}
	var assigned int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM case_breaks WHERE break_id::text = ANY($1::text[])`, ids).
		Scan(&assigned); err != nil {
		return Case{}, fmt.Errorf("cases: check break assignment: %w", err)
	}
	if assigned > 0 {
		return Case{}, ErrBreakInCase
	}

	currency := breaks[0].Currency
	var value int64
	for _, b := range breaks {
		if b.Status == BreakStatusInCase {
			return Case{}, ErrBreakInCase
		}
		if b.Status != BreakStatusOpen {
			return Case{}, fmt.Errorf("%w: %s is %s", ErrBreakNotOpen, b.ID, b.Status)
		}
		if b.Currency != currency {
			return Case{}, fmt.Errorf("%w: breaks use %s and %s", ErrInvalidRequest, currency, b.Currency)
		}
		amount := absMinor(b.DeltaMinor)
		if value > math.MaxInt64-amount {
			return Case{}, fmt.Errorf("%w: case value overflows int64", ErrInvalidRequest)
		}
		value += amount
	}

	var caseID string
	err = tx.QueryRow(ctx,
		`INSERT INTO cases (id, priority, value_minor, currency, status, version, attempts, created_at)
		 VALUES (COALESCE(NULLIF($1::text, '')::uuid, gen_random_uuid()),
		         $2, $3, $4, 'open', 0, 0, $5) RETURNING id::text`,
		preassignedID, PriorityForValue(value), value, currency, now).Scan(&caseID)
	if err != nil {
		return Case{}, fmt.Errorf("cases: insert case: %w", err)
	}

	for _, b := range breaks {
		if _, err := tx.Exec(ctx,
			`INSERT INTO case_breaks (case_id, break_id, created_at)
			 VALUES ($1::uuid, $2::uuid, $3)`, caseID, b.ID, now); err != nil {
			return Case{}, fmt.Errorf("cases: link break %s: %w", b.ID, err)
		}
	}
	tag, err := tx.Exec(ctx,
		`UPDATE breaks SET status = 'in_case'
		 WHERE id::text = ANY($1::text[]) AND status = 'open'`, ids)
	if err != nil {
		return Case{}, fmt.Errorf("cases: mark breaks in case: %w", err)
	}
	if tag.RowsAffected() != int64(len(breaks)) {
		return Case{}, ErrBreakInCase
	}

	for _, b := range breaks {
		if _, err := audit.Append(ctx, tx, audit.Entry{
			Actor:      s.actor,
			Action:     ActionBreakInCase,
			EntityType: EntityBreak,
			EntityID:   b.ID,
			Before:     map[string]any{"status": string(b.Status)},
			After:      map[string]any{"status": string(BreakStatusInCase), "case_id": caseID},
			Timestamp:  now,
		}); err != nil {
			return Case{}, err
		}
	}
	after := map[string]any{
		"priority":    PriorityForValue(value),
		"value_minor": value,
		"currency":    currency,
		"status":      string(StatusOpen),
		"version":     0,
		"break_ids":   ids,
	}
	if group != "" {
		after["group"] = group
	}
	if _, err := audit.Append(ctx, tx, audit.Entry{
		Actor:      s.actor,
		Action:     ActionCaseCreate,
		EntityType: EntityCase,
		EntityID:   caseID,
		After:      after,
		Timestamp:  now,
	}); err != nil {
		return Case{}, err
	}
	return s.getCaseTx(ctx, tx, caseID)
}

// Transition moves one case to a new status. It is a thin wrapper over the
// internal/cases/state authority: the authority owns the edge table, actor and
// reason rules, the FOR UPDATE + version CAS update, exactly one
// case.transition audit, and the lease/escalation/resolution field rules. This
// wrapper keeps the existing request shape, clock, and typed error contract for
// callers and maps the authority's Snapshot back to Case.
func (s *Service) Transition(ctx context.Context, req TransitionRequest) (Case, error) {
	if req.CaseID == "" {
		err := fmt.Errorf("%w: case id is required", ErrInvalidRequest)
		s.observeFailure(err)
		return Case{}, err
	}
	if req.ExpectedVersion < 0 {
		err := fmt.Errorf("%w: expected version must be non-negative", ErrInvalidRequest)
		s.observeFailure(err)
		return Case{}, err
	}
	if !req.Status.Valid() {
		err := fmt.Errorf("%w: %q", ErrInvalidStatus, req.Status)
		s.observeFailure(err)
		return Case{}, err
	}
	reason := ""
	if req.Status == StatusEscalated {
		reason = req.EscalationReason
	}
	now := s.clock.Now().UTC().Truncate(time.Microsecond)

	var result Case
	err := db.WithTx(ctx, s.db, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := state.Transition(ctx, tx, state.TransitionRequest{
			CaseID:          req.CaseID,
			To:              state.Status(req.Status),
			ExpectedVersion: req.ExpectedVersion,
			Actor:           s.actor.String(),
			Reason:          reason,
			ResolutionType:  req.ResolutionType,
			Now:             now,
		}); err != nil {
			return caseStateError(err)
		}
		c, err := s.getCaseTx(ctx, tx, req.CaseID)
		if err != nil {
			return err
		}
		result = c
		return nil
	})
	if err != nil {
		s.observeFailure(err)
		return Case{}, err
	}
	s.observeCase(result)
	return result, nil
}

// caseStateError adapts authority sentinels to the case service's existing
// typed errors so callers keep using errors.Is with the cases package. The
// authority's detail is preserved in the message. Sentinels without a legacy
// equivalent (illegal edge, actor, reason, resolution, already-in-state,
// terminal) are returned unchanged.
func caseStateError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, state.ErrCaseNotFound):
		return fmt.Errorf("%w: %v", ErrCaseNotFound, err)
	case errors.Is(err, state.ErrStale):
		return fmt.Errorf("%w: %v", ErrStale, err)
	case errors.Is(err, state.ErrInvalidStatus):
		return fmt.Errorf("%w: %v", ErrInvalidStatus, err)
	case errors.Is(err, state.ErrInvalidRequest):
		return fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	default:
		return err
	}
}

func uniqueNonEmpty(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, duplicate := seen[value]; duplicate {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
