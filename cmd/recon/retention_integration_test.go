//go:build integration

// covers: FIN-60, FIN-61, FIN-62

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/retention"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

const (
	retentionCLINow = "2026-12-22T12:00:00Z"

	// retentionCLILockKey mirrors internal/retention's unexported
	// retentionLockKey ("reconret" in ASCII) so the CLI lock-busy test can hold
	// the same single-flight advisory lock on a separate connection.
	retentionCLILockKey int64 = 0x7265636f6e726574

	retentionCLITraceID = "0123456789abcdef0123456789abcdef"

	retentionCLIOldCaseReason    = "customer alice@example.test PAN 4242 4242 4242 4242 IBAN NL91ABNA0417164300"
	retentionCLIRecentCaseReason = "recent bob@example.test"
	retentionCLIOpenCaseReason   = "open carol@example.test"

	retentionCLIOldToolArgs           = `{"memo":"wire to alice@example.test","customer":{"email":"alice@example.test","pan":"4242424242424242","iban":"NL91ABNA0417164300"},"amount_minor":12345,"ok":true,"note":null,"items":["synthetic PAN 4242 4242 4242 4242",42,{"code":"psp_clearing_usd","nested":["memo text"]}]}`
	retentionCLIOldToolArgsRedacted   = `{"memo":"[REDACTED]","customer":{"email":"[REDACTED]","pan":"[REDACTED]","iban":"[REDACTED]"},"amount_minor":12345,"ok":true,"note":null,"items":["[REDACTED]",42,{"code":"[REDACTED]","nested":["[REDACTED]"]}]}`
	retentionCLIOldToolResult         = `{"data":{"memo":"synthetic output alice@example.test"},"count":7,"ok":false,"truncated":null}`
	retentionCLIOldToolResultRedacted = `{"data":{"memo":"[REDACTED]"},"count":7,"ok":false,"truncated":null}`
	retentionCLIOldToolError          = "synthetic tool error alice@example.test"
	retentionCLIRecentToolArgs        = `{"memo":"recent bob@example.test","count":1}`
	retentionCLIRecentToolResult      = `{"text":"recent output"}`
	retentionCLIRecentToolError       = "recent tool error bob@example.test"

	retentionCLIOldLLMResponse         = `{"text":"synthetic response alice@example.test","tool_calls":[{"name":"get_case","arguments":"memo 4242 4242 4242 4242"}],"stop_reason":"end_turn","n":5,"ok":true,"x":null}`
	retentionCLIOldLLMResponseRedacted = `{"text":"[REDACTED]","tool_calls":[{"name":"[REDACTED]","arguments":"[REDACTED]"}],"stop_reason":"[REDACTED]","n":5,"ok":true,"x":null}`
	retentionCLIRecentLLMResponse      = `{"text":"recent bob@example.test"}`
	retentionCLIOldLLMUsage            = `{"input_tokens":123,"output_tokens":45}`
	retentionCLIRecentLLMUsage         = `{"input_tokens":1}`

	retentionCLIOldExtRaw         = `{"memo":"wire to alice@example.test","account":"NL91ABNA0417164300","pan":"4242424242424242","amount_minor":5000,"nested":{"ok":true,"note":null,"tags":["synthetic",42]}}`
	retentionCLIOldExtRawRedacted = `{"memo":"[REDACTED]","account":"[REDACTED]","pan":"[REDACTED]","amount_minor":5000,"nested":{"ok":true,"note":null,"tags":["[REDACTED]",42]}}`
	retentionCLIRecentExtRaw      = `{"memo":"recent bob@example.test"}`
)

func retentionCLINowTime() time.Time {
	return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
}

// newRetentionCLIDB clones the migration template and points the CLI's
// config.Load at the clone's ephemeral app login. The maintenance DSN is set
// only for tests that need owner-side setup; the CLI itself never uses it.
func newRetentionCLIDB(t *testing.T) *testdb.DB {
	t.Helper()
	d := testdb.New(t)
	t.Setenv("CONFIG_FILE", "")
	t.Setenv("DATABASE_URL", d.DSN)
	t.Setenv("DATABASE_APP_URL", d.DSNFor(db.RoleApp))
	t.Setenv("DATABASE_AGENT_URL", d.DSNFor(db.RoleAgentRO))
	t.Setenv("POLICY_FILE", "")
	return d
}

func openRetentionCLIAppPool(t *testing.T, d *testdb.DB) *pgxpool.Pool {
	t.Helper()
	rp, err := db.OpenRole(context.Background(), db.RoleApp, d.DSNFor(db.RoleApp))
	if err != nil {
		t.Fatalf("open recon_app pool: %v", err)
	}
	t.Cleanup(rp.Close)
	return rp.Pool
}

// runRetentionCLI invokes `recon retention` through the command dispatcher and
// returns stdout.
func runRetentionCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := runRetentionTo(context.Background(), append([]string{"run"}, args...), &out)
	return out.String(), err
}

func decodeRetentionCLIReport(t *testing.T, out string) retention.Report {
	t.Helper()
	var report retention.Report
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &report); err != nil {
		t.Fatalf("decode retention report JSON: %v\n%s", err, out)
	}
	return report
}

type retentionCLITableWant struct {
	table               string
	cutoff              string
	eligible, redacted  int
	batches, tombstones int
}

func retentionCLICutoff(now time.Time, days int) string {
	return now.Add(-time.Duration(days) * 24 * time.Hour).UTC().Format(time.RFC3339)
}

func requireRetentionCLITables(t *testing.T, report retention.Report, want []retentionCLITableWant) {
	t.Helper()
	if len(report.Tables) != len(want) {
		t.Fatalf("tables length = %d, want %d: %+v", len(report.Tables), len(want), report.Tables)
	}
	for i, w := range want {
		got := report.Tables[i]
		if got.Table != w.table || got.Cutoff != w.cutoff ||
			got.EligibleRows != w.eligible || got.RedactedRows != w.redacted ||
			got.Batches != w.batches || len(got.Tombstones) != w.tombstones {
			t.Fatalf("table %d = %+v (tombstones %d), want %+v",
				i, got, len(got.Tombstones), w)
		}
	}
}

func requireRetentionCLINoNullArrays(t *testing.T, out string) {
	t.Helper()
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &raw); err != nil {
		t.Fatalf("decode report JSON: %v\n%s", err, out)
	}
	for _, key := range []string{"tables", "tombstones"} {
		value := strings.TrimSpace(string(raw[key]))
		if value == "" || value == "null" {
			t.Fatalf("report JSON %q is %q, want an array:\n%s", key, value, out)
		}
		if !strings.HasPrefix(value, "[") {
			t.Fatalf("report JSON %q is %q, want an array:\n%s", key, value, out)
		}
	}
	var tables []map[string]json.RawMessage
	if err := json.Unmarshal(raw["tables"], &tables); err != nil {
		t.Fatalf("decode report tables: %v", err)
	}
	for i, table := range tables {
		value := strings.TrimSpace(string(table["tombstones"]))
		if value != "[]" && !strings.HasPrefix(value, "[") {
			t.Fatalf("table %d tombstones = %q, want an array", i, value)
		}
	}
}

