package periods

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"

	"github.com/TamasGorgics/recon-agent/internal/reports"
)

// capturingPDFRenderer records the HTML handed to the PDF engine and returns a
// minimal PDF marker. It proves RenderPDF reuses RenderHTML without a browser.
type capturingPDFRenderer struct {
	html []byte
}

func (r *capturingPDFRenderer) RenderPDF(_ context.Context, html []byte) ([]byte, error) {
	r.html = append([]byte(nil), html...)
	return []byte("%PDF-1.4\n%fake\n%%EOF\n"), nil
}

// covers: FIN-56, FIN-57
func TestRenderPDFUsesRenderedHTML(t *testing.T) {
	report := goldenPeriodReport()
	renderer := &capturingPDFRenderer{}
	pdf, err := RenderPDF(context.Background(), report, renderer)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("RenderPDF returned %q, want a %%PDF- prefix", pdf)
	}
	wantHTML, err := RenderHTML(report)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !bytes.Equal(renderer.html, wantHTML) {
		t.Fatal("PDF renderer did not receive the exact HTML document")
	}
}

// covers: FIN-56, FIN-57
func TestRenderPDFRequiresRenderer(t *testing.T) {
	if _, err := RenderPDF(context.Background(), goldenPeriodReport(), nil); !errors.Is(err, ErrPDFRendererRequired) {
		t.Fatalf("RenderPDF nil renderer error = %v, want ErrPDFRendererRequired", err)
	}
}

// TestPeriodReportPDFSmoke converts the period-close HTML to a real PDF and
// asserts %PDF- plus a positive page count. RECON_REQUIRE_CHROME=1 turns a
// missing browser into a hard failure (CI); otherwise the skip is loud.
func TestPeriodReportPDFSmoke(t *testing.T) {
	chromePath, err := reports.FindChrome()
	if err != nil {
		if os.Getenv("RECON_REQUIRE_CHROME") == "1" {
			t.Fatalf("RECON_REQUIRE_CHROME=1 but Chrome is unavailable: %v", err)
		}
		t.Skipf("PDF SMOKE TEST SKIPPED: Chrome/Chromium is unavailable (%v). "+
			"Install Chrome or set CHROME_PATH; CI sets RECON_REQUIRE_CHROME=1.", err)
	}

	renderer := &reports.ChromePDF{ExecPath: chromePath, Timeout: 60 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	pdf, err := RenderPDF(ctx, goldenPeriodReport(), renderer)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("PDF does not begin with %%PDF-: %q", pdf[:min(len(pdf), 8)])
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
