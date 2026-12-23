// covers: FIN-60, FIN-61, FIN-62

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/retention"
)

const retentionUnitNow = "2026-12-22T12:00:00Z"

func retentionClearCLIEnv(t *testing.T) {
	t.Helper()
	t.Setenv("CONFIG_FILE", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_APP_URL", "")
	t.Setenv("DATABASE_TEST_URL", "")
	t.Setenv("DATABASE_AGENT_URL", "")
	t.Setenv("POLICY_FILE", "")
}

func TestRetentionHelpAndUsageErrors(t *testing.T) {
	retentionClearCLIEnv(t)

	var out bytes.Buffer
	if err := runRetentionTo(context.Background(), []string{"run", "--help"}, &out); err != nil {
		t.Fatalf("retention run --help: %v", err)
	}
	help := out.String()
	for _, want := range []string{
		"usage: recon retention run",
		"--now RFC3339",
		"--dry-run",
		"--json",
		"--batch-size N",
		"exit: 0 completed",
		"1 runtime failure",
		"2 usage/config/connection/lock-busy error",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help output does not contain %q:\n%s", want, help)
		}
	}
	if strings.Contains(help, "flag: help requested") {
		t.Errorf("help output leaks the flag package error:\n%s", help)
	}

	out.Reset()
	if err := runRetentionTo(context.Background(), []string{"help"}, &out); err != nil {
		t.Fatalf("retention help: %v", err)
	}
	for _, want := range []string{"usage: recon retention", "Commands:", "run"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("group help does not contain %q:\n%s", want, out.String())
		}
	}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "missing command", args: nil,
			want: "missing command"},
		{name: "unknown subcommand", args: []string{"prune"},
			want: "unknown retention command"},
		{name: "unknown flag", args: []string{"run", "--nope"},
			want: "flag provided but not defined"},
		{name: "non integer batch size", args: []string{"run", "--batch-size", "abc"},
			want: `invalid value "abc"`},
		{name: "zero batch size", args: []string{"run", "--batch-size", "0"},
			want: "--batch-size must be between 1 and 10000"},
		{name: "negative batch size", args: []string{"run", "--batch-size", "-2"},
			want: "--batch-size must be between 1 and 10000"},
		{name: "batch size above maximum", args: []string{"run", "--batch-size", "10001"},
			want: "--batch-size must be between 1 and 10000"},
		{name: "bad now garbage", args: []string{"run", "--now", "yesterday"},
			want: "--now"},
		{name: "bad now date only", args: []string{"run", "--now", "2026-12-22"},
			want: "--now"},
		{name: "bad now missing offset", args: []string{"run", "--now", "2026-12-22T12:00:00"},
			want: "--now"},
		{name: "unexpected argument", args: []string{"run", "--dry-run", "extra"},
			want: "unexpected argument"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := runRetentionTo(context.Background(), tc.args, &buf)
			if err == nil {
				t.Fatalf("runRetentionTo(%v) = nil, want an error", tc.args)
			}
			if code := exitCode(err); code != 2 {
				t.Fatalf("exit code = %d, want 2 (%v)", code, err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.want)
			}
			if buf.Len() != 0 {
				t.Fatalf("usage error wrote to stdout: %q", buf.String())
			}
		})
	}
}

