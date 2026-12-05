package periods

import (
	"encoding/json"
	"testing"
	"time"
)

func reportDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// covers: FIN-56, FIN-57
func TestBuildReportAssemblesDeterministicModel(t *testing.T) {
	asOf := reportDate(2026, time.May, 31)
	closedAt := reportDate(2026, time.June, 1)
	closedBy := "user-1"
	period := Period{
		ID:        "period-1",
		StartDate: reportDate(2026, time.May, 1),
		EndDate:   reportDate(2026, time.May, 31),
		Status:    "closed",
		ClosedAt:  &closedAt,
		ClosedBy:  &closedBy,
	}

	// Inputs are deliberately unsorted and the coverage facts are a separate
	// slice so the assembler proves it joins by scope and sorts deterministically.
	tieoutFacts := []scopeFacts{
		{
			ScopeID:          "scope-b",
			Currency:         "USD",
			AsOfDate:         &asOf,
			LedgerBalance:    -1000,
			LedgerOnly:       200,
			StatementClosing: -1500,
			ExternalOnly:     0,
			Unexplained:      500,
			CoverageStatus:   CoverageUncovered,
		},
		{
			ScopeID:          "scope-a",
			Currency:         "EUR",
			AsOfDate:         &asOf,
			LedgerBalance:    100,
			StatementClosing: 100,
			Unexplained:      0,
			CoverageStatus:   CoverageTiedOut,
		},
	}
	coverageFacts := []scopeFacts{
		{
			ScopeID:          "scope-b",
			CaseCoverage:     600,
			SuspenseCoverage: 0,
			CoverageStatus:   CoverageCovered,
		},
	}
	integrity := integrityFacts{RunID: "run-1", Status: "passed", RunDate: &asOf}
	openItems := []ReportOpenItem{
		{
			BreakID:    "break-b",
			ScopeID:    "scope-b",
			Side:       "amount_mismatch",
			DeltaMinor: -500,
			Currency:   "USD",
			CaseID:     "case-b",
			CaseStatus: "escalated",
		},
		{
			BreakID:    "break-a",
			ScopeID:    "scope-a",
			Side:       "duplicate",
			DeltaMinor: 100,
			Currency:   "EUR",
			CaseID:     "case-a",
			CaseStatus: "waiting_info",
		},
	}
	history := []ReportHistory{
		{
			Seq:       2,
			Action:    "period.reopen",
			ActorType: "human",
			ActorID:   "user-1",
			At:        time.Date(2026, time.June, 2, 10, 0, 0, 0, time.UTC),
			Reason:    "fix",
		},
		{
			Seq:       1,
			Action:    "period.close",
			ActorType: "human",
			ActorID:   "user-1",
			At:        closedAt,
		},
	}

	report := buildReport(period, tieoutFacts, coverageFacts, integrity, openItems, history)
	report.GeneratedAt = time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC)

	if got, want := len(report.Scopes), 2; got != want {
		t.Fatalf("scopes = %d, want %d", got, want)
	}
	if report.Scopes[0].ScopeID != "scope-a" || report.Scopes[1].ScopeID != "scope-b" {
		t.Fatalf("scopes not sorted by id: %+v", report.Scopes)
	}
	if report.Scopes[1].CaseCoverageMinor != 600 ||
		report.Scopes[1].CoverageStatus != CoverageCovered {
		t.Fatalf("coverage facts not merged: %+v", report.Scopes[1])
	}
	if report.Scopes[0].AsOfDate != "2026-05-31" || report.Scopes[0].UnexplainedMinor != 0 {
		t.Fatalf("scope-a fact = %+v", report.Scopes[0])
	}
	if got := report.OpenItems[0].BreakID; got != "break-a" {
		t.Fatalf("open items not sorted by scope/break: %+v", report.OpenItems)
	}
	if got, want := []int64{report.History[0].Seq, report.History[1].Seq}, []int64{1, 2}; got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("history seq order = %v, want %v", got, want)
	}
	if report.Integrity.RunID != "run-1" || report.Integrity.RunDate != "2026-05-31" {
		t.Fatalf("integrity = %+v", report.Integrity)
	}

	got, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	want := `{"period":{"id":"period-1","start_date":"2026-05-01","end_date":"2026-05-31",` +
		`"status":"closed","closed_at":"2026-06-01T00:00:00Z","closed_by":"user-1"},` +
		`"generated_at":"2026-06-15T12:00:00Z",` +
		`"scopes":[` +
		`{"scope_id":"scope-a","currency":"EUR","as_of_date":"2026-05-31","ledger_balance_minor":100,` +
		`"ledger_only_minor":0,"statement_closing_minor":100,"external_only_minor":0,` +
		`"unexplained_minor":0,"case_coverage_minor":0,"suspense_coverage_minor":0,` +
		`"coverage_status":"tied_out"},` +
		`{"scope_id":"scope-b","currency":"USD","as_of_date":"2026-05-31","ledger_balance_minor":-1000,` +
		`"ledger_only_minor":200,"statement_closing_minor":-1500,"external_only_minor":0,` +
		`"unexplained_minor":500,"case_coverage_minor":600,"suspense_coverage_minor":0,` +
		`"coverage_status":"covered"}],` +
		`"open_items":[` +
		`{"break_id":"break-a","scope_id":"scope-a","side":"duplicate","delta_minor":100,` +
		`"currency":"EUR","case_id":"case-a","case_status":"waiting_info"},` +
		`{"break_id":"break-b","scope_id":"scope-b","side":"amount_mismatch","delta_minor":-500,` +
		`"currency":"USD","case_id":"case-b","case_status":"escalated"}],` +
		`"history":[` +
		`{"seq":1,"action":"period.close","actor_type":"human","actor_id":"user-1",` +
		`"at":"2026-06-01T00:00:00Z","reason":""},` +
		`{"seq":2,"action":"period.reopen","actor_type":"human","actor_id":"user-1",` +
		`"at":"2026-06-02T10:00:00Z","reason":"fix"}],` +
		`"integrity":{"run_id":"run-1","status":"passed","run_date":"2026-05-31"}}`
	if string(got) != want {
		t.Fatalf("report JSON =\n%s\nwant\n%s", got, want)
	}
}

// covers: FIN-56, FIN-57
func TestBuildReportEmptyCollectionsAreArrays(t *testing.T) {
	period := Period{
		ID:        "period-1",
		StartDate: reportDate(2026, time.May, 1),
		EndDate:   reportDate(2026, time.May, 31),
		Status:    "open",
	}
	report := buildReport(period, nil, nil, integrityFacts{}, nil, nil)
	got, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	want := `{"period":{"id":"period-1","start_date":"2026-05-01","end_date":"2026-05-31",` +
		`"status":"open","closed_at":null,"closed_by":null},` +
		`"generated_at":"0001-01-01T00:00:00Z","scopes":[],"open_items":[],"history":[],` +
		`"integrity":{"run_id":"","status":"","run_date":""}}`
	if string(got) != want {
		t.Fatalf("empty report JSON =\n%s\nwant\n%s", got, want)
	}
}
