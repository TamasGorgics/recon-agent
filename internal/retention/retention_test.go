// covers: FIN-60, FIN-61, FIN-62

package retention

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

func testNow() time.Time {
	return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
}

func TestCutoffStrictlyOlder(t *testing.T) {
	loc := time.FixedZone("UTC-5", -5*60*60)
	local := time.Date(2026, 12, 22, 7, 0, 0, 0, loc)
	got := cutoffAt(local, 90)
	want := time.Date(2026, 9, 23, 12, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("cutoffAt(%v, 90) = %v, want %v", local, got, want)
	}
	if got.Location() != time.UTC {
		t.Fatalf("cutoff location = %v, want UTC", got.Location())
	}
	if isOlderThan(got, got) {
		t.Fatal("a timestamp equal to the cutoff must not be eligible (strict <)")
	}
	if !isOlderThan(got.Add(-time.Second), got) {
		t.Fatal("a timestamp one second older than the cutoff must be eligible")
	}
	if isOlderThan(got.Add(time.Second), got) {
		t.Fatal("a timestamp one second newer than the cutoff must not be eligible")
	}
}

func TestRedactJSONRecursivePreservation(t *testing.T) {
	raw := []byte(`{"memo":"wire to alice@example.test","customer":{"email":"alice@example.test","pan":"4242424242424242","iban":"NL91ABNA0417164300"},"amount_minor":12345,"ratio":1.5,"ok":true,"flag":false,"note":null,"items":["synthetic PAN 4242 4242 4242 4242",42,{"code":"psp_clearing_usd","nested":["memo text"]}]}`)
	original := string(raw)
	out, changed, err := redactJSON(raw)
	if err != nil {
		t.Fatalf("redactJSON: %v", err)
	}
	if !changed {
		t.Fatal("redactJSON reported unchanged for a payload with strings")
	}
	if string(raw) != original {
		t.Fatal("redactJSON mutated its input slice")
	}

	wantRaw := `{"memo":"[REDACTED]","customer":{"email":"[REDACTED]","pan":"[REDACTED]","iban":"[REDACTED]"},"amount_minor":12345,"ratio":1.5,"ok":true,"flag":false,"note":null,"items":["[REDACTED]",42,{"code":"[REDACTED]","nested":["[REDACTED]"]}]}`
	var gotVal, wantVal any
	if err := unmarshalUseNumber(out, &gotVal); err != nil {
		t.Fatalf("redacted output is not valid JSON: %v (%s)", err, out)
	}
	if err := unmarshalUseNumber([]byte(wantRaw), &wantVal); err != nil {
		t.Fatalf("decode expected JSON: %v", err)
	}
	if !reflect.DeepEqual(gotVal, wantVal) {
		t.Fatalf("redacted JSON = %s\nwant %s", out, wantRaw)
	}
	if strings.Contains(string(out), "alice@example.test") ||
		strings.Contains(string(out), "4242424242424242") ||
		strings.Contains(string(out), "NL91ABNA0417164300") {
		t.Fatalf("redacted JSON still contains seeded PII: %s", out)
	}

	// Already-redacted output is idempotent: a second pass changes nothing
	// and returns the same bytes.
	again, changedAgain, err := redactJSON(out)
	if err != nil {
		t.Fatalf("second redactJSON: %v", err)
	}
	if changedAgain {
		t.Fatal("second redactJSON reported a change")
	}
	if !bytes.Equal(again, out) {
		t.Fatalf("second redactJSON output = %s, want unchanged %s", again, out)
	}

	// No string values: unchanged, no rewrite.
	noStrings := []byte(`{"amount":123,"ok":true,"flag":false,"note":null,"items":[],"nested":{}}`)
	out, changed, err = redactJSON(noStrings)
	if err != nil {
		t.Fatalf("redactJSON no strings: %v", err)
	}
	if changed {
		t.Fatal("redactJSON changed a payload with no string values")
	}
	if !bytes.Equal(out, noStrings) {
		t.Fatalf("redactJSON no strings output = %s, want original bytes", out)
	}

	// Marker-only strings: no change.
	markerOnly := []byte(`{"memo":"[REDACTED]","nested":["[REDACTED]"]}`)
	out, changed, err = redactJSON(markerOnly)
	if err != nil {
		t.Fatalf("redactJSON marker-only: %v", err)
	}
	if changed {
		t.Fatal("redactJSON changed a payload whose strings are already [REDACTED]")
	}
	if !bytes.Equal(out, markerOnly) {
		t.Fatalf("redactJSON marker-only output = %s, want original bytes", out)
	}
}