func TestRetentionParseNow(t *testing.T) {
	wall := time.Date(2026, 12, 22, 10, 0, 0, 0, time.FixedZone("UTC-5", -5*60*60))
	wallUTC := wall.UTC()
	got, err := parseRetentionNow("", func() time.Time { return wall })
	if err != nil {
		t.Fatalf("parseRetentionNow(empty): %v", err)
	}
	if !got.Equal(wallUTC) || got.Location() != time.UTC {
		t.Fatalf("parseRetentionNow(empty) = %v, want UTC %v", got, wallUTC)
	}

	cases := []struct {
		name  string
		value string
		want  time.Time
	}{
		{name: "east offset", value: "2026-12-22T14:00:00+02:00",
			want: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)},
		{name: "west offset", value: "2026-12-22T07:00:00-05:00",
			want: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)},
		{name: "zulu", value: "2026-12-22T12:00:00Z",
			want: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)},
		{name: "fractional seconds", value: "2026-12-22T14:00:00.123456+02:00",
			want: time.Date(2026, 12, 22, 12, 0, 0, 123456000, time.UTC)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRetentionNow(tc.value, time.Now)
			if err != nil {
				t.Fatalf("parseRetentionNow(%q): %v", tc.value, err)
			}
			if !got.Equal(tc.want) || got.Location() != time.UTC {
				t.Fatalf("parseRetentionNow(%q) = %v, want UTC %v", tc.value, got, tc.want)
			}
		})
	}

	for _, value := range []string{
		"yesterday",
		"2026-12-22",
		"2026-12-22T12:00:00",
		"2026-13-22T12:00:00Z",
	} {
		if _, err := parseRetentionNow(value, time.Now); err == nil {
			t.Errorf("parseRetentionNow(%q) = nil error, want error", value)
		}
	}
}

