package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/retention"
)

const retentionUsage = `usage: recon retention <command> [arguments]

Commands:
  run   redact aged personal fields in cases, tool_calls, llm_calls and
        external_records, recording one audit tombstone per changed batch
        usage: recon retention run [--now RFC3339] [--dry-run] [--json]
               [--batch-size N]
        --now injects the clock (RFC3339 with offset, converted to UTC);
        defaults to the current process UTC time
        --batch-size overrides retention.batch_size (validated 1..10000)
        --dry-run selects and counts rows without writing or appending audit rows
        exit: 0 completed (including no rows matched), 1 runtime failure after
        start, 2 usage/config/connection/lock-busy error
`

// runRetention dispatches the `recon retention` group.
func runRetention(ctx context.Context, args []string) error {
	return runRetentionTo(ctx, args, os.Stdout)
}

// runRetentionTo is runRetention with a testable writer and dispatch.
func runRetentionTo(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return &exitError{code: 2, err: errors.New(
			"retention: missing command (try: recon retention run)")}
	}
	switch args[0] {
	case "help", "-h", "--help":
		_, err := fmt.Fprint(out, retentionUsage)
		return err
	case "run":
		return runRetentionRunTo(ctx, args[1:], out)
	default:
		return &exitError{code: 2, err: fmt.Errorf(
			"unknown retention command %q (try: recon retention run)", args[0])}
	}
}

// runRetentionRunTo implements
// `recon retention run [--now RFC3339] [--dry-run] [--json] [--batch-size N]`.
//
// It needs only the application-role DSN and the retention config block; the
// migration DATABASE_URL and POLICY_FILE are deliberately not required. Flag,
// config, connection and lock-busy failures exit 2; a runtime failure after
// the run starts exits 1.
func runRetentionRunTo(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("retention run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	nowValue := flags.String("now", "", "clock injection in RFC3339 (converted to UTC); defaults to current UTC time")
	dryRun := flags.Bool("dry-run", false, "select and count rows without writing or appending audit rows")
	asJSON := flags.Bool("json", false, "print one JSON object")
	batchSize := flags.Int("batch-size", 0, "override retention.batch_size (1..10000)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, writeErr := fmt.Fprint(out, retentionUsage)
			return writeErr
		}
		return retentionUsageError("%v", err)
	}
	if flags.NArg() != 0 {
		return retentionUsageError("unexpected argument %q", flags.Arg(0))
	}

	// An explicit --batch-size 0 is invalid; only an absent flag uses the
	// configured batch size.
	batchSet := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "batch-size" {
			batchSet = true
		}
	})
	batchOverride := 0
	if batchSet {
		if *batchSize < config.MinRetentionBatchSize || *batchSize > config.MaxRetentionBatchSize {
			return retentionUsageError("--batch-size must be between %d and %d, got %d",
				config.MinRetentionBatchSize, config.MaxRetentionBatchSize, *batchSize)
		}
		batchOverride = *batchSize
	}

	now, err := parseRetentionNow(*nowValue, time.Now)
	if err != nil {
		return retentionUsageError("--now %q is not RFC3339 with an offset", *nowValue)
	}

	// The retention command needs only the application-role DSN and the
	// retention block. Do not require the admin DSN or policy file.
	cfg, err := config.Load()
	if err != nil {
		return &exitError{code: 2, err: fmt.Errorf("retention run: %w", err)}
	}
	if strings.TrimSpace(cfg.Database.AppURL) == "" {
		return &exitError{code: 2, err: errors.New(
			"config: database.app_url is required for recon retention run (set DATABASE_APP_URL or database.app_url in CONFIG_FILE); the admin DATABASE_URL is not used")}
	}
	if err := cfg.Retention.Validate(); err != nil {
		return &exitError{code: 2, err: fmt.Errorf("retention run: %w", err)}
	}
	app, err := db.OpenRole(ctx, db.RoleApp, cfg.Database.AppURL)
	if err != nil {
		return &exitError{code: 2, err: redactRetentionError(
			fmt.Errorf("retention run: open application role: %w", err), cfg.Database.AppURL)}
	}
	defer app.Close()

	report, err := retention.Run(ctx, app.Pool, retention.Options{
		Config:    cfg.Retention,
		Now:       now,
		DryRun:    *dryRun,
		BatchSize: batchOverride,
	})
	if err != nil {
		if errors.Is(err, retention.ErrLockBusy) {
			return &exitError{code: 2, err: retention.ErrLockBusy}
		}
		return &exitError{code: 1, err: redactRetentionError(
			fmt.Errorf("retention run: %w", err), cfg.Database.AppURL)}
	}

	if *asJSON {
		if err := writeRetentionJSON(out, report); err != nil {
			return &exitError{code: 1, err: err}
		}
	} else if err := writeRetentionHuman(out, report); err != nil {
		return &exitError{code: 1, err: err}
	}
	return nil
}

