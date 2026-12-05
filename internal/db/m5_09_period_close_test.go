//go:build integration

// covers: FIN-56, FIN-57
package db_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

const m509MigrationVersion = 20261204120000

// latestMigrationVersion is the newest embedded goose version. Tests that
// assert "the template is current" use this constant and update it with each
// additive migration; the M5-06 constant stays pinned to that migration so its
// own Up/Down checks keep their meaning.
const latestMigrationVersion = m509MigrationVersion

// TestM509PeriodCloseMigration proves the template applied M5-09 and that
// recon_app can update exactly the three period lifecycle columns and no
// others. The lifecycle UPDATE runs through the real app login, so a missing
// grant fails here instead of in the close service.
func TestM509PeriodCloseMigration(t *testing.T) {
	ctx := context.Background()
	d := testdb.New(t)
	app := openRolePool(t, d, db.RoleApp)

	var count int
	var applied bool
	if err := d.Pool.QueryRow(ctx,
		`SELECT count(*), COALESCE(bool_and(is_applied), false)
		   FROM goose_db_version WHERE version_id = $1`, m509MigrationVersion).
		Scan(&count, &applied); err != nil {
		t.Fatalf("read M5-09 goose version: %v", err)
	}
	if count != 1 || !applied {
		t.Fatalf("M5-09 migration rows/applied = %d/%t, want 1/true", count, applied)
	}

	if _, err := d.Pool.Exec(ctx,
		`INSERT INTO periods (start_date, end_date) VALUES ('2026-05-01', '2026-05-31')`); err != nil {
		t.Fatalf("insert period: %v", err)
	}

	var tableUpdate bool
	if err := d.Pool.QueryRow(ctx,
		`SELECT has_table_privilege($1::name, 'public.periods', 'UPDATE')`,
		db.RoleApp).Scan(&tableUpdate); err != nil {
		t.Fatalf("read app table-level UPDATE on periods: %v", err)
	}
	if tableUpdate {
		t.Fatal("app has table-level UPDATE on periods, want column-level only")
	}
	for _, column := range []string{"status", "closed_at", "closed_by"} {
		var allowed bool
		if err := d.Pool.QueryRow(ctx,
			`SELECT has_column_privilege($1::name, 'public.periods', $2::text, 'UPDATE')`,
			db.RoleApp, column).Scan(&allowed); err != nil {
			t.Fatalf("read app UPDATE on periods.%s: %v", column, err)
		}
		if !allowed {
			t.Errorf("app lacks UPDATE on periods.%s, want granted", column)
		}
	}
	for _, column := range []string{"id", "start_date", "end_date"} {
		var allowed bool
		if err := d.Pool.QueryRow(ctx,
			`SELECT has_column_privilege($1::name, 'public.periods', $2::text, 'UPDATE')`,
			db.RoleApp, column).Scan(&allowed); err != nil {
			t.Fatalf("read app UPDATE on periods.%s: %v", column, err)
		}
		if allowed {
			t.Errorf("app has UPDATE on periods.%s, want denied", column)
		}
	}

	var periodID string
	if err := d.Pool.QueryRow(ctx,
		`SELECT id::text FROM periods WHERE start_date = '2026-05-01' AND end_date = '2026-05-31'`).
		Scan(&periodID); err != nil {
		t.Fatalf("read inserted period: %v", err)
	}
	closedAt := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	if _, err := app.Exec(ctx,
		`UPDATE periods SET status = 'closed', closed_at = $1, closed_by = 'm5-09-test'
		  WHERE id = $2::uuid`, closedAt, periodID); err != nil {
		t.Fatalf("app UPDATE periods lifecycle columns: %v", err)
	}
	var (
		status   string
		closedBy string
	)
	if err := d.Pool.QueryRow(ctx,
		`SELECT status, closed_by FROM periods WHERE id = $1::uuid`, periodID).
		Scan(&status, &closedBy); err != nil {
		t.Fatalf("read updated period: %v", err)
	}
	if status != "closed" || closedBy != "m5-09-test" {
		t.Fatalf("period after app update = %s/%s, want closed/m5-09-test", status, closedBy)
	}

	// The grant is column-scoped: changing the period dates must still be
	// rejected with insufficient_privilege.
	err := app.QueryRow(ctx,
		`UPDATE periods SET start_date = start_date - 1 WHERE id = $1::uuid`, periodID).Scan()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != sqlStateInsufficientPrivilege {
		t.Fatalf("app UPDATE periods.start_date error = %v, want SQLSTATE %s", err, sqlStateInsufficientPrivilege)
	}

	var indexDef string
	if err := d.Pool.QueryRow(ctx,
		`SELECT indexdef FROM pg_indexes
		  WHERE schemaname = 'public' AND indexname = 'audit_log_entity_seq_idx'`).
		Scan(&indexDef); err != nil {
		t.Fatalf("read audit_log_entity_seq_idx: %v", err)
	}
	if indexDef == "" {
		t.Fatal("audit_log_entity_seq_idx is missing")
	}
}
