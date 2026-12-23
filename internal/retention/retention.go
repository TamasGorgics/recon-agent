package retention

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

const (
	// SchemaVersion is the version of the JSON report returned by Run.
	SchemaVersion = 1

	// retentionLockKey is the session-scoped advisory lock key that serializes
	// retention runs ("reconret" in ASCII). It is distinct from the audit
	// chain key ("reconaud") and the periods key ("reconpd").
	retentionLockKey int64 = 0x7265636f6e726574
)

// ErrLockBusy means another session currently holds the retention advisory
// lock, so this run must not start (the CLI maps it to exit code 2).
var ErrLockBusy = errors.New("retention run already in progress")

// Options configures one retention pass.
type Options struct {
	// Config is the validated retention policy (including the default batch
	// size when BatchSize is zero).
	Config config.RetentionConfig
	// Now is the injected clock; Run never reads the wall clock.
	Now time.Time
	// DryRun selects and counts rows without updating or appending tombstones.
	DryRun bool
	// BatchSize optionally overrides Config.BatchSize (1..10000). Zero keeps
	// the configured value.
	BatchSize int
}

// Policy is the effective retention policy recorded in the report and
// tombstones. It is the same shape as config.RetentionConfig.
type Policy = config.RetentionConfig

// Report is the JSON-serializable result of one retention run.
type Report struct {
	SchemaVersion     int           `json:"schema_version"`
	Now               string        `json:"now"`
	DryRun            bool          `json:"dry_run"`
	ConfigHash        string        `json:"config_hash"`
	Policy            Policy        `json:"policy"`
	Tables            []TableReport `json:"tables"`
	TotalRedactedRows int           `json:"total_redacted_rows"`
	Tombstones        []Tombstone   `json:"tombstones"`
}

// TableReport reports one target table. Tombstones is never nil (empty arrays
// render as [] in JSON).
type TableReport struct {
	Table        string         `json:"table"`
	Cutoff       string         `json:"cutoff"`
	EligibleRows int            `json:"eligible_rows"`
	RedactedRows int            `json:"redacted_rows"`
	Batches      int            `json:"batches"`
	Tombstones   []TombstoneRef `json:"tombstones"`
}

// TombstoneRef references one appended audit tombstone row.
type TombstoneRef struct {
	Seq int64  `json:"seq"`
	ID  string `json:"id"`
}

// Tombstone is one flattened top-level tombstone reference.
type Tombstone struct {
	Table string `json:"table"`
	Seq   int64  `json:"seq"`
	ID    string `json:"id"`
}

// tombstoneAfter is the PII-free After payload of a retention tombstone:
// table/cutoff/config hash/row count/batch number/effective policy only.
type tombstoneAfter struct {
	Table        string                 `json:"table"`
	Cutoff       string                 `json:"cutoff"`
	ConfigHash   string                 `json:"config_hash"`
	RowsRedacted int                    `json:"rows_redacted"`
	Batch        int                    `json:"batch"`
	Config       config.RetentionConfig `json:"config"`
}

type targetKind int

const (
	targetJSON targetKind = iota
	targetNullableText
)

type targetColumn struct {
	name string
	kind targetKind
}

type tablePlan struct {
	name      string
	ageColumn string
	// where is the table-specific eligibility predicate without the cutoff
	// bound; the age_column < $1 comparison is appended by eligibilityWhere.
	where   string
	days    func(config.RetentionConfig) int
	targets []targetColumn
}

var tablePlans = []tablePlan{
	{
		name:      "cases",
		ageColumn: "resolved_at",
		where:     "status = 'resolved' AND resolved_at IS NOT NULL",
		days:      func(c config.RetentionConfig) int { return c.CasesDays },
		targets: []targetColumn{
			{name: "escalation_reason", kind: targetNullableText},
		},
	},
	{
		name:      "tool_calls",
		ageColumn: "started_at",
		days:      func(c config.RetentionConfig) int { return c.ToolCallsDays },
		targets: []targetColumn{
			{name: "args", kind: targetJSON},
			{name: "result", kind: targetJSON},
			{name: "error", kind: targetNullableText},
		},
	},
	{
		name:      "llm_calls",
		ageColumn: "started_at",
		days:      func(c config.RetentionConfig) int { return c.LLMCallsDays },
		targets: []targetColumn{
			{name: "response", kind: targetJSON},
		},
	},
	{
		name:      "external_records",
		ageColumn: "occurred_at",
		days:      func(c config.RetentionConfig) int { return c.ExternalRecordsDays },
		targets: []targetColumn{
			{name: "raw", kind: targetJSON},
		},
	},
}

