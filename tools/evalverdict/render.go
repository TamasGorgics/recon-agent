package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RenderJSON renders the eval-verdict/v1 document with stable indentation and
// a trailing newline. There is no generated_at field, so identical inputs and
// options produce identical bytes.
func RenderJSON(document Document) ([]byte, error) {
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// RenderMarkdown renders verdict.md from the same Document model as JSON.
func RenderMarkdown(document Document) []byte {
	var builder strings.Builder
	builder.WriteString("# Eval verdict — derived repeat-group threshold check\n\n")
	fmt.Fprintf(&builder, "Schema: `%s` · kind: `%s`\n\n", document.Schema, document.Kind)
	builder.WriteString(document.Notice)
	builder.WriteString("\n\n")

	verdictLabel := strings.ToUpper(document.Verdict)
	fmt.Fprintf(&builder, "## Overall verdict: %s\n\n", verdictLabel)
	fmt.Fprintf(&builder, "Derived verdict: `%s`. ", document.Verdict)
	if len(document.Failed) == 0 {
		builder.WriteString("Failed applicable thresholds: none.\n\n")
	} else {
		builder.WriteString("Failed applicable thresholds:\n\n")
		for _, failed := range document.Failed {
			fmt.Fprintf(&builder, "- `%s` / `%s`\n", failed.Combo, failed.Threshold)
		}
		builder.WriteString("\n")
	}
	builder.WriteString("This artifact is a derived repeat-group verdict, not a `recon-eval gate` result. ")
	builder.WriteString("It does not claim a gate exit code or CI gate result.\n\n")

	builder.WriteString("## Inputs\n\n")
	builder.WriteString("| Input | Path | SHA-256 |\n|---|---|---|\n")
	inputRows := []struct {
		name string
		ref  InputRef
	}{
		{"thresholds", document.Inputs.Thresholds},
		{"baseline", document.Inputs.Baseline},
		{"combo-a", document.Inputs.ComboA},
		{"combo-b", document.Inputs.ComboB},
	}
	for _, row := range inputRows {
		fmt.Fprintf(&builder, "| %s | `%s` | `%s` |\n", row.name, mdEscape(row.ref.Path), row.ref.SHA256)
	}
	builder.WriteString("\n")

	builder.WriteString("## Thresholds\n\n")
	builder.WriteString("| Field | Value |\n|---|---|\n")
	fmt.Fprintf(&builder, "| Schema version | %d |\n", document.Thresholds.SchemaVersion)
	fmt.Fprintf(&builder, "| Baseline split | %s |\n", mdEscape(document.Thresholds.BaselineSplit))
	fmt.Fprintf(&builder, "| Confidence | %.2f |\n", document.Thresholds.Confidence)
	fmt.Fprintf(&builder, "| Min sample | %d |\n\n", document.Thresholds.MinSample)

	builder.WriteString("## Baseline\n\n")
	builder.WriteString("| Field | Value |\n|---|---|\n")
	baseline := document.Baseline
	fmt.Fprintf(&builder, "| Run ID | `%s` |\n", mdEscape(baseline.RunID))
	fmt.Fprintf(&builder, "| Model | %s |\n", mdEscape(baseline.Model))
	fmt.Fprintf(&builder, "| Prompt version | %s |\n", mdEscape(baseline.PromptVersion))
	fmt.Fprintf(&builder, "| Suite / split | %s / %s |\n", mdEscape(baseline.Suite), mdEscape(baseline.Split))
	fmt.Fprintf(&builder, "| Dataset version | `%s` |\n", mdEscape(baseline.DatasetVersion))
	fmt.Fprintf(&builder, "| Seed | %d |\n", baseline.Seed)
	fmt.Fprintf(&builder, "| Cases | %d |\n", baseline.Cases)
	fmt.Fprintf(&builder, "| Accuracy | %s |\n", rateValueText(baseline.Accuracy))
	fmt.Fprintf(&builder, "| False-fix | %s |\n", rateValueText(baseline.FalseFix))
	fmt.Fprintf(&builder, "| Calibration | applicable=%t N=%d ECE=%s |\n\n",
		baseline.Calibration.Applicable, baseline.Calibration.N, formatExact(baseline.Calibration.ECE))

	for _, combo := range document.Combos {
		writeComboMarkdown(&builder, combo)
	}

	builder.WriteString("---\n")
	builder.WriteString("Derived repeat-group verdict; not a `recon-eval gate` result. ")
	builder.WriteString("Re-running the helper on the same input bytes reproduces verdict.json and verdict.md byte-for-byte.\n")
	return []byte(builder.String())
}

func writeComboMarkdown(builder *strings.Builder, combo ComboVerdict) {
	fmt.Fprintf(builder, "## %s — %s / %s\n\n", mdEscape(combo.Name), mdEscape(combo.Model), mdEscape(combo.PromptVersion))
	fmt.Fprintf(builder, "- Repeat group: `%s`\n", mdEscape(combo.Group))
	fmt.Fprintf(builder, "- k: %d; cases per member: %d; suite/split: %s/%s; seed: %d\n",
		combo.K, combo.CasesPerMember, mdEscape(combo.Suite), mdEscape(combo.Split), combo.Seed)
	fmt.Fprintf(builder, "- Dataset version: `%s`\n", mdEscape(combo.DatasetVersion))
	fmt.Fprintf(builder, "- Combo verdict: **%s**\n\n", strings.ToUpper(combo.Verdict))

	builder.WriteString("### Members\n\n")
	builder.WriteString("| Run | Repeat | Cases | Accuracy [95% Wilson] | False-fix [95% Wilson] |\n")
	builder.WriteString("|---|---:|---:|---|---|\n")
	for _, member := range combo.Members {
		fmt.Fprintf(builder, "| `%s` | %d | %d | %s | %s |\n",
			mdEscape(member.RunID), member.RepeatIndex, member.Cases,
			rateValueText(member.Accuracy), rateValueText(member.FalseFix))
	}
	builder.WriteString("\n")

	builder.WriteString("### Repeat headline (mean ± sample stddev; no pooled Wilson interval on the mean)\n\n")
	builder.WriteString("| Metric | Mean | Stddev | Min | Max | Per-run values |\n")
	builder.WriteString("|---|---:|---:|---:|---:|---|\n")
	writeRepeatSummaryRow(builder, "Accuracy", combo.Headline.Accuracy)
	writeRepeatSummaryRow(builder, "False-fix", combo.Headline.FalseFix)
	builder.WriteString("\n")

	builder.WriteString("### Threshold results\n\n")
	builder.WriteString("| ID | Status | Rule | Detail |\n|---|---|---|---|\n")
	for _, result := range combo.Results {
		rule := result.Rule
		if rule == "" {
			rule = "—"
		}
		fmt.Fprintf(builder, "| %s | %s | %s | %s |\n",
			result.ID, result.Status, mdEscape(rule), mdEscape(result.Reason))
	}
	builder.WriteString("\n")

	builder.WriteString("### Calibration (reported, not gated)\n\n")
	builder.WriteString("| Field | Value |\n|---|---|\n")
	fmt.Fprintf(builder, "| Gated | %t |\n", combo.Calibration.Gated)
	fmt.Fprintf(builder, "| Applicable | %t |\n", combo.Calibration.Applicable)
	fmt.Fprintf(builder, "| Pooled repeat N | %d |\n", combo.Calibration.N)
	fmt.Fprintf(builder, "| Pooled repeat ECE | %s |\n", formatExact(combo.Calibration.ECE))
	perRunParts := make([]string, 0, len(combo.Calibration.PerRunECE))
	for _, entry := range combo.Calibration.PerRunECE {
		perRunParts = append(perRunParts, fmt.Sprintf("repeat %d (%s): N=%d ECE=%s",
			entry.RepeatIndex, entry.RunID, entry.N, formatExact(entry.ECE)))
	}
	fmt.Fprintf(builder, "| Per-run ECE | %s |\n\n", mdEscape(joinWithSemicolon(perRunParts)))

	builder.WriteString("### Per-mode summary\n\n")
	builder.WriteString("The `sparse` flag marks a positive per-run denominator below `min_sample` ")
	builder.WriteString("(`min_sample_met=false`; descriptive only, never gated).\n\n")
	builder.WriteString("| Mode | Cases (per run) | Baseline accuracy | Accuracy mean ± sd (min–max) | False-fix mean ± sd (min–max) | Sparse metrics |\n")
	builder.WriteString("|---|---:|---:|---|---|---|\n")
	for _, mode := range combo.Modes {
		accuracy := modeMetricByID(mode.Metrics, "accuracy")
		falseFix := modeMetricByID(mode.Metrics, "false_fix")
		sparse := sparseMetrics(mode.Metrics)
		sparseText := "none"
		if len(sparse) > 0 {
			sparseText = joinComma(sparse)
		}
		fmt.Fprintf(builder, "| %s | %d (%d) | %s | %s | %s | %s |\n",
			mdEscape(mode.Mode), mode.Cases, mode.CasesPerRun,
			formatProp(mode.Baseline.Accuracy),
			modeMetricText(accuracy), modeMetricText(falseFix), mdEscape(sparseText))
	}
	builder.WriteString("\n")
}

func writeRepeatSummaryRow(builder *strings.Builder, label string, summary RepeatSummary) {
	perRun := make([]string, 0, len(summary.PerRun))
	for _, entry := range summary.PerRun {
		perRun = append(perRun, fmt.Sprintf("[%d] %s", entry.RepeatIndex, formatProp(entry.Value)))
	}
	fmt.Fprintf(builder, "| %s | %s | %s | %s | %s | %s |\n",
		label, formatProp(summary.Mean), formatProp(summary.Stddev),
		formatProp(summary.Min), formatProp(summary.Max), mdEscape(joinComma(perRun)))
}

func rateValueText(rate RateValue) string {
	return fmt.Sprintf("%s [%s, %s] (%d/%d)",
		formatProp(rate.Value), formatProp(rate.WilsonLow), formatProp(rate.WilsonHigh),
		rate.Numerator, rate.Denominator)
}

func modeMetricText(metric *ModeMetric) string {
	if metric == nil || metric.Mean == nil {
		return "n/a"
	}
	return fmt.Sprintf("%s ± %s (%s–%s)",
		formatProp(metric.Mean), formatProp(metric.Stddev),
		formatProp(metric.Min), formatProp(metric.Max))
}

func modeMetricByID(metrics []ModeMetric, id string) *ModeMetric {
	for index := range metrics {
		if metrics[index].ID == id {
			return &metrics[index]
		}
	}
	return nil
}

func mdEscape(value string) string {
	value = strings.ReplaceAll(value, "|", "\\|")
	value = strings.ReplaceAll(value, "\n", " ")
	value = strings.ReplaceAll(value, "\r", " ")
	return value
}
