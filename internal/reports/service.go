package reports

import (
	"context"
	"errors"
	"fmt"

	"github.com/TamasGorgics/recon-agent/internal/clock"
)

// ServiceOptions wires the on-demand render service. Source is required; PDF
// is required only for RenderPDF calls; Clock defaults to clock.Real.
type ServiceOptions struct {
	Source Source
	PDF    PDFRenderer
	Clock  clock.Clock
}

// Service builds one report snapshot and renders it in the requested format.
// It is the shared entry point for the API and any other on-demand caller.
type Service struct {
	source Source
	pdf    PDFRenderer
	clock  clock.Clock
}

// NewService validates the dependency set and applies defaults.
func NewService(opts ServiceOptions) (*Service, error) {
	if opts.Source == nil {
		return nil, fmt.Errorf("%w: service source is required", ErrInvalidReport)
	}
	clk := opts.Clock
	if clk == nil {
		clk = clock.Real{}
	}
	return &Service{source: opts.Source, pdf: opts.PDF, clock: clk}, nil
}

// RenderHTML builds the report for businessDate and returns the self-contained
// HTML document. Future dates are rejected by Build.
func (s *Service) RenderHTML(ctx context.Context, businessDate Date) ([]byte, error) {
	report, err := Build(ctx, s.source, BuildOptions{
		BusinessDate: businessDate,
		Clock:        s.clock,
	})
	if err != nil {
		return nil, err
	}
	return RenderHTML(report)
}

// RenderPDF builds the same report and converts its HTML document to PDF.
func (s *Service) RenderPDF(ctx context.Context, businessDate Date) ([]byte, error) {
	if s.pdf == nil {
		return nil, errors.New("reports: PDF renderer is not configured")
	}
	document, err := s.RenderHTML(ctx, businessDate)
	if err != nil {
		return nil, err
	}
	return s.pdf.RenderPDF(ctx, document)
}
