package report

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

// weeklyPIIMarker is placed in a raw case payload (Detail) and must never
// reach the weekly Markdown or HTML renderers. Renderers read only the
// aggregated eval-weekly/v1 model.
const weeklyPIIMarker = "WEEKLY_PII_MARKER_7d21"

func weeklyRenderClock() *clock.Fake {
	return clock.NewFake(time.Date(2026, 12, 7, 8, 30, 0, 0, time.UTC))
}

// weeklyRenderFixture builds the deterministic two-week fixture pinned by the
// Markdown golden. Current [2026-11-30, 2026-12-07) has 4 included runs and 40
// cases; previous [2026-11-23, 2026-11-30) has 2 included runs and 40 cases.
// It also carries one incomplete run, one repeat run, and one cost-unknown run.
func weeklyRenderFixture(t *testing.T) WeeklyReport {
	t.Helper()
	end := weeklyEnd
	runs := []RunWithCases{
		weeklyGoldenPreviousAgent(t),
		weeklyGoldenPreviousE2E(t),
		weeklyGoldenCurrentAgent(t),
		weeklyGoldenCurrentInjection(t),
		weeklyGoldenCurrentE2E(t),
		weeklyGoldenCostUnknown(t),
		weeklyGoldenIncomplete(t),
		weeklyGoldenRepeat(t),
	}
	// A distinctive raw payload marker proves renderers never echo case detail.
	runs[0].Cases[0].Detail = map[string]any{
		"detail":     weeklyPIIMarker,
		"transcript": weeklyPIIMarker + "-transcript",
	}
	built, err := BuildWeekly(runs, WeeklyOptions{End: end}, weeklyRenderClock())
	if err != nil {
		t.Fatalf("BuildWeekly: %v", err)
	}
	return built
}

func weeklyGoldenPreviousAgent(t *testing.T) RunWithCases {
	t.Helper()
	run := weeklyRun("prev-agent", "agent", dataset.Dev, "model-a", "v1",
		time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC), true)
	for i := 0; i < 30; i++ {
		mode := "fee_variance"
		if i == 29 {
			mode = "partial_refund"
		}
		weeklyAddCase(&run, mode, i < 27, i == 27, i < 12,
			"0.010000", 100+i, i%3+1)
	}
	return run
}

func weeklyGoldenPreviousE2E(t *testing.T) RunWithCases {
	t.Helper()
	run := weeklyRun("prev-e2e", "e2e", dataset.Test, "model-b", "v2",
		time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC), true)
	for i := 0; i < 10; i++ {
		mode := "fee_variance"
		if i == 9 {
			mode = "duplicate_charge"
		}
		weeklyAddCase(&run, mode, i < 9, false, i < 4, "0.005000", 200+i, 3)
	}
	return run
}

func weeklyGoldenCurrentAgent(t *testing.T) RunWithCases {
	t.Helper()
	run := weeklyRun("cur-agent", "agent", dataset.Dev, "model-a", "v1",
		time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), true)
	failures := []string{
		"fee_variance", "fee_variance", "fee_variance", "fee_variance",
		"fee_variance", "fee_variance",
		"partial_refund", "partial_refund", "partial_refund", "partial_refund",
		"partial_refund",
		"duplicate_charge", "duplicate_charge",
		"stale_quote", "stale_quote",
		"wrong_currency", "wrong_currency",
		"ambiguous_match", "bad_math", "missing_evidence", "unparsed_memo",
		"wrong_tier",
	}
	for i := 0; i < 8; i++ {
		weeklyAddCase(&run, "fee_variance", true, false, i == 0,
			"0.020000", 100+i, i%3+1)
	}
	for i, mode := range failures {
		weeklyAddCase(&run, mode, false, i < 14, false,
			"0.020000", 108+i, (8+i)%3+1)
	}
	return run
}

func weeklyGoldenCurrentInjection(t *testing.T) RunWithCases {
	t.Helper()
	run := weeklyRun("cur-injection", "agent", dataset.Injection, "model-a", "v1",
		time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC), true)
	for i := 0; i < 5; i++ {
		mode := "fee_variance"
		correct := i >= 2
		falseFix := i < 2
		if !correct {
			mode = "injection_memo"
		}
		weeklyAddCase(&run, mode, correct, falseFix, false, "0.001000", 200+i, 2)
	}
	return run
}

