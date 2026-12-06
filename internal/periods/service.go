package periods

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
)

// Service closes, reopens, and reports on accounting periods. It starts its own
// transactions through DB; Clock supplies every timestamp and the UTC business
// date so close/reopen are replayable under a fake clock.
type Service struct {
	DB     db.Beginner
	Clock  clock.Clock
	Config config.LedgerConfig
}

// NewService constructs a period service. The config is normalized so a
// directly constructed LedgerConfig behaves like one loaded from YAML: blank
// suspense account codes are ignored and an explicit empty list disables
// suspense coverage.
func NewService(database db.Beginner, clk clock.Clock, cfg config.LedgerConfig) *Service {
	return &Service{DB: database, Clock: clk, Config: cfg.Normalized()}
}

// Period is one periods row. StartDate and EndDate are inclusive UTC
// business dates; ClosedAt/ClosedBy are nil while the period is open.
type Period struct {
	ID        string
	StartDate time.Time
	EndDate   time.Time
	Status    string
	ClosedAt  *time.Time
	ClosedBy  *string
}

// Actor is the authenticated caller of Close/Reopen. Type must be "human" and
// Role must be "admin" for either operation; ID becomes audit_log.actor_id.
type Actor struct {
	Type string
	ID   string
	Role string
}

// checkQueryer is the read-only subset of pgx used by the close checks; *pgxpool.Pool
// and pgx.Tx both satisfy it.
type checkQueryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const periodSelectColumns = `id::text, start_date, end_date, status, closed_at, closed_by`

// loadPeriod reads one period without locking it. A missing row is
// ErrPeriodNotFound; the returned Period may be open or closed.
func loadPeriod(ctx context.Context, q checkQueryer, id string) (Period, error) {
	return scanPeriod(ctx, q, id, false)
}

// loadPeriodForUpdate reads one period under SELECT ... FOR UPDATE. The queryer
// must be the caller's transaction for the row lock to span the close/reopen
// transaction.
func loadPeriodForUpdate(ctx context.Context, q checkQueryer, id string) (Period, error) {
	return scanPeriod(ctx, q, id, true)
}

func scanPeriod(ctx context.Context, q checkQueryer, id string, forUpdate bool) (Period, error) {
	if q == nil {
		return Period{}, errors.New("periods: load period requires a queryer")
	}
	query := `SELECT ` + periodSelectColumns + ` FROM periods WHERE id = $1::uuid`
	if forUpdate {
		query += ` FOR UPDATE`
	}

	var (
		period   Period
		closedAt *time.Time
		closedBy *string
	)
	err := q.QueryRow(ctx, query, id).Scan(
		&period.ID, &period.StartDate, &period.EndDate, &period.Status, &closedAt, &closedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return Period{}, fmt.Errorf("%w: %s", ErrPeriodNotFound, id)
	}
	if err != nil {
		return Period{}, fmt.Errorf("periods: load period %s: %w", id, err)
	}
	period.StartDate = period.StartDate.UTC()
	period.EndDate = period.EndDate.UTC()
	if closedAt != nil {
		utc := closedAt.UTC()
		period.ClosedAt = &utc
	}
	period.ClosedBy = closedBy
	return period, nil
}

// ensureEnded enforces the close gate: the period's inclusive end_date must be
// at or before the injected clock's UTC today. All date comparisons are
// date-only so a timestamp late in the UTC day still counts as that date.
func (s *Service) ensureEnded(period Period) error {
	if s == nil || s.Clock == nil {
		return errors.New("periods: service requires a clock")
	}
	today := s.Clock.Now().UTC().Format(dateLayout)
	endDate := period.EndDate.UTC().Format(dateLayout)
	if today < endDate {
		return fmt.Errorf("%w: period %s ends %s, today is %s",
			ErrPeriodNotEnded, period.ID, endDate, today)
	}
	return nil
}