func (p tablePlan) eligibilityWhere() string {
	cutoffBound := p.ageColumn + " < $1"
	if p.where == "" {
		return cutoffBound
	}
	return p.where + " AND " + cutoffBound
}

func (p tablePlan) selectExprs() []string {
	exprs := []string{"id::text", p.ageColumn}
	for _, target := range p.targets {
		if target.kind == targetJSON {
			exprs = append(exprs, target.name+"::text")
		} else {
			exprs = append(exprs, target.name)
		}
	}
	return exprs
}

type rowCell struct {
	jsonText string
	text     pgtype.Text
}

type scannedRow struct {
	id    string
	age   time.Time
	cells []rowCell
}

type columnSet struct {
	name  string
	kind  targetKind
	value string
}

// Run executes one retention pass through pool (which must be connected as the
// application role) using the injected clock and validated config. It returns
// the JSON-able report; errors from a batch roll back that batch, leaving
// earlier committed batches audited. ErrLockBusy is returned when another run
// holds the single-flight advisory lock.
func Run(ctx context.Context, pool *pgxpool.Pool, opts Options) (Report, error) {
	cfg, now, err := resolveOptions(opts)
	if err != nil {
		return Report{}, err
	}
	if pool == nil {
		return Report{}, errors.New("retention: pool is required")
	}
	actor, err := audit.SystemActor("retention")
	if err != nil {
		return Report{}, fmt.Errorf("retention: build actor: %w", err)
	}
	runID, err := newRunID()
	if err != nil {
		return Report{}, err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return Report{}, fmt.Errorf("retention: acquire connection: %w", err)
	}
	defer conn.Release()

	var locked bool
	if err := conn.QueryRow(ctx,
		`SELECT pg_try_advisory_lock($1)`, retentionLockKey).Scan(&locked); err != nil {
		return Report{}, fmt.Errorf("retention: acquire advisory lock: %w", err)
	}
	if !locked {
		return Report{}, ErrLockBusy
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = conn.Exec(unlockCtx, `SELECT pg_advisory_unlock($1)`, retentionLockKey)
	}()

	report := newReport(now, opts.DryRun, cfg)
	for _, plan := range tablePlans {
		tableReport, err := runTable(ctx, conn, plan, cfg, now, opts.DryRun, runID, actor, report.ConfigHash)
		if err != nil {
			return Report{}, err
		}
		report.Tables = append(report.Tables, tableReport)
		report.TotalRedactedRows += tableReport.RedactedRows
		for _, tombstone := range tableReport.Tombstones {
			report.Tombstones = append(report.Tombstones, Tombstone{
				Table: tableReport.Table,
				Seq:   tombstone.Seq,
				ID:    tombstone.ID,
			})
		}
	}
	return report, nil
}

func resolveOptions(opts Options) (config.RetentionConfig, time.Time, error) {
	if opts.Now.IsZero() {
		return config.RetentionConfig{}, time.Time{}, errors.New("retention: now is required")
	}
	if err := opts.Config.Validate(); err != nil {
		return config.RetentionConfig{}, time.Time{}, fmt.Errorf("retention: %w", err)
	}
	effective := opts.Config
	if opts.BatchSize != 0 {
		if opts.BatchSize < config.MinRetentionBatchSize || opts.BatchSize > config.MaxRetentionBatchSize {
			return config.RetentionConfig{}, time.Time{}, fmt.Errorf(
				"retention: batch size must be between %d and %d, got %d",
				config.MinRetentionBatchSize, config.MaxRetentionBatchSize, opts.BatchSize)
		}
		effective.BatchSize = opts.BatchSize
	}
	return effective, opts.Now.UTC(), nil
}

