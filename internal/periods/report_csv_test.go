package periods

import (
	"bytes"
	"encoding/csv"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var updatePeriodGolden = flag.Bool("update", false, "update the period-close CSV golden")

// periodCSVHeader is the frozen §6.2 column order.
const periodCSVHeader = "section,scope_id,currency,as_of_date,ledger_balance_minor," +
	"ledger_only_minor,statement_closing_minor,external_only_minor,unexplained_minor," +
	"case_coverage_minor,suspense_coverage_minor,coverage_status,break_id,side,delta_minor," +
	"case_id,case_status,integrity_run_id,integrity_status,integrity_run_date,history_seq," +
	"history_action,history_actor,history_at,history_reason"

// goldenPeriodReport is the fixed-id, fixed-clock report behind the byte-stable
// CSV golden. Collections are deliberately unsorted to prove the renderer
// sorts every section deterministically.
func goldenPeriodReport() Report {
	closedAt := time.Date(2026, time.June, 1, 10, 0, 0, 0, time.UTC)
	closedBy := "user-1"
	const (
		periodID  = "11111111-1111-4111-8111-111111111111"
		scopeA    = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		scopeB    = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
		breakA    = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
		breakB    = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
		caseA     = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
		integrity = "ffffffff-ffff-4fff-8fff-ffffffffffff"
	)
	return Report{
		Period: ReportPeriod{
			ID: periodID, StartDate: "2026-05-01", EndDate: "2026-05-31",
			Status: "closed", ClosedAt: &closedAt, ClosedBy: &closedBy,
		},
		GeneratedAt: time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC),
		Scopes: []ReportScope{
			{
				ScopeID: scopeB, Currency: "EUR", AsOfDate: "2026-05-31",
				LedgerBalanceMinor: 50_000, StatementClosingMinor: 50_000,
				CoverageStatus: CoverageTiedOut,
			},
			{
				ScopeID: scopeA, Currency: "USD", AsOfDate: "2026-05-31",
				LedgerBalanceMinor: 100_000, LedgerOnlyMinor: 250,
				StatementClosingMinor: 99_250, ExternalOnlyMinor: 0,
				UnexplainedMinor: 1_000, CaseCoverageMinor: 1_500,
				SuspenseCoverageMinor: 0, CoverageStatus: CoverageCovered,
			},
		},
		OpenItems: []ReportOpenItem{
			{
				BreakID: breakB, ScopeID: scopeB, Side: "duplicate",
				DeltaMinor: 100, Currency: "EUR",
			},
			{
				BreakID: breakA, ScopeID: scopeA, Side: "amount_mismatch",
				DeltaMinor: -1_000, Currency: "USD", CaseID: caseA,
				CaseStatus: "escalated",
			},
		},
		History: []ReportHistory{
			{
				Seq: 2, Action: "period.reopen", ActorType: "human", ActorID: "user-2",
				At:     time.Date(2026, time.June, 2, 9, 30, 0, 0, time.UTC),
				Reason: `reopened "rounding", then fixed`,
			},
			{
				Seq: 1, Action: "period.close", ActorType: "human", ActorID: "user-1",
				At: closedAt,
			},
		},
		Integrity: ReportIntegrity{
			RunID: integrity, Status: "passed", RunDate: "2026-05-31",
		},
	}
}

