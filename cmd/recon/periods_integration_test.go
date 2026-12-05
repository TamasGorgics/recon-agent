//go:build integration

package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

// covers: FIN-56, FIN-57
func TestPeriodsCLIListAndReportAgainstDatabase(t *testing.T) {
	d := testdb.New(t)
	t.Setenv("CONFIG_FILE", "")
	t.Setenv("DATABASE_URL", d.DSN)
	t.Setenv("DATABASE_APP_URL", d.DSNFor(db.RoleApp))

	ctx := context.Background()
	var periodID string
	if err := d.Pool.QueryRow(ctx,
		`INSERT INTO periods (start_date, end_date, status)
		 VALUES ('2026-07-01'::date, '2026-07-31'::date, 'open')
		 RETURNING id::text`).Scan(&periodID); err != nil {
		t.Fatalf("insert period: %v", err)
	}

	var out, errOut bytes.Buffer
	if err := runPeriodsTo(ctx, []string{"list", "--limit", "10"}, &out, &errOut); err != nil {
		t.Fatalf("recon periods list: %v", err)
	}
	for _, want := range []string{periodID, "2026-07-01", "2026-07-31", "open"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("list output is missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	errOut.Reset()
	if err := runPeriodsTo(ctx, []string{"report", "--id", periodID, "--format", "csv"}, &out, &errOut); err != nil {
		t.Fatalf("recon periods report csv: %v", err)
	}
	if !strings.HasPrefix(out.String(), "section,scope_id,") {
		t.Fatalf("report stdout does not begin with the CSV header:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	err := runPeriodsTo(ctx,
		[]string{"report", "--id", "00000000-0000-4000-8000-000000000000", "--format", "csv"},
		&out, &errOut)
	if err == nil {
		t.Fatal("unknown period id exited success")
	}
	if exitCode(err) == 0 {
		t.Fatalf("unknown period id exit code = 0 (err %v)", err)
	}
	if !strings.Contains(err.Error(), "period not found") {
		t.Fatalf("unknown period error = %q, want a clear period-not-found message", err)
	}
}
