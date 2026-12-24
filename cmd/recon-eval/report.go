package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TamasGorgics/recon-agent/eval/report"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

const ReportUsage = `usage: recon-eval report --run <eval_run_id>
                      [--dataset-dir <path>]
                      [--json <path> | --out-dir <dir>]
                      [--appendix-limit <n>]
       recon-eval report --weekly [--end YYYY-MM-DD]
                      [--format markdown|pdf] [--out <path>]

Render the Markdown eval report to stdout by default. --json writes JSON to
exactly that path and still prints Markdown. --out-dir writes report.md and
report.json and suppresses stdout. Parent directories must already exist.

--weekly compares the seven UTC days ending at --end (default: today's UTC
date) with the preceding seven. It is read-only and mutually exclusive with
--run, --json, --out-dir, --dataset-dir, and --appendix-limit. Markdown goes to
stdout unless --out is given. --format pdf requires --out, writes a PDF with a
local Chrome/Chromium, and never writes PDF bytes to stdout.

The report rebuilds and verifies the committed dataset and uses DATABASE_URL as
the durable results database. Transcript content is limited to the sanitized
snapshot v1; snapshot sanitization applies shared secret redaction plus PAN/IBAN
last-four masking to transcript text, not full PII scrubbing. Use synthetic
eval data only.
`

var reportUUIDPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// reportDeps is the command seam. Tests inject a fixture source/build so the
// CLI usage and exit-code behavior never needs a database.
type reportDeps struct {
	OpenSource func(ctx context.Context) (report.Source, func(), error)
	Build      func(ctx context.Context, src report.Source, runID string,
		opts report.Options) (report.Report, error)
	OpenWeeklySource func(ctx context.Context) (report.WeeklySource, func(), error)
	BuildWeekly      func(ctx context.Context, src report.WeeklySource,
		opts report.WeeklyOptions, clk clock.Clock) (report.WeeklyReport, error)
	NewPDF     func() (reports.PDFRenderer, error)
	ModuleRoot string
	Clock      clock.Clock
}

func defaultReportDeps() reportDeps {
	return reportDeps{
		OpenSource:       openReportSource,
		Build:            report.Build,
		OpenWeeklySource: openWeeklySource,
		BuildWeekly:      buildWeeklyReport,
		NewPDF: func() (reports.PDFRenderer, error) {
			return reports.NewChromePDF(reports.DefaultPDFTimeout)
		},
		Clock: clock.Real{},
	}
}

func openReportPool(ctx context.Context) (*pgxpool.Pool, error) {
	dsn := strings.TrimSpace(os.Getenv(config.EnvDatabaseURL))
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is required for report")
	}
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	poolConfig.MaxConns = 2
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("open results pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping results database: %w", err)
	}
	return pool, nil
}

func openReportSource(ctx context.Context) (report.Source, func(), error) {
	pool, err := openReportPool(ctx)
	if err != nil {
		return nil, nil, err
	}
	return report.NewPostgresSource(pool), pool.Close, nil
}

func openWeeklySource(ctx context.Context) (report.WeeklySource, func(), error) {
	pool, err := openReportPool(ctx)
	if err != nil {
		return nil, nil, err
	}
	return report.NewPostgresSource(pool), pool.Close, nil
}

// buildWeeklyReport loads the union of both half-open windows in one query and
// aggregates it in Go. The CLI stays a thin adapter over the report package.
func buildWeeklyReport(ctx context.Context, src report.WeeklySource,
	opts report.WeeklyOptions, clk clock.Clock) (report.WeeklyReport, error) {
	start := opts.End.AddDate(0, 0, -report.WeeklyTrendDays)
	runs, err := src.LoadRunsInRange(ctx, start, opts.End)
	if err != nil {
		return report.WeeklyReport{}, fmt.Errorf("load weekly runs: %w", err)
	}
	built, err := report.BuildWeekly(runs, opts, clk)
	if err != nil {
		return report.WeeklyReport{}, fmt.Errorf("build weekly report: %w", err)
	}
	return built, nil
}

