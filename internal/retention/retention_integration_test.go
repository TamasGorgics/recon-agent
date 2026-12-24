//go:build integration

// covers: FIN-60, FIN-61, FIN-62

package retention

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/testdb"
)

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func nullableValue[T any](v *T) any {
	if v == nil {
		return nil
	}
	return *v
}

func ptr[T any](v T) *T { return &v }

func openRetentionAppPool(t *testing.T, d *testdb.DB) *pgxpool.Pool {
	t.Helper()
	rp, err := db.OpenRole(context.Background(), db.RoleApp, d.DSNFor(db.RoleApp))
	if err != nil {
		t.Fatalf("open recon_app pool: %v", err)
	}
	t.Cleanup(rp.Close)
	return rp.Pool
}

func seedCase(t *testing.T, ctx context.Context, app *pgxpool.Pool, status string, reason *string,
	createdAt time.Time, resolvedAt *time.Time, resolutionType *string) string {
	t.Helper()
	var id string
	if err := app.QueryRow(ctx,
		`INSERT INTO cases (priority, value_minor, currency, status, escalation_reason,
		                    created_at, resolved_at, resolution_type)
		 VALUES (0, 4200, 'USD', $1, $2, $3, $4, $5)
		 RETURNING id::text`,
		status, nullableValue(reason), createdAt, nullableValue(resolvedAt), nullableValue(resolutionType)).
		Scan(&id); err != nil {
		t.Fatalf("seed case (%s): %v", status, err)
	}
	return id
}

func seedToolCall(t *testing.T, ctx context.Context, app *pgxpool.Pool, runID string, seq int,
	startedAt time.Time, args, result, resultHash string, canonicalHash, errorText *string) string {
	t.Helper()
	var id string
	if err := app.QueryRow(ctx,
		`INSERT INTO tool_calls
		     (agent_run_id, seq, tool_name, args, result, result_hash,
		      result_canonical_hash, error, started_at, duration_ms)
		 VALUES ($1::uuid, $2, 'get_case', $3::jsonb, $4::jsonb, $5, $6, $7, $8, 7)
		 RETURNING id::text`,
		runID, seq, args, result, resultHash, nullableValue(canonicalHash),
		nullableValue(errorText), startedAt).Scan(&id); err != nil {
		t.Fatalf("seed tool_call seq %d: %v", seq, err)
	}
	return id
}

func seedLLMCall(t *testing.T, ctx context.Context, app *pgxpool.Pool, runID string, seq int,
	startedAt time.Time, response, usage, requestHash, model string) string {
	t.Helper()
	var id string
	if err := app.QueryRow(ctx,
		`INSERT INTO llm_calls
		     (agent_run_id, seq, model, request_hash, response, usage, started_at, duration_ms)
		 VALUES ($1::uuid, $2, $5, $6, $3::jsonb, $4::jsonb, $7, 9)
		 RETURNING id::text`,
		runID, seq, response, usage, model, requestHash, startedAt).Scan(&id); err != nil {
		t.Fatalf("seed llm_call seq %d: %v", seq, err)
	}
	return id
}

func seedExternalRecord(t *testing.T, ctx context.Context, app *pgxpool.Pool, batchID, recordID string,
	occurredAt time.Time, raw, rawHash string) string {
	t.Helper()
	var id string
	if err := app.QueryRow(ctx,
		`INSERT INTO external_records
		     (source, source_record_id, kind, amount_minor, currency, fee_minor,
		      occurred_at, settled_at, value_date, batch_id, raw, raw_hash)
		 VALUES ('m606_bank', $1, 'charge', 5000, 'USD', 25, $2, $2, '2026-09-01',
		         $3::uuid, $4::jsonb, $5)
		 RETURNING id::text`,
		recordID, occurredAt, batchID, raw, rawHash).Scan(&id); err != nil {
		t.Fatalf("seed external_record %s: %v", recordID, err)
	}
	return id
}

type retentionFixture struct {
	caseChanged  string
	caseNull     string
	caseAlready  string
	caseBoundary string
	caseRecent   string
	caseOpen     string

	hostRun string

	toolChanged  string
	toolNullErr  string
	toolAlready  string
	toolBoundary string
	toolRecent   string

	llmChanged   string
	llmUnchanged string
	llmBoundary  string
	llmRecent    string

	batchID      string
	extChanged   string
	extUnchanged string
	extBoundary  string
	extRecent    string

	ledgerTxnID string
	proposalID  string

	seedAuditSeq int64
}

