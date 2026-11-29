package reports

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateGolden = flag.Bool("update", false, "update HTML golden files")

func renderFixture(t *testing.T) []byte {
	t.Helper()
	report := buildFixture(t)
	html, err := RenderHTML(report)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	return html
}

func TestRenderHTMLGolden(t *testing.T) {
	path := filepath.Join("testdata", "golden", "daily.html")
	got := renderFixture(t)
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create golden dir: %v", err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden (run go test ./internal/reports -run TestRenderHTMLGolden -update): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("HTML golden mismatch; run with -update to refresh intentionally.\n--- got ---\n%s", got)
	}
}

func TestRenderHTMLReversedInputIsIdentical(t *testing.T) {
	inputs := fixtureInputs()
	report := buildReport(t, inputs)
	want, err := RenderHTML(report)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}

	reversed := fixtureInputs()
	reverse(reversed.MatchRuns)
	reverse(reversed.Breaks)
	reverse(reversed.Proposals)
	reverse(reversed.Pending)
	reverse(reversed.Integrity.Checks)
	other, err := RenderHTML(buildReport(t, reversed))
	if err != nil {
		t.Fatalf("RenderHTML reversed: %v", err)
	}
	if !bytes.Equal(want, other) {
		t.Fatal("reversed input rendered different bytes")
	}
}

func TestRenderHTMLEscapesInjectedMarkup(t *testing.T) {
	inputs := fixtureInputs()
	inputs.Integrity.Checks[0].Name = `<script>alert("xss")</script>`
	html, err := RenderHTML(buildReport(t, inputs))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	text := string(html)
	if strings.Contains(text, `<script>alert("xss")</script>`) {
		t.Fatal("injected script tag was not escaped")
	}
	if !strings.Contains(text, `&lt;script&gt;alert(&#34;xss&#34;)&lt;/script&gt;`) {
		t.Fatalf("escaped fixture missing from HTML:\n%s", text)
	}
}

func TestRenderHTMLRedactsUntrustedText(t *testing.T) {
	text := string(renderFixture(t))
	for _, forbidden := range []string{
		"4111 1111 1111 1111",
		"customer memo",
		"do not print",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("HTML contains untrusted fixture text %q", forbidden)
		}
	}
}

func TestRenderHTMLContainsContractLabels(t *testing.T) {
	text := string(renderFixture(t))
	for _, want := range []string{
		"Daily reconciliation report",
		"By cause (break side)",
		"Auto-applied",
		"Human-approved",
		"Pending approvals",
		"Notable exceptions",
		"Integrity",
		"Tie-out",
		"84.62%",
		"Integrity date 2026-11-27",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("HTML is missing %q", want)
		}
	}
}

func TestRenderHTMLRendersZeroDenominatorAsNA(t *testing.T) {
	inputs := fixtureInputs()
	inputs.MatchRuns = []MatchRun{{
		ID: "run-empty", ScopeID: "scope-empty",
		StartedAt: fixtureBusinessDate,
		Stats:     MatchStats{LedgerCandidates: 2, ExternalCandidates: 0},
	}}
	html, err := RenderHTML(buildReport(t, inputs))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !strings.Contains(string(html), "n/a") {
		t.Fatal("zero denominator did not render n/a")
	}
}

func TestRenderHTMLTruncationLine(t *testing.T) {
	inputs := fixtureInputs()
	inputs.EscalatedCases = []string{
		"case-01", "case-02", "case-03", "case-04", "case-05", "case-06",
		"case-07", "case-08", "case-09", "case-10", "case-11", "case-12",
	}
	inputs.ApplyFailedProposals = nil
	for i := range inputs.Breaks {
		if inputs.Breaks[i].ID == "break-07" {
			inputs.Breaks[i].MinValueDate = nil
		}
	}
	inputs.Pending = nil
	html, err := RenderHTML(buildReport(t, inputs))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !strings.Contains(string(html), "and 2 more") {
		t.Fatal("truncated exception list is missing the stable 'and 2 more' line")
	}
}

// TestRenderHTMLIntegrityMissing covers the bounded missing-run label.
func TestRenderHTMLIntegrityMissing(t *testing.T) {
	inputs := fixtureInputs()
	inputs.Integrity = nil
	html, err := RenderHTML(buildReport(t, inputs))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !strings.Contains(string(html), "No integrity run row exists for 2026-11-27.") {
		t.Fatal("missing integrity run note absent")
	}
	if !strings.Contains(string(html), "missing integrity run") {
		t.Fatal("missing integrity exception label absent")
	}
}

func TestRenderHTMLIsSelfContained(t *testing.T) {
	text := string(renderFixture(t))
	for _, forbidden := range []string{"http://", "https://", "<link ", "<script"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("HTML references an external or executable asset: %q", forbidden)
		}
	}
	if !strings.Contains(text, "<style>") {
		t.Fatal("HTML has no inline CSS")
	}
}
