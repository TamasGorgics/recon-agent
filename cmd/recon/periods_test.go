package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/periods"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

type fakePeriodService struct {
	report    periods.Report
	reportErr error
	list      []periods.PeriodSummary
	listErr   error
	reportID  string
	lastLimit int
}

func (f *fakePeriodService) Report(_ context.Context, periodID string) (periods.Report, error) {
	f.reportID = periodID
	return f.report, f.reportErr
}

func (f *fakePeriodService) List(_ context.Context, limit int) ([]periods.PeriodSummary, error) {
	f.lastLimit = limit
	return f.list, f.listErr
}

type periodCLIFakeRenderer struct {
	html []byte
}

func (r *periodCLIFakeRenderer) RenderPDF(_ context.Context, html []byte) ([]byte, error) {
	r.html = append([]byte(nil), html...)
	return []byte("%PDF-1.4\n%fake\n%%EOF\n"), nil
}

func periodCLIDeps(svc *fakePeriodService, renderer reports.PDFRenderer) periodsDependencies {
	return periodsDependencies{
		OpenService: func(context.Context) (periodReportService, func(), error) {
			return svc, func() {}, nil
		},
		NewPDFRenderer: func() (reports.PDFRenderer, error) {
			return renderer, nil
		},
	}
}

func periodCLIReport() periods.Report {
	return periods.Report{
		Period: periods.ReportPeriod{
			ID: "11111111-1111-4111-8111-111111111111", StartDate: "2026-05-01",
			EndDate: "2026-05-31", Status: "open",
		},
		GeneratedAt: time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC),
		Scopes: []periods.ReportScope{{
			ScopeID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Currency: "USD",
			AsOfDate: "2026-05-31", CoverageStatus: periods.CoverageTiedOut,
		}},
	}
}

func runPeriodsCLI(t *testing.T, svc *fakePeriodService, renderer reports.PDFRenderer, args ...string) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := runPeriodsToWithDeps(context.Background(), args, &out, &errOut, periodCLIDeps(svc, renderer))
	return out.String(), errOut.String(), err
}

// covers: FIN-56, FIN-57
func TestPeriodsHelpAndNoCloseReopenCLI(t *testing.T) {
	out, _, err := runPeriodsCLI(t, &fakePeriodService{}, nil, "help")
	if err != nil {
		t.Fatalf("periods help: %v", err)
	}
	for _, want := range []string{"recon periods", "report", "list"} {
		if !strings.Contains(out, want) {
			t.Fatalf("usage is missing %q:\n%s", want, out)
		}
	}

	for _, command := range []string{"close", "reopen"} {
		_, _, err := runPeriodsCLI(t, &fakePeriodService{}, nil, command)
		if err == nil {
			t.Fatalf("periods %s unexpectedly succeeded (no close/reopen CLI)", command)
		}
		if code := exitCode(err); code != 2 {
			t.Fatalf("periods %s exit code = %d, want 2", command, code)
		}
	}
}

// covers: FIN-56, FIN-57
func TestPeriodsReportCSVStdout(t *testing.T) {
	report := periodCLIReport()
	svc := &fakePeriodService{report: report}
	out, errOut, err := runPeriodsCLI(t, svc, nil, "report", "--id", report.Period.ID, "--format", "csv")
	if err != nil {
		t.Fatalf("periods report csv: %v", err)
	}
	want, err := periods.RenderCSV(report)
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	if out != string(want) {
		t.Fatalf("stdout CSV = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Fatalf("stderr = %q, want empty", errOut)
	}
	if svc.reportID != report.Period.ID {
		t.Fatalf("report id = %q, want %q", svc.reportID, report.Period.ID)
	}
}

// covers: FIN-56, FIN-57
func TestPeriodsReportCSVOutFile(t *testing.T) {
	report := periodCLIReport()
	svc := &fakePeriodService{report: report}
	target := filepath.Join(t.TempDir(), "close.csv")

	out, errOut, err := runPeriodsCLI(t, svc, nil, "report", "--id", report.Period.ID, "--format", "csv", "--out", target)
	if err != nil {
		t.Fatalf("periods report csv --out: %v", err)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty when --out is set", out)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read CSV: %v", err)
	}
	want, err := periods.RenderCSV(report)
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("CSV file = %q, want %q", got, want)
	}
	if !strings.Contains(errOut, target) {
		t.Fatalf("stderr = %q, want the written path %q", errOut, target)
	}
}

