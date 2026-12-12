package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
	"github.com/TamasGorgics/recon-agent/eval/report"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

// weeklyCLINow is the injected clock's instant. The default weekly end is its
// UTC date (2026-12-07), never the wall clock.
var weeklyCLINow = time.Date(2026, 12, 7, 23, 59, 59, 0, time.UTC)

type weeklyCLISource struct {
	runs       []report.RunWithCases
	err        error
	start, end time.Time
	calls      int
}

func (source *weeklyCLISource) LoadRunsInRange(_ context.Context, start, end time.Time) ([]report.RunWithCases, error) {
	source.calls++
	source.start, source.end = start, end
	if source.err != nil {
		return nil, source.err
	}
	return source.runs, nil
}

type weeklyCLIPDF struct {
	data []byte
	err  error
	html []byte
}

func (renderer *weeklyCLIPDF) RenderPDF(_ context.Context, html []byte) ([]byte, error) {
	renderer.html = html
	if renderer.err != nil {
		return nil, renderer.err
	}
	return renderer.data, nil
}

func weeklyCLIRun(id string, started time.Time, cases int) report.RunWithCases {
	ended := started.Add(10 * time.Minute)
	run := report.RunWithCases{Run: report.RunRow{
		ID:             id,
		Suite:          "agent",
		Split:          dataset.Dev,
		DatasetVersion: "eval-dev-v1",
		Model:          "model-a",
		PromptVersion:  "v1",
		StartedAt:      started,
		EndedAt:        &ended,
	}}
	for i := 0; i < cases; i++ {
		run.Cases = append(run.Cases, report.CaseRow{
			RunID:       id,
			ScenarioID:  fmt.Sprintf("%s-s%d", id, i),
			FailureMode: "fee_variance",
			Correct:     true,
			CostUSD:     "0.010000",
			LatencyMS:   100,
			Steps:       2,
		})
	}
	return run
}

func weeklyCLIRuns() []report.RunWithCases {
	return []report.RunWithCases{
		weeklyCLIRun("prev", time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC), 31),
		weeklyCLIRun("cur", time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), 31),
	}
}

func weeklyCLIDeps(t *testing.T) reportDeps {
	t.Helper()
	return reportDeps{
		OpenSource: func(context.Context) (report.Source, func(), error) {
			return nil, func() {}, nil
		},
		Build: func(context.Context, report.Source, string, report.Options) (report.Report, error) {
			return report.Report{}, nil
		},
		OpenWeeklySource: func(context.Context) (report.WeeklySource, func(), error) {
			return &weeklyCLISource{runs: weeklyCLIRuns()}, func() {}, nil
		},
		BuildWeekly: buildWeeklyReport,
		NewPDF: func() (reports.PDFRenderer, error) {
			return &weeklyCLIPDF{data: []byte("%PDF-1.4\n%%EOF\n")}, nil
		},
		Clock: clock.NewFake(weeklyCLINow),
	}
}

func TestReportWeeklyHelp(t *testing.T) {
	code, _, stderr := runReportCLI(t, weeklyCLIDeps(t), "--help")
	if code != 0 {
		t.Fatalf("report --help code = %d", code)
	}
	for _, want := range []string{"--weekly", "--end", "--format", "--out"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("report help missing %q: %q", want, stderr)
		}
	}
}

func TestReportWeeklyUsageErrors(t *testing.T) {
	cases := map[string][]string{
		"weekly and run":            {"--weekly", "--run", cliRunID},
		"weekly and json":           {"--weekly", "--json", "out.json"},
		"weekly and out-dir":        {"--weekly", "--out-dir", "."},
		"weekly and dataset-dir":    {"--weekly", "--dataset-dir", "./eval/datasets/dev"},
		"weekly and appendix-limit": {"--weekly", "--appendix-limit", "5"},
		"timestamp end":             {"--weekly", "--end", "2026-12-07T00:00:00Z"},
		"single-digit end":          {"--weekly", "--end", "2026-12-7"},
		"bad end":                   {"--weekly", "--end", "next-monday"},
		"empty end":                 {"--weekly", "--end", ""},
		"unknown format":            {"--weekly", "--format", "html"},
		"pdf without out":           {"--weekly", "--format", "pdf"},
		"pdf to dash":               {"--weekly", "--format", "pdf", "--out", "-"},
		"markdown to dash":          {"--weekly", "--out", "-"},
		"empty out":                 {"--weekly", "--out", ""},
		"extra argument":            {"--weekly", "extra"},
		"weeks unknown":             {"--weekly", "--weeks", "2"},
		"format without weekly":     {"--format", "pdf"},
		"end without weekly":        {"--end", "2026-12-07"},
		"out without weekly":        {"--out", "x"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			deps := weeklyCLIDeps(t)
			deps.OpenWeeklySource = func(context.Context) (report.WeeklySource, func(), error) {
				t.Fatal("usage error opened the weekly source")
				return nil, nil, errors.New("unreachable")
			}
			code, stdout, stderr := runReportCLI(t, deps, args...)
			if code != 2 {
				t.Fatalf("code = %d, want 2; stderr=%q", code, stderr)
			}
			if stdout != "" {
				t.Fatalf("usage error wrote stdout: %q", stdout)
			}
		})
	}
}