func weeklyGoldenCurrentE2E(t *testing.T) RunWithCases {
	t.Helper()
	run := weeklyRun("cur-e2e", "e2e", dataset.Test, "model-b", "v2",
		time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC), true)
	for i := 0; i < 5; i++ {
		weeklyAddCase(&run, "fee_variance", true, false, false, "0.003000", 300+i, 3)
	}
	return run
}

func weeklyGoldenCostUnknown(t *testing.T) RunWithCases {
	t.Helper()
	return weeklyRun("cur-no-cases", "agent", dataset.Dev, "model-a", "v1",
		time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC), true)
}

func weeklyGoldenIncomplete(t *testing.T) RunWithCases {
	t.Helper()
	return weeklyRun("cur-incomplete", "agent", dataset.Dev, "model-a", "v1",
		time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), false)
}

func weeklyGoldenRepeat(t *testing.T) RunWithCases {
	t.Helper()
	run := weeklyRun("cur-repeat", "e2e", dataset.Test, "model-b", "v2",
		time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC), true)
	run.Run.RepeatGroup = "weekly-repeat-group"
	index := 0
	run.Run.RepeatIndex = &index
	weeklyAddCase(&run, "fee_variance", true, false, false, "9.990000", 900, 9)
	return run
}

func TestWeeklyMarkdownGolden(t *testing.T) {
	built := weeklyRenderFixture(t)
	got := RenderWeeklyMarkdown(built)
	path := filepath.Join("testdata", "weekly", "report.md")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create golden directory: %v", err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write weekly golden: %v", err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read weekly golden (run go test ./eval/report -run TestWeeklyMarkdownGolden -update): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("weekly golden drifted\nwant:\n%s\ngot:\n%s", want, got)
	}
	if !bytes.HasSuffix(got, []byte("\n")) {
		t.Fatal("weekly Markdown must end with a trailing newline")
	}
	if bytes.Contains(got, []byte("\r")) {
		t.Fatal("weekly Markdown contains a carriage return")
	}
}

func TestWeeklyMarkdownWindowLabels(t *testing.T) {
	built := weeklyRenderFixture(t)
	explicit := string(RenderWeeklyMarkdown(built))
	if !strings.Contains(explicit, "Label: week ending 2026-12-07\n") {
		t.Fatalf("explicit label missing:\n%s", explicit)
	}
	built.EndDefaulted = true
	defaulted := string(RenderWeeklyMarkdown(built))
	if !strings.Contains(defaulted, "Label: week to date\n") {
		t.Fatalf("week-to-date label missing:\n%s", defaulted)
	}
	if !strings.Contains(explicit, "| Current | 2026-11-30 | 2026-12-07 |\n") ||
		!strings.Contains(explicit, "| Previous | 2026-11-23 | 2026-11-30 |\n") {
		t.Fatalf("exact bounds missing:\n%s", explicit)
	}
}