// covers: FIN-56, FIN-57
func TestPeriodsReportPDFOutFile(t *testing.T) {
	report := periodCLIReport()
	svc := &fakePeriodService{report: report}
	renderer := &periodCLIFakeRenderer{}
	target := filepath.Join(t.TempDir(), "close.pdf")

	out, errOut, err := runPeriodsCLI(t, svc, renderer, "report", "--id", report.Period.ID, "--format", "pdf", "--out", target)
	if err != nil {
		t.Fatalf("periods report pdf --out: %v", err)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty when --out is set", out)
	}
	pdf, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read PDF: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatalf("PDF file = %q, want %%PDF- prefix", pdf)
	}
	if len(renderer.html) == 0 {
		t.Fatal("PDF renderer received no HTML")
	}
	if !strings.Contains(errOut, target) {
		t.Fatalf("stderr = %q, want the written path %q", errOut, target)
	}
}

// covers: FIN-56, FIN-57
func TestPeriodsReportPDFStdoutWhenOutAbsent(t *testing.T) {
	report := periodCLIReport()
	svc := &fakePeriodService{report: report}
	renderer := &periodCLIFakeRenderer{}

	out, _, err := runPeriodsCLI(t, svc, renderer, "report", "--id", report.Period.ID, "--format", "pdf")
	if err != nil {
		t.Fatalf("periods report pdf: %v", err)
	}
	if !strings.HasPrefix(out, "%PDF-") {
		t.Fatalf("stdout PDF = %q, want %%PDF- prefix", out)
	}
	wantHTML, err := periods.RenderHTML(report)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !bytes.Equal(renderer.html, wantHTML) {
		t.Fatal("PDF renderer did not receive the period HTML")
	}
}

// covers: FIN-56, FIN-57
func TestPeriodsReportUnknownIDIsNonZero(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000000"
	svc := &fakePeriodService{
		reportErr: errors.Join(periods.ErrPeriodNotFound, errors.New(id)),
	}
	out, _, err := runPeriodsCLI(t, svc, nil, "report", "--id", id, "--format", "csv")
	if err == nil {
		t.Fatalf("unknown id exited success with output %q", out)
	}
	if code := exitCode(err); code == 0 {
		t.Fatalf("unknown id exit code = %d, want non-zero", code)
	}
	if !strings.Contains(err.Error(), "period not found") {
		t.Fatalf("error = %q, want a clear period-not-found message", err)
	}
}

// covers: FIN-56, FIN-57
func TestPeriodsReportUsageErrors(t *testing.T) {
	cases := [][]string{
		{"report", "--format", "csv"},
		{"report", "--id", "p1", "--format", "html"},
		{"report", "--id", "p1", "--format", "csv", "extra"},
		{"report", "--id", "p1", "--format", "csv", "--unknown"},
		{"list", "--limit", "0"},
		{"list", "--limit", "201"},
	}
	for _, args := range cases {
		_, _, err := runPeriodsCLI(t, &fakePeriodService{}, nil, args...)
		if err == nil {
			t.Fatalf("periods %v unexpectedly succeeded", args)
		}
		if code := exitCode(err); code != 2 {
			t.Fatalf("periods %v exit code = %d, want 2", args, code)
		}
	}
}

// covers: FIN-56, FIN-57
func TestPeriodsListTableAndLimit(t *testing.T) {
	svc := &fakePeriodService{list: []periods.PeriodSummary{
		{
			ID: "period-1", StartDate: "2026-06-01", EndDate: "2026-06-30", Status: "open",
			TieOutSummary: []periods.TieOutScopeSummary{{
				ScopeID: "scope-1", Currency: "USD", AsOfDate: "2026-06-30", UnexplainedMinor: 0,
			}},
		},
		{ID: "period-2", StartDate: "2026-05-01", EndDate: "2026-05-31", Status: "closed"},
	}}
	out, _, err := runPeriodsCLI(t, svc, nil, "list", "--limit", "2")
	if err != nil {
		t.Fatalf("periods list: %v", err)
	}
	for _, want := range []string{
		"period-1", "2026-06-01", "2026-06-30", "open",
		"scope-1", "USD", "2026-06-30", "0",
		"period-2", "closed",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("list output is missing %q:\n%s", want, out)
		}
	}
	if svc.lastLimit != 2 {
		t.Fatalf("List limit = %d, want 2", svc.lastLimit)
	}

	if _, _, err := runPeriodsCLI(t, svc, nil, "list"); err != nil {
		t.Fatalf("periods list default: %v", err)
	}
	if svc.lastLimit != 50 {
		t.Fatalf("default List limit = %d, want 50", svc.lastLimit)
	}
}

// covers: FIN-56, FIN-57
func TestMainDispatchesPeriods(t *testing.T) {
	err := runTo(context.Background(), []string{"periods", "bogus"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "unknown periods command") {
		t.Fatalf("runTo periods bogus error = %v, want the periods dispatcher error", err)
	}
}
