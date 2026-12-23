//go:build integration

// covers: FIN-60, FIN-61, FIN-62

package db_test

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
	"github.com/TamasGorgics/recon-agent/migrations"
)

const (
	m606MigrationVersion = 20261222120000
	m606PreviousVersion  = 20261204120000
)

func m606ColumnPrivilege(t *testing.T, d *testdb.DB, role, table, column, privilege string) bool {
	t.Helper()
	var allowed bool
	if err := d.Pool.QueryRow(context.Background(),
		`SELECT has_column_privilege($1::name, 'public.' || $2::text, $3::text, $4::text)`,
		role, table, column, privilege).Scan(&allowed); err != nil {
		t.Fatalf("read %s %s on %s.%s: %v", role, privilege, table, column, err)
	}
	return allowed
}

func m606TablePrivilege(t *testing.T, d *testdb.DB, role, table, privilege string) bool {
	t.Helper()
	var allowed bool
	if err := d.Pool.QueryRow(context.Background(),
		`SELECT has_table_privilege($1::name, 'public.' || $2::text, $3::text)`,
		role, table, privilege).Scan(&allowed); err != nil {
		t.Fatalf("read %s %s on %s: %v", role, privilege, table, err)
	}
	return allowed
}

type m606Fixture struct {
	caseID       string
	runID        string
	toolCallID   string
	llmCallID    string
	batchID      string
	externalID   string
	proposalID   string
	ledgerTxnID  string
	seedAuditSeq int64
}

func m606Time() time.Time {
	return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
}

