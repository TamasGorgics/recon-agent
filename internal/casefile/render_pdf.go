package casefile

import (
	"context"
	"errors"
	"fmt"

	"github.com/TamasGorgics/recon-agent/internal/reports"
)

// ErrPDFRendererRequired reports a PDF request without a configured renderer.
var ErrPDFRendererRequired = errors.New("casefile: PDF renderer is required")

// RenderPDF renders the exact same HTML document as RenderHTML and converts it
// with the reports PDF renderer (ChromePDF in production). No second PDF
// engine is introduced.
func RenderPDF(ctx context.Context, file CaseFile, renderer reports.PDFRenderer) ([]byte, error) {
	if renderer == nil {
		return nil, ErrPDFRendererRequired
	}
	document, err := RenderHTML(file)
	if err != nil {
		return nil, err
	}
	pdf, err := renderer.RenderPDF(ctx, document)
	if err != nil {
		return nil, fmt.Errorf("casefile: render PDF: %w", err)
	}
	return pdf, nil
}