func TestRedactJSONTopLevelAndErrors(t *testing.T) {
	out, changed, err := redactJSON([]byte(`"secret"`))
	if err != nil {
		t.Fatalf("redactJSON top-level string: %v", err)
	}
	if !changed || string(out) != `"[REDACTED]"` {
		t.Fatalf("redactJSON top-level string = %s changed=%t, want \"[REDACTED]\" true", out, changed)
	}
	out, changed, err = redactJSON([]byte(`"[REDACTED]"`))
	if err != nil {
		t.Fatalf("redactJSON top-level marker: %v", err)
	}
	if changed || string(out) != `"[REDACTED]"` {
		t.Fatalf("redactJSON top-level marker = %s changed=%t, want unchanged false", out, changed)
	}
	for _, bad := range []string{"", "{", `{"a":}`, `{} {}`, `{"a":1} trailing`} {
		if _, _, err := redactJSON([]byte(bad)); err == nil {
			t.Errorf("redactJSON(%q) returned nil error, want invalid JSON error", bad)
		}
	}
}

func TestRedactNullableText(t *testing.T) {
	if got, changed := redactNullableText(nil); changed || got != "" {
		t.Fatalf("redactNullableText(nil) = %q changed=%t, want unchanged", got, changed)
	}
	marker := RedactedMarker
	if got, changed := redactNullableText(&marker); changed || got != "" {
		t.Fatalf("redactNullableText([REDACTED]) = %q changed=%t, want unchanged", got, changed)
	}
	for _, value := range []string{"hello", "", "alice@example.test", "  spaced  "} {
		v := value
		got, changed := redactNullableText(&v)
		if !changed || got != RedactedMarker {
			t.Errorf("redactNullableText(%q) = %q changed=%t, want %q true", value, got, changed, RedactedMarker)
		}
	}
}

func TestResolveOptionsAndEffectiveHash(t *testing.T) {
	now := testNow()
	cfg := config.DefaultRetentionConfig()

	if _, _, err := resolveOptions(Options{Config: cfg}); err == nil {
		t.Fatal("resolveOptions accepted a zero now")
	}
	if _, _, err := resolveOptions(Options{Config: cfg, Now: now, BatchSize: -1}); err == nil {
		t.Fatal("resolveOptions accepted a negative batch size")
	}
	if _, _, err := resolveOptions(Options{Config: cfg, Now: now, BatchSize: config.MaxRetentionBatchSize + 1}); err == nil {
		t.Fatal("resolveOptions accepted a batch size above the maximum")
	}
	bad := cfg
	bad.CasesDays = 0
	if _, _, err := resolveOptions(Options{Config: bad, Now: now}); err == nil {
		t.Fatal("resolveOptions accepted an invalid retention config")
	} else if !strings.Contains(err.Error(), "retention.cases_days") {
		t.Fatalf("invalid config error = %v, want retention.cases_days context", err)
	}

	eff, gotNow, err := resolveOptions(Options{Config: cfg, Now: now})
	if err != nil {
		t.Fatalf("resolveOptions default: %v", err)
	}
	if !gotNow.Equal(now) || gotNow.Location() != time.UTC {
		t.Fatalf("resolved now = %v, want UTC %v", gotNow, now)
	}
	if eff != cfg {
		t.Fatalf("effective config = %+v, want config unchanged %+v", eff, cfg)
	}

	for _, batch := range []int{config.MinRetentionBatchSize, config.MaxRetentionBatchSize} {
		eff, _, err := resolveOptions(Options{Config: cfg, Now: now, BatchSize: batch})
		if err != nil {
			t.Fatalf("resolveOptions batch %d: %v", batch, err)
		}
		if eff.BatchSize != batch {
			t.Fatalf("effective batch size = %d, want %d", eff.BatchSize, batch)
		}
	}

	override := 2
	eff, _, err = resolveOptions(Options{Config: cfg, Now: now, BatchSize: override})
	if err != nil {
		t.Fatalf("resolveOptions override: %v", err)
	}
	if eff.BatchSize != override {
		t.Fatalf("effective batch size = %d, want %d", eff.BatchSize, override)
	}
	if eff.Hash() == cfg.Hash() {
		t.Fatal("config hash did not change when the batch-size override changed the effective policy")
	}
	sum := sha256.Sum256([]byte(`{"ledger_years":7,"audit_years":7,"cases_days":90,"tool_calls_days":30,"llm_calls_days":30,"external_records_days":90,"batch_size":2}`))
	if want := hex.EncodeToString(sum[:]); eff.Hash() != want {
		t.Fatalf("effective config hash = %s, want %s", eff.Hash(), want)
	}
}