func TestReportWeeklyNotSetStillRequiresRun(t *testing.T) {
	code, _, stderr := runReportCLI(t, weeklyCLIDeps(t), "--format", "markdown")
	if code != 2 || !strings.Contains(stderr, "--format requires --weekly") {
		t.Fatalf("single-run weekly flag = code %d stderr %q", code, stderr)
	}
}

func TestReportWeeklyMarkdownStdoutDefaultEnd(t *testing.T) {
	deps := weeklyCLIDeps(t)
	source := &weeklyCLISource{runs: weeklyCLIRuns()}
	deps.OpenWeeklySource = func(context.Context) (report.WeeklySource, func(), error) {
		return source, func() {}, nil
	}
	code, stdout, stderr := runReportCLI(t, deps, "--weekly")
	if code != 0 {
		t.Fatalf("code = %d stderr=%q", code, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q", stderr)
	}
	for _, want := range []string{
		"# Weekly Eval Report",
		"Schema: eval-weekly/v1",
		"Generated at: 2026-12-07T23:59:59Z",
		"Label: week to date",
		"| Current | 2026-11-30 | 2026-12-07 |",
		"| Previous | 2026-11-23 | 2026-11-30 |",
		"## Warnings",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout missing %q\n%s", want, stdout)
		}
	}
	if !strings.HasSuffix(stdout, "\n") {
		t.Fatal("stdout does not end with a newline")
	}
	if !source.start.Equal(time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)) ||
		!source.end.Equal(time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("load range = [%s, %s)", source.start, source.end)
	}
}

func TestReportWeeklyExplicitEndAndOutFile(t *testing.T) {
	deps := weeklyCLIDeps(t)
	source := &weeklyCLISource{runs: weeklyCLIRuns()}
	deps.OpenWeeklySource = func(context.Context) (report.WeeklySource, func(), error) {
		return source, func() {}, nil
	}
	path := filepath.Join(t.TempDir(), "weekly.md")
	code, stdout, stderr := runReportCLI(t, deps,
		"--weekly", "--end", "2026-12-07", "--out", path)
	if code != 0 {
		t.Fatalf("code = %d stderr=%q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("--out wrote stdout: %q", stdout)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read weekly Markdown: %v", err)
	}
	if !strings.Contains(string(data), "Label: week ending 2026-12-07") {
		t.Fatalf("weekly Markdown missing explicit label:\n%s", data)
	}
}

func TestReportWeeklyEmptyAndPartialWeeks(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		deps.OpenWeeklySource = func(context.Context) (report.WeeklySource, func(), error) {
			return &weeklyCLISource{}, func() {}, nil
		}
		code, stdout, stderr := runReportCLI(t, deps, "--weekly")
		if code != 0 {
			t.Fatalf("code = %d stderr=%q", code, stderr)
		}
		for _, want := range []string{
			"no runs in current window",
			"no runs in previous window",
			"| Cost | USD 0.00 | USD 0.00 | USD 0.00 | — |",
		} {
			if !strings.Contains(stdout, want) {
				t.Fatalf("empty weekly stdout missing %q\n%s", want, stdout)
			}
		}
	})

	t.Run("partial current only", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		runs := []report.RunWithCases{weeklyCLIRuns()[1]}
		deps.OpenWeeklySource = func(context.Context) (report.WeeklySource, func(), error) {
			return &weeklyCLISource{runs: runs}, func() {}, nil
		}
		code, stdout, stderr := runReportCLI(t, deps, "--weekly")
		if code != 0 {
			t.Fatalf("code = %d stderr=%q", code, stderr)
		}
		if strings.Contains(stdout, "no runs in current window") {
			t.Fatalf("partial current week reported empty:\n%s", stdout)
		}
		if !strings.Contains(stdout, "no runs in previous window") {
			t.Fatalf("partial previous week warning missing:\n%s", stdout)
		}
	})
}

