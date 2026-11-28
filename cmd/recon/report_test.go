package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

var reportTestNow = time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)

type cliReportSource struct {
	inputs reports.Inputs
	err    error
}

func (s *cliReportSource) Snapshot(context.Context, reports.SnapshotRequest) (reports.Inputs, error) {
	return s.inputs, s.err
}

type fakePDFRenderer struct {
	pdf []byte
	err error
}

func (r *fakePDFRenderer) RenderPDF(context.Context, []byte) ([]byte, error) {
	return r.pdf, r.err
}

func reportTestInputs() reports.Inputs {
	minDate := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	return reports.Inputs{
		MatchRuns: []reports.MatchRun{{
			ID: "run-1", ScopeID: "scope-1",
			StartedAt: time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC),
			Stats: reports.MatchStats{
				LedgerCandidates: 10, ExternalCandidates: 8, Matched: 6,
				UnmatchedExternal: 2, UnmatchedLedger: 4,
			},
		}},
		Breaks: []reports.Break{{
			ID: "break-1", Side: reports.SideLedgerOnly, Status: "open",
			DetectedAt: time.Date(2026, 11, 27, 5, 0, 0, 0, time.UTC),
			DeltaMinor: 150, MinValueDate: &minDate,
		}},
	}
}

func testReportDeps(source reports.Source, renderer reports.PDFRenderer) reportDependencies {
	return reportDependencies{
		Clock: clock.NewFake(reportTestNow),
		OpenSource: func(context.Context) (reports.Source, func(), error) {
			return source, func() {}, nil
		},
		NewPDFRenderer: func() (reports.PDFRenderer, error) { return renderer, nil },
	}
}

func TestReportDailyUsageErrorsExitTwo(t *testing.T) {
	source := &cliReportSource{inputs: reportTestInputs()}
	cases := []struct {
		name string
		args []string
	}{
		{"no subcommand", nil},
		{"unknown subcommand", []string{"weekly"}},
		{"missing date", []string{"daily"}},
		{"invalid date", []string{"daily", "--date", "2026-1-1"}},
		{"future date", []string{"daily", "--date", "2026-11-29"}},
		{"bad format", []string{"daily", "--date", "2026-11-27", "--format", "csv"}},
		{"extra argument", []string{"daily", "--date", "2026-11-27", "extra"}},
	}
	for _, test := range cases {
		var out, errOut bytes.Buffer
		err := runReportToWithDeps(context.Background(), test.args, &out, &errOut,
			testReportDeps(source, &fakePDFRenderer{}))
		if got := exitCode(err); got != 2 {
			t.Fatalf("%s: exit code = %d, want 2 (err %v)", test.name, got, err)
		}
	}
}

func TestReportDailyHTMLToStdout(t *testing.T) {
	source := &cliReportSource{inputs: reportTestInputs()}
	var out, errOut bytes.Buffer
	err := runReportToWithDeps(context.Background(),
		[]string{"daily", "--date", "2026-11-27"},
		&out, &errOut, testReportDeps(source, &fakePDFRenderer{}))
	if err != nil {
		t.Fatalf("runReport: %v", err)
	}
	if !strings.Contains(out.String(), "<!DOCTYPE html>") {
		t.Fatalf("stdout is not an HTML document: %q", out.String())
	}
	if !strings.Contains(out.String(), "Daily reconciliation report") {
		t.Fatal("stdout is missing the report title")
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr = %q, want empty for stdout HTML", errOut.String())
	}
}

func TestReportDailyHTMLOutFile(t *testing.T) {
	source := &cliReportSource{inputs: reportTestInputs()}
	target := filepath.Join(t.TempDir(), "report.html")
	err := runReportToWithDeps(context.Background(),
		[]string{"daily", "--date", "2026-11-27", "--out", target},
		new(bytes.Buffer), new(bytes.Buffer), testReportDeps(source, &fakePDFRenderer{}))
	if err != nil {
		t.Fatalf("runReport: %v", err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !strings.Contains(string(data), "<!DOCTYPE html>") {
		t.Fatal("HTML output file is not a document")
	}
}

func TestReportDailyPDFDefaultNameAndOverride(t *testing.T) {
	t.Chdir(t.TempDir())
	source := &cliReportSource{inputs: reportTestInputs()}
	pdf := []byte("%PDF-1.7\nbody\n%%EOF\n")
	var out, errOut bytes.Buffer
	err := runReportToWithDeps(context.Background(),
		[]string{"daily", "--date", "2026-11-27", "--format", "pdf"},
		&out, &errOut, testReportDeps(source, &fakePDFRenderer{pdf: pdf}))
	if err != nil {
		t.Fatalf("runReport pdf: %v", err)
	}
	defaultPath := "daily-2026-11-27.pdf"
	data, err := os.ReadFile(defaultPath)
	if err != nil {
		t.Fatalf("read default PDF %s: %v", defaultPath, err)
	}
	if !bytes.Equal(data, pdf) {
		t.Fatal("default PDF bytes differ from renderer output")
	}
	if !strings.Contains(errOut.String(), defaultPath) {
		t.Fatalf("stderr = %q, want chosen path %q", errOut.String(), defaultPath)
	}

	override := filepath.Join(t.TempDir(), "custom.pdf")
	out.Reset()
	errOut.Reset()
	err = runReportToWithDeps(context.Background(),
		[]string{"daily", "--date", "2026-11-27", "--format", "pdf", "--out", override},
		&out, &errOut, testReportDeps(source, &fakePDFRenderer{pdf: pdf}))
	if err != nil {
		t.Fatalf("runReport pdf override: %v", err)
	}
	if _, err := os.Stat(override); err != nil {
		t.Fatalf("override PDF missing: %v", err)
	}
	if !strings.Contains(errOut.String(), override) {
		t.Fatalf("stderr = %q, want chosen path %q", errOut.String(), override)
	}
}

func TestReportDailyOperationalErrorsExitOne(t *testing.T) {
	boom := errors.New("database unavailable")
	cases := []struct {
		name     string
		source   reports.Source
		renderer reports.PDFRenderer
		args     []string
	}{
		{
			name: "source build error", source: &cliReportSource{err: boom},
			renderer: &fakePDFRenderer{}, args: []string{"daily", "--date", "2026-11-27"},
		},
		{
			name: "pdf unavailable", source: &cliReportSource{inputs: reportTestInputs()},
			renderer: &fakePDFRenderer{err: reports.ErrChromeUnavailable},
			args:     []string{"daily", "--date", "2026-11-27", "--format", "pdf"},
		},
	}
	for _, test := range cases {
		var out, errOut bytes.Buffer
		err := runReportToWithDeps(context.Background(), test.args, &out, &errOut,
			testReportDeps(test.source, test.renderer))
		if got := exitCode(err); got != 1 {
			t.Fatalf("%s: exit code = %d, want 1 (err %v)", test.name, got, err)
		}
	}
}

func TestReportDailyOpenSourceErrorExitOne(t *testing.T) {
	deps := testReportDeps(&cliReportSource{inputs: reportTestInputs()}, &fakePDFRenderer{})
	deps.OpenSource = func(context.Context) (reports.Source, func(), error) {
		return nil, nil, errors.New("open failed")
	}
	err := runReportToWithDeps(context.Background(),
		[]string{"daily", "--date", "2026-11-27"}, new(bytes.Buffer), new(bytes.Buffer), deps)
	if got := exitCode(err); got != 1 {
		t.Fatalf("exit code = %d, want 1", got)
	}
}