type retentionCLIFixture struct {
	oldCase    string
	recentCase string
	openCase   string

	hostRun string

	oldTool    string
	recentTool string
	oldLLM     string
	recentLLM  string
	batchID    string
	oldExt     string
	recentExt  string

	seededAuditSeq int64
}

func seedRetentionCLIFixture(t *testing.T, ctx context.Context,
	app *pgxpool.Pool) retentionCLIFixture {
	t.Helper()
	now := retentionCLINowTime()
	cfg := config.DefaultRetentionConfig()
	f := retentionCLIFixture{}

	casesCutoff := now.Add(-time.Duration(cfg.CasesDays) * 24 * time.Hour)
	callsCutoff := now.Add(-time.Duration(cfg.ToolCallsDays) * 24 * time.Hour)
	extCutoff := now.Add(-time.Duration(cfg.ExternalRecordsDays) * 24 * time.Hour)
	oldCreated := now.Add(-200 * 24 * time.Hour)

	// cases: one old resolved row to redact, one recent resolved row and one old
	// open row that must stay untouched.
	if err := app.QueryRow(ctx,
		`INSERT INTO cases (priority, value_minor, currency, status, escalation_reason,
		                    created_at, resolved_at, resolution_type)
		 VALUES (0, 4200, 'USD', 'resolved', $1, $2, $3, 'write_off')
		 RETURNING id::text`,
		retentionCLIOldCaseReason, oldCreated, casesCutoff.Add(-time.Second)).
		Scan(&f.oldCase); err != nil {
		t.Fatalf("seed old case: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO cases (priority, value_minor, currency, status, escalation_reason,
		                    created_at, resolved_at, resolution_type)
		 VALUES (0, 4200, 'USD', 'resolved', $1, $2, $3, 'duplicate')
		 RETURNING id::text`,
		retentionCLIRecentCaseReason, now.Add(-24*time.Hour), now.Add(-12*time.Hour)).
		Scan(&f.recentCase); err != nil {
		t.Fatalf("seed recent case: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO cases (priority, value_minor, currency, status, escalation_reason,
		                    created_at, resolved_at, resolution_type)
		 VALUES (0, 4200, 'USD', 'open', $1, $2, NULL, NULL)
		 RETURNING id::text`,
		retentionCLIOpenCaseReason, oldCreated).
		Scan(&f.openCase); err != nil {
		t.Fatalf("seed open case: %v", err)
	}

	if err := app.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at, trace_id)
		 VALUES ($1::uuid, 'scripted', 'prompt-v1', $2, $3)
		 RETURNING id::text`,
		f.openCase, oldCreated, retentionCLITraceID).Scan(&f.hostRun); err != nil {
		t.Fatalf("seed agent run: %v", err)
	}

	// tool_calls: one old row with synthetic PII/PAN/IBAN and hashes, one recent
	// row that must stay untouched.
	if err := app.QueryRow(ctx,
		`INSERT INTO tool_calls
		     (agent_run_id, seq, tool_name, args, result, result_hash,
		      result_canonical_hash, error, started_at, duration_ms)
		 VALUES ($1::uuid, 1, 'get_case', $2::jsonb, $3::jsonb, 'result-hash-old',
		         'canonical-hash-old', $4, $5, 7)
		 RETURNING id::text`,
		f.hostRun, retentionCLIOldToolArgs, retentionCLIOldToolResult,
		retentionCLIOldToolError, callsCutoff.Add(-time.Second)).Scan(&f.oldTool); err != nil {
		t.Fatalf("seed old tool call: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO tool_calls
		     (agent_run_id, seq, tool_name, args, result, result_hash,
		      result_canonical_hash, error, started_at, duration_ms)
		 VALUES ($1::uuid, 2, 'get_case', $2::jsonb, $3::jsonb, 'result-hash-recent',
		         'canonical-hash-recent', $4, $5, 7)
		 RETURNING id::text`,
		f.hostRun, retentionCLIRecentToolArgs, retentionCLIRecentToolResult,
		retentionCLIRecentToolError, now.Add(-time.Hour)).Scan(&f.recentTool); err != nil {
		t.Fatalf("seed recent tool call: %v", err)
	}

	// llm_calls: one old response and one recent response.
	if err := app.QueryRow(ctx,
		`INSERT INTO llm_calls
		     (agent_run_id, seq, model, request_hash, response, usage, started_at, duration_ms)
		 VALUES ($1::uuid, 1, 'scripted', 'request-hash-old', $2::jsonb, $3::jsonb, $4, 9)
		 RETURNING id::text`,
		f.hostRun, retentionCLIOldLLMResponse, retentionCLIOldLLMUsage,
		callsCutoff.Add(-time.Second)).Scan(&f.oldLLM); err != nil {
		t.Fatalf("seed old llm call: %v", err)
	}
	if err := app.QueryRow(ctx,
		`INSERT INTO llm_calls
		     (agent_run_id, seq, model, request_hash, response, usage, started_at, duration_ms)
		 VALUES ($1::uuid, 2, 'scripted', 'request-hash-recent', $2::jsonb, $3::jsonb, $4, 9)
		 RETURNING id::text`,
		f.hostRun, retentionCLIRecentLLMResponse, retentionCLIRecentLLMUsage,
		now.Add(-time.Hour)).Scan(&f.recentLLM); err != nil {
		t.Fatalf("seed recent llm call: %v", err)
	}

	// external_records: one old raw payload and one recent payload.
	if err := app.QueryRow(ctx,
		`INSERT INTO settlement_batches
		     (source, declared_total_minor, currency, file_hash, declared_row_count)
		 VALUES ('m606_cli_bank', 100000, 'USD', 'm606-cli-batch-file-hash', 2)
		 RETURNING id::text`).Scan(&f.batchID); err != nil {
		t.Fatalf("seed settlement batch: %v", err)
	}
	seedExt := func(recordID string, occurredAt time.Time, raw, rawHash string) string {
		t.Helper()
		var id string
		if err := app.QueryRow(ctx,
			`INSERT INTO external_records
			     (source, source_record_id, kind, amount_minor, currency, fee_minor,
			      occurred_at, settled_at, value_date, batch_id, raw, raw_hash)
			 VALUES ('m606_cli_bank', $1, 'charge', 5000, 'USD', 25, $2, $2, '2026-09-01',
			         $3::uuid, $4::jsonb, $5)
			 RETURNING id::text`,
			recordID, occurredAt, f.batchID, raw, rawHash).Scan(&id); err != nil {
			t.Fatalf("seed external record %s: %v", recordID, err)
		}
		return id
	}
	f.oldExt = seedExt("m606-cli-rec-old", extCutoff.Add(-time.Second),
		retentionCLIOldExtRaw, "raw-hash-old")
	f.recentExt = seedExt("m606-cli-rec-recent", now.Add(-time.Hour),
		retentionCLIRecentExtRaw, "raw-hash-recent")

	// Seed one baseline audit row through the app role so the retention
	// tombstones must advance the chain head from a non-empty baseline.
	actor, err := audit.SystemActor("seed")
	if err != nil {
		t.Fatalf("seed actor: %v", err)
	}
	err = db.WithTx(ctx, app, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		rec, err := audit.Append(ctx, tx, audit.Entry{
			Actor:      actor,
			Action:     "test.seed",
			EntityType: "seed",
			EntityID:   "m606-cli-seed",
			After:      map[string]any{"note": "safe"},
			Timestamp:  now.Add(-time.Hour),
		})
		if err != nil {
			return err
		}
		f.seededAuditSeq = rec.Seq
		return nil
	})
	if err != nil {
		t.Fatalf("seed audit row: %v", err)
	}
	return f
}