func reportCommand(ctx context.Context, args []string, stdout, stderr io.Writer,
	deps reportDeps) int {
	fs := flag.NewFlagSet("recon-eval report", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { _, _ = fmt.Fprint(stderr, ReportUsage) }

	var (
		runID         string
		datasetDir    string
		jsonPath      string
		outDir        string
		appendixLimit int
		weekly        bool
		endDate       string
		format        string
		outPath       string
	)
	fs.StringVar(&runID, "run", "", "eval run ID (UUID)")
	fs.StringVar(&datasetDir, "dataset-dir", "", "committed dataset directory")
	fs.StringVar(&jsonPath, "json", "", "write JSON to this exact path")
	fs.StringVar(&outDir, "out-dir", "", "write report.md and report.json in this directory")
	fs.IntVar(&appendixLimit, "appendix-limit", report.DefaultAppendixLimit,
		"maximum failure appendix rows")
	fs.BoolVar(&weekly, "weekly", false, "render the two-week comparison instead of one run")
	fs.StringVar(&endDate, "end", "", "weekly window end date (YYYY-MM-DD)")
	fs.StringVar(&format, "format", "markdown", "weekly output format: markdown or pdf")
	fs.StringVar(&outPath, "out", "", "weekly output path (PDF requires a path)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "recon-eval: %v\n", err)
		return 2
	}
	if fs.NArg() != 0 {
		_, _ = fmt.Fprintf(stderr, "recon-eval: unexpected arguments: %s\n",
			strings.Join(fs.Args(), " "))
		return 2
	}
	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })
	if weekly {
		return runWeeklyReport(ctx, stdout, stderr, deps, weeklyArgs{
			end:       endDate,
			endSet:    setFlags["end"],
			format:    format,
			outPath:   outPath,
			outSet:    setFlags["out"],
			exclusive: setFlags,
		})
	}
	for _, name := range []string{"end", "format", "out"} {
		if setFlags[name] {
			_, _ = fmt.Fprintf(stderr, "recon-eval: --%s requires --weekly\n", name)
			return 2
		}
	}
	runID = strings.ToLower(strings.TrimSpace(runID))
	if runID == "" {
		_, _ = fmt.Fprintln(stderr, "recon-eval: --run is required")
		return 2
	}
	if !reportUUIDPattern.MatchString(runID) {
		_, _ = fmt.Fprintf(stderr, "recon-eval: --run %q is not a UUID\n", runID)
		return 2
	}
	if jsonPath != "" && outDir != "" {
		_, _ = fmt.Fprintln(stderr, "recon-eval: --json and --out-dir are mutually exclusive")
		return 2
	}
	if appendixLimit < 1 {
		_, _ = fmt.Fprintln(stderr, "recon-eval: --appendix-limit must be at least 1")
		return 2
	}
	if outDir != "" {
		info, err := os.Stat(outDir)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "recon-eval: --out-dir %q: %v\n", outDir, err)
			return 1
		}
		if !info.IsDir() {
			_, _ = fmt.Fprintf(stderr, "recon-eval: --out-dir %q is not a directory\n", outDir)
			return 1
		}
	}
	if jsonPath != "" {
		parent := filepath.Dir(jsonPath)
		info, err := os.Stat(parent)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "recon-eval: --json parent %q: %v\n", parent, err)
			return 1
		}
		if !info.IsDir() {
			_, _ = fmt.Fprintf(stderr, "recon-eval: --json parent %q is not a directory\n", parent)
			return 1
		}
	}

	source, closeSource, err := deps.OpenSource(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: %v\n", err)
		return 1
	}
	defer closeSource()

	opts := report.Options{
		DatasetDir:    datasetDir,
		ModuleRoot:    deps.ModuleRoot,
		Clock:         deps.Clock,
		AppendixLimit: appendixLimit,
	}
	built, err := deps.Build(ctx, source, runID, opts)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: %v\n", err)
		return 1
	}
	markdown, err := report.RenderMarkdown(built)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: render Markdown: %v\n", err)
		return 1
	}
	jsonBytes, err := report.RenderJSON(built)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: render JSON: %v\n", err)
		return 1
	}

	switch {
	case outDir != "":
		markdownPath := filepath.Join(outDir, "report.md")
		jsonOut := filepath.Join(outDir, "report.json")
		if err := os.WriteFile(markdownPath, markdown, 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "recon-eval: write %s: %v\n", markdownPath, err)
			return 1
		}
		if err := os.WriteFile(jsonOut, jsonBytes, 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "recon-eval: write %s: %v\n", jsonOut, err)
			return 1
		}
	case jsonPath != "":
		if err := os.WriteFile(jsonPath, jsonBytes, 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "recon-eval: write %s: %v\n", jsonPath, err)
			return 1
		}
		_, _ = stdout.Write(markdown)
	default:
		_, _ = stdout.Write(markdown)
	}
	return 0
}