func TestReportWeeklyPDF(t *testing.T) {
	deps := weeklyCLIDeps(t)
	pdf := &weeklyCLIPDF{data: []byte("%PDF-1.4\n%%EOF\n")}
	deps.NewPDF = func() (reports.PDFRenderer, error) { return pdf, nil }
	path := filepath.Join(t.TempDir(), "weekly.pdf")
	code, stdout, stderr := runReportCLI(t, deps,
		"--weekly", "--end", "2026-12-07", "--format", "pdf", "--out", path)
	if code != 0 {
		t.Fatalf("code = %d stderr=%q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("PDF wrote stdout: %q", stdout)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read weekly PDF: %v", err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatalf("weekly PDF prefix = %q", data[:min(len(data), 8)])
	}
	if !strings.Contains(string(pdf.html), "Weekly Eval Report") ||
		!strings.Contains(string(pdf.html), "eval-weekly/v1") {
		t.Fatalf("PDF HTML missing weekly content:\n%s", pdf.html)
	}
}

func TestReportWeeklyErrors(t *testing.T) {
	t.Run("source open", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		deps.OpenWeeklySource = func(context.Context) (report.WeeklySource, func(), error) {
			return nil, nil, errors.New("database unavailable")
		}
		code, stdout, stderr := runReportCLI(t, deps, "--weekly")
		if code != 1 || !strings.Contains(stderr, "open weekly source") ||
			!strings.Contains(stderr, "database unavailable") {
			t.Fatalf("code = %d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})

	t.Run("load", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		deps.OpenWeeklySource = func(context.Context) (report.WeeklySource, func(), error) {
			return &weeklyCLISource{err: errors.New("query failed")}, func() {}, nil
		}
		code, _, stderr := runReportCLI(t, deps, "--weekly")
		if code != 1 || !strings.Contains(stderr, "load weekly runs") {
			t.Fatalf("code = %d stderr=%q", code, stderr)
		}
	})

	t.Run("build", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		deps.BuildWeekly = func(context.Context, report.WeeklySource,
			report.WeeklyOptions, clock.Clock) (report.WeeklyReport, error) {
			return report.WeeklyReport{}, errors.New("bad end")
		}
		code, _, stderr := runReportCLI(t, deps, "--weekly")
		if code != 1 || !strings.Contains(stderr, "bad end") {
			t.Fatalf("code = %d stderr=%q", code, stderr)
		}
	})

	t.Run("markdown write", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		path := filepath.Join(t.TempDir(), "missing", "weekly.md")
		code, _, stderr := runReportCLI(t, deps, "--weekly", "--out", path)
		if code != 1 || !strings.Contains(stderr, "write weekly Markdown") {
			t.Fatalf("code = %d stderr=%q", code, stderr)
		}
	})

	t.Run("chrome unavailable", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		deps.NewPDF = func() (reports.PDFRenderer, error) {
			return nil, reports.ErrChromeUnavailable
		}
		path := filepath.Join(t.TempDir(), "weekly.pdf")
		code, stdout, stderr := runReportCLI(t, deps,
			"--weekly", "--format", "pdf", "--out", path)
		if code != 1 || !strings.Contains(stderr, "Chrome") {
			t.Fatalf("code = %d stdout=%q stderr=%q", code, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("PDF failure wrote stdout: %q", stdout)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("PDF failure left %s behind (stat err %v)", path, err)
		}
	})

	t.Run("pdf render", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		deps.NewPDF = func() (reports.PDFRenderer, error) {
			return &weeklyCLIPDF{err: errors.New("chrome crashed")}, nil
		}
		path := filepath.Join(t.TempDir(), "weekly.pdf")
		code, stdout, stderr := runReportCLI(t, deps,
			"--weekly", "--format", "pdf", "--out", path)
		if code != 1 || !strings.Contains(stderr, "render weekly PDF") {
			t.Fatalf("code = %d stdout=%q stderr=%q", code, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("PDF failure wrote stdout: %q", stdout)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("PDF failure left %s behind (stat err %v)", path, err)
		}
	})

	t.Run("pdf write", func(t *testing.T) {
		deps := weeklyCLIDeps(t)
		path := filepath.Join(t.TempDir(), "missing", "weekly.pdf")
		code, _, stderr := runReportCLI(t, deps,
			"--weekly", "--format", "pdf", "--out", path)
		if code != 1 || !strings.Contains(stderr, "write weekly PDF") {
			t.Fatalf("code = %d stderr=%q", code, stderr)
		}
	})
}