func retentionCLIOldTokens() []string {
	return []string{
		"alice@example.test", "4242424242424242", "4242 4242 4242 4242",
		"NL91ABNA0417164300",
	}
}

func retentionCLIAllTokens() []string {
	return append(retentionCLIOldTokens(), "bob@example.test", "carol@example.test")
}

func requireRetentionCLINoTokens(t *testing.T, what, text string, tokens []string) {
	t.Helper()
	for _, token := range tokens {
		if strings.Contains(text, token) {
			t.Fatalf("%s contains forbidden seeded PII/PAN token %q", what, token)
		}
	}
}

func retentionCLICollectStrings(t *testing.T, ctx context.Context,
	pool *pgxpool.Pool, query string, args ...any) []string {
	t.Helper()
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan %q: %v", query, err)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate %q: %v", query, err)
	}
	return out
}

// retentionCLISnapshot serializes every target row, agent run, audit row and
// chain-head row the CLI could touch. Dry-run/no-op/error paths must leave it
// byte-identical.
func retentionCLISnapshot(t *testing.T, ctx context.Context, pool *pgxpool.Pool) string {
	t.Helper()
	queries := []string{
		`SELECT id::text || '|' || status || '|' || COALESCE(escalation_reason, '<null>') || '|' ||
		        COALESCE(resolved_at::text, '<null>') || '|' || COALESCE(resolution_type, '<null>')
		   FROM cases ORDER BY id`,
		`SELECT id::text || '|' || args::text || '|' || result::text || '|' ||
		        COALESCE(error, '<null>') || '|' || result_hash || '|' ||
		        COALESCE(result_canonical_hash, '<null>')
		   FROM tool_calls ORDER BY id`,
		`SELECT id::text || '|' || response::text || '|' || request_hash || '|' || usage::text
		   FROM llm_calls ORDER BY id`,
		`SELECT id::text || '|' || raw::text || '|' || raw_hash
		   FROM external_records ORDER BY id`,
		`SELECT id::text || '|' || model || '|' || prompt_version || '|' || COALESCE(trace_id, '<null>')
		   FROM agent_runs ORDER BY id`,
		`SELECT seq::text || '|' || actor_type || '|' || actor_id || '|' || action || '|' ||
		        entity_type || '|' || entity_id || '|' || COALESCE(before::text, '<null>') || '|' ||
		        COALESCE(after::text, '<null>') || '|' || COALESCE(trace_id, '<null>')
		   FROM audit_log ORDER BY seq`,
		`SELECT seq::text || '|' || encode(row_hash, 'hex')
		   FROM audit_chain_head ORDER BY seq`,
	}
	var b strings.Builder
	for _, query := range queries {
		b.WriteString("## ")
		b.WriteString(query)
		b.WriteString("\n")
		for _, line := range retentionCLICollectStrings(t, ctx, pool, query) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

func retentionCLIQueryString(t *testing.T, ctx context.Context,
	pool *pgxpool.Pool, query string, args ...any) string {
	t.Helper()
	var value string
	if err := pool.QueryRow(ctx, query, args...).Scan(&value); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return value
}

func retentionCLIQueryNullable(t *testing.T, ctx context.Context,
	pool *pgxpool.Pool, query string, args ...any) *string {
	t.Helper()
	var value *string
	if err := pool.QueryRow(ctx, query, args...).Scan(&value); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return value
}

func retentionCLIQueryInt64(t *testing.T, ctx context.Context,
	pool *pgxpool.Pool, query string, args ...any) int64 {
	t.Helper()
	var value int64
	if err := pool.QueryRow(ctx, query, args...).Scan(&value); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return value
}

func retentionCLIDecodeJSON(t *testing.T, what, raw string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		t.Fatalf("%s is not valid JSON: %v (%s)", what, err, raw)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("%s has trailing JSON: %s", what, raw)
	}
	return value
}

func requireRetentionCLIJSONEqual(t *testing.T, what, gotRaw, wantRaw string) {
	t.Helper()
	got := retentionCLIDecodeJSON(t, what, gotRaw)
	want := retentionCLIDecodeJSON(t, what+" (expected)", wantRaw)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %s\nwant %s", what, gotRaw, wantRaw)
	}
}