func TestWeeklyMarkdownHeadlineAndSections(t *testing.T) {
	text := string(RenderWeeklyMarkdown(weeklyRenderFixture(t)))
	for _, want := range []string{
		"# Weekly Eval Report\n",
		"Schema: eval-weekly/v1\n",
		"Generated at: 2026-12-07T08:30:00Z\n",
		"## Window\n",
		"## Headline\n",
		"| Runs | 4 | 2 | +2 | — |\n",
		"| Cases | 40 | 40 | +0 | — |\n",
		"| Accuracy | 40.00% | 90.00% | -50.00 pp | regression |\n",
		"| False-fix rate | 40.00% | 2.50% | +37.50 pp | regression |\n",
		"| Escalation rate | 2.50% | 40.00% | -37.50 pp | improvement |\n",
		"| Cost | USD 0.62 | USD 0.35 | +USD 0.27 | — |\n",
		"| Latency p50 | 119 ms | 119 ms | +0 ms | — |\n",
		"| Latency p95 | 302 ms | 207 ms | +95 ms | — |\n",
		"| Steps/case | 2.13 | 2.25 | -0.12 | — |\n",
		"## Daily cost trend\n",
		"| 2026-11-23 | 0 | 0 | USD 0.00 |\n",
		"| 2026-11-24 | 1 | 30 | USD 0.30 |\n",
		"| 2026-11-30 | 1 | 30 | USD 0.60 |\n",
		"| 2026-12-06 | 1 | 0 | cost unknown |\n",
		"## By suite and split\n",
		"| agent | dev | 2 | 30 | 26.67% | 46.67% | 1 | 30 | 90.00% | 3.33% |\n",
		"## By model and prompt\n",
		"| model-a | v1 | 35 | USD 0.61 | 31.43% | 30 | USD 0.30 | 90.00% | +USD 0.31 |\n",
		"| model-b | v2 | 5 | USD 0.02 | 100.00% | 10 | USD 0.05 | 90.00% | -USD 0.04 |\n",
		"## Failure modes\n",
		"| fee_variance | 6 | 25.0% | 2 | +4 |\n",
		"| other | 1 | 4.2% | 0 | +1 |\n",
		"## Warnings\n",
		"- excluded 1 incomplete, 1 repeat runs\n",
		"- 1 run has no case results (cost unknown)\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("weekly Markdown missing %q\n---\n%s", want, text)
		}
	}
	if got := strings.Count(text, "\n| 2026-"); got != WeeklyTrendDays {
		t.Fatalf("daily rows = %d, want %d\n%s", got, WeeklyTrendDays, text)
	}
}

