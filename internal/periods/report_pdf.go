package periods

import (
	"context"
	"errors"
	"fmt"

	"github.com/TamasGorgics/recon-agent/internal/reports"
)

// ErrPDFRendererRequired reports a PDF request without a configured renderer.
var ErrPDFRendererRequired = errors.New("periods: PDF renderer is required")

// RenderPDF renders the same HTML document as RenderHTML and converts it with
// the shared reports PDF renderer (reports.ChromePDF in production). No second
// PDF engine is introduced.
func RenderPDF(ctx context.Context, report Report, renderer reports.PDFRenderer) ([]byte, error) {
	if renderer == nil {
		return nil, ErrPDFRendererRequired
	}
	document, err := RenderHTML(report)
	if err != nil {
		return nil, err
	}
	pdf, err := renderer.RenderPDF(ctx, document)
	if err != nil {
		return nil, fmt.Errorf("periods: render PDF: %w", err)
	}
	return pdf, nil
}