// covers: FIN-56, FIN-57
func TestRenderCSVGolden(t *testing.T) {
	path := filepath.Join("testdata", "golden", "period_close.csv")
	got, err := RenderCSV(goldenPeriodReport())
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	if *updatePeriodGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create golden dir: %v", err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run go test ./internal/periods -run TestRenderCSVGolden -update): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("CSV golden mismatch; run with -update, review the diff, then re-run.\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

// covers: FIN-56, FIN-57
func TestRenderCSVHeaderAndSections(t *testing.T) {
	document, err := RenderCSV(goldenPeriodReport())
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	text := string(document)
	if strings.Contains(text, "\r") {
		t.Fatalf("CSV contains CR line endings:\n%q", text)
	}
	if !strings.HasSuffix(text, "\n") {
		t.Fatal("CSV does not end with a newline")
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if lines[0] != periodCSVHeader {
		t.Fatalf("header = %q, want %q", lines[0], periodCSVHeader)
	}
	if len(lines) != 8 {
		t.Fatalf("CSV lines = %d, want header + 2 scopes + 2 open items + integrity + 2 history = 8 lines", len(lines))
	}

	records, err := csv.NewReader(bytes.NewReader(document)).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if got := len(records[0]); got != 25 {
		t.Fatalf("column count = %d, want 25", got)
	}
	sections := make([]string, 0, len(records)-1)
	for _, record := range records[1:] {
		if len(record) != 25 {
			t.Fatalf("row %q has %d columns, want 25", record[0], len(record))
		}
		sections = append(sections, record[0])
	}
	want := []string{"scope", "scope", "open_item", "open_item", "integrity", "history", "history"}
	if strings.Join(sections, ",") != strings.Join(want, ",") {
		t.Fatalf("sections = %v, want %v", sections, want)
	}
}

// covers: FIN-56, FIN-57
func TestRenderCSVQuotesReasonAndFormulas(t *testing.T) {
	cases := []struct {
		name   string
		reason string
		want   string
	}{
		{name: "comma and quote", reason: `fix "rounding", then reopen`, want: `fix "rounding", then reopen`},
		{name: "equals", reason: "=SUM(A1:A2)", want: "'=SUM(A1:A2)"},
		{name: "plus", reason: "+1+cmd", want: "'+1+cmd"},
		{name: "minus", reason: "-2-3", want: "'-2-3"},
		{name: "at", reason: "@SUM(A1)", want: "'@SUM(A1)"},
		{name: "newline", reason: "line one\nline two", want: "line one\nline two"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := Report{
				History: []ReportHistory{{
					Seq: 1, Action: "period.reopen", ActorType: "human", ActorID: "user-1",
					At: time.Date(2026, time.June, 2, 9, 30, 0, 0, time.UTC), Reason: tc.reason,
				}},
			}
			document, err := RenderCSV(report)
			if err != nil {
				t.Fatalf("RenderCSV: %v", err)
			}
			records, err := csv.NewReader(bytes.NewReader(document)).ReadAll()
			if err != nil {
				t.Fatalf("parse CSV: %v", err)
			}
			if got := len(records); got != 2 {
				t.Fatalf("records = %d, want header + history", got)
			}
			if got := records[1][24]; got != tc.want {
				t.Fatalf("history_reason = %q, want %q", got, tc.want)
			}
			if got := records[1][22]; got != "human:user-1" {
				t.Fatalf("history_actor = %q, want %q", got, "human:user-1")
			}
			if got := records[1][23]; got != "2026-06-02T09:30:00Z" {
				t.Fatalf("history_at = %q, want RFC3339 UTC", got)
			}
		})
	}
}

// covers: FIN-56, FIN-57
func TestRenderCSVEmptyIntegrityAndCollectionsAreDeterministic(t *testing.T) {
	report := Report{
		Scopes: []ReportScope{
			{ScopeID: "scope-b", Currency: "USD", CoverageStatus: CoverageTiedOut},
			{ScopeID: "scope-a", Currency: "USD", CoverageStatus: CoverageTiedOut},
		},
	}
	first, err := RenderCSV(report)
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	reversed, err := RenderCSV(Report{
		Scopes: []ReportScope{
			{ScopeID: "scope-a", Currency: "USD", CoverageStatus: CoverageTiedOut},
			{ScopeID: "scope-b", Currency: "USD", CoverageStatus: CoverageTiedOut},
		},
	})
	if err != nil {
		t.Fatalf("RenderCSV reversed: %v", err)
	}
	if !bytes.Equal(first, reversed) {
		t.Fatal("reversed scope input rendered different CSV bytes")
	}
	records, err := csv.NewReader(bytes.NewReader(first)).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("records = %d, want header + two scopes (no empty integrity row)", len(records))
	}
	for _, record := range records[1:] {
		if record[0] != "scope" || record[1] != "scope-a" && record[1] != "scope-b" {
			t.Fatalf("unexpected scope row %v", record)
		}
		for _, index := range []int{12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24} {
			if record[index] != "" {
				t.Fatalf("scope row column %d = %q, want empty", index, record[index])
			}
		}
	}
}