func TestReportJSONShape(t *testing.T) {
	now := testNow()
	cfg := config.DefaultRetentionConfig()
	report := newReport(now, false, cfg)
	b, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal empty report: %v", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("report is not a JSON object: %v (%s)", err, b)
	}
	for _, key := range []string{
		"schema_version", "now", "dry_run", "config_hash", "policy",
		"tables", "total_redacted_rows", "tombstones",
	} {
		if _, ok := doc[key]; !ok {
			t.Errorf("report JSON missing key %q: %s", key, b)
		}
	}
	if len(doc) != 8 {
		t.Errorf("report JSON has %d keys, want 8: %s", len(doc), b)
	}
	if string(doc["schema_version"]) != "1" {
		t.Errorf("schema_version = %s, want 1", doc["schema_version"])
	}
	if string(doc["dry_run"]) != "false" {
		t.Errorf("dry_run = %s, want false", doc["dry_run"])
	}
	wantNow, _ := json.Marshal(formatTimestamp(now))
	if !bytes.Equal(doc["now"], wantNow) {
		t.Errorf("now = %s, want %s", doc["now"], wantNow)
	}
	wantHash, _ := json.Marshal(cfg.Hash())
	if !bytes.Equal(doc["config_hash"], wantHash) {
		t.Errorf("config_hash = %s, want %s", doc["config_hash"], wantHash)
	}
	if string(doc["tables"]) != "[]" {
		t.Errorf("tables = %s, want [] (empty arrays not null)", doc["tables"])
	}
	if string(doc["tombstones"]) != "[]" {
		t.Errorf("tombstones = %s, want [] (empty arrays not null)", doc["tombstones"])
	}
	if string(doc["total_redacted_rows"]) != "0" {
		t.Errorf("total_redacted_rows = %s, want 0", doc["total_redacted_rows"])
	}
	var policy config.RetentionConfig
	if err := json.Unmarshal(doc["policy"], &policy); err != nil {
		t.Fatalf("decode policy: %v", err)
	}
	if policy != cfg {
		t.Errorf("policy = %+v, want %+v", policy, cfg)
	}

	report = newReport(now, true, cfg)
	report.Tables = append(report.Tables, TableReport{
		Table:        "cases",
		Cutoff:       formatTimestamp(cutoffAt(now, cfg.CasesDays)),
		EligibleRows: 2,
		RedactedRows: 1,
		Batches:      1,
		Tombstones:   make([]TombstoneRef, 0),
	})
	b, err = json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal populated report: %v", err)
	}
	if !strings.Contains(string(b), `"tombstones":[]`) {
		t.Fatalf("table tombstones array is null or missing: %s", b)
	}
	var tableDoc struct {
		DryRun bool `json:"dry_run"`
		Tables []struct {
			Table        string            `json:"table"`
			Cutoff       string            `json:"cutoff"`
			EligibleRows int               `json:"eligible_rows"`
			RedactedRows int               `json:"redacted_rows"`
			Batches      int               `json:"batches"`
			Tombstones   []json.RawMessage `json:"tombstones"`
		} `json:"tables"`
	}
	if err := json.Unmarshal(b, &tableDoc); err != nil {
		t.Fatalf("decode populated report: %v", err)
	}
	if !tableDoc.DryRun || len(tableDoc.Tables) != 1 || tableDoc.Tables[0].Tombstones == nil {
		t.Fatalf("populated report = %s, want dry_run true and one table with non-nil tombstones array", b)
	}
	if tableDoc.Tables[0].Table != "cases" || tableDoc.Tables[0].EligibleRows != 2 ||
		tableDoc.Tables[0].RedactedRows != 1 || tableDoc.Tables[0].Batches != 1 {
		t.Fatalf("table report = %+v", tableDoc.Tables[0])
	}
}