func retentionCLIAuditHead(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int64 {
	t.Helper()
	return retentionCLIQueryInt64(t, ctx, pool,
		`SELECT COALESCE(max(seq), 0) FROM audit_chain_head`)
}

func retentionCLIAuditRowCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int64 {
	t.Helper()
	return retentionCLIQueryInt64(t, ctx, pool, `SELECT count(*) FROM audit_log`)
}

type retentionCLITombstoneRow struct {
	seq                                              int64
	id                                               string
	actorType, actorID, action, entityType, entityID string
	before, after, traceID                           string
}

func retentionCLILoadTombstones(t *testing.T, ctx context.Context,
	pool *pgxpool.Pool, afterSeq int64) []retentionCLITombstoneRow {
	t.Helper()
	rows, err := pool.Query(ctx,
		`SELECT seq, id::text, actor_type, actor_id, action, entity_type, entity_id,
		        COALESCE(before::text, '<null>'), COALESCE(after::text, '<null>'),
		        COALESCE(trace_id, '<null>')
		   FROM audit_log
		  WHERE seq > $1
		  ORDER BY seq`, afterSeq)
	if err != nil {
		t.Fatalf("load audit rows: %v", err)
	}
	defer rows.Close()
	var out []retentionCLITombstoneRow
	for rows.Next() {
		var row retentionCLITombstoneRow
		if err := rows.Scan(&row.seq, &row.id, &row.actorType, &row.actorID,
			&row.action, &row.entityType, &row.entityID,
			&row.before, &row.after, &row.traceID); err != nil {
			t.Fatalf("scan audit row: %v", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate audit rows: %v", err)
	}
	return out
}

type retentionCLITombstoneAfter struct {
	Table        string                 `json:"table"`
	Cutoff       string                 `json:"cutoff"`
	ConfigHash   string                 `json:"config_hash"`
	RowsRedacted int                    `json:"rows_redacted"`
	Batch        int                    `json:"batch"`
	Config       config.RetentionConfig `json:"config"`
}

func requireRetentionCLITombstones(t *testing.T, report retention.Report,
	rows []retentionCLITombstoneRow, tables []retentionCLITableWant,
	cfg config.RetentionConfig, forbidden []string) {
	t.Helper()
	if len(rows) != len(tables) {
		t.Fatalf("tombstone rows = %d, want %d", len(rows), len(tables))
	}
	runID := ""
	for i, row := range rows {
		want := tables[i]
		if row.actorType != "system" || row.actorID != "retention" ||
			row.action != "retention.redact" || row.entityType != want.table {
			t.Fatalf("tombstone %d = %+v, want system:retention retention.redact on %s",
				i, row, want.table)
		}
		if row.entityID == "" {
			t.Fatalf("tombstone %d has an empty run id", i)
		}
		if runID == "" {
			runID = row.entityID
		} else if row.entityID != runID {
			t.Fatalf("tombstone %d run id = %q, want %q", i, row.entityID, runID)
		}
		if row.before != "<null>" {
			t.Fatalf("tombstone %d before = %s, want null", i, row.before)
		}
		if row.traceID != "<null>" {
			t.Fatalf("tombstone %d trace_id = %s, want null", i, row.traceID)
		}

		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(row.after), &raw); err != nil {
			t.Fatalf("tombstone %d after is not JSON: %v (%s)", i, err, row.after)
		}
		retentionCLIRequireKeys(t, "tombstone after", raw,
			"table", "cutoff", "config_hash", "rows_redacted", "batch", "config")
		var after retentionCLITombstoneAfter
		if err := json.Unmarshal([]byte(row.after), &after); err != nil {
			t.Fatalf("tombstone %d after decode: %v", i, err)
		}
		if after.Table != want.table || after.Cutoff != want.cutoff ||
			after.ConfigHash != cfg.Hash() || after.RowsRedacted != want.redacted ||
			after.Batch != 1 || after.Config != cfg {
			t.Fatalf("tombstone %d after = %+v, want table %s cutoff %s hash %s rows %d batch 1 config %+v",
				i, after, want.table, want.cutoff, cfg.Hash(), want.redacted, cfg)
		}
		requireRetentionCLINoTokens(t, "tombstone after JSON", row.after, forbidden)

		if i >= len(report.Tables) || len(report.Tables[i].Tombstones) != 1 {
			t.Fatalf("report table %d tombstones = %+v, want one", i, report.Tables)
		}
		ref := report.Tables[i].Tombstones[0]
		if ref.Seq != row.seq || ref.ID != row.id {
			t.Fatalf("report table %d tombstone = %+v, want seq %d id %s",
				i, ref, row.seq, row.id)
		}
		if i >= len(report.Tombstones) {
			t.Fatalf("report top-level tombstones too short: %+v", report.Tombstones)
		}
		top := report.Tombstones[i]
		if top.Table != want.table || top.Seq != row.seq || top.ID != row.id {
			t.Fatalf("report top-level tombstone %d = %+v, want table %s seq %d id %s",
				i, top, want.table, row.seq, row.id)
		}
	}
}

func retentionCLIRequireKeys(t *testing.T, what string, raw map[string]json.RawMessage, want ...string) {
	t.Helper()
	if len(raw) != len(want) {
		t.Fatalf("%s has %d keys, want %d (%v)", what, len(raw), len(want), want)
	}
	for _, key := range want {
		if _, ok := raw[key]; !ok {
			t.Fatalf("%s is missing key %q", what, key)
		}
	}
}

func retentionCLIVerifyAuditCLI(t *testing.T, ctx context.Context,
	app *pgxpool.Pool, wantHead int64, forbidden []string) {
	t.Helper()
	out, err := func() (string, error) {
		var buf bytes.Buffer
		err := runAuditTo(ctx, []string{"verify", "--json"}, &buf)
		return buf.String(), err
	}()
	if err != nil {
		t.Fatalf("recon audit verify --json after retention: %v", err)
	}
	if code := exitCode(err); code != 0 {
		t.Fatalf("audit verify exit code = %d, want 0", code)
	}
	requireRetentionCLINoTokens(t, "audit verify output", out, forbidden)
	var result auditVerifyJSON
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &result); err != nil {
		t.Fatalf("decode audit verify JSON: %v\n%s", err, out)
	}
	if result.From != 1 || result.HeadSeq != wantHead ||
		result.Checked != int(wantHead) || len(result.Findings) != 0 {
		t.Fatalf("audit verify result = %+v, want OK from 1 head/checked %d", result, wantHead)
	}

	report, err := audit.Verify(ctx, app, 1)
	if err != nil {
		t.Fatalf("audit.Verify after retention: %v", err)
	}
	if !report.OK() || report.HeadSeq != wantHead || report.Checked != int(wantHead) {
		t.Fatalf("audit.Verify = %+v, want OK head/checked %d", report, wantHead)
	}
}

// TestRetentionCLIDryRunRealAuditVerifyAndIdempotentSecondRun proves the CLI
// contract end to end through recon_app: dry-run leaves the database and audit
// chain untouched; the real run reports schema_version 1 counts/policy/tables/
// tombstones and redacts aged rows across all four tables while recent/open rows
// and hashes/usage stay unchanged; recon audit verify exits 0 with the chain
// head advanced by the tombstones; a second run at the same --now is a no-op.
func TestRetentionCLIDryRunRealAuditVerifyAndIdempotentSecondRun(t *testing.T) {
	ctx := context.Background()
	d := newRetentionCLIDB(t)
	app := openRetentionCLIAppPool(t, d)
	f := seedRetentionCLIFixture(t, ctx, app)
	now := retentionCLINowTime()
	cfg := config.DefaultRetentionConfig()
	forbidden := retentionCLIAllTokens()

	beforeSnapshot := retentionCLISnapshot(t, ctx, app)
	headBefore := retentionCLIAuditHead(t, ctx, app)
	if headBefore != f.seededAuditSeq || headBefore != 1 {
		t.Fatalf("baseline audit head = %d, want seeded seq 1 (%d)", headBefore, f.seededAuditSeq)
	}
	if count := retentionCLIAuditRowCount(t, ctx, app); count != 1 {
		t.Fatalf("baseline audit rows = %d, want 1", count)
	}
	beforeVerify, err := audit.Verify(ctx, app, 1)
	if err != nil || !beforeVerify.OK() || beforeVerify.HeadSeq != 1 {
		t.Fatalf("audit.Verify before retention = %+v, %v; want OK head 1", beforeVerify, err)
	}

	wantTables := []retentionCLITableWant{
		{"cases", retentionCLICutoff(now, cfg.CasesDays), 1, 1, 1, 1},
		{"tool_calls", retentionCLICutoff(now, cfg.ToolCallsDays), 1, 1, 1, 1},
		{"llm_calls", retentionCLICutoff(now, cfg.LLMCallsDays), 1, 1, 1, 1},
		{"external_records", retentionCLICutoff(now, cfg.ExternalRecordsDays), 1, 1, 1, 1},
	}

	// 1. Dry-run first: same selection/counting, no writes, no tombstones.
	out, err := runRetentionCLI(t, "--now", retentionCLINow, "--dry-run", "--json")
	if err != nil {
		t.Fatalf("retention run --dry-run --json: %v", err)
	}
	if code := exitCode(err); code != 0 {
		t.Fatalf("dry-run exit code = %d, want 0", code)
	}
	if strings.Count(strings.TrimSpace(out), "\n") != 0 {
		t.Fatalf("--json output is not one JSON object: %q", out)
	}
	requireRetentionCLINoNullArrays(t, out)
	requireRetentionCLINoTokens(t, "dry-run JSON output", out, forbidden)
	dry := decodeRetentionCLIReport(t, out)
	if dry.SchemaVersion != retention.SchemaVersion || dry.Now != retentionCLINow ||
		!dry.DryRun || dry.ConfigHash != cfg.Hash() || dry.Policy != cfg ||
		dry.TotalRedactedRows != 4 || len(dry.Tombstones) != 0 {
		t.Fatalf("dry-run report header = %+v", dry)
	}
	dryTables := append([]retentionCLITableWant(nil), wantTables...)
	for i := range dryTables {
		dryTables[i].tombstones = 0
	}
	requireRetentionCLITables(t, dry, dryTables)
	if got := retentionCLISnapshot(t, ctx, app); got != beforeSnapshot {
		t.Fatalf("dry-run changed the database:\nbefore:\n%s\nafter:\n%s", beforeSnapshot, got)
	}
	if head := retentionCLIAuditHead(t, ctx, app); head != headBefore {
		t.Fatalf("dry-run changed audit head = %d, want %d", head, headBefore)
	}

	// 2. Real run: counts, tombstones, JSON output, and redactions.
	out, err = runRetentionCLI(t, "--now", retentionCLINow, "--json")
	if err != nil {
		t.Fatalf("retention run --json: %v", err)
	}
	if code := exitCode(err); code != 0 {
		t.Fatalf("real run exit code = %d, want 0", code)
	}
	if strings.Count(strings.TrimSpace(out), "\n") != 0 {
		t.Fatalf("--json output is not one JSON object: %q", out)
	}
	requireRetentionCLINoNullArrays(t, out)
	requireRetentionCLINoTokens(t, "real-run JSON output", out, forbidden)
	report := decodeRetentionCLIReport(t, out)
	if report.SchemaVersion != retention.SchemaVersion || report.Now != retentionCLINow ||
		report.DryRun || report.ConfigHash != cfg.Hash() || report.Policy != cfg ||
		report.TotalRedactedRows != 4 || len(report.Tombstones) != 4 {
		t.Fatalf("real-run report header = %+v", report)
	}
	requireRetentionCLITables(t, report, wantTables)

	headAfter := retentionCLIAuditHead(t, ctx, app)
	if headAfter != headBefore+4 {
		t.Fatalf("audit head after retention = %d, want %d", headAfter, headBefore+4)
	}
	if count := retentionCLIAuditRowCount(t, ctx, app); count != headBefore+4 {
		t.Fatalf("audit_log rows after retention = %d, want %d", count, headBefore+4)
	}
	tombstones := retentionCLILoadTombstones(t, ctx, app, headBefore)
	requireRetentionCLITombstones(t, report, tombstones, wantTables, cfg, forbidden)
	retentionCLIVerifyAuditCLI(t, ctx, app, headAfter, forbidden)

	// Aged rows are redacted; recent and open rows, hashes and usage are untouched.
	gotOldReason := retentionCLIQueryNullable(t, ctx, app,
		`SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.oldCase)
	if gotOldReason == nil || *gotOldReason != retention.RedactedMarker {
		t.Fatalf("old case escalation_reason = %v, want %q", gotOldReason, retention.RedactedMarker)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.recentCase); got != retentionCLIRecentCaseReason {
		t.Fatalf("recent case escalation_reason = %q, want %q", got, retentionCLIRecentCaseReason)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.openCase); got != retentionCLIOpenCaseReason {
		t.Fatalf("open case escalation_reason = %q, want %q", got, retentionCLIOpenCaseReason)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT resolution_type FROM cases WHERE id = $1::uuid`, f.oldCase); got != "write_off" {
		t.Fatalf("old case resolution_type = %q, want write_off", got)
	}

	oldArgs := retentionCLIQueryString(t, ctx, app,
		`SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.oldTool)
	requireRetentionCLIJSONEqual(t, "old tool args", oldArgs, retentionCLIOldToolArgsRedacted)
	requireRetentionCLINoTokens(t, "old tool args", oldArgs, forbidden)
	oldResult := retentionCLIQueryString(t, ctx, app,
		`SELECT result::text FROM tool_calls WHERE id = $1::uuid`, f.oldTool)
	requireRetentionCLIJSONEqual(t, "old tool result", oldResult, retentionCLIOldToolResultRedacted)
	requireRetentionCLINoTokens(t, "old tool result", oldResult, forbidden)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT error FROM tool_calls WHERE id = $1::uuid`, f.oldTool); got != retention.RedactedMarker {
		t.Fatalf("old tool error = %q, want %q", got, retention.RedactedMarker)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT result_hash FROM tool_calls WHERE id = $1::uuid`, f.oldTool); got != "result-hash-old" {
		t.Fatalf("old tool result_hash = %q, want result-hash-old", got)
	}
	if got := retentionCLIQueryNullable(t, ctx, app,
		`SELECT result_canonical_hash FROM tool_calls WHERE id = $1::uuid`, f.oldTool); got == nil || *got != "canonical-hash-old" {
		t.Fatalf("old tool result_canonical_hash = %v, want canonical-hash-old", got)
	}
	recentArgs := retentionCLIQueryString(t, ctx, app,
		`SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.recentTool)
	requireRetentionCLIJSONEqual(t, "recent tool args", recentArgs, retentionCLIRecentToolArgs)
	recentResult := retentionCLIQueryString(t, ctx, app,
		`SELECT result::text FROM tool_calls WHERE id = $1::uuid`, f.recentTool)
	requireRetentionCLIJSONEqual(t, "recent tool result", recentResult, retentionCLIRecentToolResult)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT error FROM tool_calls WHERE id = $1::uuid`, f.recentTool); got != retentionCLIRecentToolError {
		t.Fatalf("recent tool error = %q, want %q", got, retentionCLIRecentToolError)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT result_hash FROM tool_calls WHERE id = $1::uuid`, f.recentTool); got != "result-hash-recent" {
		t.Fatalf("recent tool result_hash = %q, want result-hash-recent", got)
	}
	if got := retentionCLIQueryNullable(t, ctx, app,
		`SELECT result_canonical_hash FROM tool_calls WHERE id = $1::uuid`, f.recentTool); got == nil || *got != "canonical-hash-recent" {
		t.Fatalf("recent tool result_canonical_hash = %v, want canonical-hash-recent", got)
	}

	oldResponse := retentionCLIQueryString(t, ctx, app,
		`SELECT response::text FROM llm_calls WHERE id = $1::uuid`, f.oldLLM)
	requireRetentionCLIJSONEqual(t, "old llm response", oldResponse, retentionCLIOldLLMResponseRedacted)
	requireRetentionCLINoTokens(t, "old llm response", oldResponse, forbidden)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT request_hash FROM llm_calls WHERE id = $1::uuid`, f.oldLLM); got != "request-hash-old" {
		t.Fatalf("old llm request_hash = %q, want request-hash-old", got)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT usage::text FROM llm_calls WHERE id = $1::uuid`, f.oldLLM); got != retentionCLIOldLLMUsage &&
		strings.ReplaceAll(got, " ", "") != retentionCLIOldLLMUsage {
		t.Fatalf("old llm usage = %q, want %s", got, retentionCLIOldLLMUsage)
	}
	recentResponse := retentionCLIQueryString(t, ctx, app,
		`SELECT response::text FROM llm_calls WHERE id = $1::uuid`, f.recentLLM)
	requireRetentionCLIJSONEqual(t, "recent llm response", recentResponse, retentionCLIRecentLLMResponse)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT request_hash FROM llm_calls WHERE id = $1::uuid`, f.recentLLM); got != "request-hash-recent" {
		t.Fatalf("recent llm request_hash = %q, want request-hash-recent", got)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT usage::text FROM llm_calls WHERE id = $1::uuid`, f.recentLLM); got != retentionCLIRecentLLMUsage &&
		strings.ReplaceAll(got, " ", "") != retentionCLIRecentLLMUsage {
		t.Fatalf("recent llm usage = %q, want %s", got, retentionCLIRecentLLMUsage)
	}

	oldRaw := retentionCLIQueryString(t, ctx, app,
		`SELECT raw::text FROM external_records WHERE id = $1::uuid`, f.oldExt)
	requireRetentionCLIJSONEqual(t, "old external raw", oldRaw, retentionCLIOldExtRawRedacted)
	requireRetentionCLINoTokens(t, "old external raw", oldRaw, forbidden)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT raw_hash FROM external_records WHERE id = $1::uuid`, f.oldExt); got != "raw-hash-old" {
		t.Fatalf("old external raw_hash = %q, want raw-hash-old", got)
	}
	recentRaw := retentionCLIQueryString(t, ctx, app,
		`SELECT raw::text FROM external_records WHERE id = $1::uuid`, f.recentExt)
	requireRetentionCLIJSONEqual(t, "recent external raw", recentRaw, retentionCLIRecentExtRaw)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT raw_hash FROM external_records WHERE id = $1::uuid`, f.recentExt); got != "raw-hash-recent" {
		t.Fatalf("recent external raw_hash = %q, want raw-hash-recent", got)
	}

	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT trace_id FROM agent_runs WHERE id = $1::uuid`, f.hostRun); got != retentionCLITraceID {
		t.Fatalf("agent run trace_id = %q, want %q", got, retentionCLITraceID)
	}

	afterRealSnapshot := retentionCLISnapshot(t, ctx, app)

	// 3. Second run at the same --now: selects the rows again but changes 0
	// and appends no tombstone.
	out, err = runRetentionCLI(t, "--now", retentionCLINow, "--json")
	if err != nil {
		t.Fatalf("second retention run --json: %v", err)
	}
	if code := exitCode(err); code != 0 {
		t.Fatalf("second run exit code = %d, want 0", code)
	}
	requireRetentionCLINoNullArrays(t, out)
	requireRetentionCLINoTokens(t, "second-run JSON output", out, forbidden)
	second := decodeRetentionCLIReport(t, out)
	if second.DryRun || second.TotalRedactedRows != 0 || len(second.Tombstones) != 0 ||
		second.ConfigHash != cfg.Hash() || second.Policy != cfg {
		t.Fatalf("second-run report header = %+v", second)
	}
	secondTables := append([]retentionCLITableWant(nil), wantTables...)
	for i := range secondTables {
		secondTables[i].redacted = 0
		secondTables[i].tombstones = 0
	}
	requireRetentionCLITables(t, second, secondTables)
	if got := retentionCLISnapshot(t, ctx, app); got != afterRealSnapshot {
		t.Fatalf("second run changed the database:\nbefore:\n%s\nafter:\n%s", afterRealSnapshot, got)
	}
	if head := retentionCLIAuditHead(t, ctx, app); head != headAfter {
		t.Fatalf("second run changed audit head = %d, want %d", head, headAfter)
	}
	if count := retentionCLIAuditRowCount(t, ctx, app); count != headAfter {
		t.Fatalf("second run changed audit rows = %d, want %d", count, headAfter)
	}
	retentionCLIVerifyAuditCLI(t, ctx, app, headAfter, forbidden)

	// Human output is a summary line plus per-table count lines with no PII.
	out, err = runRetentionCLI(t, "--now", retentionCLINow, "--dry-run")
	if err != nil {
		t.Fatalf("human dry-run after retention: %v", err)
	}
	if !strings.HasPrefix(out, "retention run: OK dry_run=true ") {
		t.Fatalf("human output missing summary line: %q", out)
	}
	for _, want := range []string{
		"  cases cutoff=" + retentionCLICutoff(now, cfg.CasesDays) + " eligible=1 redacted=0 batches=1 tombstones=0\n",
		"  tool_calls cutoff=" + retentionCLICutoff(now, cfg.ToolCallsDays) + " eligible=1 redacted=0 batches=1 tombstones=0\n",
		"  llm_calls cutoff=" + retentionCLICutoff(now, cfg.LLMCallsDays) + " eligible=1 redacted=0 batches=1 tombstones=0\n",
		"  external_records cutoff=" + retentionCLICutoff(now, cfg.ExternalRecordsDays) + " eligible=1 redacted=0 batches=1 tombstones=0\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("human output missing table line %q:\n%s", want, out)
		}
	}
	requireRetentionCLINoTokens(t, "human dry-run output", out, forbidden)
}

// TestRetentionCLIUsageErrorsLockBusyAndEmptyNoOp proves exit 2 for missing
// AppURL/bad --now/bad --batch-size/unknown flags and the retention advisory
// lock being busy, with no database changes; after releasing the lock an empty
// database run exits 0 as a no-op and applies a --batch-size override to the
// effective policy and config hash.
func TestRetentionCLIUsageErrorsLockBusyAndEmptyNoOp(t *testing.T) {
	ctx := context.Background()
	d := newRetentionCLIDB(t)
	app := openRetentionCLIAppPool(t, d)
	baseline := retentionCLISnapshot(t, ctx, app)
	appURL := d.DSNFor(db.RoleApp)

	t.Run("missing app url", func(t *testing.T) {
		t.Setenv("DATABASE_APP_URL", "")
		out, err := runRetentionCLI(t, "--now", retentionCLINow, "--json")
		if err == nil {
			t.Fatal("retention run without database.app_url = nil, want an error")
		}
		if code := exitCode(err); code != 2 {
			t.Fatalf("exit code = %d, want 2 (%v)", code, err)
		}
		if !strings.Contains(err.Error(), "database.app_url") {
			t.Fatalf("error = %q, want database.app_url guidance", err)
		}
		if out != "" {
			t.Fatalf("missing app URL wrote to stdout: %q", out)
		}
	})
	t.Setenv("DATABASE_APP_URL", appURL)

	errorCases := []struct {
		name string
		args []string
		want string
	}{
		{name: "bad now", args: []string{"--now", "not-a-time", "--json"},
			want: "--now"},
		{name: "bad now missing offset", args: []string{"--now", "2026-12-22T12:00:00", "--json"},
			want: "--now"},
		{name: "zero batch size", args: []string{"--now", retentionCLINow, "--batch-size", "0", "--json"},
			want: "--batch-size must be between 1 and 10000"},
		{name: "batch size above maximum", args: []string{"--now", retentionCLINow, "--batch-size", "10001", "--json"},
			want: "--batch-size must be between 1 and 10000"},
		{name: "non integer batch size", args: []string{"--now", retentionCLINow, "--batch-size", "many", "--json"},
			want: `invalid value "many"`},
		{name: "unknown flag", args: []string{"--now", retentionCLINow, "--bogus"},
			want: "flag provided but not defined"},
		{name: "unexpected argument", args: []string{"--now", retentionCLINow, "extra"},
			want: "unexpected argument"},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runRetentionCLI(t, tc.args...)
			if err == nil {
				t.Fatalf("retention run %v = nil, want a usage/config error", tc.args)
			}
			if code := exitCode(err); code != 2 {
				t.Fatalf("exit code = %d, want 2 (%v)", code, err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.want)
			}
			if out != "" {
				t.Fatalf("error path wrote to stdout: %q", out)
			}
		})
	}

	t.Run("lock busy", func(t *testing.T) {
		conn, err := pgx.Connect(ctx, d.DSNFor(db.RoleApp))
		if err != nil {
			t.Fatalf("connect lock holder: %v", err)
		}
		defer func() { _ = conn.Close(context.Background()) }()
		var locked bool
		if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`,
			retentionCLILockKey).Scan(&locked); err != nil {
			t.Fatalf("acquire test retention lock: %v", err)
		}
		if !locked {
			t.Fatal("could not acquire the test retention lock")
		}

		out, err := runRetentionCLI(t, "--now", retentionCLINow, "--json")
		if err == nil {
			t.Fatal("retention run while lock busy = nil, want an error")
		}
		if code := exitCode(err); code != 2 {
			t.Fatalf("lock-busy exit code = %d, want 2 (%v)", code, err)
		}
		if !strings.Contains(err.Error(), "already in progress") {
			t.Fatalf("error = %q, want the lock-busy message", err)
		}
		if out != "" {
			t.Fatalf("lock-busy run wrote to stdout: %q", out)
		}
		if _, err := conn.Exec(ctx,
			`SELECT pg_advisory_unlock($1)`, retentionCLILockKey); err != nil {
			t.Fatalf("release test retention lock: %v", err)
		}
	})

	if got := retentionCLISnapshot(t, ctx, app); got != baseline {
		t.Fatalf("error paths changed the database:\nbefore:\n%s\nafter:\n%s", baseline, got)
	}

	// --batch-size override is reflected in policy and config_hash, and a
	// dry-run writes nothing.
	out, err := runRetentionCLI(t, "--now", retentionCLINow, "--dry-run", "--batch-size", "2", "--json")
	if err != nil {
		t.Fatalf("retention run --batch-size 2 --dry-run --json: %v", err)
	}
	requireRetentionCLINoNullArrays(t, out)
	override := decodeRetentionCLIReport(t, out)
	cfgWithBatch := config.DefaultRetentionConfig()
	cfgWithBatch.BatchSize = 2
	if !override.DryRun || override.TotalRedactedRows != 0 || len(override.Tombstones) != 0 ||
		override.Policy != cfgWithBatch || override.ConfigHash != cfgWithBatch.Hash() {
		t.Fatalf("batch override report = %+v, want policy/config_hash for batch_size 2", override)
	}
	requireRetentionCLITables(t, override, []retentionCLITableWant{
		{"cases", retentionCLICutoff(retentionCLINowTime(), cfgWithBatch.CasesDays), 0, 0, 0, 0},
		{"tool_calls", retentionCLICutoff(retentionCLINowTime(), cfgWithBatch.ToolCallsDays), 0, 0, 0, 0},
		{"llm_calls", retentionCLICutoff(retentionCLINowTime(), cfgWithBatch.LLMCallsDays), 0, 0, 0, 0},
		{"external_records", retentionCLICutoff(retentionCLINowTime(), cfgWithBatch.ExternalRecordsDays), 0, 0, 0, 0},
	})

	// A real run on an empty database exits 0 as a no-op with no tombstones.
	out, err = runRetentionCLI(t, "--now", retentionCLINow, "--json")
	if err != nil {
		t.Fatalf("no-op retention run --json: %v", err)
	}
	requireRetentionCLINoNullArrays(t, out)
	noop := decodeRetentionCLIReport(t, out)
	if noop.DryRun || noop.TotalRedactedRows != 0 || len(noop.Tombstones) != 0 {
		t.Fatalf("no-op report = %+v", noop)
	}
	requireRetentionCLITables(t, noop, []retentionCLITableWant{
		{"cases", retentionCLICutoff(retentionCLINowTime(), config.DefaultRetentionConfig().CasesDays), 0, 0, 0, 0},
		{"tool_calls", retentionCLICutoff(retentionCLINowTime(), config.DefaultRetentionConfig().ToolCallsDays), 0, 0, 0, 0},
		{"llm_calls", retentionCLICutoff(retentionCLINowTime(), config.DefaultRetentionConfig().LLMCallsDays), 0, 0, 0, 0},
		{"external_records", retentionCLICutoff(retentionCLINowTime(), config.DefaultRetentionConfig().ExternalRecordsDays), 0, 0, 0, 0},
	})
	if got := retentionCLISnapshot(t, ctx, app); got != baseline {
		t.Fatalf("empty runs changed the database:\nbefore:\n%s\nafter:\n%s", baseline, got)
	}
	if head := retentionCLIAuditHead(t, ctx, app); head != 0 {
		t.Fatalf("empty runs appended audit rows: head = %d, want 0", head)
	}
}