func newReport(now time.Time, dryRun bool, cfg config.RetentionConfig) Report {
	return Report{
		SchemaVersion: SchemaVersion,
		Now:           formatTimestamp(now),
		DryRun:        dryRun,
		ConfigHash:    cfg.Hash(),
		Policy:        cfg,
		Tables:        make([]TableReport, 0, len(tablePlans)),
		Tombstones:    make([]Tombstone, 0),
	}
}

func formatTimestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func cutoffAt(now time.Time, days int) time.Time {
	return now.UTC().Add(-time.Duration(days) * 24 * time.Hour)
}

// isOlderThan is the strict (<) age comparison used by every cutoff: a row
// exactly at the cutoff is not eligible.
func isOlderThan(ts, cutoff time.Time) bool {
	return ts.Before(cutoff)
}

func newRunID() (string, error) {
	var raw [16]byte
	if _, err := io.ReadFull(rand.Reader, raw[:]); err != nil {
		return "", fmt.Errorf("retention: generate run id: %w", err)
	}
	raw[6] = (raw[6] & 0x0f) | 0x40 // version 4
	raw[8] = (raw[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16]), nil
}

func tombstoneEntry(actor audit.Actor, runID, table, cutoff, configHash string,
	rowsRedacted, batch int, cfg config.RetentionConfig, now time.Time) audit.Entry {
	return audit.Entry{
		Actor:      actor,
		Action:     "retention.redact",
		EntityType: table,
		EntityID:   runID,
		Before:     nil,
		After: tombstoneAfter{
			Table:        table,
			Cutoff:       cutoff,
			ConfigHash:   configHash,
			RowsRedacted: rowsRedacted,
			Batch:        batch,
			Config:       cfg,
		},
		TraceID:   nil,
		Timestamp: now.UTC(),
	}
}

func runTable(ctx context.Context, conn *pgxpool.Conn, plan tablePlan,
	cfg config.RetentionConfig, now time.Time, dryRun bool, runID string,
	actor audit.Actor, configHash string) (TableReport, error) {
	cutoff := cutoffAt(now, plan.days(cfg))
	report := TableReport{
		Table:      plan.name,
		Cutoff:     formatTimestamp(cutoff),
		Tombstones: make([]TombstoneRef, 0),
	}

	var cursorAge time.Time
	var cursorID string
	first := true
	batchNumber := 0

	for {
		txOpts := pgx.TxOptions{}
		if dryRun {
			txOpts.AccessMode = pgx.ReadOnly
		}
		tx, err := conn.BeginTx(ctx, txOpts)
		if err != nil {
			return TableReport{}, fmt.Errorf("retention: begin %s batch: %w", plan.name, err)
		}

		batch, nextAge, nextID, err := readBatch(ctx, tx, plan, cutoff, first,
			cursorAge, cursorID, cfg.BatchSize, dryRun)
		if err != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			return TableReport{}, err
		}
		if len(batch) == 0 {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			break
		}

		batchNumber++
		report.Batches = batchNumber
		report.EligibleRows += len(batch)

		changed := 0
		for i := range batch {
			sets, err := redactRow(plan, &batch[i])
			if err != nil {
				_ = tx.Rollback(context.WithoutCancel(ctx))
				return TableReport{}, fmt.Errorf("retention: redact %s row %s: %w",
					plan.name, batch[i].id, err)
			}
			if len(sets) == 0 {
				continue
			}
			if !dryRun {
				if err := updateRow(ctx, tx, plan.name, batch[i].id, sets); err != nil {
					_ = tx.Rollback(context.WithoutCancel(ctx))
					return TableReport{}, fmt.Errorf("retention: update %s row %s: %w",
						plan.name, batch[i].id, err)
				}
			}
			changed++
			report.RedactedRows++
		}

		if !dryRun && changed > 0 {
			entry := tombstoneEntry(actor, runID, plan.name, report.Cutoff, configHash,
				changed, batchNumber, cfg, now)
			record, err := audit.Append(ctx, tx, entry)
			if err != nil {
				_ = tx.Rollback(context.WithoutCancel(ctx))
				return TableReport{}, fmt.Errorf("retention: append %s tombstone: %w", plan.name, err)
			}
			report.Tombstones = append(report.Tombstones, TombstoneRef{
				Seq: record.Seq,
				ID:  record.ID,
			})
		}

		if dryRun {
			if err := tx.Rollback(context.WithoutCancel(ctx)); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
				return TableReport{}, fmt.Errorf("retention: rollback dry-run %s batch: %w", plan.name, err)
			}
		} else if err := tx.Commit(ctx); err != nil {
			return TableReport{}, fmt.Errorf("retention: commit %s batch: %w", plan.name, err)
		}

		cursorAge, cursorID = nextAge, nextID
		first = false
		if len(batch) < cfg.BatchSize {
			break
		}
	}
	return report, nil
}