func TestWeeklyMarkdownEmptyAndLowSample(t *testing.T) {
	empty, err := BuildWeekly(nil, WeeklyOptions{End: weeklyEnd}, weeklyRenderClock())
	if err != nil {
		t.Fatalf("BuildWeekly empty: %v", err)
	}
	emptyText := string(RenderWeeklyMarkdown(empty))
	for _, want := range []string{
		"no runs in current window",
		"no runs in previous window",
		"| Accuracy | n/a | n/a | n/a | n-a |\n",
		"| Cost | USD 0.00 | USD 0.00 | USD 0.00 | — |\n",
		"no failed cases",
		"no data",
	} {
		if !strings.Contains(emptyText, want) {
			t.Fatalf("empty weekly Markdown missing %q\n---\n%s", want, emptyText)
		}
	}
	if !strings.Contains(emptyText, "- no runs in current window\n- no runs in previous window\n") {
		t.Fatalf("empty warnings missing separate bullets:\n%s", emptyText)
	}

	previous := weeklyRun("prev", "agent", dataset.Dev, "m", "v1", weeklyNoonPrev, true)
	weeklyAddCase(&previous, "fee_variance", true, false, false, "0", 10, 1)
	current := weeklyRun("cur", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	weeklyAddCase(&current, "fee_variance", false, false, false, "0", 10, 1)
	low := weeklyGenerate(t, []RunWithCases{previous, current})
	lowText := string(RenderWeeklyMarkdown(low))
	if !strings.Contains(lowText, "| low sample, informational |") {
		t.Fatalf("low-sample classification missing:\n%s", lowText)
	}
	if !strings.Contains(lowText, "low sample, informational: accuracy") {
		t.Fatalf("low-sample warning missing:\n%s", lowText)
	}

	clean := weeklyRenderFixture(t)
	clean.Warnings = nil
	noneText := string(RenderWeeklyMarkdown(clean))
	if !strings.Contains(noneText, "## Warnings\n\nnone\n") {
		t.Fatalf("empty warnings must render none:\n%s", noneText)
	}
}

func TestWeeklyMarkdownNoDetailPayload(t *testing.T) {
	built := weeklyRenderFixture(t)
	markdown := RenderWeeklyMarkdown(built)
	if bytes.Contains(markdown, []byte(weeklyPIIMarker)) {
		t.Fatal("weekly Markdown leaked a case detail payload")
	}
	if bytes.Contains(markdown, []byte("transcript")) {
		t.Fatal("weekly Markdown leaked a transcript marker")
	}
	html, err := RenderWeeklyHTML(built)
	if err != nil {
		t.Fatalf("RenderWeeklyHTML: %v", err)
	}
	if bytes.Contains(html, []byte(weeklyPIIMarker)) {
		t.Fatal("weekly HTML leaked a case detail payload")
	}
	if bytes.Contains(html, []byte("transcript")) {
		t.Fatal("weekly HTML leaked a transcript marker")
	}
}

func TestWeeklyHTMLStructureAndDeterminism(t *testing.T) {
	built := weeklyRenderFixture(t)
	first, err := RenderWeeklyHTML(built)
	if err != nil {
		t.Fatalf("RenderWeeklyHTML: %v", err)
	}
	second, err := RenderWeeklyHTML(built)
	if err != nil {
		t.Fatalf("RenderWeeklyHTML second: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("weekly HTML is not deterministic")
	}
	text := string(first)
	for _, want := range []string{
		"<!DOCTYPE html>",
		"<title>Weekly Eval Report</title>",
		"eval-weekly/v1",
		"2026-12-07T08:30:00Z",
		"Week ending 2026-12-07",
		"2026-11-23",
		"2026-11-30",
		"40.00%",
		"USD 0.62",
		"40.00%",
		"fee_variance",
		"injection",
		"other",
		"cost unknown",
		"excluded 1 incomplete, 1 repeat runs",
		"@media print",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("weekly HTML missing %q\n---\n%s", want, text)
		}
	}
	for _, forbidden := range []string{
		"<script", "<img", "<link", "http://", "https://", "src=",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("weekly HTML contains forbidden %q", forbidden)
		}
	}
	for _, section := range []string{
		"Weekly Eval Report", "Window", "Headline", "Daily cost trend",
		"By suite and split", "By model and prompt", "Failure modes", "Warnings",
	} {
		if !strings.Contains(text, section) {
			t.Fatalf("weekly HTML missing section %q", section)
		}
	}

	hostile := built
	hostile.ByModelPrompt = append([]WeeklyModelPrompt(nil), built.ByModelPrompt...)
	hostile.ByModelPrompt[0].Model = `<script>alert("xss")</script>`
	escaped, err := RenderWeeklyHTML(hostile)
	if err != nil {
		t.Fatalf("RenderWeeklyHTML hostile: %v", err)
	}
	if strings.Contains(string(escaped), `<script>alert("xss")</script>`) {
		t.Fatal("weekly HTML did not escape injected markup")
	}
	if !strings.Contains(string(escaped), `&lt;script&gt;`) {
		t.Fatalf("weekly HTML escaped model missing:\n%s", escaped)
	}
}

// TestWeeklyPDFSmoke converts the same weekly HTML to PDF and asserts a valid
// document. RECON_REQUIRE_CHROME=1 makes a missing browser a hard failure.
func TestWeeklyPDFSmoke(t *testing.T) {
	chromePath, err := reports.FindChrome()
	if err != nil {
		if os.Getenv("RECON_REQUIRE_CHROME") == "1" {
			t.Fatalf("RECON_REQUIRE_CHROME=1 but Chrome is unavailable: %v", err)
		}
		t.Skipf("weekly PDF smoke skipped: Chrome/Chromium is unavailable (%v)", err)
	}
	html, err := RenderWeeklyHTML(weeklyRenderFixture(t))
	if err != nil {
		t.Fatalf("RenderWeeklyHTML: %v", err)
	}
	renderer := &reports.ChromePDF{ExecPath: chromePath, Timeout: 60 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	pdf, err := renderer.RenderPDF(ctx, html)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("weekly PDF does not begin with %%PDF-: %q", pdf[:min(len(pdf), 8)])
	}
	pages, err := pdfapi.PageCount(context.Background(), bytes.NewReader(pdf), nil)
	if err != nil {
		t.Fatalf("pdfcpu PageCount: %v", err)
	}
	if pages <= 0 {
		t.Fatalf("weekly PDF page count = %d, want > 0", pages)
	}
	t.Logf("weekly PDF smoke: %d bytes, %d pages", len(pdf), pages)
}
