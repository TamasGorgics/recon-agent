package periods

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"time"
)

// CSV section labels. Each row is exactly one section; a period header is not
// emitted because the frozen §6.2 column list has no period/generated fields.
const (
	csvSectionScope     = "scope"
	csvSectionOpenItem  = "open_item"
	csvSectionIntegrity = "integrity"
	csvSectionHistory   = "history"
)

// csvColumns is the frozen §6.2 column order.
var csvColumns = []string{
	"section",
	"scope_id",
	"currency",
	"as_of_date",
	"ledger_balance_minor",
	"ledger_only_minor",
	"statement_closing_minor",
	"external_only_minor",
	"unexplained_minor",
	"case_coverage_minor",
	"suspense_coverage_minor",
	"coverage_status",
	"break_id",
	"side",
	"delta_minor",
	"case_id",
	"case_status",
	"integrity_run_id",
	"integrity_status",
	"integrity_run_date",
	"history_seq",
	"history_action",
	"history_actor",
	"history_at",
	"history_reason",
}

// RenderCSV renders the §6.2 report as deterministic UTF-8 CSV: RFC 4180
// quoting, LF line endings, the frozen column order, one row per scope, open
// item, integrity record, and history event, and empty cells for absent
// fields. Collections are sorted defensively so a hand-built Report is still
// byte-stable. History reasons are untrusted free text and are
// formula-neutralized before writing.
func RenderCSV(report Report) ([]byte, error) {
	report = sortedReport(report)

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	writer.UseCRLF = false
	if err := writer.Write(csvColumns); err != nil {
		return nil, fmt.Errorf("periods: render CSV header: %w", err)
	}

	for _, scope := range report.Scopes {
		row := emptyCSVRow(csvSectionScope)
		row[1] = scope.ScopeID
		row[2] = scope.Currency
		row[3] = scope.AsOfDate
		row[4] = formatMinor(scope.LedgerBalanceMinor)
		row[5] = formatMinor(scope.LedgerOnlyMinor)
		row[6] = formatMinor(scope.StatementClosingMinor)
		row[7] = formatMinor(scope.ExternalOnlyMinor)
		row[8] = formatMinor(scope.UnexplainedMinor)
		row[9] = formatMinor(scope.CaseCoverageMinor)
		row[10] = formatMinor(scope.SuspenseCoverageMinor)
		row[11] = scope.CoverageStatus
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("periods: render CSV scope row: %w", err)
		}
	}

	for _, item := range report.OpenItems {
		row := emptyCSVRow(csvSectionOpenItem)
		row[12] = item.BreakID
		row[1] = item.ScopeID
		row[13] = item.Side
		row[14] = formatMinor(item.DeltaMinor)
		row[2] = item.Currency
		row[15] = item.CaseID
		row[16] = item.CaseStatus
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("periods: render CSV open-item row: %w", err)
		}
	}

	if report.Integrity != (ReportIntegrity{}) {
		row := emptyCSVRow(csvSectionIntegrity)
		row[17] = report.Integrity.RunID
		row[18] = report.Integrity.Status
		row[19] = report.Integrity.RunDate
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("periods: render CSV integrity row: %w", err)
		}
	}

	for _, event := range report.History {
		row := emptyCSVRow(csvSectionHistory)
		row[20] = strconv.FormatInt(event.Seq, 10)
		row[21] = event.Action
		row[22] = csvActor(event)
		row[23] = formatHistoryTime(event.At)
		row[24] = neutralizeCSVFormula(event.Reason)
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("periods: render CSV history row: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("periods: render CSV: %w", err)
	}
	return buffer.Bytes(), nil
}

func emptyCSVRow(section string) []string {
	row := make([]string, len(csvColumns))
	row[0] = section
	return row
}

func formatMinor(value int64) string {
	return strconv.FormatInt(value, 10)
}

// csvActor keeps both audit dimensions in the single history_actor column using
// the repository's existing "type:id" convention.
func csvActor(event ReportHistory) string {
	if event.ActorType == "" && event.ActorID == "" {
		return ""
	}
	return event.ActorType + ":" + event.ActorID
}

func formatHistoryTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

// neutralizeCSVFormula prefixes spreadsheet formula sentinels so a reopen
// reason cannot execute when the CSV is opened in a spreadsheet (spec §10).
// The leading apostrophe is the standard text guard and is preserved by
// ordinary CSV readers.
func neutralizeCSVFormula(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@':
		return "'" + value
	default:
		return value
	}
}
