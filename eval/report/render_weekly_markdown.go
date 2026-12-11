package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// RenderWeeklyMarkdown renders the eval-weekly/v1 model as deterministic
// Markdown. It reads the model only: no clocks, environment text, locale, or
// unsorted maps. The output always ends with exactly one newline.
func RenderWeeklyMarkdown(report WeeklyReport) []byte {
	var builder strings.Builder
	builder.WriteString("# Weekly Eval Report\n\n")
	fmt.Fprintf(&builder, "Schema: %s\n", WeeklySchema)
	fmt.Fprintf(&builder, "Generated at: %s\n\n",
		report.GeneratedAt.UTC().Format(time.RFC3339))
	writeWeeklyWindow(&builder, report)
	writeWeeklyHeadline(&builder, report)
	writeWeeklyDaily(&builder, report)
	writeWeeklySuiteSplit(&builder, report)
	writeWeeklyModelPrompt(&builder, report)
	writeWeeklyFailureModes(&builder, report)
	writeWeeklyWarnings(&builder, report.Warnings)
	return []byte(builder.String())
}

func writeWeeklyWindow(builder *strings.Builder, report WeeklyReport) {
	window := report.Window
	builder.WriteString("## Window\n\n")
	builder.WriteString("| Window | Start (UTC) | End (UTC) |\n")
	builder.WriteString("|---|---|---|\n")
	fmt.Fprintf(builder, "| Current | %s | %s |\n",
		weeklyDate(window.CurrentStart), weeklyDate(window.CurrentEnd))
	fmt.Fprintf(builder, "| Previous | %s | %s |\n",
		weeklyDate(window.PreviousStart), weeklyDate(window.PreviousEnd))
	builder.WriteString("\n")
	if report.EndDefaulted {
		builder.WriteString("Label: week to date\n\n")
	} else {
		fmt.Fprintf(builder, "Label: week ending %s\n\n", weeklyDate(window.CurrentEnd))
	}
	builder.WriteString("Bounds are half-open [start, end); dates are UTC midnights.\n\n")
}

func writeWeeklyHeadline(builder *strings.Builder, report WeeklyReport) {
	current, previous := report.Current, report.Previous
	headline := report.Headline
	builder.WriteString("## Headline\n\n")
	builder.WriteString("| Metric | Current | Previous | Delta | Classification |\n")
	builder.WriteString("|---|---|---|---|---|\n")
	writeWeeklyCountRow(builder, "Runs", current.Runs, previous.Runs, headline.RunsDelta)
	writeWeeklyCountRow(builder, "Cases", current.Cases, previous.Cases, headline.CasesDelta)
	builder.WriteString("| Accuracy | " + weeklyRateValue(current.Accuracy) + " | " +
		weeklyRateValue(previous.Accuracy) + " | " +
		weeklyPPDelta(headline.Accuracy.DeltaPP) + " | " +
		weeklyClassification(headline.Accuracy) + " |\n")
	builder.WriteString("| False-fix rate | " + weeklyRateValue(current.FalseFix) + " | " +
		weeklyRateValue(previous.FalseFix) + " | " +
		weeklyPPDelta(headline.FalseFix.DeltaPP) + " | " +
		weeklyClassification(headline.FalseFix) + " |\n")
	builder.WriteString("| Escalation rate | " + weeklyRateValue(current.Escalation) + " | " +
		weeklyRateValue(previous.Escalation) + " | " +
		weeklyPPDelta(headline.Escalation.DeltaPP) + " | " +
		weeklyClassification(headline.Escalation) + " |\n")
	fmt.Fprintf(builder, "| Cost | %s | %s | %s | — |\n",
		weeklyCostCell(current.Cases, current.CostUnknownRuns, current.CostUSD),
		weeklyCostCell(previous.Cases, previous.CostUnknownRuns, previous.CostUSD),
		weeklyUSDDelta(headline.CostDeltaUSD))
	fmt.Fprintf(builder, "| Latency p50 | %s | %s | %s | — |\n",
		weeklyLatencyCell(current.Latency.P50MS), weeklyLatencyCell(previous.Latency.P50MS),
		weeklyMillisecondsDelta(headline.P50DeltaMS))
	fmt.Fprintf(builder, "| Latency p95 | %s | %s | %s | — |\n",
		weeklyLatencyCell(current.Latency.P95MS), weeklyLatencyCell(previous.Latency.P95MS),
		weeklyMillisecondsDelta(headline.P95DeltaMS))
	fmt.Fprintf(builder, "| Steps/case | %s | %s | %s | — |\n",
		weeklyStepsCell(current.Steps.Mean), weeklyStepsCell(previous.Steps.Mean),
		weeklyStepsDelta(headline.StepsDelta))
	builder.WriteString("\n")
}

func writeWeeklyCountRow(builder *strings.Builder, label string, current, previous, delta int) {
	fmt.Fprintf(builder, "| %s | %d | %d | %+d | — |\n", label, current, previous, delta)
}

func writeWeeklyDaily(builder *strings.Builder, report WeeklyReport) {
	builder.WriteString("## Daily cost trend\n\n")
	builder.WriteString("| Date (UTC) | Runs | Cases | Cost |\n")
	builder.WriteString("|---|---|---|---|\n")
	if len(report.Daily) == 0 {
		builder.WriteString("| no data | | | |\n\n")
		return
	}
	for _, day := range report.Daily {
		fmt.Fprintf(builder, "| %s | %d | %d | %s |\n",
			weeklyDate(day.Day), day.Runs, day.Cases,
			weeklyCostCell(day.Cases, day.CostUnknownRuns, day.CostUSD))
	}
	builder.WriteString("\n")
}

