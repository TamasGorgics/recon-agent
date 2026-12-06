package periods

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// covers: FIN-56, FIN-57
func TestRenderHTMLDeterministicAndEscaped(t *testing.T) {
	report := goldenPeriodReport()
	report.Period.ID = `period-<script>alert("id")</script>`
	report.History[1].Reason = `<script>alert("reason")</script>`

	first, err := RenderHTML(report)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	second, err := RenderHTML(report)
	if err != nil {
		t.Fatalf("RenderHTML second: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("RenderHTML is not deterministic")
	}

	text := string(first)
	for _, forbidden := range []string{
		`<script>alert("id")</script>`,
		`<script>alert("reason")</script>`,
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("HTML contains unescaped value %q", forbidden)
		}
	}
	for _, want := range []string{
		"<!DOCTYPE html>",
		"<style>",
		"Period close report",
		"&lt;script&gt;alert(&#34;id&#34;)&lt;/script&gt;",
		"&lt;script&gt;alert(&#34;reason&#34;)&lt;/script&gt;",
		"Scopes",
		"Open items",
		"Integrity",
		"History",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("HTML is missing %q:\n%s", want, text)
		}
	}
	for _, forbidden := range []string{"http://", "https://"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("HTML unexpectedly references %q", forbidden)
		}
	}
}

// covers: FIN-56, FIN-57
func TestRenderHTMLReversedInputIsIdentical(t *testing.T) {
	want, err := RenderHTML(goldenPeriodReport())
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	report := goldenPeriodReport()
	for left, right := 0, len(report.Scopes)-1; left < right; left, right = left+1, right-1 {
		report.Scopes[left], report.Scopes[right] = report.Scopes[right], report.Scopes[left]
	}
	for left, right := 0, len(report.OpenItems)-1; left < right; left, right = left+1, right-1 {
		report.OpenItems[left], report.OpenItems[right] = report.OpenItems[right], report.OpenItems[left]
	}
	for left, right := 0, len(report.History)-1; left < right; left, right = left+1, right-1 {
		report.History[left], report.History[right] = report.History[right], report.History[left]
	}
	got, err := RenderHTML(report)
	if err != nil {
		t.Fatalf("RenderHTML reversed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("reversed input rendered different HTML bytes")
	}
}

// covers: FIN-56, FIN-57
func TestRenderHTMLEmptyReport(t *testing.T) {
	document, err := RenderHTML(Report{
		Period:      ReportPeriod{ID: "period-1", StartDate: "2026-05-01", EndDate: "2026-05-31", Status: "open"},
		GeneratedAt: time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	text := string(document)
	if strings.Count(text, "not recorded") < 3 {
		t.Fatalf("empty report has %d \"not recorded\" markers, want >= 3:\n%s",
			strings.Count(text, "not recorded"), text)
	}
	if strings.Contains(text, "<script") {
		t.Fatalf("empty report contains a script tag:\n%s", text)
	}
}