func TestRetentionRequiresAppURLAndIgnoresOtherConfig(t *testing.T) {
	retentionClearCLIEnv(t)

	var out bytes.Buffer
	err := runRetentionTo(context.Background(),
		[]string{"run", "--now", retentionUnitNow}, &out)
	if err == nil {
		t.Fatal("retention run without database.app_url = nil, want an error")
	}
	if code := exitCode(err); code != 2 {
		t.Fatalf("exit code = %d, want 2 (%v)", code, err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "database.app_url") || !strings.Contains(msg, "DATABASE_APP_URL") {
		t.Fatalf("error = %q, want database.app_url/DATABASE_APP_URL guidance", msg)
	}
	if strings.Contains(msg, "database.url is required") {
		t.Fatalf("error = %q, want no database.url requirement", msg)
	}
	if strings.Contains(msg, "policy.file is required") {
		t.Fatalf("error = %q, want no policy.file requirement", msg)
	}
	if out.Len() != 0 {
		t.Fatalf("missing app URL wrote to stdout: %q", out.String())
	}

	// An AppURL-only config with no DATABASE_URL or POLICY_FILE must reach the
	// role-pool opener, not fail generic config validation. The bad DSN stops
	// before any network connection, and an offset --now must parse first.
	t.Setenv("DATABASE_APP_URL", "not-a-dsn")
	out.Reset()
	err = runRetentionTo(context.Background(),
		[]string{"run", "--now", "2026-12-22T14:00:00+02:00"}, &out)
	if err == nil {
		t.Fatal("retention run with a malformed app DSN = nil, want an error")
	}
	if code := exitCode(err); code != 2 {
		t.Fatalf("exit code = %d, want 2 (%v)", code, err)
	}
	msg = err.Error()
	if !strings.Contains(msg, "application role") {
		t.Fatalf("error = %q, want the application-role open to be reached", msg)
	}
	if strings.Contains(msg, "database.url is required") ||
		strings.Contains(msg, "policy.file is required") {
		t.Fatalf("error = %q, rejected AppURL-only config for unrelated settings", msg)
	}
	if strings.Contains(msg, "--now") {
		t.Fatalf("error = %q, offset --now was rejected", msg)
	}
	if out.Len() != 0 {
		t.Fatalf("bad DSN wrote to stdout: %q", out.String())
	}
}

func TestRetentionConfigValidationIsExitTwo(t *testing.T) {
	retentionClearCLIEnv(t)
	t.Setenv("DATABASE_APP_URL", "not-a-dsn")

	invalidTTL := filepath.Join(t.TempDir(), "retention-zero.yaml")
	if err := os.WriteFile(invalidTTL, []byte("retention:\n  cases_days: 0\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	t.Setenv("CONFIG_FILE", invalidTTL)

	var out bytes.Buffer
	err := runRetentionTo(context.Background(),
		[]string{"run", "--now", retentionUnitNow}, &out)
	if err == nil {
		t.Fatal("retention run with retention.cases_days: 0 = nil, want an error")
	}
	if code := exitCode(err); code != 2 {
		t.Fatalf("exit code = %d, want 2 (%v)", code, err)
	}
	if !strings.Contains(err.Error(), "retention.cases_days") {
		t.Fatalf("error = %q, want it to name retention.cases_days", err)
	}
	if out.Len() != 0 {
		t.Fatalf("invalid config wrote to stdout: %q", out.String())
	}

	unknownKey := filepath.Join(t.TempDir(), "retention-unknown.yaml")
	if err := os.WriteFile(unknownKey,
		[]byte("retention:\n  cases_days: 30\n  unknown_key: 1\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	t.Setenv("CONFIG_FILE", unknownKey)
	out.Reset()
	err = runRetentionTo(context.Background(),
		[]string{"run", "--now", retentionUnitNow}, &out)
	if err == nil {
		t.Fatal("retention run with an unknown retention key = nil, want an error")
	}
	if code := exitCode(err); code != 2 {
		t.Fatalf("exit code = %d, want 2 (%v)", code, err)
	}
	if !strings.Contains(err.Error(), "parse config file") {
		t.Fatalf("error = %q, want a strict YAML parse error", err)
	}
	if out.Len() != 0 {
		t.Fatalf("unknown config key wrote to stdout: %q", out.String())
	}
}

func TestRetentionReportRenderers(t *testing.T) {
	cfg := config.DefaultRetentionConfig()
	report := retention.Report{
		SchemaVersion: retention.SchemaVersion,
		Now:           retentionUnitNow,
		DryRun:        true,
		ConfigHash:    cfg.Hash(),
		Policy:        cfg,
		Tables: []retention.TableReport{
			{
				Table:        "cases",
				Cutoff:       "2026-09-23T12:00:00Z",
				EligibleRows: 3,
				RedactedRows: 1,
				Batches:      2,
				Tombstones: []retention.TombstoneRef{
					{Seq: 2, ID: "audit-tombstone-2"},
				},
			},
			{
				Table:        "tool_calls",
				Cutoff:       "2026-11-22T12:00:00Z",
				EligibleRows: 2,
				RedactedRows: 0,
				Batches:      1,
				Tombstones:   []retention.TombstoneRef{},
			},
		},
		TotalRedactedRows: 1,
		Tombstones: []retention.Tombstone{
			{Table: "cases", Seq: 2, ID: "audit-tombstone-2"},
		},
	}

	var jsonOut bytes.Buffer
	if err := writeRetentionJSON(&jsonOut, report); err != nil {
		t.Fatalf("writeRetentionJSON: %v", err)
	}
	encoded := jsonOut.String()
	if strings.Count(encoded, "\n") != 1 || !strings.HasSuffix(encoded, "\n") {
		t.Fatalf("JSON output is not one line: %q", encoded)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(encoded), &raw); err != nil {
		t.Fatalf("decode JSON: %v\n%s", err, encoded)
	}
	retentionRequireKeys(t, "report", raw,
		"schema_version", "now", "dry_run", "config_hash", "policy",
		"tables", "total_redacted_rows", "tombstones")

	var policyRaw map[string]json.RawMessage
	if err := json.Unmarshal(raw["policy"], &policyRaw); err != nil {
		t.Fatalf("decode policy: %v", err)
	}
	retentionRequireKeys(t, "policy", policyRaw,
		"ledger_years", "audit_years", "cases_days", "tool_calls_days",
		"llm_calls_days", "external_records_days", "batch_size")

	var tablesRaw []map[string]json.RawMessage
	if err := json.Unmarshal(raw["tables"], &tablesRaw); err != nil {
		t.Fatalf("decode tables: %v", err)
	}
	if len(tablesRaw) != 2 {
		t.Fatalf("tables length = %d, want 2", len(tablesRaw))
	}
	retentionRequireKeys(t, "table", tablesRaw[0],
		"table", "cutoff", "eligible_rows", "redacted_rows", "batches", "tombstones")
	if got := strings.TrimSpace(string(tablesRaw[0]["tombstones"])); got != `[{"seq":2,"id":"audit-tombstone-2"}]` {
		t.Fatalf("table tombstones = %s", got)
	}
	if got := strings.TrimSpace(string(tablesRaw[1]["tombstones"])); got != "[]" {
		t.Fatalf("empty table tombstones = %s, want []", got)
	}
	if got := strings.TrimSpace(string(raw["tombstones"])); got != `[{"table":"cases","seq":2,"id":"audit-tombstone-2"}]` {
		t.Fatalf("top-level tombstones = %s", got)
	}
	if strings.TrimSpace(string(raw["schema_version"])) != "1" ||
		strings.TrimSpace(string(raw["now"])) != `"2026-12-22T12:00:00Z"` ||
		strings.TrimSpace(string(raw["dry_run"])) != "true" {
		t.Fatalf("unexpected JSON header fields: %s", encoded)
	}

	// The zero report must still render empty arrays, never null.
	var emptyJSON bytes.Buffer
	if err := writeRetentionJSON(&emptyJSON, retention.Report{}); err != nil {
		t.Fatalf("writeRetentionJSON(zero): %v", err)
	}
	var emptyRaw map[string]json.RawMessage
	if err := json.Unmarshal(emptyJSON.Bytes(), &emptyRaw); err != nil {
		t.Fatalf("decode zero report JSON: %v", err)
	}
	if string(emptyRaw["tables"]) != "[]" || string(emptyRaw["tombstones"]) != "[]" {
		t.Fatalf("zero report null arrays: %s", emptyJSON.String())
	}

	var human bytes.Buffer
	if err := writeRetentionHuman(&human, report); err != nil {
		t.Fatalf("writeRetentionHuman: %v", err)
	}
	wantHuman := "retention run: OK dry_run=true now=2026-12-22T12:00:00Z config_hash=" +
		cfg.Hash() + " tables=2 total_redacted_rows=1 tombstones=1\n" +
		"  cases cutoff=2026-09-23T12:00:00Z eligible=3 redacted=1 batches=2 tombstones=1\n" +
		"  tool_calls cutoff=2026-11-22T12:00:00Z eligible=2 redacted=0 batches=1 tombstones=0\n"
	if human.String() != wantHuman {
		t.Fatalf("human output = %q, want %q", human.String(), wantHuman)
	}

	for _, token := range []string{
		"alice@example.test", "4242424242424242", "4242 4242 4242 4242",
		"NL91ABNA0417164300", "bob@example.test", "carol@example.test",
	} {
		if strings.Contains(encoded, token) || strings.Contains(human.String(), token) {
			t.Fatalf("renderer output leaked seeded PII token %q", token)
		}
	}

	var failing retentionFailWriter
	if err := writeRetentionJSON(failing, report); err == nil {
		t.Fatal("writeRetentionJSON with a failing writer = nil, want an error")
	}
	if err := writeRetentionHuman(failing, report); err == nil {
		t.Fatal("writeRetentionHuman with a failing writer = nil, want an error")
	}
}

func TestRetentionDispatch(t *testing.T) {
	var out bytes.Buffer
	err := runTo(context.Background(), []string{"retention", "prune"}, &out)
	if err == nil {
		t.Fatal("runTo(retention prune) = nil, want an unknown subcommand error")
	}
	if code := exitCode(err); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("unknown subcommand wrote to stdout: %q", out.String())
	}

	out.Reset()
	if err := runRetentionTo(context.Background(), []string{"help"}, &out); err != nil {
		t.Fatalf("retention help: %v", err)
	}
	if !strings.Contains(out.String(), "usage: recon retention") {
		t.Fatalf("retention help = %q", out.String())
	}

	out.Reset()
	if err := runTo(context.Background(), []string{"help"}, &out); err != nil {
		t.Fatalf("recon help: %v", err)
	}
	for _, want := range []string{"retention run", "usage: recon retention run"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("top-level help does not list %q:\n%s", want, out.String())
		}
	}
}

func retentionRequireKeys(t *testing.T, what string, raw map[string]json.RawMessage, want ...string) {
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

type retentionFailWriter struct{}

func (retentionFailWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
