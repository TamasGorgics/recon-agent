package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/periods"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

const periodsUsage = `usage: recon periods <command> [arguments]

Commands:
  report  render the live close report for one period
          usage: recon periods report --id <uuid> --format csv|pdf [--out PATH]
          --format defaults to csv; stdout when --out is absent (PDF included)
          exit: 0 success, 2 usage/validation, 1 operational/query error
  list    list recent periods with a bounded per-scope tie-out summary
          usage: recon periods list [--limit N]
          --limit defaults to 50 and is capped at 200
          exit: 0 success, 2 usage/validation, 1 operational/query error

Close and reopen are audited API operations; this CLI is read-only.
`

// periodReportService is the narrow read surface the periods CLI consumes. The
// production implementation is *periods.Service; tests substitute a fake.
type periodReportService interface {
	Report(ctx context.Context, periodID string) (periods.Report, error)
	List(ctx context.Context, limit int) ([]periods.PeriodSummary, error)
}

// periodsDependencies are the process boundaries the command tests replace.
type periodsDependencies struct {
	OpenService    func(ctx context.Context) (periodReportService, func(), error)
	NewPDFRenderer func() (reports.PDFRenderer, error)
}

func productionPeriodsDependencies() periodsDependencies {
	return periodsDependencies{
		OpenService: func(ctx context.Context) (periodReportService, func(), error) {
			cfg, err := config.Load()
			if err != nil {
				return nil, nil, err
			}
			if strings.TrimSpace(cfg.Database.AppURL) == "" {
				return nil, nil, errors.New(
					"config: database.app_url is required for recon periods (set DATABASE_APP_URL or database.app_url in CONFIG_FILE)")
			}
			app, err := db.OpenRole(ctx, db.RoleApp, cfg.Database.AppURL)
			if err != nil {
				return nil, nil, fmt.Errorf("open application role: %w", err)
			}
			service := periods.NewService(app.Pool, clock.Real{}, cfg.Ledger)
			return service, app.Close, nil
		},
		NewPDFRenderer: func() (reports.PDFRenderer, error) {
			return reports.NewChromePDF(reports.DefaultPDFTimeout)
		},
	}
}

// runPeriods dispatches `recon periods`.
func runPeriods(ctx context.Context, args []string) error {
	return runPeriodsTo(ctx, args, os.Stdout, os.Stderr)
}

func runPeriodsTo(ctx context.Context, args []string, out, errOut io.Writer) error {
	return runPeriodsToWithDeps(ctx, args, out, errOut, productionPeriodsDependencies())
}

func runPeriodsToWithDeps(
	ctx context.Context,
	args []string,
	out, errOut io.Writer,
	deps periodsDependencies,
) error {
	if len(args) == 0 {
		return periodsUsageError("missing command (try: recon periods report)")
	}
	switch args[0] {
	case "help", "-h", "--help":
		_, err := fmt.Fprint(out, periodsUsage)
		return err
	case "report":
		return runPeriodsReport(ctx, args[1:], out, errOut, deps)
	case "list":
		return runPeriodsList(ctx, args[1:], out, errOut, deps)
	default:
		return periodsUsageError("unknown periods command %q (try: recon periods report|list)", args[0])
	}
}