func writeWeeklySuiteSplit(builder *strings.Builder, report WeeklyReport) {
	builder.WriteString("## By suite and split\n\n")
	builder.WriteString("| Suite | Split | Current runs | Current cases | Current accuracy | " +
		"Current false-fix | Previous runs | Previous cases | Previous accuracy | " +
		"Previous false-fix |\n")
	builder.WriteString("|---|---|---|---|---|---|---|---|---|---|\n")
	if len(report.BySuiteSplit) == 0 {
		builder.WriteString("| no data | | | | | | | | | |\n\n")
		return
	}
	for _, row := range report.BySuiteSplit {
		fmt.Fprintf(builder, "| %s | %s | %d | %d | %s | %s | %d | %d | %s | %s |\n",
			mdEscape(row.Suite), mdEscape(string(row.Split)),
			row.Current.Runs, row.Current.Cases,
			weeklyRatePointer(row.Current.Accuracy),
			weeklyRatePointer(row.Current.FalseFix),
			row.Previous.Runs, row.Previous.Cases,
			weeklyRatePointer(row.Previous.Accuracy),
			weeklyRatePointer(row.Previous.FalseFix))
	}
	builder.WriteString("\n")
}

func writeWeeklyModelPrompt(builder *strings.Builder, report WeeklyReport) {
	builder.WriteString("## By model and prompt\n\n")
	builder.WriteString("| Model | Prompt | Current cases | Current cost | Current accuracy | " +
		"Previous cases | Previous cost | Previous accuracy | Cost delta |\n")
	builder.WriteString("|---|---|---|---|---|---|---|---|---|\n")
	if len(report.ByModelPrompt) == 0 {
		builder.WriteString("| no data | | | | | | | | |\n\n")
		return
	}
	for _, row := range report.ByModelPrompt {
		fmt.Fprintf(builder, "| %s | %s | %d | %s | %s | %d | %s | %s | %s |\n",
			mdEscape(row.Model), mdEscape(row.PromptVersion),
			row.Current.Cases,
			weeklyCostCell(row.Current.Cases, row.Current.CostUnknownRuns, row.Current.CostUSD),
			weeklyRatePointer(row.Current.Accuracy),
			row.Previous.Cases,
			weeklyCostCell(row.Previous.Cases, row.Previous.CostUnknownRuns,
				row.Previous.CostUSD),
			weeklyRatePointer(row.Previous.Accuracy),
			weeklyUSDDelta(row.CostDeltaUSD))
	}
	builder.WriteString("\n")
}

func writeWeeklyFailureModes(builder *strings.Builder, report WeeklyReport) {
	builder.WriteString("## Failure modes\n\n")
	rows := report.FailureModes
	if report.FailureOther != nil {
		rows = append(append([]WeeklyFailureMode(nil), rows...), *report.FailureOther)
	}
	if len(rows) == 0 {
		builder.WriteString("no failed cases\n\n")
		return
	}
	builder.WriteString("| Failure mode | Current | Share | Previous | Delta |\n")
	builder.WriteString("|---|---|---|---|---|\n")
	for _, row := range rows {
		fmt.Fprintf(builder, "| %s | %d | %s%% | %d | %+d |\n",
			mdEscape(row.Mode), row.Current, row.SharePercent.StringFixed(1),
			row.Previous, row.Delta)
	}
	builder.WriteString("\n")
}

func writeWeeklyWarnings(builder *strings.Builder, warnings []string) {
	builder.WriteString("## Warnings\n\n")
	if len(warnings) == 0 {
		builder.WriteString("none\n")
		return
	}
	for _, warning := range warnings {
		fmt.Fprintf(builder, "- %s\n", mdEscape(warning))
	}
}

func weeklyDate(value time.Time) string {
	return value.UTC().Format("2006-01-02")
}

func weeklyRateValue(rate WeeklyRate) string {
	return weeklyRatePointer(rate.Value)
}

func weeklyRatePointer(value *float64) string {
	if value == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.2f%%", *value*100)
}

func weeklyPPDelta(value *float64) string {
	if value == nil {
		return "n/a"
	}
	return fmt.Sprintf("%+.2f pp", *value)
}

func weeklyClassification(delta WeeklyClassifiedDelta) string {
	if delta.LowSample {
		return "low sample, informational"
	}
	switch delta.Classification {
	case ClassificationNotApplicable:
		return "n-a"
	default:
		return delta.Classification
	}
}

func weeklyLatencyCell(value *int64) string {
	if value == nil {
		return "n/a"
	}
	return fmt.Sprintf("%d ms", *value)
}

func weeklyMillisecondsDelta(value *int64) string {
	if value == nil {
		return "n/a"
	}
	return fmt.Sprintf("%+d ms", *value)
}

func weeklyStepsCell(value *decimal.Decimal) string {
	if value == nil {
		return "n/a"
	}
	return value.StringFixed(2)
}

func weeklyStepsDelta(value *decimal.Decimal) string {
	if value == nil {
		return "n/a"
	}
	if value.IsNegative() {
		return value.StringFixed(2)
	}
	return "+" + value.StringFixed(2)
}

// weeklyCostCell never renders a cost-unknown group as a measured USD 0.00.
func weeklyCostCell(cases, unknownRuns int, cost decimal.Decimal) string {
	if cases == 0 && unknownRuns > 0 {
		return "cost unknown"
	}
	return "USD " + cost.StringFixed(2)
}

// weeklyUSDDelta renders a signed USD delta, with no sign for an exact zero.
func weeklyUSDDelta(delta decimal.Decimal) string {
	if delta.IsZero() {
		return "USD 0.00"
	}
	sign := "+"
	value := delta
	if delta.IsNegative() {
		sign = "-"
		value = delta.Neg()
	}
	return sign + "USD " + value.StringFixed(2)
}