func readBatch(ctx context.Context, tx pgx.Tx, plan tablePlan, cutoff time.Time,
	first bool, cursorAge time.Time, cursorID string, batchSize int, dryRun bool) ([]scannedRow, time.Time, string, error) {
	where := plan.eligibilityWhere()
	args := []any{cutoff}
	limitPlaceholder := "$2"
	if !first {
		where += fmt.Sprintf(" AND (%s, id) > ($2, $3::uuid)", plan.ageColumn)
		args = append(args, cursorAge, cursorID)
		limitPlaceholder = "$4"
	}
	args = append(args, batchSize)

	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s ORDER BY %s, id LIMIT %s",
		strings.Join(plan.selectExprs(), ", "), plan.name, where, plan.ageColumn, limitPlaceholder)
	if !dryRun {
		query += " FOR UPDATE"
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, time.Time{}, "", fmt.Errorf("retention: select %s: %w", plan.name, err)
	}
	defer rows.Close()

	var batch []scannedRow
	for rows.Next() {
		row := scannedRow{cells: make([]rowCell, len(plan.targets))}
		dest := make([]any, 0, 2+len(plan.targets))
		dest = append(dest, &row.id, &row.age)
		for i, target := range plan.targets {
			if target.kind == targetJSON {
				dest = append(dest, &row.cells[i].jsonText)
			} else {
				dest = append(dest, &row.cells[i].text)
			}
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, time.Time{}, "", fmt.Errorf("retention: scan %s: %w", plan.name, err)
		}
		batch = append(batch, row)
	}
	if err := rows.Err(); err != nil {
		return nil, time.Time{}, "", fmt.Errorf("retention: iterate %s: %w", plan.name, err)
	}
	if len(batch) == 0 {
		return nil, time.Time{}, "", nil
	}
	last := batch[len(batch)-1]
	return batch, last.age, last.id, nil
}

func redactRow(plan tablePlan, row *scannedRow) ([]columnSet, error) {
	var sets []columnSet
	for i, target := range plan.targets {
		cell := row.cells[i]
		switch target.kind {
		case targetJSON:
			redacted, changed, err := redactJSON([]byte(cell.jsonText))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", target.name, err)
			}
			if changed {
				sets = append(sets, columnSet{name: target.name, kind: target.kind, value: string(redacted)})
			}
		case targetNullableText:
			var current *string
			if cell.text.Valid {
				value := cell.text.String
				current = &value
			}
			if value, changed := redactNullableText(current); changed {
				sets = append(sets, columnSet{name: target.name, kind: target.kind, value: value})
			}
		}
	}
	return sets, nil
}

func updateRow(ctx context.Context, tx pgx.Tx, table, id string, sets []columnSet) error {
	assignments := make([]string, 0, len(sets))
	args := make([]any, 0, len(sets)+1)
	for _, set := range sets {
		placeholder := fmt.Sprintf("$%d", len(args)+1)
		if set.kind == targetJSON {
			assignments = append(assignments, fmt.Sprintf("%s = %s::jsonb", set.name, placeholder))
		} else {
			assignments = append(assignments, fmt.Sprintf("%s = %s::text", set.name, placeholder))
		}
		args = append(args, set.value)
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d::uuid",
		table, strings.Join(assignments, ", "), len(args))
	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return err
	}
	return nil
}
