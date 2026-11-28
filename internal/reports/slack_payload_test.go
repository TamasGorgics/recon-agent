package reports

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNewDailyReportPayloadBounded(t *testing.T) {
	payload := NewDailyReportPayload(buildFixture(t))
	if payload.Date != "2026-11-27" {
		t.Fatalf("date = %q", payload.Date)
	}
	if payload.Totals.Matched != 110 || payload.Totals.ExternalCandidates != 130 {
		t.Fatalf("totals = %+v", payload.Totals)
	}
	if payload.MatchRateBPS == nil || *payload.MatchRateBPS != 8462 {
		t.Fatalf("match rate = %v", payload.MatchRateBPS)
	}
	if len(payload.TopCauses) != 3 {
		t.Fatalf("top causes = %+v, want 3", payload.TopCauses)
	}
	for _, cause := range payload.TopCauses {
		if cause.Detected != 2 {
			t.Fatalf("top cause = %+v, want detected 2", cause)
		}
	}
	if payload.AgingTotal != 8 || payload.AgingAmountMinor != 4100 {
		t.Fatalf("aging = %d/%d", payload.AgingTotal, payload.AgingAmountMinor)
	}
	if payload.IntegrityStatus != "passed" {
		t.Fatalf("integrity status = %q", payload.IntegrityStatus)
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

// TestNewDailyReportPayloadKeepsSignedAgingAmount proves the aging amount is a
// signed net-minor sum: projection and JSON marshal preserve a negative value,
// and Validate accepts it because it is not a count.
func TestNewDailyReportPayloadKeepsSignedAgingAmount(t *testing.T) {
	inputs := fixtureInputs()
	inputs.Breaks = []Break{{
		ID: "break-negative", Side: SideAmountMismatch, Status: "open",
		DetectedAt: fixtureBusinessDate, DeltaMinor: -125,
		MinValueDate: &fixtureBusinessDate,
	}}
	report := buildReport(t, inputs)
	if got := report.Aging.Total.AmountMinor; got != -125 {
		t.Fatalf("report aging amount = %d, want the signed -125", got)
	}

	payload := NewDailyReportPayload(report)
	if payload.AgingTotal != 1 || payload.AgingAmountMinor != -125 {
		t.Fatalf("aging = %d/%d, want 1/-125", payload.AgingTotal, payload.AgingAmountMinor)
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("negative aging payload rejected: %v", err)
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(encoded), `"aging_amount_minor":-125`) {
		t.Fatalf("JSON did not preserve the signed aging amount: %s", encoded)
	}
}

func TestDailyReportPayloadJSONIsBoundedAndPIIFree(t *testing.T) {
	payload := NewDailyReportPayload(buildFixture(t))
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := string(encoded)
	for _, hidden := range []string{"4111", "customer memo", "do not print", "rationale"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("payload contains %q: %s", hidden, text)
		}
	}
	for _, key := range []string{
		`"date"`, `"totals"`, `"match_rate_bps"`, `"top_causes"`,
		`"aging_total"`, `"aging_amount_minor"`, `"integrity_status"`,
	} {
		if !strings.Contains(text, key) {
			t.Fatalf("payload is missing %s: %s", key, text)
		}
	}
}

func TestDailyReportPayloadValidation(t *testing.T) {
	valid := func() DailyReportPayload {
		return DailyReportPayload{
			Date: "2026-11-27",
			Totals: SlackTotals{
				LedgerCandidates: 1, ExternalCandidates: 1, Matched: 1,
			},
			MatchRateBPS:    int64Pointer(10000),
			TopCauses:       []SlackCause{{Side: SideLedgerOnly, Detected: 1}},
			AgingTotal:      1,
			IntegrityStatus: "passed",
		}
	}
	if err := valid().Validate(); err != nil {
		t.Fatalf("valid payload rejected: %v", err)
	}
	cases := []struct {
		name    string
		mutate  func(*DailyReportPayload)
		wantErr string
	}{
		{"bad date", func(p *DailyReportPayload) { p.Date = "2026-1-1" }, ""},
		{"negative matched count", func(p *DailyReportPayload) { p.Totals.Matched = -1 }, "counts must be non-negative"},
		{"negative unmatched ledger count", func(p *DailyReportPayload) { p.Totals.UnmatchedLedger = -1 }, "counts must be non-negative"},
		{"negative aging total", func(p *DailyReportPayload) { p.AgingTotal = -1 }, "counts must be non-negative"},
		{"negative top cause", func(p *DailyReportPayload) {
			p.TopCauses = []SlackCause{{Side: SideLedgerOnly, Detected: -1}}
		}, "top_causes count is negative"},
		{"rate over range", func(p *DailyReportPayload) { p.MatchRateBPS = int64Pointer(10001) }, ""},
		{"unknown side", func(p *DailyReportPayload) { p.TopCauses = []SlackCause{{Side: "root_cause", Detected: 1}} }, ""},
		{"duplicate side", func(p *DailyReportPayload) {
			p.TopCauses = []SlackCause{{Side: SideLedgerOnly, Detected: 1}, {Side: SideLedgerOnly, Detected: 2}}
		}, ""},
		{"unknown integrity", func(p *DailyReportPayload) { p.IntegrityStatus = "skipped" }, ""},
	}
	for _, test := range cases {
		payload := valid()
		test.mutate(&payload)
		err := payload.Validate()
		if err == nil {
			t.Fatalf("%s: payload accepted", test.name)
		}
		if test.wantErr != "" && !strings.Contains(err.Error(), test.wantErr) {
			t.Fatalf("%s: error = %q, want %q", test.name, err, test.wantErr)
		}
	}
}

func TestTopicDailyReport(t *testing.T) {
	if TopicDailyReport != "report.daily" {
		t.Fatalf("TopicDailyReport = %q", TopicDailyReport)
	}
}

func int64Pointer(value int64) *int64 { return &value }
