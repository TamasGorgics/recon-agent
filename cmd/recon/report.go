package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/reports"
)

const reportUsage = `usage: recon report <command> [arguments]

Commands:
  daily   render the daily reconciliation report for one UTC business date
          usage: recon report daily --date YYYY-MM-DD [--format html|pdf] [--out PATH]
          --format defaults to html; html defaults to stdout
          pdf defaults to daily-<date>.pdf and prints the path to stderr
          exit: 0 success, 2 usage/validation, 1 operational/config/render error
`

// reportDependencies are the process boundaries the command tests replace.
type reportDependencies struct {
	Clock          clock.Clock
	OpenSource     func(ctx context.Context) (reports.Source, func(), error)
	NewPDFRenderer func() (reports.PDFRenderer, error)
}

func productionReportDependencies() reportDependencies {
	return reportDependencies{
		Clock: clock.Real{},
		OpenSource: func(ctx context.Context) (reports.Source, func(), error) {
			cfg, err := config.Load()
			if err != nil {
				return nil, nil, err
			}
			if strings.TrimSpace(cfg.Database.AppURL) == "" {
				return nil, nil, errors.New(
					"config: database.app_url is required for recon report (set DATABASE_APP_URL or database.app_url in CONFIG_FILE)")
			}
			app, err := db.OpenRole(ctx, db.RoleApp, cfg.Database.AppURL)
			if err != nil {
				return nil, nil, fmt.Errorf("open application role: %w", err)
			}
			source, err := reports.NewSQLSource(app.Pool)
			if err != nil {
				app.Close()
				return nil, nil, err
			}
			return source, app.Close, nil
		},
		NewPDFRenderer: func() (reports.PDFRenderer, error) {
			return reports.NewChromePDF(reports.DefaultPDFTimeout)
		},
	}
}

// runReport dispatches `recon report`.
func runReport(ctx context.Context, args []string) error {
	return runReportTo(ctx, args, os.Stdout, os.Stderr)
}

func runReportTo(ctx context.Context, args []string, out, errOut io.Writer) error {
	return runReportToWithDeps(ctx, args, out, errOut, productionReportDependencies())
}

func runReportToWithDeps(
	ctx context.Context,
	args []string,
	out, errOut io.Writer,
	deps reportDependencies,
) error {
	if len(args) == 0 {
		return reportUsageError("missing command (try: recon report daily)")
	}
	switch args[0] {
	case "help", "-h", "--help":
		_, err := fmt.Fprint(out, reportUsage)
		return err
	case "daily":
		return runReportDaily(ctx, args[1:], out, errOut, deps)
	default:
		return reportUsageError("unknown report command %q (try: recon report daily)", args[0])
	}
}

func runReportDaily(
	ctx context.Context,
	args []string,
	out, errOut io.Writer,
	deps reportDependencies,
) error {
	flags := flag.NewFlagSet("report daily", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	date := flags.String("date", "", "UTC business date, YYYY-MM-DD")
	format := flags.String("format", "html", "output format: html or pdf")
	outPath := flags.String("out", "", "output path")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, writeErr := fmt.Fprint(out, reportUsage)
			return writeErr
		}
		return reportUsageError("%v", err)
	}
	if flags.NArg() != 0 {
		return reportUsageError("unexpected argument %q", flags.Arg(0))
	}
	if strings.TrimSpace(*date) == "" {
		return reportUsageError("--date is required")
	}
	if *format != "html" && *format != "pdf" {
		return reportUsageError("--format %q is not html or pdf", *format)
	}
	clk := deps.Clock
	if clk == nil {
		clk = clock.Real{}
	}
	businessDate, err := reports.ParseBusinessDate(*date, clk)
	if err != nil {
		return reportUsageError("--date %q: %v", *date, err)
	}
	if deps.OpenSource == nil {
		return errors.New("recon report: report source is not configured")
	}
	source, closeSource, err := deps.OpenSource(ctx)
	if err != nil {
		return fmt.Errorf("recon report: %w", err)
	}
	if closeSource != nil {
		defer closeSource()
	}

	report, err := reports.Build(ctx, source, reports.BuildOptions{
		BusinessDate: businessDate,
		Clock:        clk,
	})
	if err != nil {
		return fmt.Errorf("recon report: %w", err)
	}
	document, err := reports.RenderHTML(report)
	if err != nil {
		return fmt.Errorf("recon report: %w", err)
	}

	switch *format {
	case "html":
		if *outPath == "" {
			if _, err := out.Write(document); err != nil {
				return fmt.Errorf("recon report: write HTML: %w", err)
			}
			return nil
		}
		if err := os.WriteFile(*outPath, document, 0o644); err != nil {
			return fmt.Errorf("recon report: write HTML to %s: %w", *outPath, err)
		}
		return nil
	case "pdf":
		if deps.NewPDFRenderer == nil {
			return errors.New("recon report: PDF renderer is not configured")
		}
		renderer, err := deps.NewPDFRenderer()
		if err != nil {
			return fmt.Errorf("recon report: PDF is unavailable: %w", err)
		}
		pdf, err := renderer.RenderPDF(ctx, document)
		if err != nil {
			return fmt.Errorf("recon report: render PDF: %w", err)
		}
		target := *outPath
		if target == "" {
			target = reports.DefaultPDFOutputName(businessDate)
		}
		if err := os.WriteFile(target, pdf, 0o644); err != nil {
			return fmt.Errorf("recon report: write PDF to %s: %w", target, err)
		}
		_, _ = fmt.Fprintf(errOut, "recon report: wrote %s\n", target)
		return nil
	default:
		return reportUsageError("--format %q is not html or pdf", *format)
	}
}

// reportUsageError marks a flag/argument/date/format problem as exit 2.
func reportUsageError(format string, args ...any) error {
	return &exitError{code: 2, err: fmt.Errorf("recon report: "+format, args...)}
}
