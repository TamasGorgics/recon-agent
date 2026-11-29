package casefile

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateGolden = flag.Bool("update", false, "update case-file HTML golden files")

func TestRenderHTMLGolden(t *testing.T) {
	path := filepath.Join("testdata", "casefile", "full_case.golden.html")
	got, err := RenderHTML(buildFixture(t))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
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
		t.Fatalf("read golden (run go test ./internal/casefile -run TestRenderHTMLGolden -update): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("HTML golden mismatch; run with -update, review the diff, then re-run.\n--- got ---\n%s", got)
	}
}

func TestRenderHTMLReversedInputIsIdentical(t *testing.T) {
	input := loadFixture(t)
	want, err := RenderHTML(mustBuild(t, input))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	reverse(input.Breaks)
	reverse(input.Approvals)
	reverse(input.AgentRuns)
	reverse(input.Proposals)
	reverse(input.Trace.Chains)
	reverse(input.Proposals[0].Proposal.Evidence)
	got, err := RenderHTML(mustBuild(t, input))
	if err != nil {
		t.Fatalf("RenderHTML reversed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("reversed input rendered different bytes")
	}
}

func TestRenderHTMLNilSectionsSayNotRecorded(t *testing.T) {
	file := CaseFile{GeneratedAt: fixtureNow}
	html, err := RenderHTML(file)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	text := string(html)
	if count := strings.Count(text, "not recorded"); count < 8 {
		t.Fatalf("nil document rendered %d \"not recorded\" markers, want >= 8:\n%s", count, text)
	}
	for _, forbidden := range []string{"<script", "http://", "https://"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("nil document unexpectedly contains %q", forbidden)
		}
	}
}

func TestRenderHTMLRedactsAndEscapesFixture(t *testing.T) {
	html, err := RenderHTML(buildFixture(t))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	text := string(html)
	for _, forbidden := range []string{
		"4111 1111 1111 1111",
		"4111-1111-1111-1111",
		"4111111111111111",
		"customer memo",
		"do not print",
		"<script",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("HTML contains untrusted/raw text %q", forbidden)
		}
	}
	for _, want := range []string{
		RedactedPAN,
		RedactedMemo,
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		"&lt;script&gt;alert(2)&lt;/script&gt;",
		"&lt;script&gt;alert(3)&lt;/script&gt;",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("HTML is missing %q", want)
		}
	}
}

func TestRenderHTMLSectionOrder(t *testing.T) {
	html, err := RenderHTML(buildFixture(t))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	text := string(html)
	headings := []string{
		"Identity and status",
		"Break and evidence",
		"Trace summary",
		"Proposal",
		"Verifier",
		"Policy decision",
		"Approvers and decisions",
		"Outcome and resolution",
	}
	position := 0
	for _, heading := range headings {
		index := strings.Index(text[position:], heading)
		if index < 0 {
			t.Fatalf("heading %q missing or out of order after offset %d", heading, position)
		}
		position += index + len(heading)
	}
	generated := strings.Index(text, "2026-11-29T12:00:00Z")
	if generated < 0 || generated < position {
		t.Fatalf("GeneratedAt footer is missing or before the last section")
	}
}

func TestRenderHTMLPhoenixLink(t *testing.T) {
	html, err := RenderHTML(buildFixture(t))
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	text := string(html)
	want := `href="https://phoenix.example.test/projects/recon/traces/` + validTraceID + `"`
	if !strings.Contains(text, want) {
		t.Fatalf("HTML is missing Phoenix link %s", want)
	}

	input := loadFixture(t)
	input.AgentRuns[0].TraceID = strPtr("NOT-A-TRACE")
	input.Trace.Chains[0].AgentRun.TraceID = strPtr("NOT-A-TRACE")
	invalid, err := RenderHTML(mustBuild(t, input))
	if err != nil {
		t.Fatalf("RenderHTML invalid trace: %v", err)
	}
	if strings.Contains(string(invalid), "phoenix.example.test") {
		t.Fatal("invalid trace id still rendered a Phoenix link")
	}
	if !strings.Contains(string(invalid), "trace unavailable") {
		t.Fatalf("invalid trace id is missing the stable trace-unavailable text:\n%s", invalid)
	}
}

func mustBuild(t *testing.T, input Input) CaseFile {
	t.Helper()
	file, err := Build(input, newFixtureClock())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return file
}
