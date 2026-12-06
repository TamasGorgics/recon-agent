package periods

import (
	"bytes"
	"fmt"
	"html/template"
	"time"
)

// RenderHTML renders the period-close report as one self-contained HTML
// document: inline CSS, no scripts, no external assets, and html/template
// auto-escaping for every value. Collections are sorted so the bytes are
// deterministic for the same Report.
func RenderHTML(report Report) ([]byte, error) {
	report = sortedReport(report)
	var buffer bytes.Buffer
	if err := periodReportTemplate.Execute(&buffer, report); err != nil {
		return nil, fmt.Errorf("periods: render HTML: %w", err)
	}
	return buffer.Bytes(), nil
}

var periodReportTemplate = template.Must(template.New("period-close-report").Funcs(template.FuncMap{
	"ts":       formatHTMLTime,
	"tsp":      formatHTMLTimePtr,
	"recorded": recordedOrMissing,
	"actor":    csvActor,
}).Parse(periodReportTemplateSource))

func formatHTMLTime(value time.Time) string {
	if value.IsZero() {
		return "not recorded"
	}
	return value.UTC().Format(time.RFC3339)
}

func formatHTMLTimePtr(value *time.Time) string {
	if value == nil {
		return "not recorded"
	}
	return formatHTMLTime(*value)
}

func recordedOrMissing(value string) string {
	if value == "" {
		return "not recorded"
	}
	return value
}

const periodReportTemplateSource = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Period close report {{.Period.ID}}</title>
<style>
:root { color-scheme: light; }
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
       margin: 0; padding: 32px; color: #1f2933; background: #ffffff; line-height: 1.45; }
main { max-width: 1100px; margin: 0 auto; }
h1 { font-size: 24px; margin: 0 0 4px 0; }
h2 { font-size: 15px; text-transform: uppercase; letter-spacing: 0.06em;
     margin: 28px 0 8px 0; padding-bottom: 4px; border-bottom: 1px solid #d9e2ec; }
p.meta { color: #52606d; margin: 2px 0; font-size: 13px; }
p.empty { font-size: 13px; color: #52606d; font-style: italic; }
dl.facts { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px;
           font-size: 13px; margin: 0; }
dl.facts dt { color: #52606d; }
dl.facts dd { margin: 0; overflow-wrap: anywhere; }
table { width: 100%; border-collapse: collapse; font-size: 12px; margin-top: 8px; }
th, td { text-align: left; padding: 5px 8px; border-bottom: 1px solid #e4e7eb;
         vertical-align: top; overflow-wrap: anywhere; }
th { background: #f5f7fa; font-weight: 600; }
td.num { text-align: right; font-variant-numeric: tabular-nums; }
footer { margin-top: 32px; padding-top: 8px; border-top: 1px solid #d9e2ec;
         color: #52606d; font-size: 12px; }
</style>
</head>
<body>
<main>
<h1>Period close report</h1>
<p class="meta">Period {{recorded .Period.ID}} · {{recorded .Period.StartDate}} to {{recorded .Period.EndDate}} · {{recorded .Period.Status}}</p>

<section>
<h2>Period</h2>
<dl class="facts">
<dt>Status</dt><dd>{{recorded .Period.Status}}</dd>
<dt>Closed at</dt><dd>{{tsp .Period.ClosedAt}}</dd>
<dt>Closed by</dt><dd>{{if .Period.ClosedBy}}{{.Period.ClosedBy}}{{else}}not recorded{{end}}</dd>
<dt>Generated at</dt><dd>{{ts .GeneratedAt}}</dd>
</dl>
</section>

<section>
<h2>Scopes</h2>
{{if .Scopes}}
<table>
<thead><tr><th>Scope</th><th>Currency</th><th>As of</th><th>Ledger balance</th><th>Ledger only</th><th>Statement closing</th><th>External only</th><th>Unexplained</th><th>Case coverage</th><th>Suspense coverage</th><th>Coverage</th></tr></thead>
<tbody>
{{- range .Scopes}}
<tr><td>{{.ScopeID}}</td><td>{{.Currency}}</td><td>{{recorded .AsOfDate}}</td><td class="num">{{.LedgerBalanceMinor}}</td><td class="num">{{.LedgerOnlyMinor}}</td><td class="num">{{.StatementClosingMinor}}</td><td class="num">{{.ExternalOnlyMinor}}</td><td class="num">{{.UnexplainedMinor}}</td><td class="num">{{.CaseCoverageMinor}}</td><td class="num">{{.SuspenseCoverageMinor}}</td><td>{{.CoverageStatus}}</td></tr>
{{- end}}
</tbody>
</table>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Open items</h2>
{{if .OpenItems}}
<table>
<thead><tr><th>Break</th><th>Scope</th><th>Side</th><th>Delta</th><th>Currency</th><th>Case</th><th>Case status</th></tr></thead>
<tbody>
{{- range .OpenItems}}
<tr><td>{{.BreakID}}</td><td>{{.ScopeID}}</td><td>{{.Side}}</td><td class="num">{{.DeltaMinor}}</td><td>{{.Currency}}</td><td>{{recorded .CaseID}}</td><td>{{recorded .CaseStatus}}</td></tr>
{{- end}}
</tbody>
</table>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Integrity</h2>
{{if or .Integrity.RunID .Integrity.Status .Integrity.RunDate}}
<dl class="facts">
<dt>Run</dt><dd>{{recorded .Integrity.RunID}}</dd>
<dt>Status</dt><dd>{{recorded .Integrity.Status}}</dd>
<dt>Run date</dt><dd>{{recorded .Integrity.RunDate}}</dd>
</dl>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>History</h2>
{{if .History}}
<table>
<thead><tr><th>Seq</th><th>Action</th><th>Actor</th><th>At</th><th>Reason</th></tr></thead>
<tbody>
{{- range .History}}
<tr><td class="num">{{.Seq}}</td><td>{{.Action}}</td><td>{{actor .}}</td><td>{{ts .At}}</td><td>{{recorded .Reason}}</td></tr>
{{- end}}
</tbody>
</table>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<footer>Generated at {{ts .GeneratedAt}} · period {{recorded .Period.ID}}</footer>
</main>
</body>
</html>
`