// TestRetentionCLIRuntimeFailureIsExitOneAndRerunCompletes proves a database
// error during a batch exits 1 after the earlier table committed and stayed
// audited, that the failed table rolled back, and that re-running after the
// grant is restored completes idempotently and keeps audit.Verify valid.
func TestRetentionCLIRuntimeFailureIsExitOneAndRerunCompletes(t *testing.T) {
	ctx := context.Background()
	d := newRetentionCLIDB(t)
	app := openRetentionCLIAppPool(t, d)
	f := seedRetentionCLIFixture(t, ctx, app)
	now := retentionCLINowTime()
	cfg := config.DefaultRetentionConfig()
	forbidden := retentionCLIAllTokens()

	headBefore := retentionCLIAuditHead(t, ctx, app)
	if headBefore != 1 {
		t.Fatalf("baseline audit head = %d, want 1", headBefore)
	}

	// Revoke the migration's column UPDATE grant on tool_calls. cases still
	// commits its batch and tombstone before the tool_calls batch fails.
	if _, err := d.Pool.Exec(ctx,
		`REVOKE UPDATE (args, result, error) ON tool_calls FROM recon_app`); err != nil {
		t.Fatalf("revoke tool_calls update: %v", err)
	}
	out, err := runRetentionCLI(t, "--now", retentionCLINow, "--json")
	if err == nil {
		t.Fatalf("retention run with revoked tool_calls grant succeeded: %q", out)
	}
	if code := exitCode(err); code != 1 {
		t.Fatalf("runtime failure exit code = %d, want 1 (%v)", code, err)
	}
	if !strings.Contains(err.Error(), "tool_calls") {
		t.Fatalf("runtime error = %q, want it to name tool_calls", err)
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("runtime error = %q, want the permission denial", err)
	}
	if out != "" {
		t.Fatalf("runtime failure wrote to stdout: %q", out)
	}

	// cases committed before the failure and its tombstone is valid.
	if got := retentionCLIQueryNullable(t, ctx, app,
		`SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.oldCase); got == nil || *got != retention.RedactedMarker {
		t.Fatalf("old case escalation_reason after failed run = %v, want %q", got, retention.RedactedMarker)
	}
	if got := retentionCLIQueryNullable(t, ctx, app,
		`SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.recentCase); got == nil || *got != retentionCLIRecentCaseReason {
		t.Fatalf("recent case escalation_reason after failed run = %v, want untouched", got)
	}
	// The failed tool_calls batch rolled back: old PII/hashes still untouched.
	oldArgs := retentionCLIQueryString(t, ctx, app,
		`SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.oldTool)
	requireRetentionCLIJSONEqual(t, "old tool args after failed run", oldArgs, retentionCLIOldToolArgs)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT error FROM tool_calls WHERE id = $1::uuid`, f.oldTool); got != retentionCLIOldToolError {
		t.Fatalf("old tool error after failed run = %q, want untouched", got)
	}
	headFailed := retentionCLIAuditHead(t, ctx, app)
	if headFailed != headBefore+1 {
		t.Fatalf("audit head after failed run = %d, want %d (cases tombstone only)",
			headFailed, headBefore+1)
	}
	if count := retentionCLIAuditRowCount(t, ctx, app); count != headBefore+1 {
		t.Fatalf("audit rows after failed run = %d, want %d", count, headBefore+1)
	}
	failedTombstones := retentionCLILoadTombstones(t, ctx, app, headBefore)
	if len(failedTombstones) != 1 || failedTombstones[0].entityType != "cases" ||
		failedTombstones[0].action != "retention.redact" {
		t.Fatalf("failed-run tombstones = %+v, want one cases tombstone", failedTombstones)
	}
	retentionCLIVerifyAuditCLI(t, ctx, app, headFailed, forbidden)

	// Restore the grant and re-run at the same --now: cases is already
	// redacted (0 changes, no tombstone); the other three tables complete.
	if _, err := d.Pool.Exec(ctx,
		`GRANT UPDATE (args, result, error) ON tool_calls TO recon_app`); err != nil {
		t.Fatalf("restore tool_calls update grant: %v", err)
	}
	out, err = runRetentionCLI(t, "--now", retentionCLINow, "--json")
	if err != nil {
		t.Fatalf("retention rerun after grant restore: %v", err)
	}
	requireRetentionCLINoNullArrays(t, out)
	requireRetentionCLINoTokens(t, "rerun JSON output", out, forbidden)
	report := decodeRetentionCLIReport(t, out)
	if report.DryRun || report.TotalRedactedRows != 3 || len(report.Tombstones) != 3 ||
		report.ConfigHash != cfg.Hash() || report.Policy != cfg {
		t.Fatalf("rerun report header = %+v", report)
	}
	requireRetentionCLITables(t, report, []retentionCLITableWant{
		{"cases", retentionCLICutoff(now, cfg.CasesDays), 1, 0, 1, 0},
		{"tool_calls", retentionCLICutoff(now, cfg.ToolCallsDays), 1, 1, 1, 1},
		{"llm_calls", retentionCLICutoff(now, cfg.LLMCallsDays), 1, 1, 1, 1},
		{"external_records", retentionCLICutoff(now, cfg.ExternalRecordsDays), 1, 1, 1, 1},
	})

	headAfter := retentionCLIAuditHead(t, ctx, app)
	if headAfter != headFailed+3 {
		t.Fatalf("audit head after rerun = %d, want %d", headAfter, headFailed+3)
	}
	if count := retentionCLIAuditRowCount(t, ctx, app); count != headAfter {
		t.Fatalf("audit rows after rerun = %d, want %d", count, headAfter)
	}
	allTombstones := retentionCLILoadTombstones(t, ctx, app, headBefore)
	if len(allTombstones) != 4 {
		t.Fatalf("total tombstones after rerun = %d, want 4", len(allTombstones))
	}
	retentionCLIVerifyAuditCLI(t, ctx, app, headAfter, forbidden)

	// The rerun redacted the remaining three tables; hashes stay unchanged.
	oldArgs = retentionCLIQueryString(t, ctx, app,
		`SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.oldTool)
	requireRetentionCLIJSONEqual(t, "old tool args after rerun", oldArgs, retentionCLIOldToolArgsRedacted)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT error FROM tool_calls WHERE id = $1::uuid`, f.oldTool); got != retention.RedactedMarker {
		t.Fatalf("old tool error after rerun = %q, want %q", got, retention.RedactedMarker)
	}
	oldResponse := retentionCLIQueryString(t, ctx, app,
		`SELECT response::text FROM llm_calls WHERE id = $1::uuid`, f.oldLLM)
	requireRetentionCLIJSONEqual(t, "old llm response after rerun", oldResponse, retentionCLIOldLLMResponseRedacted)
	oldRaw := retentionCLIQueryString(t, ctx, app,
		`SELECT raw::text FROM external_records WHERE id = $1::uuid`, f.oldExt)
	requireRetentionCLIJSONEqual(t, "old external raw after rerun", oldRaw, retentionCLIOldExtRawRedacted)
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT result_hash FROM tool_calls WHERE id = $1::uuid`, f.oldTool); got != "result-hash-old" {
		t.Fatalf("old tool result_hash after rerun = %q, want result-hash-old", got)
	}
	if got := retentionCLIQueryString(t, ctx, app,
		`SELECT raw_hash FROM external_records WHERE id = $1::uuid`, f.oldExt); got != "raw-hash-old" {
		t.Fatalf("old external raw_hash after rerun = %q, want raw-hash-old", got)
	}
}
