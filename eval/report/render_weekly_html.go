package report

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/shopspring/decimal"
)

// RenderWeeklyHTML renders the same eval-weekly/v1 model as deterministic,
// self-contained HTML for the PDF path. It uses html/template escaping, inline
// print CSS consistent with internal/reports, and no external assets or
// scripts. The Markdown and HTML surfaces share every model field.
func RenderWeeklyHTML(report WeeklyReport) ([]byte, error) {
	var buffer bytes.Buffer
	if err := weeklyHTMLTemplate.Execute(&buffer, report); err != nil {
		return nil, fmt.Errorf("eval/report: render weekly HTML: %w", err)
	}
	return buffer.Bytes(), nil
}

var weeklyHTMLTemplate = template.Must(template.New("weekly-report").Funcs(template.FuncMap{
	"date":           weeklyDate,
	"timestamp":      func(value time.Time) string { return value.UTC().Format(time.RFC3339) },
	"percent":        weeklyRatePointer,
	"pp":             weeklyPPDelta,
	"usd":            func(value decimal.Decimal) string { return "USD " + value.StringFixed(2) },
	"usdDelta":       weeklyUSDDelta,
	"latency":        weeklyLatencyCell,
	"msDelta":        weeklyMillisecondsDelta,
	"steps":          weeklyStepsCell,
	"stepsDelta":     weeklyStepsDelta,
	"costCell":       weeklyCostCell,
	"classification": weeklyClassification,
	"share":          func(value decimal.Decimal) string { return value.StringFixed(1) + "%" },
}).Parse(weeklyReportTemplate))

const weeklyReportTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Weekly Eval Report</title>
<style>
:root { color-scheme: light; }
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
       margin: 0; padding: 32px; color: #1f2933; background: #ffffff; line-height: 1.45; }