func runPeriodsReport(
	ctx context.Context,
	args []string,
	out, errOut io.Writer,
	deps periodsDependencies,
) error {
	flags := flag.NewFlagSet("periods report", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	id := flags.String("id", "", "period UUID")
	format := flags.String("format", "csv", "output format: csv or pdf")
	outPath := flags.String("out", "", "output path; stdout when omitted")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, writeErr := fmt.Fprint(out, periodsUsage)
			return writeErr
		}
		return periodsUsageError("%v", err)
	}
	if flags.NArg() != 0 {
		return periodsUsageError("unexpected argument %q", flags.Arg(0))
	}
	if strings.TrimSpace(*id) == "" {
		return periodsUsageError("--id is required")
	}
	if *format != "csv" && *format != "pdf" {
		return periodsUsageError("--format %q is not csv or pdf", *format)
	}
	if deps.OpenService == nil {
		return &exitError{code: 1, err: errors.New("recon periods: service is not configured")}
	}

	service, closeService, err := deps.OpenService(ctx)
	if err != nil {
		return fmt.Errorf("recon periods: %w", err)
	}
	if closeService != nil {
		defer closeService()
	}

	report, err := service.Report(ctx, *id)
	if err != nil {
		if errors.Is(err, periods.ErrPeriodNotFound) {
			return &exitError{code: 1, err: fmt.Errorf("recon periods: period not found: %s", *id)}
		}
		return fmt.Errorf("recon periods: %w", err)
	}

	switch *format {
	case "csv":
		document, err := periods.RenderCSV(report)
		if err != nil {
			return fmt.Errorf("recon periods: %w", err)
		}
		return writePeriodsArtifact(out, errOut, *outPath, document, "CSV")
	case "pdf":
		if deps.NewPDFRenderer == nil {
			return &exitError{code: 1, err: errors.New("recon periods: PDF renderer is not configured")}
		}
		renderer, err := deps.NewPDFRenderer()
		if err != nil {
			return &exitError{code: 1, err: fmt.Errorf("recon periods: PDF is unavailable: %w", err)}
		}
		pdf, err := periods.RenderPDF(ctx, report, renderer)
		if err != nil {
			return fmt.Errorf("recon periods: %w", err)
		}
		return writePeriodsArtifact(out, errOut, *outPath, pdf, "PDF")
	default:
		return periodsUsageError("--format %q is not csv or pdf", *format)
	}
}

// writePeriodsArtifact writes to stdout when path is empty; otherwise it writes
// the file and reports the path on stderr so stdout stays machine-readable.
func writePeriodsArtifact(out, errOut io.Writer, path string, data []byte, kind string) error {
	if path == "" {
		if _, err := out.Write(data); err != nil {
			return fmt.Errorf("recon periods: write %s: %w", kind, err)
		}
		return nil
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("recon periods: write %s to %s: %w", kind, path, err)
	}
	_, _ = fmt.Fprintf(errOut, "recon periods: wrote %s\n", path)
	return nil
}

func runPeriodsList(
	ctx context.Context,
	args []string,
	out, errOut io.Writer,
	deps periodsDependencies,
) error {
	flags := flag.NewFlagSet("periods list", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	limit := flags.Int("limit", periods.DefaultListLimit, "maximum periods to return (1-200)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, writeErr := fmt.Fprint(out, periodsUsage)
			return writeErr
		}
		return periodsUsageError("%v", err)
	}
	if flags.NArg() != 0 {
		return periodsUsageError("unexpected argument %q", flags.Arg(0))
	}
	if *limit < 1 || *limit > periods.MaxListLimit {
		return periodsUsageError("--limit %d is outside 1-%d", *limit, periods.MaxListLimit)
	}
	if deps.OpenService == nil {
		return &exitError{code: 1, err: errors.New("recon periods: service is not configured")}
	}

	service, closeService, err := deps.OpenService(ctx)
	if err != nil {
		return fmt.Errorf("recon periods: %w", err)
	}
	if closeService != nil {
		defer closeService()
	}

	summaries, err := service.List(ctx, *limit)
	if err != nil {
		return fmt.Errorf("recon periods: %w", err)
	}
	if err := writePeriodsList(out, summaries); err != nil {
		return fmt.Errorf("recon periods: write list: %w", err)
	}
	return nil
}

func writePeriodsList(out io.Writer, summaries []periods.PeriodSummary) error {
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(table, "ID\tSTART\tEND\tSTATUS\tTIE-OUT"); err != nil {
		return err
	}
	for _, summary := range summaries {
		if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n",
			summary.ID, summary.StartDate, summary.EndDate, summary.Status,
			formatTieOutSummary(summary.TieOutSummary)); err != nil {
			return err
		}
	}
	return table.Flush()
}

func formatTieOutSummary(rows []periods.TieOutScopeSummary) string {
	if len(rows) == 0 {
		return "no tie-out rows"
	}
	parts := make([]string, 0, len(rows))
	for _, row := range rows {
		asOf := row.AsOfDate
		if asOf == "" {
			asOf = "not recorded"
		}
		parts = append(parts, fmt.Sprintf("%s %s as of %s: %d minor",
			row.ScopeID, row.Currency, asOf, row.UnexplainedMinor))
	}
	return strings.Join(parts, "; ")
}

func periodsUsageError(format string, args ...any) error {
	return &exitError{code: 2, err: fmt.Errorf("recon periods: "+format, args...)}
}