func seedRetentionFixture(t *testing.T, ctx context.Context, d *testdb.DB, app *pgxpool.Pool,
	now time.Time, cfg config.RetentionConfig) retentionFixture {
	t.Helper()
	f := retentionFixture{}

	casesCutoff := cutoffAt(now, cfg.CasesDays)
	callsCutoff := cutoffAt(now, cfg.ToolCallsDays)
	llmCutoff := cutoffAt(now, cfg.LLMCallsDays)
	extCutoff := cutoffAt(now, cfg.ExternalRecordsDays)
	oldCreated := now.Add(-200 * 24 * time.Hour)

	// cases: 3 eligible (changed, NULL reason, already redacted), boundary and
	// recent resolved rows and an old open case stay untouched.
	f.caseChanged = seedCase(t, ctx, app, "resolved",
		ptr("customer alice@example.test PAN 4242 4242 4242 4242 IBAN NL91ABNA0417164300"),
		oldCreated, ptr(casesCutoff.Add(-time.Second)), ptr("write_off"))
	f.caseNull = seedCase(t, ctx, app, "resolved", nil,
		oldCreated, ptr(casesCutoff.Add(-2*time.Hour)), ptr("duplicate"))
	f.caseAlready = seedCase(t, ctx, app, "resolved", ptr("[REDACTED]"),
		oldCreated, ptr(casesCutoff.Add(-3*time.Hour)), nil)
	f.caseBoundary = seedCase(t, ctx, app, "resolved", ptr("boundary alice@example.test"),
		oldCreated, ptr(casesCutoff), ptr("duplicate"))
	f.caseRecent = seedCase(t, ctx, app, "resolved", ptr("recent alice@example.test"),
		now.Add(-24*time.Hour), ptr(now.Add(-12*time.Hour)), ptr("duplicate"))
	f.caseOpen = seedCase(t, ctx, app, "open", ptr("open alice@example.test"),
		oldCreated, nil, nil)

	// One agent run hosts the trace rows; its trace_id proves trace IDs are
	// never modified.
	if err := app.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at, trace_id)
		 VALUES ($1::uuid, 'scripted', 'prompt-v1', $2, '0123456789abcdef0123456789abcdef')
		 RETURNING id::text`, f.caseOpen, oldCreated).Scan(&f.hostRun); err != nil {
		t.Fatalf("seed agent run: %v", err)
	}

	f.toolChanged = seedToolCall(t, ctx, app, f.hostRun, 1, callsCutoff.Add(-4*time.Second),
		`{"memo":"wire to alice@example.test","customer":{"email":"alice@example.test","pan":"4242424242424242","iban":"NL91ABNA0417164300"},"amount_minor":12345,"ok":true,"note":null,"items":["synthetic PAN 4242 4242 4242 4242",42,{"code":"psp_clearing_usd","nested":["memo text"]}]}`,
		`{"data":{"memo":"synthetic output"},"count":7,"ok":false,"truncated":null}`,
		"result-hash-changed", ptr("canonical-hash-changed"),
		ptr("synthetic tool error alice@example.test"))
	f.toolNullErr = seedToolCall(t, ctx, app, f.hostRun, 2, callsCutoff.Add(-3*time.Second),
		`{"memo":"synthetic memo two"}`,
		`{"text":"synthetic output two"}`,
		"result-hash-null", nil, nil)
	f.toolAlready = seedToolCall(t, ctx, app, f.hostRun, 3, callsCutoff.Add(-2*time.Second),
		`{"memo":"[REDACTED]","count":12,"ok":true}`,
		`{"items":["[REDACTED]"],"flag":false,"missing":null}`,
		"result-hash-already", ptr("canonical-hash-already"), ptr("[REDACTED]"))
	f.toolBoundary = seedToolCall(t, ctx, app, f.hostRun, 4, callsCutoff,
		`{"memo":"boundary alice@example.test 4242424242424242"}`,
		`{"text":"boundary output"}`,
		"result-hash-boundary", ptr("canonical-hash-boundary"),
		ptr("boundary error alice@example.test"))
	f.toolRecent = seedToolCall(t, ctx, app, f.hostRun, 5, now.Add(-time.Hour),
		`{"memo":"recent alice@example.test"}`,
		`{"text":"recent output"}`,
		"result-hash-recent", ptr("canonical-hash-recent"),
		ptr("recent error alice@example.test"))

	f.llmChanged = seedLLMCall(t, ctx, app, f.hostRun, 1, callsCutoff.Add(-30*time.Second),
		`{"text":"synthetic response alice@example.test","tool_calls":[{"name":"get_case","arguments":"memo 4242 4242 4242 4242"}],"stop_reason":"end_turn","n":5,"ok":true,"x":null}`,
		`{"input_tokens":123,"output_tokens":45}`,
		"request-hash-changed", "scripted")
	f.llmUnchanged = seedLLMCall(t, ctx, app, f.hostRun, 2, callsCutoff.Add(-20*time.Second),
		`{"count":123,"ok":true,"items":[],"note":null}`,
		`{"input_tokens":1}`,
		"request-hash-unchanged", "scripted")
	f.llmBoundary = seedLLMCall(t, ctx, app, f.hostRun, 3, llmCutoff,
		`{"text":"boundary alice@example.test"}`,
		`{"input_tokens":2}`,
		"request-hash-boundary", "scripted")
	f.llmRecent = seedLLMCall(t, ctx, app, f.hostRun, 4, now.Add(-time.Hour),
		`{"text":"recent alice@example.test"}`,
		`{"input_tokens":3}`,
		"request-hash-recent", "scripted")

	if err := app.QueryRow(ctx,
		`INSERT INTO settlement_batches
		     (source, declared_total_minor, currency, file_hash, declared_row_count)
		 VALUES ('m606_bank', 100000, 'USD', 'm606-batch-file-hash', 4)
		 RETURNING id::text`).Scan(&f.batchID); err != nil {
		t.Fatalf("seed settlement batch: %v", err)
	}
	f.extChanged = seedExternalRecord(t, ctx, app, f.batchID, "m606-rec-old-1",
		extCutoff.Add(-time.Second),
		`{"memo":"wire to alice@example.test","account":"NL91ABNA0417164300","pan":"4242424242424242","amount_minor":5000,"nested":{"ok":true,"note":null,"tags":["synthetic",42]}}`,
		"raw-hash-changed")
	f.extUnchanged = seedExternalRecord(t, ctx, app, f.batchID, "m606-rec-old-2",
		extCutoff.Add(-2*time.Hour),
		`{"count":9,"ok":true,"items":["[REDACTED]"],"note":null}`,
		"raw-hash-unchanged")
	f.extBoundary = seedExternalRecord(t, ctx, app, f.batchID, "m606-rec-boundary",
		extCutoff,
		`{"memo":"boundary alice@example.test"}`,
		"raw-hash-boundary")
	f.extRecent = seedExternalRecord(t, ctx, app, f.batchID, "m606-rec-recent",
		now.Add(-time.Hour),
		`{"memo":"recent alice@example.test"}`,
		"raw-hash-recent")

	seedLedgerFixture(t, ctx, d, &f)
	if err := d.Pool.QueryRow(ctx,
		`INSERT INTO proposals
		     (case_id, agent_run_id, type, payload, rationale, confidence,
		      status, state_hash, idempotency_key, created_at)
		 VALUES ($1::uuid, $2::uuid, 'link', '{"note":"keep"}'::jsonb,
		         'proposal preserve', 0.5000, 'proposed', 'proposal-state-hash',
		         'm606-proposal-key', $3)
		 RETURNING id::text`, f.caseRecent, f.hostRun, now.Add(-time.Hour)).
		Scan(&f.proposalID); err != nil {
		t.Fatalf("seed proposal: %v", err)
	}

	seedAuditRow(t, ctx, app, &f, now)
	return f
}

func seedLedgerFixture(t *testing.T, ctx context.Context, d *testdb.DB, f *retentionFixture) {
	t.Helper()
	err := db.WithTx(ctx, d.Pool, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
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
	})
	if err != nil {
		t.Fatalf("seed ledger fixture: %v", err)
	}
}

func seedAuditRow(t *testing.T, ctx context.Context, app *pgxpool.Pool, f *retentionFixture, now time.Time) {
	t.Helper()
	actor, err := audit.SystemActor("seed")
	if err != nil {
		t.Fatalf("seed actor: %v", err)
	}
	err = db.WithTx(ctx, app, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		rec, err := audit.Append(ctx, tx, audit.Entry{
			Actor:      actor,
			Action:     "test.seed",
			EntityType: "seed",
			EntityID:   "m606-seed",
			After:      map[string]any{"note": "safe"},
			Timestamp:  now.Add(-time.Hour),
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

func snapshotTable(t *testing.T, ctx context.Context, pool *pgxpool.Pool, table, orderBy string) string {
	t.Helper()
	rows, err := pool.Query(ctx,
		fmt.Sprintf(`SELECT row_to_json(x)::text FROM %s AS x ORDER BY %s`, table, orderBy))
	if err != nil {
		t.Fatalf("snapshot %s: %v", table, err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan %s snapshot: %v", table, err)
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate %s snapshot: %v", table, err)
	}
	return strings.Join(lines, "\n")
}

func snapshotAuditThrough(t *testing.T, ctx context.Context, pool *pgxpool.Pool, head int64) string {
	t.Helper()
	rows, err := pool.Query(ctx,
		`SELECT row_to_json(x)::text FROM audit_log AS x WHERE seq <= $1 ORDER BY seq`, head)
	if err != nil {
		t.Fatalf("snapshot audit_log through %d: %v", head, err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan audit snapshot: %v", err)
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate audit snapshot: %v", err)
	}
	return strings.Join(lines, "\n")
}

func snapshotTables(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tables []string) map[string]string {
	t.Helper()
	out := make(map[string]string, len(tables))
	for _, table := range tables {
		out[table] = snapshotTable(t, ctx, pool, table, "id")
	}
	return out
}

func requireSameSnapshots(t *testing.T, label string, want, got map[string]string) {
	t.Helper()
	for table, wantRow := range want {
		if gotRow := got[table]; gotRow != wantRow {
			t.Errorf("%s: table %s changed\nbefore:\n%s\nafter:\n%s", label, table, wantRow, gotRow)
		}
	}
}

func queryText(t *testing.T, ctx context.Context, q querier, sql string, args ...any) string {
	t.Helper()
	var value string
	if err := q.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
		t.Fatalf("query text %q: %v", sql, err)
	}
	return value
}

func queryNullableText(t *testing.T, ctx context.Context, q querier, sql string, args ...any) *string {
	t.Helper()
	var value *string
	if err := q.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
		t.Fatalf("query nullable text %q: %v", sql, err)
	}
	return value
}

func queryInt64(t *testing.T, ctx context.Context, q querier, sql string, args ...any) int64 {
	t.Helper()
	var value int64
	if err := q.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
		t.Fatalf("query int64 %q: %v", sql, err)
	}
	return value
}

func queryBool(t *testing.T, ctx context.Context, q querier, sql string, args ...any) bool {
	t.Helper()
	var value bool
	if err := q.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
		t.Fatalf("query bool %q: %v", sql, err)
	}
	return value
}

func queryTime(t *testing.T, ctx context.Context, q querier, sql string, args ...any) time.Time {
	t.Helper()
	var value time.Time
	if err := q.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
		t.Fatalf("query time %q: %v", sql, err)
	}
	return value.UTC()
}

func decodeJSON(t *testing.T, raw string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		t.Fatalf("decode JSON %q: %v", raw, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("trailing JSON in %q", raw)
	}
	return value
}

func requireJSONEqual(t *testing.T, what, gotRaw, wantRaw string) {
	t.Helper()
	got := decodeJSON(t, gotRaw)
	want := decodeJSON(t, wantRaw)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %s\nwant %s", what, gotRaw, wantRaw)
	}
}

func requireNullableText(t *testing.T, what string, got *string, want *string) {
	t.Helper()
	if got == nil || want == nil {
		if got != nil || want != nil {
			t.Fatalf("%s = %v, want %v", what, derefString(got), derefString(want))
		}
		return
	}
	if *got != *want {
		t.Fatalf("%s = %q, want %q", what, *got, *want)
	}
}

func derefString(v *string) string {
	if v == nil {
		return "<NULL>"
	}
	return *v
}

type tableExpectation struct {
	table      string
	eligible   int
	redacted   int
	batches    int
	tombstones int
	cutoff     time.Time
}

func requireTableExpectations(t *testing.T, report Report, expectations []tableExpectation) {
	t.Helper()
	if len(report.Tables) != len(expectations) {
		t.Fatalf("tables len = %d, want %d", len(report.Tables), len(expectations))
	}
	for i, want := range expectations {
		got := report.Tables[i]
		if got.Table != want.table {
			t.Errorf("tables[%d].table = %q, want %q", i, got.Table, want.table)
		}
		if got.Cutoff != formatTimestamp(want.cutoff) {
			t.Errorf("%s cutoff = %q, want %q", want.table, got.Cutoff, formatTimestamp(want.cutoff))
		}
		if got.EligibleRows != want.eligible {
			t.Errorf("%s eligible_rows = %d, want %d", want.table, got.EligibleRows, want.eligible)
		}
		if got.RedactedRows != want.redacted {
			t.Errorf("%s redacted_rows = %d, want %d", want.table, got.RedactedRows, want.redacted)
		}
		if got.Batches != want.batches {
			t.Errorf("%s batches = %d, want %d", want.table, got.Batches, want.batches)
		}
		if len(got.Tombstones) != want.tombstones {
			t.Errorf("%s tombstones = %d, want %d", want.table, len(got.Tombstones), want.tombstones)
		}
		if got.Tombstones == nil {
			t.Errorf("%s tombstones slice is nil, want non-nil array", want.table)
		}
	}
}

func requireReportBasics(t *testing.T, report Report, now time.Time, cfg config.RetentionConfig, dryRun bool) {
	t.Helper()
	if SchemaVersion != 1 {
		t.Fatalf("SchemaVersion constant = %d, want 1", SchemaVersion)
	}
	if report.SchemaVersion != SchemaVersion {
		t.Errorf("schema_version = %d, want %d", report.SchemaVersion, SchemaVersion)
	}
	if report.Now != formatTimestamp(now) {
		t.Errorf("now = %q, want %q", report.Now, formatTimestamp(now))
	}
	if report.DryRun != dryRun {
		t.Errorf("dry_run = %t, want %t", report.DryRun, dryRun)
	}
	if report.ConfigHash != cfg.Hash() {
		t.Errorf("config_hash = %q, want %q", report.ConfigHash, cfg.Hash())
	}
	if report.Policy != cfg {
		t.Errorf("policy = %+v, want %+v", report.Policy, cfg)
	}
	if report.Tables == nil || report.Tombstones == nil {
		t.Errorf("tables/tombstones must be non-nil arrays")
	}
}

func fixtureForbiddenTokens(f retentionFixture) []string {
	return []string{
		"alice@example.test",
		"4242424242424242",
		"4242 4242 4242 4242",
		"NL91ABNA0417164300",
		"m606-rec-old-1",
		"m606-rec-old-2",
		"m606-rec-boundary",
		"m606-rec-recent",
		"m606 escalation memo",
		"write_off",
		f.caseChanged, f.caseNull, f.caseAlready, f.caseBoundary, f.caseRecent, f.caseOpen,
		f.hostRun,
		f.toolChanged, f.toolNullErr, f.toolAlready, f.toolBoundary, f.toolRecent,
		f.llmChanged, f.llmUnchanged, f.llmBoundary, f.llmRecent,
		f.batchID, f.extChanged, f.extUnchanged, f.extBoundary, f.extRecent,
		f.ledgerTxnID, f.proposalID,
	}
}

func requireNoForbidden(t *testing.T, what, text string, forbidden []string) {
	t.Helper()
	for _, token := range forbidden {
		if token == "" {
			continue
		}
		if strings.Contains(text, token) {
			t.Errorf("%s contains forbidden token %q: %s", what, token, text)
		}
	}
}

func requireNoNullArrays(t *testing.T, raw []byte) {
	t.Helper()
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("report is not a JSON object: %v", err)
	}
	if string(doc["tables"]) == "null" || len(doc["tables"]) == 0 || doc["tables"][0] != '[' {
		t.Fatalf("top-level tables is not an array: %s", doc["tables"])
	}
	if string(doc["tombstones"]) == "null" || len(doc["tombstones"]) == 0 || doc["tombstones"][0] != '[' {
		t.Fatalf("top-level tombstones is not an array: %s", doc["tombstones"])
	}
	var tables []map[string]json.RawMessage
	if err := json.Unmarshal(doc["tables"], &tables); err != nil {
		t.Fatalf("decode tables: %v", err)
	}
	for i, table := range tables {
		value := string(table["tombstones"])
		if value == "null" || len(value) == 0 || value[0] != '[' {
			t.Errorf("tables[%d].tombstones is not an array: %s", i, value)
		}
	}
}

var uuidV4Re = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type auditTombstoneRow struct {
	seq        int64
	id         string
	ts         time.Time
	actorType  string
	actorID    string
	action     string
	entityType string
	entityID   string
	traceID    *string
	beforeNull bool
	afterText  string
}

func loadTombstoneRows(t *testing.T, ctx context.Context, app *pgxpool.Pool, afterSeq int64) []auditTombstoneRow {
	t.Helper()
	rows, err := app.Query(ctx,
		`SELECT seq, id::text, ts, actor_type, actor_id, action, entity_type, entity_id,
		        trace_id, before IS NULL, after::text
		   FROM audit_log WHERE seq > $1 ORDER BY seq`, afterSeq)
	if err != nil {
		t.Fatalf("query tombstone rows: %v", err)
	}
	defer rows.Close()
	var out []auditTombstoneRow
	for rows.Next() {
		var row auditTombstoneRow
		if err := rows.Scan(&row.seq, &row.id, &row.ts, &row.actorType, &row.actorID,
			&row.action, &row.entityType, &row.entityID, &row.traceID,
			&row.beforeNull, &row.afterText); err != nil {
			t.Fatalf("scan tombstone row: %v", err)
		}
		row.ts = row.ts.UTC()
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate tombstone rows: %v", err)
	}
	return out
}

type tombstonePayload struct {
	Table        string                 `json:"table"`
	Cutoff       string                 `json:"cutoff"`
	ConfigHash   string                 `json:"config_hash"`
	RowsRedacted int                    `json:"rows_redacted"`
	Batch        int                    `json:"batch"`
	Config       config.RetentionConfig `json:"config"`
}

func parseTombstonePayload(t *testing.T, raw string) tombstonePayload {
	t.Helper()
	var keyDoc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &keyDoc); err != nil {
		t.Fatalf("tombstone after is not JSON object: %v (%s)", err, raw)
	}
	wantKeys := []string{"table", "cutoff", "config_hash", "rows_redacted", "batch", "config"}
	if len(keyDoc) != len(wantKeys) {
		t.Fatalf("tombstone after keys = %d, want %d: %s", len(keyDoc), len(wantKeys), raw)
	}
	for _, key := range wantKeys {
		if _, ok := keyDoc[key]; !ok {
			t.Fatalf("tombstone after missing key %q: %s", key, raw)
		}
	}
	var payload tombstonePayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("decode tombstone after: %v", err)
	}
	var configDoc map[string]json.RawMessage
	if err := json.Unmarshal(keyDoc["config"], &configDoc); err != nil {
		t.Fatalf("decode tombstone config: %v", err)
	}
	if len(configDoc) != 7 {
		t.Fatalf("tombstone config has %d keys, want 7: %s", len(configDoc), keyDoc["config"])
	}
	return payload
}

func requireTombstones(t *testing.T, report Report, rows []auditTombstoneRow, now time.Time,
	cfg config.RetentionConfig, baseSeq int64, expectations []tableExpectation,
	forbidden []string) string {
	t.Helper()
	if len(rows) != len(expectations) {
		t.Fatalf("audit tombstone rows = %d, want %d", len(rows), len(expectations))
	}
	if len(report.Tombstones) != len(expectations) {
		t.Fatalf("report top-level tombstones = %d, want %d", len(report.Tombstones), len(expectations))
	}
	runID := rows[0].entityID
	if !uuidV4Re.MatchString(runID) {
		t.Fatalf("tombstone EntityID = %q, want a v4 UUID run id", runID)
	}
	for i, want := range expectations {
		row := rows[i]
		if row.seq != baseSeq+int64(i)+1 {
			t.Errorf("tombstone[%d].seq = %d, want %d", i, row.seq, baseSeq+int64(i)+1)
		}
		if row.id == "" {
			t.Errorf("tombstone[%d].id is empty", i)
		}
		if row.actorType != "system" || row.actorID != "retention" {
			t.Errorf("tombstone[%d] actor = %s:%s, want system:retention", i, row.actorType, row.actorID)
		}
		if row.action != "retention.redact" {
			t.Errorf("tombstone[%d].action = %q, want retention.redact", i, row.action)
		}
		if row.entityType != want.table {
			t.Errorf("tombstone[%d].entity_type = %q, want %q", i, row.entityType, want.table)
		}
		if row.entityID != runID {
			t.Errorf("tombstone[%d].entity_id = %q, want same run id %q", i, row.entityID, runID)
		}
		if row.traceID != nil {
			t.Errorf("tombstone[%d].trace_id = %q, want NULL", i, *row.traceID)
		}
		if !row.beforeNull {
			t.Errorf("tombstone[%d].before is not NULL", i)
		}
		if !row.ts.Equal(now.UTC()) {
			t.Errorf("tombstone[%d].ts = %v, want %v", i, row.ts, now.UTC())
		}
		payload := parseTombstonePayload(t, row.afterText)
		if payload.Table != want.table || payload.Cutoff != formatTimestamp(want.cutoff) ||
			payload.ConfigHash != cfg.Hash() || payload.RowsRedacted != want.redacted ||
			payload.Batch != 1 || payload.Config != cfg {
			t.Errorf("tombstone[%d] payload = %+v, want table=%s cutoff=%s hash=%s rows=%d batch=1 config=%+v",
				i, payload, want.table, formatTimestamp(want.cutoff), cfg.Hash(), want.redacted, cfg)
		}
		requireNoForbidden(t, fmt.Sprintf("tombstone[%d] after", i), row.afterText, forbidden)

		top := report.Tombstones[i]
		if top.Table != want.table || top.Seq != row.seq || top.ID != row.id {
			t.Errorf("report tombstones[%d] = %+v, want table=%s seq=%d id=%s",
				i, top, want.table, row.seq, row.id)
		}
		tableTombstones := report.Tables[i].Tombstones
		if len(tableTombstones) != 1 {
			t.Fatalf("%s table tombstones = %d, want 1", want.table, len(tableTombstones))
		}
		if tableTombstones[0].Seq != row.seq || tableTombstones[0].ID != row.id {
			t.Errorf("%s table tombstone = %+v, want seq=%d id=%s",
				want.table, tableTombstones[0], row.seq, row.id)
		}
	}
	return runID
}

// TestRetentionRunIntegration proves Design 3/5 end to end through the real
// recon_app login: aged rows in all four tables are redacted, recent/open/
// boundary rows stay intact, ledger/proposals/audit rows and all hashes/usage
// columns are untouched, tombstones are PII-free and form a valid audit chain,
// dry-run writes nothing, and a second run is a 0-update no-op.
func TestRetentionRunIntegration(t *testing.T) {
	ctx := context.Background()
	d := testdb.New(t)
	app := openRetentionAppPool(t, d)
	now := testNow()
	cfg := config.DefaultRetentionConfig()
	f := seedRetentionFixture(t, ctx, d, app, now, cfg)

	targetTables := []string{"cases", "tool_calls", "llm_calls", "external_records"}
	untouchedTables := []string{"ledger_txns", "ledger_entries", "proposals", "approvals", "agent_runs"}

	targetBefore := snapshotTables(t, ctx, app, targetTables)
	untouchedBefore := snapshotTables(t, ctx, app, untouchedTables)
	auditBefore := snapshotTable(t, ctx, app, "audit_log", "seq")
	headBeforeSnapshot := snapshotTable(t, ctx, app, "audit_chain_head", "seq")
	headBefore := queryInt64(t, ctx, app, `SELECT COALESCE(max(seq), 0) FROM audit_chain_head`)
	if headBefore != f.seedAuditSeq || headBefore != 1 {
		t.Fatalf("baseline audit head = %d, want seeded seq 1 (%d)", headBefore, f.seedAuditSeq)
	}

	verifyBefore, err := audit.Verify(ctx, app, 1)
	if err != nil {
		t.Fatalf("audit.Verify before retention: %v", err)
	}
	if !verifyBefore.OK() || verifyBefore.HeadSeq != headBefore || verifyBefore.Checked != int(headBefore) {
		t.Fatalf("audit.Verify before retention = %+v, want OK head/checked %d", verifyBefore, headBefore)
	}

	expectations := []tableExpectation{
		{"cases", 3, 1, 1, 1, cutoffAt(now, cfg.CasesDays)},
		{"tool_calls", 3, 2, 1, 1, cutoffAt(now, cfg.ToolCallsDays)},
		{"llm_calls", 2, 1, 1, 1, cutoffAt(now, cfg.LLMCallsDays)},
		{"external_records", 2, 1, 1, 1, cutoffAt(now, cfg.ExternalRecordsDays)},
	}
	redactedExpectations := append([]tableExpectation(nil), expectations...)
	for i := range redactedExpectations {
		redactedExpectations[i].tombstones = 0
	}
	forbidden := fixtureForbiddenTokens(f)

	// 1. Dry-run first: same selection/counting, no writes, no audit rows.
	dryRun, err := Run(ctx, app, Options{Config: cfg, Now: now, DryRun: true})
	if err != nil {
		t.Fatalf("dry-run retention: %v", err)
	}
	requireReportBasics(t, dryRun, now, cfg, true)
	requireTableExpectations(t, dryRun, redactedExpectations)
	if dryRun.TotalRedactedRows != 5 {
		t.Fatalf("dry-run total_redacted_rows = %d, want 5", dryRun.TotalRedactedRows)
	}
	if len(dryRun.Tombstones) != 0 {
		t.Fatalf("dry-run tombstones = %d, want 0", len(dryRun.Tombstones))
	}
	dryJSON, err := json.Marshal(dryRun)
	if err != nil {
		t.Fatalf("marshal dry-run report: %v", err)
	}
	requireNoNullArrays(t, dryJSON)
	requireNoForbidden(t, "dry-run report JSON", string(dryJSON), forbidden)
	requireSameSnapshots(t, "after dry-run", targetBefore, snapshotTables(t, ctx, app, targetTables))
	requireSameSnapshots(t, "after dry-run", untouchedBefore, snapshotTables(t, ctx, app, untouchedTables))
	if got := snapshotTable(t, ctx, app, "audit_log", "seq"); got != auditBefore {
		t.Fatalf("dry-run changed audit_log:\nbefore: %s\nafter: %s", auditBefore, got)
	}
	if got := snapshotTable(t, ctx, app, "audit_chain_head", "seq"); got != headBeforeSnapshot {
		t.Fatalf("dry-run changed audit_chain_head:\nbefore: %s\nafter: %s", headBeforeSnapshot, got)
	}

	// 2. Real run: exact counts, tombstones, redactions.
	report, err := Run(ctx, app, Options{Config: cfg, Now: now})
	if err != nil {
		t.Fatalf("retention run: %v", err)
	}
	requireReportBasics(t, report, now, cfg, false)
	requireTableExpectations(t, report, expectations)
	if report.TotalRedactedRows != 5 {
		t.Fatalf("total_redacted_rows = %d, want 5", report.TotalRedactedRows)
	}
	reportJSON, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	requireNoNullArrays(t, reportJSON)
	requireNoForbidden(t, "report JSON", string(reportJSON), forbidden)

	rows := loadTombstoneRows(t, ctx, app, headBefore)
	runID := requireTombstones(t, report, rows, now, cfg, headBefore, expectations, forbidden)
	if runID == "" {
		t.Fatal("empty retention run id")
	}

	// Untouched tables and the pre-existing audit row are byte-identical.
	requireSameSnapshots(t, "after retention", untouchedBefore, snapshotTables(t, ctx, app, untouchedTables))
	if got := snapshotAuditThrough(t, ctx, app, headBefore); got != auditBefore {
		t.Fatalf("existing audit_log rows changed:\nbefore: %s\nafter: %s", auditBefore, got)
	}
	headAfter := queryInt64(t, ctx, app, `SELECT COALESCE(max(seq), 0) FROM audit_chain_head`)
	if headAfter != headBefore+4 {
		t.Fatalf("audit head after retention = %d, want %d", headAfter, headBefore+4)
	}
	if count := queryInt64(t, ctx, app, `SELECT count(*) FROM audit_log`); count != headBefore+4 {
		t.Fatalf("audit_log rows = %d, want %d", count, headBefore+4)
	}
	verifyAfter, err := audit.Verify(ctx, app, 1)
	if err != nil {
		t.Fatalf("audit.Verify after retention: %v", err)
	}
	if !verifyAfter.OK() || verifyAfter.HeadSeq != headAfter || verifyAfter.Checked != int(headAfter) {
		t.Fatalf("audit.Verify after retention = %+v, want OK head/checked %d", verifyAfter, headAfter)
	}

	// Cases: old resolved reason redacted; NULL stays NULL; boundary, recent,
	// and open cases untouched; resolution_type and other columns preserved.
	requireNullableText(t, "caseChanged escalation_reason",
		queryNullableText(t, ctx, app, `SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.caseChanged),
		ptr("[REDACTED]"))
	if got := queryText(t, ctx, app, `SELECT resolution_type FROM cases WHERE id = $1::uuid`, f.caseChanged); got != "write_off" {
		t.Errorf("caseChanged resolution_type = %q, want write_off", got)
	}
	if got := queryText(t, ctx, app, `SELECT status FROM cases WHERE id = $1::uuid`, f.caseChanged); got != "resolved" {
		t.Errorf("caseChanged status = %q, want resolved", got)
	}
	requireNullableText(t, "caseNull escalation_reason",
		queryNullableText(t, ctx, app, `SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.caseNull), nil)
	if got := queryText(t, ctx, app, `SELECT resolution_type FROM cases WHERE id = $1::uuid`, f.caseNull); got != "duplicate" {
		t.Errorf("caseNull resolution_type = %q, want duplicate", got)
	}
	requireNullableText(t, "caseAlready escalation_reason",
		queryNullableText(t, ctx, app, `SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.caseAlready),
		ptr("[REDACTED]"))
	requireNullableText(t, "caseBoundary escalation_reason",
		queryNullableText(t, ctx, app, `SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.caseBoundary),
		ptr("boundary alice@example.test"))
	requireNullableText(t, "caseRecent escalation_reason",
		queryNullableText(t, ctx, app, `SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.caseRecent),
		ptr("recent alice@example.test"))
	requireNullableText(t, "caseOpen escalation_reason",
		queryNullableText(t, ctx, app, `SELECT escalation_reason FROM cases WHERE id = $1::uuid`, f.caseOpen),
		ptr("open alice@example.test"))
	if got := queryText(t, ctx, app, `SELECT status FROM cases WHERE id = $1::uuid`, f.caseOpen); got != "open" {
		t.Errorf("caseOpen status = %q, want open", got)
	}
	if !queryBool(t, ctx, app, `SELECT resolved_at IS NULL FROM cases WHERE id = $1::uuid`, f.caseOpen) {
		t.Error("caseOpen resolved_at was set")
	}

	// Tool calls: recursive JSON string redaction preserves keys, array order,
	// numbers, booleans, and nulls; hashes and other columns stay untouched.
	changedArgs, changedResult :=
		queryText(t, ctx, app, `SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.toolChanged),
		queryText(t, ctx, app, `SELECT result::text FROM tool_calls WHERE id = $1::uuid`, f.toolChanged)
	requireJSONEqual(t, "toolChanged args", changedArgs,
		`{"memo":"[REDACTED]","customer":{"email":"[REDACTED]","pan":"[REDACTED]","iban":"[REDACTED]"},"amount_minor":12345,"ok":true,"note":null,"items":["[REDACTED]",42,{"code":"[REDACTED]","nested":["[REDACTED]"]}]}`)
	requireJSONEqual(t, "toolChanged result", changedResult,
		`{"data":{"memo":"[REDACTED]"},"count":7,"ok":false,"truncated":null}`)
	requireNullableText(t, "toolChanged error",
		queryNullableText(t, ctx, app, `SELECT error FROM tool_calls WHERE id = $1::uuid`, f.toolChanged),
		ptr("[REDACTED]"))
	if got := queryText(t, ctx, app, `SELECT result_hash FROM tool_calls WHERE id = $1::uuid`, f.toolChanged); got != "result-hash-changed" {
		t.Errorf("toolChanged result_hash = %q, want preserved", got)
	}
	requireNullableText(t, "toolChanged result_canonical_hash",
		queryNullableText(t, ctx, app, `SELECT result_canonical_hash FROM tool_calls WHERE id = $1::uuid`, f.toolChanged),
		ptr("canonical-hash-changed"))
	if got := queryText(t, ctx, app, `SELECT tool_name FROM tool_calls WHERE id = $1::uuid`, f.toolChanged); got != "get_case" {
		t.Errorf("toolChanged tool_name = %q, want get_case", got)
	}
	if got := queryText(t, ctx, app, `SELECT agent_run_id::text FROM tool_calls WHERE id = $1::uuid`, f.toolChanged); got != f.hostRun {
		t.Errorf("toolChanged agent_run_id = %q, want %q", got, f.hostRun)
	}
	if got := queryTime(t, ctx, app, `SELECT started_at FROM tool_calls WHERE id = $1::uuid`, f.toolChanged); !got.Equal(cutoffAt(now, cfg.ToolCallsDays).Add(-4 * time.Second)) {
		t.Errorf("toolChanged started_at = %v, want preserved", got)
	}
	if got := queryInt64(t, ctx, app, `SELECT duration_ms FROM tool_calls WHERE id = $1::uuid`, f.toolChanged); got != 7 {
		t.Errorf("toolChanged duration_ms = %d, want 7", got)
	}

	requireJSONEqual(t, "toolNullErr args",
		queryText(t, ctx, app, `SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.toolNullErr),
		`{"memo":"[REDACTED]"}`)
	requireJSONEqual(t, "toolNullErr result",
		queryText(t, ctx, app, `SELECT result::text FROM tool_calls WHERE id = $1::uuid`, f.toolNullErr),
		`{"text":"[REDACTED]"}`)
	requireNullableText(t, "toolNullErr error",
		queryNullableText(t, ctx, app, `SELECT error FROM tool_calls WHERE id = $1::uuid`, f.toolNullErr), nil)
	if got := queryText(t, ctx, app, `SELECT result_hash FROM tool_calls WHERE id = $1::uuid`, f.toolNullErr); got != "result-hash-null" {
		t.Errorf("toolNullErr result_hash = %q, want preserved", got)
	}
	requireNullableText(t, "toolNullErr result_canonical_hash",
		queryNullableText(t, ctx, app, `SELECT result_canonical_hash FROM tool_calls WHERE id = $1::uuid`, f.toolNullErr), nil)

	requireJSONEqual(t, "toolAlready args",
		queryText(t, ctx, app, `SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.toolAlready),
		`{"memo":"[REDACTED]","count":12,"ok":true}`)
	requireJSONEqual(t, "toolAlready result",
		queryText(t, ctx, app, `SELECT result::text FROM tool_calls WHERE id = $1::uuid`, f.toolAlready),
		`{"items":["[REDACTED]"],"flag":false,"missing":null}`)
	requireNullableText(t, "toolAlready error",
		queryNullableText(t, ctx, app, `SELECT error FROM tool_calls WHERE id = $1::uuid`, f.toolAlready),
		ptr("[REDACTED]"))
	if got := queryText(t, ctx, app, `SELECT result_hash FROM tool_calls WHERE id = $1::uuid`, f.toolAlready); got != "result-hash-already" {
		t.Errorf("toolAlready result_hash = %q, want preserved", got)
	}
	if got := queryText(t, ctx, app, `SELECT result_canonical_hash FROM tool_calls WHERE id = $1::uuid`, f.toolAlready); got != "canonical-hash-already" {
		t.Errorf("toolAlready result_canonical_hash = %q, want preserved", got)
	}

	requireJSONEqual(t, "toolBoundary args",
		queryText(t, ctx, app, `SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.toolBoundary),
		`{"memo":"boundary alice@example.test 4242424242424242"}`)
	requireNullableText(t, "toolBoundary error",
		queryNullableText(t, ctx, app, `SELECT error FROM tool_calls WHERE id = $1::uuid`, f.toolBoundary),
		ptr("boundary error alice@example.test"))
	requireJSONEqual(t, "toolRecent args",
		queryText(t, ctx, app, `SELECT args::text FROM tool_calls WHERE id = $1::uuid`, f.toolRecent),
		`{"memo":"recent alice@example.test"}`)
	requireNullableText(t, "toolRecent error",
		queryNullableText(t, ctx, app, `SELECT error FROM tool_calls WHERE id = $1::uuid`, f.toolRecent),
		ptr("recent error alice@example.test"))

	// llm_calls: response strings redacted; usage, request_hash, model kept.
	requireJSONEqual(t, "llmChanged response",
		queryText(t, ctx, app, `SELECT response::text FROM llm_calls WHERE id = $1::uuid`, f.llmChanged),
		`{"text":"[REDACTED]","tool_calls":[{"name":"[REDACTED]","arguments":"[REDACTED]"}],"stop_reason":"[REDACTED]","n":5,"ok":true,"x":null}`)
	requireJSONEqual(t, "llmChanged usage",
		queryText(t, ctx, app, `SELECT usage::text FROM llm_calls WHERE id = $1::uuid`, f.llmChanged),
		`{"input_tokens":123,"output_tokens":45}`)
	if got := queryText(t, ctx, app, `SELECT request_hash FROM llm_calls WHERE id = $1::uuid`, f.llmChanged); got != "request-hash-changed" {
		t.Errorf("llmChanged request_hash = %q, want preserved", got)
	}
	if got := queryText(t, ctx, app, `SELECT model FROM llm_calls WHERE id = $1::uuid`, f.llmChanged); got != "scripted" {
		t.Errorf("llmChanged model = %q, want scripted", got)
	}
	requireJSONEqual(t, "llmUnchanged response",
		queryText(t, ctx, app, `SELECT response::text FROM llm_calls WHERE id = $1::uuid`, f.llmUnchanged),
		`{"count":123,"ok":true,"items":[],"note":null}`)
	requireJSONEqual(t, "llmBoundary response",
		queryText(t, ctx, app, `SELECT response::text FROM llm_calls WHERE id = $1::uuid`, f.llmBoundary),
		`{"text":"boundary alice@example.test"}`)
	requireJSONEqual(t, "llmRecent response",
		queryText(t, ctx, app, `SELECT response::text FROM llm_calls WHERE id = $1::uuid`, f.llmRecent),
		`{"text":"recent alice@example.test"}`)

	// external_records: raw redacted; raw_hash, source_record_id, and money
	// columns kept.
	requireJSONEqual(t, "extChanged raw",
		queryText(t, ctx, app, `SELECT raw::text FROM external_records WHERE id = $1::uuid`, f.extChanged),
		`{"memo":"[REDACTED]","account":"[REDACTED]","pan":"[REDACTED]","amount_minor":5000,"nested":{"ok":true,"note":null,"tags":["[REDACTED]",42]}}`)
	if got := queryText(t, ctx, app, `SELECT raw_hash FROM external_records WHERE id = $1::uuid`, f.extChanged); got != "raw-hash-changed" {
		t.Errorf("extChanged raw_hash = %q, want preserved", got)
	}
	if got := queryText(t, ctx, app, `SELECT source_record_id FROM external_records WHERE id = $1::uuid`, f.extChanged); got != "m606-rec-old-1" {
		t.Errorf("extChanged source_record_id = %q, want preserved", got)
	}
	if got := queryInt64(t, ctx, app, `SELECT amount_minor FROM external_records WHERE id = $1::uuid`, f.extChanged); got != 5000 {
		t.Errorf("extChanged amount_minor = %d, want 5000", got)
	}
	if got := queryText(t, ctx, app, `SELECT batch_id::text FROM external_records WHERE id = $1::uuid`, f.extChanged); got != f.batchID {
		t.Errorf("extChanged batch_id = %q, want %q", got, f.batchID)
	}
	if got := queryText(t, ctx, app, `SELECT value_date::text FROM external_records WHERE id = $1::uuid`, f.extChanged); got != "2026-09-01" {
		t.Errorf("extChanged value_date = %q, want 2026-09-01", got)
	}
	requireJSONEqual(t, "extUnchanged raw",
		queryText(t, ctx, app, `SELECT raw::text FROM external_records WHERE id = $1::uuid`, f.extUnchanged),
		`{"count":9,"ok":true,"items":["[REDACTED]"],"note":null}`)
	requireJSONEqual(t, "extBoundary raw",
		queryText(t, ctx, app, `SELECT raw::text FROM external_records WHERE id = $1::uuid`, f.extBoundary),
		`{"memo":"boundary alice@example.test"}`)
	requireJSONEqual(t, "extRecent raw",
		queryText(t, ctx, app, `SELECT raw::text FROM external_records WHERE id = $1::uuid`, f.extRecent),
		`{"memo":"recent alice@example.test"}`)
	if got := queryText(t, ctx, app, `SELECT trace_id FROM agent_runs WHERE id = $1::uuid`, f.hostRun); got != "0123456789abcdef0123456789abcdef" {
		t.Errorf("agent_runs.trace_id = %q, want preserved", got)
	}

	// 3. Dry-run after the real run: 0 would-be updates, no writes/audit.
	afterTarget := snapshotTables(t, ctx, app, targetTables)
	afterUntouched := snapshotTables(t, ctx, app, untouchedTables)
	auditThrough := snapshotAuditThrough(t, ctx, app, headAfter)
	headSnapshot := snapshotTable(t, ctx, app, "audit_chain_head", "seq")
	noOpExpectations := make([]tableExpectation, len(expectations))
	for i, e := range expectations {
		noOpExpectations[i] = tableExpectation{e.table, e.eligible, 0, 1, 0, e.cutoff}
	}
	dryAfter, err := Run(ctx, app, Options{Config: cfg, Now: now, DryRun: true})
	if err != nil {
		t.Fatalf("dry-run after retention: %v", err)
	}
	requireReportBasics(t, dryAfter, now, cfg, true)
	requireTableExpectations(t, dryAfter, noOpExpectations)
	if dryAfter.TotalRedactedRows != 0 || len(dryAfter.Tombstones) != 0 {
		t.Fatalf("dry-run after retention = %d redacted / %d tombstones, want 0/0",
			dryAfter.TotalRedactedRows, len(dryAfter.Tombstones))
	}
	requireSameSnapshots(t, "after dry-run again", afterTarget, snapshotTables(t, ctx, app, targetTables))
	requireSameSnapshots(t, "after dry-run again", afterUntouched, snapshotTables(t, ctx, app, untouchedTables))
	if got := snapshotAuditThrough(t, ctx, app, headAfter); got != auditThrough {
		t.Fatal("dry-run after retention changed existing audit rows")
	}
	if got := snapshotTable(t, ctx, app, "audit_chain_head", "seq"); got != headSnapshot {
		t.Fatal("dry-run after retention changed audit_chain_head")
	}

	// 4. Second real run: 0 redacted, no tombstones, head unchanged.
	second, err := Run(ctx, app, Options{Config: cfg, Now: now})
	if err != nil {
		t.Fatalf("second retention run: %v", err)
	}
	requireReportBasics(t, second, now, cfg, false)
	requireTableExpectations(t, second, noOpExpectations)
	if second.TotalRedactedRows != 0 || len(second.Tombstones) != 0 {
		t.Fatalf("second run = %d redacted / %d tombstones, want 0/0",
			second.TotalRedactedRows, len(second.Tombstones))
	}
	requireSameSnapshots(t, "after second run", afterTarget, snapshotTables(t, ctx, app, targetTables))
	requireSameSnapshots(t, "after second run", afterUntouched, snapshotTables(t, ctx, app, untouchedTables))
	if got := queryInt64(t, ctx, app, `SELECT COALESCE(max(seq), 0) FROM audit_chain_head`); got != headAfter {
		t.Fatalf("audit head after second run = %d, want %d", got, headAfter)
	}
	if got := queryInt64(t, ctx, app, `SELECT count(*) FROM audit_log`); got != headAfter {
		t.Fatalf("audit_log rows after second run = %d, want %d", got, headAfter)
	}
	if got := snapshotAuditThrough(t, ctx, app, headAfter); got != auditThrough {
		t.Fatal("second run changed existing audit rows")
	}
	verifySecond, err := audit.Verify(ctx, app, 1)
	if err != nil {
		t.Fatalf("audit.Verify after second run: %v", err)
	}
	if !verifySecond.OK() || verifySecond.HeadSeq != headAfter {
		t.Fatalf("audit.Verify after second run = %+v, want OK head %d", verifySecond, headAfter)
	}
}

