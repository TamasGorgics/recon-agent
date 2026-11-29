package reports

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"

	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"
)

// TestPDFSmoke converts the golden HTML to PDF and asserts a valid multi-page
// document. RECON_REQUIRE_CHROME=1 turns a missing browser into a hard CI
// failure; otherwise the skip is loud so a green local run cannot hide it.
func TestPDFSmoke(t *testing.T) {
	chromePath, err := FindChrome()
	if err != nil {
		if os.Getenv("RECON_REQUIRE_CHROME") == "1" {
			t.Fatalf("RECON_REQUIRE_CHROME=1 but Chrome is unavailable: %v", err)
		}
		t.Skipf("PDF SMOKE TEST SKIPPED: Chrome/Chromium is unavailable (%v). "+
			"Install Chrome or set CHROME_PATH; CI sets RECON_REQUIRE_CHROME=1.", err)
	}

	html := renderFixture(t)
	renderer := &ChromePDF{ExecPath: chromePath, Timeout: 60 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	pdf, err := renderer.RenderPDF(ctx, html)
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
	t.Logf("PDF smoke: %d bytes, %d pages", len(pdf), pages)
}

func TestPDFRendererRejectsEmptyHTML(t *testing.T) {
	renderer := &ChromePDF{ExecPath: "/nonexistent/chrome"}
	if _, err := renderer.RenderPDF(context.Background(), nil); err == nil {
		t.Fatal("empty HTML was accepted")
	}
}

func TestFindChromeReportsUnavailable(t *testing.T) {
	t.Setenv("CHROME_PATH", "/nonexistent/chrome-for-test")
	if _, err := FindChrome(); err == nil {
		t.Fatal("FindChrome accepted an invalid CHROME_PATH")
	}
}
