package casefile

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"

	"github.com/TamasGorgics/recon-agent/internal/reports"
)

// capturingPDFRenderer records the exact HTML handed to the PDF engine. It lets
// the redaction contract be proven without a PDF text extractor: if the raw
// markers never reach the renderer, they cannot appear in the extracted text.
type capturingPDFRenderer struct {
	html []byte
}

func (r *capturingPDFRenderer) RenderPDF(_ context.Context, html []byte) ([]byte, error) {
	r.html = append([]byte(nil), html...)
	return []byte("%PDF-1.4\n%fake\n%%EOF\n"), nil
}

func TestRenderPDFRequiresRenderer(t *testing.T) {
	if _, err := RenderPDF(context.Background(), buildFixture(t), nil); err == nil {
		t.Fatal("RenderPDF accepted a nil renderer")
	}
}

// TestRenderPDFUsesRedactedHTML pins the PDF redaction contract at the only
// boundary the package controls: the HTML passed to the PDF renderer. The
// fixture plants a PAN, memo markers and <script> payloads in untrusted fields;
// the captured document must carry the redacted/escaped forms and none of the
// raw markers, while still rendering every expected section.
func TestRenderPDFUsesRedactedHTML(t *testing.T) {
	renderer := &capturingPDFRenderer{}
	pdf, err := RenderPDF(context.Background(), buildFixture(t), renderer)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("RenderPDF returned %q, want a %%PDF- prefix", pdf[:min(len(pdf), 8)])
	}
	if len(renderer.html) == 0 {
		t.Fatal("PDF renderer received no HTML")
	}
	text := string(renderer.html)
	for _, forbidden := range []string{
		"4111 1111 1111 1111",
		"4111-1111-1111-1111",
		"4111111111111111",
		"customer memo",
		"do not print",
		"<script",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("HTML passed to the PDF renderer contains untrusted/raw text %q", forbidden)
		}
	}
	for _, want := range []string{
		RedactedPAN,
		RedactedMemo,
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		"Identity and status",
		"Break and evidence",
		"Trace summary",
		"Proposal",
		"Verifier",
		"Policy decision",
		"Approvers and decisions",
		"Outcome and resolution",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("HTML passed to the PDF renderer is missing %q", want)
		}
	}
}

// TestRenderPDFUsesRedactedHTMLForSeparatorVariantPANs pins the adversary
// finding at the PDF boundary: dotted/mixed-separator PANs and decorated
// UUID evidence refs must be resolved before the HTML reaches the renderer.
func TestRenderPDFUsesRedactedHTMLForSeparatorVariantPANs(t *testing.T) {
	const uuid = "11111111-1111-1111-a111-aaaaaaaaaaaa"
	hostile := "card 4111.\t1111__1111//1111"
	input := loadFixture(t)
	for index := range input.Proposals {
		input.Proposals[index].Proposal.Rationale = hostile
		input.Proposals[index].Proposal.Evidence = []string{"ledger_txn:" + uuid}
	}
	file, err := Build(input, newFixtureClock())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	renderer := &capturingPDFRenderer{}
	if _, err := RenderPDF(context.Background(), file, renderer); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	text := string(renderer.html)
	for _, forbidden := range []string{"card 4111", "1111__1111", "4111111111111111", "ledger_txn:[REDACTED-PAN]"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("HTML passed to the PDF renderer still contains %q", forbidden)
		}
	}
	if !strings.Contains(text, "ledger_txn:"+uuid) {
		t.Fatalf("HTML passed to the PDF renderer corrupted the evidence ref:\n%s", text)
	}
	if !strings.Contains(text, RedactedPAN) {
		t.Fatalf("HTML passed to the PDF renderer is missing %s", RedactedPAN)
	}
}

// TestRenderPDFUsesRedactedHTMLForOverlappingIdentifierPANs pins the BLOCKER 1
// overlap class at the PDF boundary: neither the rationale nor the evidence ref
// may carry the raw PAN into the HTML handed to the renderer.
func TestRenderPDFUsesRedactedHTMLForOverlappingIdentifierPANs(t *testing.T) {
	cases := []struct {
		name    string
		overlap string
		pan     string
	}{
		{"13 digit pan", overlapPAN(13), strings.Repeat("4", 13)},
		{"14 digit pan", overlapPAN(14), strings.Repeat("4", 14)},
		{"15 digit pan", overlapPAN(15), strings.Repeat("4", 15)},
		{"16 digit pan", overlapPAN(16), strings.Repeat("4", 16)},
		{"19 digit pan", overlapPAN(19), strings.Repeat("4", 19)},
		{"20 digit pan", overlapPAN(20), strings.Repeat("4", 20)},
		{"uuid prefix completing pan", "aaaaaaaa-aaaa-aaaa-aaaa-4111111111111111", "4111111111111111"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			input := loadFixture(t)
			for index := range input.Proposals {
				input.Proposals[index].Proposal.Rationale = "card " + test.overlap + " end"
				input.Proposals[index].Proposal.Evidence = []string{"ext:psp_a:" + test.overlap}
			}
			file, err := Build(input, newFixtureClock())
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			renderer := &capturingPDFRenderer{}
			if _, err := RenderPDF(context.Background(), file, renderer); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			text := string(renderer.html)
			for _, forbidden := range []string{test.overlap, test.pan, "card " + test.pan} {
				if strings.Contains(text, forbidden) {
					t.Fatalf("HTML passed to the PDF renderer still contains %q", forbidden)
				}
			}
			if !strings.Contains(text, RedactedPAN) {
				t.Fatalf("HTML passed to the PDF renderer is missing %s", RedactedPAN)
			}
		})
	}
}

// TestPDFSmoke converts the golden HTML to PDF and asserts a valid multi-page
// document. RECON_REQUIRE_CHROME=1 turns a missing browser into a hard CI
// failure; otherwise the skip is loud so a green local run cannot hide it.
func TestPDFSmoke(t *testing.T) {
	chromePath, err := reports.FindChrome()
	if err != nil {
		if os.Getenv("RECON_REQUIRE_CHROME") == "1" {
			t.Fatalf("RECON_REQUIRE_CHROME=1 but Chrome is unavailable: %v", err)
		}
		t.Skipf("CASE FILE PDF SMOKE TEST SKIPPED: Chrome/Chromium is unavailable (%v). "+
			"Install Chrome or set CHROME_PATH; CI sets RECON_REQUIRE_CHROME=1.", err)
	}

	file := buildFixture(t)
	renderer := &reports.ChromePDF{ExecPath: chromePath, Timeout: 60 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	pdf, err := RenderPDF(ctx, file, renderer)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("PDF does not begin with %%PDF-: %q", pdf[:min(len(pdf), 8)])
	}
	if !bytes.HasSuffix(bytes.TrimSpace(pdf), []byte("%%EOF")) {
		t.Fatal("PDF does not end with the EOF marker")
	}
	pages, err := pdfapi.PageCount(context.Background(), bytes.NewReader(pdf), nil)
	if err != nil {
		t.Fatalf("pdfcpu PageCount: %v", err)
	}
	if pages <= 0 {
		t.Fatalf("PDF page count = %d, want > 0", pages)
	}
	t.Logf("case file PDF smoke: %d bytes, %d pages", len(pdf), pages)
}