// TestRetentionBatchSizeOverrideIntegration proves keyset batching with a
// small --batch-size override: 4 eligible rows in 2 batches, one unchanged
// row, one tombstone per changed batch with rows_redacted 2 and 1, and the
// effective policy/config hash recorded.
func TestRetentionBatchSizeOverrideIntegration(t *testing.T) {
	ctx := context.Background()
	d := testdb.New(t)
	app := openRetentionAppPool(t, d)
	now := testNow()
	cfg := config.DefaultRetentionConfig()
	eff := cfg
	eff.BatchSize = 2

	caseID := seedCase(t, ctx, app, "open", ptr("host case"), now.Add(-100*24*time.Hour), nil, nil)
	var runID string
	if err := app.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at)
		 VALUES ($1::uuid, 'scripted', 'prompt-v1', $2) RETURNING id::text`,
		caseID, now.Add(-100*24*time.Hour)).Scan(&runID); err != nil {
		t.Fatalf("seed agent run: %v", err)
	}
	callsCutoff := cutoffAt(now, cfg.ToolCallsDays)
	seedToolCall(t, ctx, app, runID, 1, callsCutoff.Add(-4*time.Second),
		`{"memo":"one alice@example.test"}`, `{"out":"one"}`, "hash-one", ptr("canon-one"),
		ptr("error one"))
	seedToolCall(t, ctx, app, runID, 2, callsCutoff.Add(-3*time.Second),
		`{"memo":"two alice@example.test"}`, `{"out":"two"}`, "hash-two", ptr("canon-two"),
		ptr("error two"))
	seedToolCall(t, ctx, app, runID, 3, callsCutoff.Add(-2*time.Second),
		`{"memo":"[REDACTED]","count":3}`, `{"items":["[REDACTED]"]}`, "hash-three",
		ptr("canon-three"), ptr("[REDACTED]"))
	seedToolCall(t, ctx, app, runID, 4, callsCutoff.Add(-time.Second),
		`{"memo":"four alice@example.test"}`, `{"out":"four"}`, "hash-four", ptr("canon-four"),
		ptr("error four"))

	report, err := Run(ctx, app, Options{Config: cfg, Now: now, BatchSize: 2})
	if err != nil {
		t.Fatalf("retention with batch override: %v", err)
	}
	requireReportBasics(t, report, now, eff, false)
	if report.Policy.BatchSize != 2 || report.Policy != eff {
		t.Fatalf("policy = %+v, want effective batch_size 2", report.Policy)
	}
	if report.ConfigHash != eff.Hash() || report.ConfigHash == cfg.Hash() {
		t.Fatalf("config_hash = %s, want effective config hash %s", report.ConfigHash, eff.Hash())
	}
	expectations := []tableExpectation{
		{"cases", 0, 0, 0, 0, cutoffAt(now, cfg.CasesDays)},
		{"tool_calls", 4, 3, 2, 2, cutoffAt(now, cfg.ToolCallsDays)},
		{"llm_calls", 0, 0, 0, 0, cutoffAt(now, cfg.LLMCallsDays)},
		{"external_records", 0, 0, 0, 0, cutoffAt(now, cfg.ExternalRecordsDays)},
	}
	requireTableExpectations(t, report, expectations)
	if report.TotalRedactedRows != 3 || len(report.Tombstones) != 2 {
		t.Fatalf("report total/tombstones = %d/%d, want 3/2",
			report.TotalRedactedRows, len(report.Tombstones))
	}

	rows := loadTombstoneRows(t, ctx, app, 0)
	if len(rows) != 2 {
		t.Fatalf("audit tombstones = %d, want 2", len(rows))
	}
	if rows[0].entityID != rows[1].entityID || !uuidV4Re.MatchString(rows[0].entityID) {
		t.Fatalf("tombstone entity ids = %q/%q, want one shared v4 UUID", rows[0].entityID, rows[1].entityID)
	}
	for i, row := range rows {
		if row.seq != int64(i+1) {
			t.Errorf("tombstone[%d].seq = %d, want %d", i, row.seq, i+1)
		}
		if row.actorType != "system" || row.actorID != "retention" ||
			row.action != "retention.redact" || row.entityType != "tool_calls" ||
			row.traceID != nil || !row.beforeNull {
			t.Errorf("tombstone[%d] metadata = %+v", i, row)
		}
		payload := parseTombstonePayload(t, row.afterText)
		wantRows := 2
		if i == 1 {
			wantRows = 1
		}
		if payload.Table != "tool_calls" || payload.RowsRedacted != wantRows ||
			payload.Batch != i+1 || payload.Config != eff ||
			payload.ConfigHash != eff.Hash() ||
			payload.Cutoff != formatTimestamp(callsCutoff) {
			t.Errorf("tombstone[%d] payload = %+v, want rows=%d batch=%d config=%+v",
				i, payload, wantRows, i+1, eff)
		}
		top := report.Tombstones[i]
		if top.Table != "tool_calls" || top.Seq != row.seq || top.ID != row.id {
			t.Errorf("report tombstones[%d] = %+v, want seq=%d id=%s", i, top, row.seq, row.id)
		}
		tableTombstones := report.Tables[1].Tombstones
		if i < len(tableTombstones) && (tableTombstones[i].Seq != row.seq || tableTombstones[i].ID != row.id) {
			t.Errorf("report table tombstones[%d] = %+v, want seq=%d id=%s",
				i, tableTombstones[i], row.seq, row.id)
		}
	}
	if count := queryInt64(t, ctx, app, `SELECT count(*) FROM tool_calls WHERE args::text LIKE '%alice@example.test%'`); count != 0 {
		t.Errorf("redacted tool calls still contain seeded email: %d", count)
	}
	verify, err := audit.Verify(ctx, app, 1)
	if err != nil {
		t.Fatalf("audit.Verify after batch run: %v", err)
	}
	if !verify.OK() || verify.HeadSeq != 2 || verify.Checked != 2 {
		t.Fatalf("audit.Verify after batch run = %+v, want OK head/checked 2", verify)
	}
}

// TestRetentionLockBusyIntegration proves single-flight: a second run while
// the retention advisory lock is held returns ErrLockBusy without writing, and
// the lock is released afterward so a new run can proceed.
func TestRetentionLockBusyIntegration(t *testing.T) {
	ctx := context.Background()
	d := testdb.New(t)
	app := openRetentionAppPool(t, d)
	cfg := config.DefaultRetentionConfig()
	now := testNow()

	conn, err := app.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire app connection: %v", err)
	}
	locked := false
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, retentionLockKey).Scan(&locked); err != nil {
		conn.Release()
		t.Fatalf("acquire retention lock: %v", err)
	}
	if !locked {
		conn.Release()
		t.Fatal("pg_try_advisory_lock returned false on a fresh database")
	}
	released := false
	unlock := func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = conn.Exec(unlockCtx, `SELECT pg_advisory_unlock($1)`, retentionLockKey)
		conn.Release()
	}
	defer func() {
		if !released {
			unlock()
		}
	}()

	if _, err := Run(ctx, app, Options{Config: cfg, Now: now}); !errors.Is(err, ErrLockBusy) {
		t.Fatalf("Run while lock held error = %v, want ErrLockBusy", err)
	}
	if count := queryInt64(t, ctx, app, `SELECT count(*) FROM audit_log`); count != 0 {
		t.Fatalf("busy run wrote %d audit rows, want 0", count)
	}

	unlock()
	released = true
	report, err := Run(ctx, app, Options{Config: cfg, Now: now, DryRun: true})
	if err != nil {
		t.Fatalf("Run after lock release: %v", err)
	}
	if report.TotalRedactedRows != 0 || len(report.Tables) != 4 {
		t.Fatalf("Run after lock release report = %+v, want empty 4-table report", report)
	}
}