func m606SeedTargets(t *testing.T, ctx context.Context, app *pgxpool.Pool) m606Fixture {
	t.Helper()
	f := m606Fixture{}
	ts := m606Time()

	if err := app.QueryRow(ctx,
		`INSERT INTO cases (priority, value_minor, currency, status,
		                    escalation_reason, created_at, resolved_at, resolution_type)
		 VALUES (0, 250, 'USD', 'resolved', 'm606 escalation memo', $1, $1, 'write_off')
		 RETURNING id::text`, ts).Scan(&f.caseID); err != nil {
		t.Fatalf("seed case: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at, trace_id)
		 VALUES ($1::uuid, 'scripted', 'prompt-v1', $2, '0123456789abcdef0123456789abcdef')
		 RETURNING id::text`, f.caseID, ts).Scan(&f.runID); err != nil {
		t.Fatalf("seed agent run: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO tool_calls
		     (agent_run_id, seq, tool_name, args, result, result_hash,
		      result_canonical_hash, error, started_at, duration_ms)
		 VALUES ($1::uuid, 1, 'get_case', '{"memo":"synthetic memo"}'::jsonb,
		         '{"out":"synthetic output"}'::jsonb, 'tool-result-hash',
		         'tool-canonical-hash', 'synthetic tool error', $2, 7)
		 RETURNING id::text`, f.runID, ts).Scan(&f.toolCallID); err != nil {
		t.Fatalf("seed tool call: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO llm_calls
		     (agent_run_id, seq, model, request_hash, response, usage, started_at, duration_ms)
		 VALUES ($1::uuid, 1, 'scripted', 'request-hash',
		         '{"text":"synthetic response"}'::jsonb,
		         '{"input_tokens":12,"output_tokens":3}'::jsonb, $2, 9)
		 RETURNING id::text`, f.runID, ts).Scan(&f.llmCallID); err != nil {
		t.Fatalf("seed llm call: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO settlement_batches
		     (source, declared_total_minor, currency, file_hash, declared_row_count)
		 VALUES ('m606_bank', 100, 'USD', 'm606-file-hash', 1)
		 RETURNING id::text`).Scan(&f.batchID); err != nil {
		t.Fatalf("seed settlement batch: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO external_records
		     (source, source_record_id, kind, amount_minor, currency, fee_minor,
		      occurred_at, value_date, batch_id, raw, raw_hash)
		 VALUES ('m606_bank', 'm606-rec-1', 'charge', 100, 'USD', 0,
		         $1, '2026-01-15', $2::uuid, '{"memo":"synthetic raw"}'::jsonb,
		         'raw-hash')
		 RETURNING id::text`, ts, f.batchID).Scan(&f.externalID); err != nil {
		t.Fatalf("seed external record: %v", err)
	}

	return f
}

func m606SeedLedgerAndProposal(t *testing.T, ctx context.Context, d *testdb.DB, f *m606Fixture) {
	t.Helper()

	if err := db.WithTx(ctx, d.Pool, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		var clearingID, revenueID, periodID string
		if err := tx.QueryRow(ctx,
			`INSERT INTO accounts (code, name, type, currency, status)
			 VALUES ('m606_clearing_usd', 'M606 Clearing USD', 'asset', 'USD', 'active')
			 RETURNING id::text`).Scan(&clearingID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO accounts (code, name, type, currency, status)
			 VALUES ('m606_revenue_usd', 'M606 Revenue USD', 'revenue', 'USD', 'active')
			 RETURNING id::text`).Scan(&revenueID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`SELECT id::text FROM periods WHERE status = 'open' ORDER BY start_date LIMIT 1`).
			Scan(&periodID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO ledger_txns
			     (value_date, kind, idempotency_key, request_hash, description, period_id)
			 VALUES ('2026-09-01', 'charge', 'm606-ledger-key', 'm606-ledger-request-hash',
			         'm606 synthetic ledger', $1::uuid)
			 RETURNING id::text`, periodID).Scan(&f.ledgerTxnID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO ledger_entries (txn_id, account_id, direction, amount_minor, currency)
			 VALUES ($1::uuid, $2::uuid, 'debit', 5000, 'USD')`,
			f.ledgerTxnID, clearingID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO ledger_entries (txn_id, account_id, direction, amount_minor, currency)
			 VALUES ($1::uuid, $2::uuid, 'credit', 5000, 'USD')`,
			f.ledgerTxnID, revenueID)
		return err
	}); err != nil {
		t.Fatalf("seed ledger: %v", err)
	}

	if err := d.Pool.QueryRow(ctx,
		`INSERT INTO proposals
		     (case_id, agent_run_id, type, payload, rationale, confidence,
		      status, state_hash, idempotency_key, created_at)
		 VALUES ($1::uuid, $2::uuid, 'link', '{"note":"keep"}'::jsonb,
		         'proposal preserve', 0.5000, 'proposed', 'proposal-state-hash',
		         'm606-proposal-key', $3)
		 RETURNING id::text`, f.caseID, f.runID, m606Time().Add(-time.Hour)).
		Scan(&f.proposalID); err != nil {
		t.Fatalf("seed proposal: %v", err)
	}
}

func m606SeedAuditRow(t *testing.T, ctx context.Context, app *pgxpool.Pool, f *m606Fixture) {
	t.Helper()
	actor, err := audit.SystemActor("m606")
	if err != nil {
		t.Fatalf("system actor: %v", err)
	}
	err = db.WithTx(ctx, app, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		rec, err := audit.Append(ctx, tx, audit.Entry{
			Actor:      actor,
			Action:     "test.seed",
			EntityType: "seed",
			EntityID:   "m606-seed",
			After:      map[string]any{"note": "safe"},
			Timestamp:  m606Time().Add(-time.Hour),
		})
		if err != nil {
			return err
		}
		f.seedAuditSeq = rec.Seq
		return nil
	})
	if err != nil {
		t.Fatalf("seed audit row: %v", err)
	}
}

func m606AppSeedAll(t *testing.T, ctx context.Context, d *testdb.DB, app *pgxpool.Pool) m606Fixture {
	t.Helper()
	f := m606SeedTargets(t, ctx, app)
	m606SeedLedgerAndProposal(t, ctx, d, &f)
	m606SeedAuditRow(t, ctx, app, &f)
	return f
}

// TestM606RetentionGrantsMigration proves Design 4: recon_app receives only
// the five column-scoped UPDATE grants (tool_calls.args/result/error,
// llm_calls.response, external_records.raw), all other columns stay denied,
// DELETE stays denied on all four tables, and ledger/audit/proposal rows remain
// unwritable through the app role (with triggers as the owner backstop).
func TestM606RetentionGrantsMigration(t *testing.T) {
	ctx := context.Background()
	d := testdb.New(t)
	app := openRolePool(t, d, db.RoleApp)

	var applied bool
	if err := d.Pool.QueryRow(ctx,
		`SELECT is_applied FROM goose_db_version WHERE version_id = $1`,
		m606MigrationVersion).Scan(&applied); err != nil {
		t.Fatalf("read M6-06 goose version: %v", err)
	}
	if !applied {
		t.Fatal("M6-06 retention grants migration is not applied")
	}

	granted := map[string][]string{
		"tool_calls":       {"args", "result", "error"},
		"llm_calls":        {"response"},
		"external_records": {"raw"},
	}
	denied := map[string][]string{
		"tool_calls": {
			"id", "agent_run_id", "seq", "tool_name", "result_hash",
			"result_canonical_hash", "started_at", "duration_ms", "injection_flags",
		},
		"llm_calls": {
			"id", "agent_run_id", "seq", "model", "request_hash", "usage",
			"started_at", "duration_ms",
		},
		"external_records": {
			"id", "source", "source_record_id", "kind", "amount_minor", "currency",
			"fee_minor", "occurred_at", "settled_at", "value_date", "batch_id",
			"raw_hash",
		},
	}
	for table, columns := range granted {
		for _, column := range columns {
			if !m606ColumnPrivilege(t, d, db.RoleApp, table, column, "UPDATE") {
				t.Errorf("recon_app lacks UPDATE on %s.%s, want granted", table, column)
			}
		}
	}
	for table, columns := range denied {
		for _, column := range columns {
			if m606ColumnPrivilege(t, d, db.RoleApp, table, column, "UPDATE") {
				t.Errorf("recon_app has UPDATE on %s.%s, want denied", table, column)
			}
		}
	}

	for _, table := range []string{"tool_calls", "llm_calls", "external_records"} {
		if !m606TablePrivilege(t, d, db.RoleApp, table, "SELECT") ||
			!m606TablePrivilege(t, d, db.RoleApp, table, "INSERT") {
			t.Errorf("recon_app lacks SELECT/INSERT on %s", table)
		}
		if m606TablePrivilege(t, d, db.RoleApp, table, "UPDATE") {
			t.Errorf("recon_app has table-level UPDATE on %s, want column-only", table)
		}
		if m606TablePrivilege(t, d, db.RoleApp, table, "DELETE") {
			t.Errorf("recon_app has DELETE on %s, want denied", table)
		}
	}
	for _, privilege := range []string{"SELECT", "INSERT", "UPDATE"} {
		if !m606TablePrivilege(t, d, db.RoleApp, "cases", privilege) {
			t.Errorf("recon_app lost existing %s on cases", privilege)
		}
	}
	if m606TablePrivilege(t, d, db.RoleApp, "cases", "DELETE") {
		t.Error("recon_app has DELETE on cases, want denied")
	}

	for _, role := range []string{db.RoleExecutor, db.RoleAgentRO, db.RoleAuditRO} {
		for table, columns := range granted {
			if m606TablePrivilege(t, d, role, table, "UPDATE") {
				t.Errorf("%s has table-level UPDATE on %s, want none", role, table)
			}
			if m606TablePrivilege(t, d, role, table, "DELETE") {
				t.Errorf("%s has DELETE on %s, want none", role, table)
			}
			for _, column := range columns {
				if m606ColumnPrivilege(t, d, role, table, column, "UPDATE") {
					t.Errorf("%s has UPDATE on %s.%s, want none", role, table, column)
				}
			}
		}
	}
	for _, table := range []string{"ledger_txns", "ledger_entries", "audit_log", "audit_chain_head", "approvals"} {
		if m606TablePrivilege(t, d, db.RoleApp, table, "UPDATE") {
			t.Errorf("recon_app has UPDATE on %s, want denied", table)
		}
		if m606TablePrivilege(t, d, db.RoleApp, table, "DELETE") {
			t.Errorf("recon_app has DELETE on %s, want denied", table)
		}
	}

	f := m606AppSeedAll(t, ctx, d, app)

	allowed := []struct {
		name    string
		sql     string
		args    []any
		columns []string
	}{
		{
			name: "tool_calls.args",
			sql:  `UPDATE tool_calls SET args = '{"redacted":true}'::jsonb WHERE id = $1::uuid`,
			args: []any{f.toolCallID},
		},
		{
			name: "tool_calls.result",
			sql:  `UPDATE tool_calls SET result = '{"redacted":true}'::jsonb WHERE id = $1::uuid`,
			args: []any{f.toolCallID},
		},
		{
			name: "tool_calls.error",
			sql:  `UPDATE tool_calls SET error = '[REDACTED]' WHERE id = $1::uuid`,
			args: []any{f.toolCallID},
		},
		{
			name: "llm_calls.response",
			sql:  `UPDATE llm_calls SET response = '{"redacted":true}'::jsonb WHERE id = $1::uuid`,
			args: []any{f.llmCallID},
		},
		{
			name: "external_records.raw",
			sql:  `UPDATE external_records SET raw = '{"redacted":true}'::jsonb WHERE id = $1::uuid`,
			args: []any{f.externalID},
		},
		{
			name: "cases.escalation_reason",
			sql:  `UPDATE cases SET escalation_reason = '[REDACTED]' WHERE id = $1::uuid`,
			args: []any{f.caseID},
		},
	}
	for _, tc := range allowed {
		t.Run("allowed/"+tc.name, func(t *testing.T) {
			tag, err := app.Exec(ctx, tc.sql, tc.args...)
			if err != nil {
				t.Fatalf("recon_app UPDATE %s: %v", tc.name, err)
			}
			if tag.RowsAffected() != 1 {
				t.Fatalf("recon_app UPDATE %s affected %d rows, want 1", tc.name, tag.RowsAffected())
			}
		})
	}

	deniedUpdates := []struct {
		name string
		sql  string
		args []any
	}{
		{"tool_calls.result_hash", `UPDATE tool_calls SET result_hash = result_hash WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"tool_calls.result_canonical_hash", `UPDATE tool_calls SET result_canonical_hash = result_canonical_hash WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"tool_calls.tool_name", `UPDATE tool_calls SET tool_name = tool_name WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"tool_calls.agent_run_id", `UPDATE tool_calls SET agent_run_id = agent_run_id WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"tool_calls.seq", `UPDATE tool_calls SET seq = seq WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"tool_calls.started_at", `UPDATE tool_calls SET started_at = started_at WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"tool_calls.duration_ms", `UPDATE tool_calls SET duration_ms = duration_ms WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"llm_calls.request_hash", `UPDATE llm_calls SET request_hash = request_hash WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"llm_calls.usage", `UPDATE llm_calls SET usage = usage WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"llm_calls.model", `UPDATE llm_calls SET model = model WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"llm_calls.agent_run_id", `UPDATE llm_calls SET agent_run_id = agent_run_id WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"llm_calls.seq", `UPDATE llm_calls SET seq = seq WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"llm_calls.started_at", `UPDATE llm_calls SET started_at = started_at WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"llm_calls.duration_ms", `UPDATE llm_calls SET duration_ms = duration_ms WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"external_records.raw_hash", `UPDATE external_records SET raw_hash = raw_hash WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.source_record_id", `UPDATE external_records SET source_record_id = source_record_id WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.source", `UPDATE external_records SET source = source WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.kind", `UPDATE external_records SET kind = kind WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.amount_minor", `UPDATE external_records SET amount_minor = amount_minor WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.currency", `UPDATE external_records SET currency = currency WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.fee_minor", `UPDATE external_records SET fee_minor = fee_minor WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.occurred_at", `UPDATE external_records SET occurred_at = occurred_at WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.settled_at", `UPDATE external_records SET settled_at = settled_at WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.value_date", `UPDATE external_records SET value_date = value_date WHERE id = $1::uuid`, []any{f.externalID}},
		{"external_records.batch_id", `UPDATE external_records SET batch_id = batch_id WHERE id = $1::uuid`, []any{f.externalID}},
	}
	for _, tc := range deniedUpdates {
		t.Run("denied/"+tc.name, func(t *testing.T) {
			_, err := app.Exec(ctx, tc.sql, tc.args...)
			pgErr := requirePgError(t, err, sqlStateInsufficientPrivilege)
			if !strings.Contains(strings.ToLower(pgErr.Message), "permission denied") {
				t.Fatalf("%s error = %q, want permission denied", tc.name, pgErr.Message)
			}
		})
	}

	deniedDeletes := []struct {
		name string
		sql  string
		args []any
	}{
		{"cases", `DELETE FROM cases WHERE id = $1::uuid`, []any{f.caseID}},
		{"tool_calls", `DELETE FROM tool_calls WHERE id = $1::uuid`, []any{f.toolCallID}},
		{"llm_calls", `DELETE FROM llm_calls WHERE id = $1::uuid`, []any{f.llmCallID}},
		{"external_records", `DELETE FROM external_records WHERE id = $1::uuid`, []any{f.externalID}},
	}
	for _, tc := range deniedDeletes {
		t.Run("delete/"+tc.name, func(t *testing.T) {
			_, err := app.Exec(ctx, tc.sql, tc.args...)
			requirePgError(t, err, sqlStateInsufficientPrivilege)
		})
	}

	ledgerDenied := []struct {
		name string
		sql  string
		args []any
	}{
		{"update ledger_txns", `UPDATE ledger_txns SET description = description WHERE id = $1::uuid`, []any{f.ledgerTxnID}},
		{"delete ledger_txns", `DELETE FROM ledger_txns WHERE id = $1::uuid`, []any{f.ledgerTxnID}},
		{"update ledger_entries", `UPDATE ledger_entries SET amount_minor = amount_minor WHERE txn_id = $1::uuid`, []any{f.ledgerTxnID}},
		{"delete ledger_entries", `DELETE FROM ledger_entries WHERE txn_id = $1::uuid`, []any{f.ledgerTxnID}},
	}
	for _, tc := range ledgerDenied {
		t.Run("ledger/"+tc.name, func(t *testing.T) {
			_, err := app.Exec(ctx, tc.sql, tc.args...)
			requirePgError(t, err, sqlStateInsufficientPrivilege)
		})
	}

	auditDenied := []struct {
		name string
		sql  string
		args []any
	}{
		{"update audit_log", `UPDATE audit_log SET action = 'tampered' WHERE seq = $1`, []any{f.seedAuditSeq}},
		{"delete audit_log", `DELETE FROM audit_log WHERE seq = $1`, []any{f.seedAuditSeq}},
		{"update audit_chain_head", `UPDATE audit_chain_head SET row_hash = row_hash WHERE seq = $1`, []any{f.seedAuditSeq}},
		{"delete audit_chain_head", `DELETE FROM audit_chain_head WHERE seq = $1`, []any{f.seedAuditSeq}},
		{"truncate audit_log", `TRUNCATE audit_log`, nil},
		{"truncate audit_chain_head", `TRUNCATE audit_chain_head`, nil},
	}
	for _, tc := range auditDenied {
		t.Run("audit/"+tc.name, func(t *testing.T) {
			_, err := app.Exec(ctx, tc.sql, tc.args...)
			requirePgError(t, err, sqlStateInsufficientPrivilege)
		})
	}

	proposalDenied := []struct {
		name string
		sql  string
		args []any
	}{
		{"update proposals.payload", `UPDATE proposals SET payload = payload WHERE id = $1::uuid`, []any{f.proposalID}},
		{"update proposals.rationale", `UPDATE proposals SET rationale = rationale WHERE id = $1::uuid`, []any{f.proposalID}},
		{"delete proposals", `DELETE FROM proposals WHERE id = $1::uuid`, []any{f.proposalID}},
	}
	for _, tc := range proposalDenied {
		t.Run("proposal/"+tc.name, func(t *testing.T) {
			_, err := app.Exec(ctx, tc.sql, tc.args...)
			requirePgError(t, err, sqlStateInsufficientPrivilege)
		})
	}

	// Owner-level trigger backstop: even the maintenance role cannot rewrite
	// ledger or audit rows (FIN-11/FIN-31).
	ownerDenied := []struct {
		name string
		sql  string
		args []any
	}{
		{"update ledger_txns", `UPDATE ledger_txns SET description = 'tampered' WHERE id = $1::uuid`, []any{f.ledgerTxnID}},
		{"delete ledger_txns", `DELETE FROM ledger_txns WHERE id = $1::uuid`, []any{f.ledgerTxnID}},
		{"update audit_log", `UPDATE audit_log SET action = 'tampered' WHERE seq = $1`, []any{f.seedAuditSeq}},
		{"delete audit_log", `DELETE FROM audit_log WHERE seq = $1`, []any{f.seedAuditSeq}},
		{"update audit_chain_head", `UPDATE audit_chain_head SET row_hash = row_hash WHERE seq = $1`, []any{f.seedAuditSeq}},
		{"delete audit_chain_head", `DELETE FROM audit_chain_head WHERE seq = $1`, []any{f.seedAuditSeq}},
	}
	for _, tc := range ownerDenied {
		t.Run("trigger/"+tc.name, func(t *testing.T) {
			_, err := d.Pool.Exec(ctx, tc.sql, tc.args...)
			requirePgError(t, err, sqlStateRestrictViolation)
		})
	}

	var exists bool
	if err := app.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM cases WHERE id = $1::uuid AND escalation_reason = '[REDACTED]')`,
		f.caseID).Scan(&exists); err != nil {
		t.Fatalf("read updated case: %v", err)
	}
	if !exists {
		t.Fatal("app UPDATE cases.escalation_reason did not persist")
	}
}

func m606ColumnGrants(t *testing.T, d *testdb.DB, role string) []string {
	t.Helper()
	rows, err := d.Pool.Query(context.Background(),
		`SELECT table_name || '.' || column_name || ':' || privilege_type
		   FROM information_schema.role_column_grants
		  WHERE grantee = $1 AND table_schema = 'public'
		  ORDER BY 1`, role)
	if err != nil {
		t.Fatalf("read column grants for %s: %v", role, err)
	}
	defer rows.Close()
	var grants []string
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			t.Fatalf("scan column grant: %v", err)
		}
		grants = append(grants, grant)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate column grants: %v", err)
	}
	return grants
}

func m606TableGrants(t *testing.T, d *testdb.DB, role string) []string {
	t.Helper()
	rows, err := d.Pool.Query(context.Background(),
		`SELECT table_name || ':' || privilege_type
		   FROM information_schema.role_table_grants
		  WHERE grantee = $1 AND table_schema = 'public'
		  ORDER BY 1`, role)
	if err != nil {
		t.Fatalf("read table grants for %s: %v", role, err)
	}
	defer rows.Close()
	var grants []string
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			t.Fatalf("scan table grant: %v", err)
		}
		grants = append(grants, grant)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate table grants: %v", err)
	}
	return grants
}