// weeklyArgs carries the parsed weekly flag values and the set of explicitly
// supplied flags. Exclusive flags are rejected before any database work.
type weeklyArgs struct {
	end       string
	endSet    bool
	format    string
	outPath   string
	outSet    bool
	exclusive map[string]bool
}

func runWeeklyReport(ctx context.Context, stdout, stderr io.Writer, deps reportDeps,
	args weeklyArgs) int {
	for _, name := range []string{"run", "json", "out-dir", "dataset-dir", "appendix-limit"} {
		if args.exclusive[name] {
			_, _ = fmt.Fprintf(stderr,
				"recon-eval: --weekly and --%s are mutually exclusive\n", name)
			return 2
		}
	}
	switch args.format {
	case "markdown", "pdf":
	default:
		_, _ = fmt.Fprintf(stderr,
			"recon-eval: --format %q must be markdown or pdf\n", args.format)
		return 2
	}
	if args.outSet && strings.TrimSpace(args.outPath) == "" {
		_, _ = fmt.Fprintln(stderr, "recon-eval: --out requires a path")
		return 2
	}
	if args.outPath == "-" {
		_, _ = fmt.Fprintln(stderr, "recon-eval: --out - is not supported; provide a path")
		return 2
	}
	if args.format == "pdf" && args.outPath == "" {
		_, _ = fmt.Fprintln(stderr, "recon-eval: --format pdf requires --out")
		return 2
	}
	if deps.Clock == nil {
		deps.Clock = clock.Real{}
	}

	end, err := weeklyEnd(args, deps.Clock)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: %v\n", err)
		return 2
	}
	if deps.OpenWeeklySource == nil || deps.BuildWeekly == nil {
		_, _ = fmt.Fprintln(stderr, "recon-eval: weekly report dependencies are missing")
		return 1
	}
	source, closeSource, err := deps.OpenWeeklySource(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: open weekly source: %v\n", err)
		return 1
	}
	defer closeSource()

	opts := report.WeeklyOptions{End: end, EndDefaulted: !args.endSet}
	built, err := deps.BuildWeekly(ctx, source, opts, deps.Clock)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: %v\n", err)
		return 1
	}
	switch args.format {
	case "markdown":
		markdown := report.RenderWeeklyMarkdown(built)
		if args.outPath == "" {
			_, _ = stdout.Write(markdown)
			return 0
		}
		if err := os.WriteFile(args.outPath, markdown, 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "recon-eval: write weekly Markdown %s: %v\n",
				args.outPath, err)
			return 1
		}
		return 0
	default:
		return runWeeklyPDF(ctx, stderr, deps, built, args.outPath)
	}
}

func weeklyEnd(args weeklyArgs, clk clock.Clock) (time.Time, error) {
	if !args.endSet {
		now := clk.Now().UTC()
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	value := strings.TrimSpace(args.end)
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Format("2006-01-02") != value {
		return time.Time{}, fmt.Errorf("--end %q must be exactly YYYY-MM-DD", value)
	}
	return parsed, nil
}

func runWeeklyPDF(ctx context.Context, stderr io.Writer, deps reportDeps,
	built report.WeeklyReport, outPath string) int {
	html, err := report.RenderWeeklyHTML(built)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: render weekly HTML: %v\n", err)
		return 1
	}
	if deps.NewPDF == nil {
		_, _ = fmt.Fprintln(stderr, "recon-eval: PDF renderer dependency is missing")
		return 1
	}
	renderer, err := deps.NewPDF()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: PDF renderer: %v\n", err)
		return 1
	}
	pdf, err := renderer.RenderPDF(ctx, html)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: render weekly PDF: %v\n", err)
		return 1
	}
	if err := writeFileAtomic(outPath, pdf, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "recon-eval: write weekly PDF %s: %v\n", outPath, err)
		return 1
	}
	return 0
}

// writeFileAtomic writes a temp file in the destination directory and renames
// it into place, so a PDF failure never leaves a partial file behind.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, ".weekly-*.tmp")
	if err != nil {
		return err
	}
	name := temp.Name()
	_, writeErr := temp.Write(data)
	closeErr := temp.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(name)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	if err := os.Chmod(name, mode); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}