main { max-width: 1000px; margin: 0 auto; }
h1 { font-size: 24px; margin: 0 0 4px 0; }
h2 { font-size: 15px; text-transform: uppercase; letter-spacing: 0.06em;
     margin: 28px 0 8px 0; padding-bottom: 4px; border-bottom: 1px solid #d9e2ec; }
p.meta { color: #52606d; margin: 2px 0; font-size: 13px; }
table { width: 100%; border-collapse: collapse; font-size: 13px; margin-top: 8px; }
th, td { text-align: left; padding: 5px 8px; border-bottom: 1px solid #e4e7eb; }
th { background: #f5f7fa; font-weight: 600; }
td.num, th.num { text-align: right; font-variant-numeric: tabular-nums; }
p.empty { font-size: 13px; color: #52606d; font-style: italic; }
ul.plain { margin: 4px 0 0 18px; padding: 0; font-size: 13px; }
@media print {
  body { padding: 0; }
  main { max-width: none; }
  h2 { break-after: avoid; }
  tr { break-inside: avoid; }
}
</style>
</head>
<body>
<main>
<h1>Weekly Eval Report</h1>
<p class="meta">Schema: {{.Schema}} · generated at {{timestamp .GeneratedAt}}</p>

<h2>Window</h2>
<table>
<thead><tr><th>Window</th><th>Start (UTC)</th><th>End (UTC)</th></tr></thead>
<tbody>
<tr><td>Current</td><td>{{date .Window.CurrentStart}}</td><td>{{date .Window.CurrentEnd}}</td></tr>
<tr><td>Previous</td><td>{{date .Window.PreviousStart}}</td><td>{{date .Window.PreviousEnd}}</td></tr>
</tbody>
</table>
<p class="meta">{{if .EndDefaulted}}Week to date{{else}}Week ending {{date .Window.CurrentEnd}}{{end}} · bounds are half-open [start, end); dates are UTC midnights.</p>

<h2>Headline</h2>
<table>
<thead><tr><th>Metric</th><th class="num">Current</th><th class="num">Previous</th><th class="num">Delta</th><th>Classification</th></tr></thead>
<tbody>
<tr><td>Runs</td><td class="num">{{.Current.Runs}}</td><td class="num">{{.Previous.Runs}}</td><td class="num">{{printf "%+d" .Headline.RunsDelta}}</td><td>—</td></tr>
<tr><td>Cases</td><td class="num">{{.Current.Cases}}</td><td class="num">{{.Previous.Cases}}</td><td class="num">{{printf "%+d" .Headline.CasesDelta}}</td><td>—</td></tr>
<tr><td>Accuracy</td><td class="num">{{percent .Current.Accuracy.Value}}</td><td class="num">{{percent .Previous.Accuracy.Value}}</td><td class="num">{{pp .Headline.Accuracy.DeltaPP}}</td><td>{{classification .Headline.Accuracy}}</td></tr>
<tr><td>False-fix rate</td><td class="num">{{percent .Current.FalseFix.Value}}</td><td class="num">{{percent .Previous.FalseFix.Value}}</td><td class="num">{{pp .Headline.FalseFix.DeltaPP}}</td><td>{{classification .Headline.FalseFix}}</td></tr>
<tr><td>Escalation rate</td><td class="num">{{percent .Current.Escalation.Value}}</td><td class="num">{{percent .Previous.Escalation.Value}}</td><td class="num">{{pp .Headline.Escalation.DeltaPP}}</td><td>{{classification .Headline.Escalation}}</td></tr>
<tr><td>Cost</td><td class="num">{{costCell .Current.Cases .Current.CostUnknownRuns .Current.CostUSD}}</td><td class="num">{{costCell .Previous.Cases .Previous.CostUnknownRuns .Previous.CostUSD}}</td><td class="num">{{usdDelta .Headline.CostDeltaUSD}}</td><td>—</td></tr>
<tr><td>Latency p50</td><td class="num">{{latency .Current.Latency.P50MS}}</td><td class="num">{{latency .Previous.Latency.P50MS}}</td><td class="num">{{msDelta .Headline.P50DeltaMS}}</td><td>—</td></tr>
<tr><td>Latency p95</td><td class="num">{{latency .Current.Latency.P95MS}}</td><td class="num">{{latency .Previous.Latency.P95MS}}</td><td class="num">{{msDelta .Headline.P95DeltaMS}}</td><td>—</td></tr>
<tr><td>Steps/case</td><td class="num">{{steps .Current.Steps.Mean}}</td><td class="num">{{steps .Previous.Steps.Mean}}</td><td class="num">{{stepsDelta .Headline.StepsDelta}}</td><td>—</td></tr>
</tbody>
</table>

<h2>Daily cost trend</h2>
<table>
<thead><tr><th>Date (UTC)</th><th class="num">Runs</th><th class="num">Cases</th><th class="num">Cost</th></tr></thead>
<tbody>
{{- if .Daily}}
{{- range .Daily}}
<tr><td>{{date .Day}}</td><td class="num">{{.Runs}}</td><td class="num">{{.Cases}}</td><td class="num">{{costCell .Cases .CostUnknownRuns .CostUSD}}</td></tr>
{{- end}}
{{- else}}
<tr><td colspan="4">no data</td></tr>
{{- end}}
</tbody>
</table>

<h2>By suite and split</h2>
<table>
<thead><tr><th>Suite</th><th>Split</th><th class="num">Current runs</th><th class="num">Current cases</th><th class="num">Current accuracy</th><th class="num">Current false-fix</th><th class="num">Previous runs</th><th class="num">Previous cases</th><th class="num">Previous accuracy</th><th class="num">Previous false-fix</th></tr></thead>
<tbody>
{{- if .BySuiteSplit}}
{{- range .BySuiteSplit}}
<tr><td>{{.Suite}}</td><td>{{.Split}}</td><td class="num">{{.Current.Runs}}</td><td class="num">{{.Current.Cases}}</td><td class="num">{{percent .Current.Accuracy}}</td><td class="num">{{percent .Current.FalseFix}}</td><td class="num">{{.Previous.Runs}}</td><td class="num">{{.Previous.Cases}}</td><td class="num">{{percent .Previous.Accuracy}}</td><td class="num">{{percent .Previous.FalseFix}}</td></tr>
{{- end}}
{{- else}}
<tr><td colspan="10">no data</td></tr>
{{- end}}
</tbody>
</table>

<h2>By model and prompt</h2>
<table>
<thead><tr><th>Model</th><th>Prompt</th><th class="num">Current cases</th><th class="num">Current cost</th><th class="num">Current accuracy</th><th class="num">Previous cases</th><th class="num">Previous cost</th><th class="num">Previous accuracy</th><th class="num">Cost delta</th></tr></thead>
<tbody>
{{- if .ByModelPrompt}}
{{- range .ByModelPrompt}}
<tr><td>{{.Model}}</td><td>{{.PromptVersion}}</td><td class="num">{{.Current.Cases}}</td><td class="num">{{costCell .Current.Cases .Current.CostUnknownRuns .Current.CostUSD}}</td><td class="num">{{percent .Current.Accuracy}}</td><td class="num">{{.Previous.Cases}}</td><td class="num">{{costCell .Previous.Cases .Previous.CostUnknownRuns .Previous.CostUSD}}</td><td class="num">{{percent .Previous.Accuracy}}</td><td class="num">{{usdDelta .CostDeltaUSD}}</td></tr>
{{- end}}
{{- else}}
<tr><td colspan="9">no data</td></tr>
{{- end}}
</tbody>
</table>

<h2>Failure modes</h2>
{{if or .FailureModes .FailureOther}}
<table>
<thead><tr><th>Failure mode</th><th class="num">Current</th><th class="num">Share</th><th class="num">Previous</th><th class="num">Delta</th></tr></thead>
<tbody>
{{- range .FailureModes}}
<tr><td>{{.Mode}}</td><td class="num">{{.Current}}</td><td class="num">{{share .SharePercent}}</td><td class="num">{{.Previous}}</td><td class="num">{{printf "%+d" .Delta}}</td></tr>
{{- end}}
{{- with .FailureOther}}
<tr><td>{{.Mode}}</td><td class="num">{{.Current}}</td><td class="num">{{share .SharePercent}}</td><td class="num">{{.Previous}}</td><td class="num">{{printf "%+d" .Delta}}</td></tr>
{{- end}}
</tbody>
</table>
{{else}}
<p class="empty">no failed cases</p>
{{end}}

<h2>Warnings</h2>
{{if .Warnings}}
<ul class="plain">
{{- range .Warnings}}
<li>{{.}}</li>
{{- end}}
</ul>
{{else}}
<p class="empty">none</p>
{{end}}
</main>
</body>
</html>
`