func TestTombstoneEntryShapeAndNoPII(t *testing.T) {
	now := testNow()
	cfg := config.DefaultRetentionConfig()
	runID := "12345678-1234-4234-8234-123456789012"
	actor, err := audit.SystemActor("retention")
	if err != nil {
		t.Fatalf("retention actor: %v", err)
	}
	cutoff := cutoffAt(now, cfg.ToolCallsDays)
	cutoffText := formatTimestamp(cutoff)
	entry := tombstoneEntry(actor, runID, "tool_calls", cutoffText, cfg.Hash(), 3, 2, cfg, now)

	if got := entry.Actor.String(); got != "system:retention" {
		t.Fatalf("actor = %q, want system:retention", got)
	}
	if entry.Action != "retention.redact" {
		t.Fatalf("action = %q, want retention.redact", entry.Action)
	}
	if entry.EntityType != "tool_calls" || entry.EntityID != runID {
		t.Fatalf("entity = %q/%q, want tool_calls/%s", entry.EntityType, entry.EntityID, runID)
	}
	if entry.Before != nil {
		t.Fatalf("Before = %v, want nil", entry.Before)
	}
	if entry.TraceID != nil {
		t.Fatalf("TraceID = %v, want nil", *entry.TraceID)
	}
	if !entry.Timestamp.UTC().Equal(now) {
		t.Fatalf("Timestamp = %v, want %v", entry.Timestamp, now)
	}

	raw, err := json.Marshal(entry.After)
	if err != nil {
		t.Fatalf("marshal tombstone After: %v", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("tombstone After is not a JSON object: %v (%s)", err, raw)
	}
	for _, key := range []string{"table", "cutoff", "config_hash", "rows_redacted", "batch", "config"} {
		if _, ok := doc[key]; !ok {
			t.Errorf("tombstone After missing key %q: %s", key, raw)
		}
	}
	if len(doc) != 6 {
		t.Errorf("tombstone After has %d keys, want 6: %s", len(doc), raw)
	}
	var after struct {
		Table        string                 `json:"table"`
		Cutoff       string                 `json:"cutoff"`
		ConfigHash   string                 `json:"config_hash"`
		RowsRedacted int                    `json:"rows_redacted"`
		Batch        int                    `json:"batch"`
		Config       config.RetentionConfig `json:"config"`
	}
	if err := json.Unmarshal(raw, &after); err != nil {
		t.Fatalf("decode tombstone After: %v", err)
	}
	if after.Table != "tool_calls" || after.Cutoff != cutoffText ||
		after.ConfigHash != cfg.Hash() || after.RowsRedacted != 3 ||
		after.Batch != 2 || after.Config != cfg {
		t.Fatalf("tombstone After = %+v, want table/cutoff/hash/3/2/config", after)
	}
	if _, err := time.Parse(time.RFC3339, after.Cutoff); err != nil {
		t.Fatalf("tombstone cutoff %q is not RFC3339: %v", after.Cutoff, err)
	}
	for _, forbidden := range []string{
		"alice@example.test", "4242424242424242", "NL91ABNA0417164300",
		"memo", "row_id", "source_record_id",
	} {
		if strings.Contains(string(raw), forbidden) {
			t.Errorf("tombstone After contains forbidden token %q: %s", forbidden, raw)
		}
	}
}

func TestRetentionLockKeyDistinct(t *testing.T) {
	if retentionLockKey == 0 {
		t.Fatal("retentionLockKey is zero")
	}
	if retentionLockKey == 0x7265636f6e617564 { // audit chainLockKey ("reconaud")
		t.Fatal("retentionLockKey collides with the audit chain advisory lock")
	}
	if retentionLockKey == 0x7265636f6e7064 { // periods periodLockKey ("reconpd")
		t.Fatal("retentionLockKey collides with the periods advisory lock")
	}
	if retentionLockKey != 0x7265636f6e726574 { // "reconret"
		t.Fatalf("retentionLockKey = %#x, want 0x7265636f6e726574", retentionLockKey)
	}
}

func unmarshalUseNumber(raw []byte, out *any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON value")
		}
		return err
	}
	return nil
}