// parseRetentionNow parses --now as RFC3339 with an offset and converts it to
// UTC. An absent or empty value uses the injected wall clock in UTC; only the
// CLI supplies wall-clock time, never the service.
func parseRetentionNow(value string, wallClock func() time.Time) (time.Time, error) {
	if value == "" {
		if wallClock == nil {
			return time.Now().UTC(), nil
		}
		return wallClock().UTC(), nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

// normalizeRetentionReport fills nil slices with empty ones so JSON renders
// [] rather than null without mutating the caller's table slice.
func normalizeRetentionReport(report retention.Report) retention.Report {
	if report.Tables == nil {
		report.Tables = make([]retention.TableReport, 0)
	} else {
		tables := make([]retention.TableReport, len(report.Tables))
		copy(tables, report.Tables)
		report.Tables = tables
	}
	for i := range report.Tables {
		if report.Tables[i].Tombstones == nil {
			report.Tables[i].Tombstones = make([]retention.TombstoneRef, 0)
		}
	}
	if report.Tombstones == nil {
		report.Tombstones = make([]retention.Tombstone, 0)
	}
	return report
}

// writeRetentionJSON prints one JSON object from the service report; counts
// and IDs only, never row payloads or PII.
func writeRetentionJSON(out io.Writer, report retention.Report) error {
	encoded, err := json.Marshal(normalizeRetentionReport(report))
	if err != nil {
		return fmt.Errorf("retention run: encode JSON: %w", err)
	}
	if _, err := fmt.Fprintf(out, "%s\n", encoded); err != nil {
		return fmt.Errorf("retention run: write JSON: %w", err)
	}
	return nil
}

// writeRetentionHuman prints one summary line plus a count line per table:
// cutoff, eligible/redacted rows, batches and tombstone count. It never prints
// rows or payloads.
func writeRetentionHuman(out io.Writer, report retention.Report) error {
	report = normalizeRetentionReport(report)
	if _, err := fmt.Fprintf(out,
		"retention run: OK dry_run=%t now=%s config_hash=%s tables=%d total_redacted_rows=%d tombstones=%d\n",
		report.DryRun, report.Now, report.ConfigHash, len(report.Tables),
		report.TotalRedactedRows, len(report.Tombstones)); err != nil {
		return fmt.Errorf("retention run: write summary: %w", err)
	}
	for _, table := range report.Tables {
		if _, err := fmt.Fprintf(out,
			"  %s cutoff=%s eligible=%d redacted=%d batches=%d tombstones=%d\n",
			table.Table, table.Cutoff, table.EligibleRows, table.RedactedRows,
			table.Batches, len(table.Tombstones)); err != nil {
			return fmt.Errorf("retention run: write table: %w", err)
		}
	}
	return nil
}

// retentionUsageError marks a flag/argument problem as exit 2.
func retentionUsageError(format string, args ...any) error {
	return &exitError{code: 2, err: fmt.Errorf("retention run: "+format, args...)}
}

// redactRetentionError strips a known DSN from an operator-facing error so a
// malformed connection error can never echo credentials.
func redactRetentionError(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		message = strings.ReplaceAll(message, secret, "<redacted>")
	}
	return errors.New(message)
}