func m606WithoutGrants(all, remove []string) []string {
	out := make([]string, 0, len(all))
	for _, entry := range all {
		if slices.Contains(remove, entry) {
			continue
		}
		out = append(out, entry)
	}
	return out
}

// TestM606RetentionGrantsMigrationDownUp proves the Down migration revokes
// exactly the five column grants without touching any other grant or row and
// that Up re-applies cleanly on an isolated clone.
func TestM606RetentionGrantsMigrationDownUp(t *testing.T) {
	ctx := context.Background()
	d := testdb.New(t)
	app := openRolePool(t, d, db.RoleApp)

	var version int64
	if err := d.Pool.QueryRow(ctx,
		`SELECT COALESCE(max(version_id), 0) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatalf("read goose version: %v", err)
	}
	if version != m606MigrationVersion {
		t.Fatalf("goose version = %d, want %d", version, m606MigrationVersion)
	}

	columnBefore := m606ColumnGrants(t, d, db.RoleApp)
	tableBefore := m606TableGrants(t, d, db.RoleApp)

	f := m606SeedTargets(t, ctx, app)
	var beforeResult, beforeError, beforeHash string
	if err := app.QueryRow(ctx,
		`SELECT result::text, error, result_hash FROM tool_calls WHERE id = $1::uuid`,
		f.toolCallID).Scan(&beforeResult, &beforeError, &beforeHash); err != nil {
		t.Fatalf("read seeded tool call: %v", err)
	}
	if _, err := app.Exec(ctx,
		`UPDATE tool_calls SET args = '{"before":"down"}'::jsonb WHERE id = $1::uuid`,
		f.toolCallID); err != nil {
		t.Fatalf("app UPDATE before Down: %v", err)
	}

	sqlDB, err := sql.Open("pgx", d.DSN)
	if err != nil {
		t.Fatalf("open scratch database: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("configure goose: %v", err)
	}

	if err := goose.DownContext(ctx, sqlDB, "."); err != nil {
		t.Fatalf("apply M6-06 Down: %v", err)
	}
	if err := d.Pool.QueryRow(ctx,
		`SELECT COALESCE(max(version_id), 0) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatalf("read version after Down: %v", err)
	}
	if version != m606PreviousVersion {
		t.Fatalf("version after Down = %d, want %d", version, m606PreviousVersion)
	}

	removed := []string{
		"tool_calls.args:UPDATE",
		"tool_calls.result:UPDATE",
		"tool_calls.error:UPDATE",
		"llm_calls.response:UPDATE",
		"external_records.raw:UPDATE",
	}
	if got, want := m606ColumnGrants(t, d, db.RoleApp), m606WithoutGrants(columnBefore, removed); !slices.Equal(got, want) {
		t.Fatalf("column grants after Down differ from before minus M6-06:\n got %v\nwant %v", got, want)
	}
	if got := m606TableGrants(t, d, db.RoleApp); !slices.Equal(got, tableBefore) {
		t.Fatalf("table grants changed by M6-06 Down:\n got %v\nwant %v", got, tableBefore)
	}
	for table, columns := range map[string][]string{
		"tool_calls":       {"args", "result", "error"},
		"llm_calls":        {"response"},
		"external_records": {"raw"},
	} {
		for _, column := range columns {
			if m606ColumnPrivilege(t, d, db.RoleApp, table, column, "UPDATE") {
				t.Errorf("recon_app still has UPDATE on %s.%s after Down", table, column)
			}
		}
	}
	if !m606TablePrivilege(t, d, db.RoleApp, "tool_calls", "SELECT") ||
		!m606TablePrivilege(t, d, db.RoleApp, "tool_calls", "INSERT") {
		t.Error("Down revoked existing tool_calls SELECT/INSERT")
	}
	if !m606TablePrivilege(t, d, db.RoleApp, "cases", "UPDATE") {
		t.Error("Down revoked existing cases UPDATE")
	}

	var afterResult, afterError, afterHash, afterArgsBefore string
	if err := app.QueryRow(ctx,
		`SELECT result::text, error, result_hash, args->>'before' FROM tool_calls WHERE id = $1::uuid`,
		f.toolCallID).Scan(&afterResult, &afterError, &afterHash, &afterArgsBefore); err != nil {
		t.Fatalf("read tool call after Down: %v", err)
	}
	if afterResult != beforeResult || afterError != beforeError || afterHash != beforeHash {
		t.Fatalf("M6-06 Down modified row data: result/hash changed")
	}
	if afterArgsBefore != "down" {
		t.Fatalf("args.before after Down = %q, want down", afterArgsBefore)
	}
	if _, err := app.Exec(ctx, `UPDATE tool_calls SET args = args WHERE id = $1::uuid`, f.toolCallID); err == nil {
		t.Fatal("app UPDATE tool_calls.args succeeded after Down, want permission denied")
	} else {
		requirePgError(t, err, sqlStateInsufficientPrivilege)
	}
	if _, err := app.Exec(ctx,
		`UPDATE cases SET escalation_reason = escalation_reason WHERE id = $1::uuid`, f.caseID); err != nil {
		t.Fatalf("existing cases UPDATE lost after Down: %v", err)
	}

	if err := goose.UpContext(ctx, sqlDB, "."); err != nil {
		t.Fatalf("re-apply M6-06 Up: %v", err)
	}
	if err := d.Pool.QueryRow(ctx,
		`SELECT COALESCE(max(version_id), 0) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatalf("read version after re-Up: %v", err)
	}
	if version != m606MigrationVersion {
		t.Fatalf("version after re-Up = %d, want %d", version, m606MigrationVersion)
	}
	if got := m606ColumnGrants(t, d, db.RoleApp); !slices.Equal(got, columnBefore) {
		t.Fatalf("column grants after re-Up differ from before:\n got %v\nwant %v", got, columnBefore)
	}
	if got := m606TableGrants(t, d, db.RoleApp); !slices.Equal(got, tableBefore) {
		t.Fatalf("table grants after re-Up differ from before:\n got %v\nwant %v", got, tableBefore)
	}
	for _, update := range []string{
		`UPDATE tool_calls SET args = '{"after":"up"}'::jsonb WHERE id = $1::uuid`,
		`UPDATE tool_calls SET result = '{"after":"up"}'::jsonb WHERE id = $1::uuid`,
		`UPDATE tool_calls SET error = '[REDACTED]' WHERE id = $1::uuid`,
	} {
		if _, err := app.Exec(ctx, update, f.toolCallID); err != nil {
			t.Fatalf("app UPDATE tool_calls after re-Up: %v", err)
		}
	}
	if _, err := app.Exec(ctx,
		`UPDATE llm_calls SET response = '{"after":"up"}'::jsonb WHERE id = $1::uuid`,
		f.llmCallID); err != nil {
		t.Fatalf("app UPDATE llm_calls.response after re-Up: %v", err)
	}
	if _, err := app.Exec(ctx,
		`UPDATE external_records SET raw = '{"after":"up"}'::jsonb WHERE id = $1::uuid`,
		f.externalID); err != nil {
		t.Fatalf("app UPDATE external_records.raw after re-Up: %v", err)
	}
	var exists bool
	if err := app.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM tool_calls WHERE id = $1::uuid AND args = '{"after":"up"}'::jsonb)`,
		f.toolCallID).Scan(&exists); err != nil {
		t.Fatalf("read tool call after re-Up: %v", err)
	}
	if !exists {
		t.Fatal("row data was not preserved through Down/Up")
	}
}
