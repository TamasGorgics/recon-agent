package reports

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/clock"
)

// recordingPDF records the HTML it received and returns fixed PDF bytes.
type recordingPDF struct {
	output  []byte
	err     error
	gotHTML []byte
	calls   int
}

func (r *recordingPDF) RenderPDF(_ context.Context, html []byte) ([]byte, error) {
	r.calls++
	r.gotHTML = append([]byte(nil), html...)
	if r.err != nil {
		return nil, r.err
	}
	return r.output, nil
}

func TestServiceRendersHTMLAndPDFFromOneSnapshotEach(t *testing.T) {
	source := &fixtureSource{inputs: fixtureInputs()}
	pdf := &recordingPDF{output: []byte("%PDF-test")}
	service, err := NewService(ServiceOptions{
		Source: source,
		PDF:    pdf,
		Clock:  clock.NewFake(fixtureNow),
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	document, err := service.RenderHTML(context.Background(), fixtureDate)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if source.calls != 1 {
		t.Fatalf("snapshot calls = %d, want 1", source.calls)
	}
	if !bytes.Contains(document, []byte("Daily reconciliation report 2026-11-27")) {
		t.Fatalf("HTML does not carry the report date:\n%s", document)
	}

	pdfBytes, err := service.RenderPDF(context.Background(), fixtureDate)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.Equal(pdfBytes, pdf.output) {
		t.Fatalf("RenderPDF bytes = %q, want %q", pdfBytes, pdf.output)
	}
	if pdf.calls != 1 {
		t.Fatalf("PDF render calls = %d, want 1", pdf.calls)
	}
	if !bytes.Equal(pdf.gotHTML, document) {
		t.Fatal("PDF renderer did not receive the rendered HTML from the same service path")
	}
	if source.calls != 2 {
		t.Fatalf("snapshot calls = %d, want 2 (one per render)", source.calls)
	}
}

func TestServicePropagatesSnapshotError(t *testing.T) {
	sourceErr := errors.New("snapshot backend unavailable")
	source := &fixtureSource{err: sourceErr}
	pdf := &recordingPDF{output: []byte("%PDF-test")}
	service, err := NewService(ServiceOptions{Source: source, PDF: pdf, Clock: clock.NewFake(fixtureNow)})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}

	if _, err := service.RenderHTML(context.Background(), fixtureDate); !errors.Is(err, sourceErr) {
		t.Fatalf("RenderHTML error = %v, want the snapshot error", err)
	}
	if _, err := service.RenderPDF(context.Background(), fixtureDate); !errors.Is(err, sourceErr) {
		t.Fatalf("RenderPDF error = %v, want the snapshot error", err)
	}
	if pdf.calls != 0 {
		t.Fatalf("PDF render calls = %d, want 0 on a snapshot failure", pdf.calls)
	}
}

func TestServiceRejectsFutureDate(t *testing.T) {
	source := &fixtureSource{inputs: fixtureInputs()}
	service, err := NewService(ServiceOptions{
		Source: source,
		PDF:    &recordingPDF{},
		Clock:  clock.NewFake(fixtureNow),
	})
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	future := fixtureDate.AddDays(2)
	if _, err := service.RenderHTML(context.Background(), future); !errors.Is(err, ErrFutureDate) {
		t.Fatalf("RenderHTML future error = %v, want ErrFutureDate", err)
	}
	if source.calls != 0 {
		t.Fatalf("snapshot calls = %d, want 0 for a future date", source.calls)
	}
}

func TestServiceRequiresSourceAndPDF(t *testing.T) {
	if _, err := NewService(ServiceOptions{PDF: &recordingPDF{}}); err == nil {
		t.Fatal("NewService accepted a nil source")
	}
	service, err := NewService(ServiceOptions{Source: &fixtureSource{inputs: fixtureInputs()}})
	if err != nil {
		t.Fatalf("NewService without PDF: %v", err)
	}
	_, err = service.RenderPDF(context.Background(), fixtureDate)
	if err == nil || !strings.Contains(err.Error(), "PDF renderer") {
		t.Fatalf("RenderPDF without a renderer error = %v, want a configured-renderer error", err)
	}
}
