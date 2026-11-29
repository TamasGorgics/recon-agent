package reports

import (
	"bytes"
	"fmt"
	"html/template"
	"time"
)

// RenderHTML renders the self-contained daily report document. It uses
// html/template escaping, inline CSS, and no external assets, so the bytes are
// deterministic for a fixed report value.
func RenderHTML(report Report) ([]byte, error) {
	var buffer bytes.Buffer
	if err := dailyTemplate.Execute(&buffer, report); err != nil {
		return nil, fmt.Errorf("reports: render HTML: %w", err)
	}
	return buffer.Bytes(), nil
}

var dailyTemplate = template.Must(template.New("daily-report").Funcs(template.FuncMap{
	"rate":       formatRate,
	"minor":      func(value int64) string { return fmt.Sprintf("%d", value) },
	"hours":      formatHours,
	"count":      func(value any) string { return fmt.Sprintf("%v", value) },
	"timeFormat": func(value time.Time) string { return value.UTC().Format(time.RFC3339) },
}).Parse(dailyReportTemplate))

// formatRate renders integer basis points as a fixed 2-decimal percentage.
// The nil case is the explicit zero-denominator "n/a".
func formatRate(bps *int64) string {
	if bps == nil {
		return "n/a"
	}
	value := *bps
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	return fmt.Sprintf("%s%d.%02d%%", sign, value/100, value%100)
}

func formatHours(hours *int64) string {
	if hours == nil {
		return "n/a"
	}
	return fmt.Sprintf("%dh", *hours)
}

const dailyReportTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Daily reconciliation report {{.BusinessDate}}</title>
<style>
:root { color-scheme: light; }
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
       margin: 0; padding: 32px; color: #1f2933; background: #ffffff; line-height: 1.45; }
main { max-width: 960px; margin: 0 auto; }
h1 { font-size: 24px; margin: 0 0 4px 0; }
h2 { font-size: 15px; text-transform: uppercase; letter-spacing: 0.06em;
     margin: 28px 0 8px 0; padding-bottom: 4px; border-bottom: 1px solid #d9e2ec; }
p.meta { color: #52606d; margin: 2px 0; font-size: 13px; }
table { width: 100%; border-collapse: collapse; font-size: 13px; }
th, td { text-align: left; padding: 5px 8px; border-bottom: 1px solid #e4e7eb; }
th { background: #f5f7fa; font-weight: 600; }
td.num, th.num { text-align: right; font-variant-numeric: tabular-nums; }
tr.total td { font-weight: 600; border-top: 2px solid #9fb3c8; }
dl.facts { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px;
           font-size: 13px; margin: 0; }
dl.facts dt { color: #52606d; }
dl.facts dd { margin: 0; }
p.note { font-size: 12px; color: #52606d; margin: 6px 0 0 0; }
p.empty { font-size: 13px; color: #52606d; font-style: italic; }
ul.plain { margin: 4px 0 0 18px; padding: 0; font-size: 13px; }
</style>
</head>
<body>
<main>
<h1>Daily reconciliation report</h1>
<p class="meta">Business date {{.BusinessDate}} · report version {{.Version}}</p>
<p class="meta">Integrity date {{.IntegrityDate}} · generated at {{timeFormat .GeneratedAt}}</p>

<h2>Totals</h2>
<table>
<thead><tr><th>Metric</th><th class="num">Count</th></tr></thead>
<tbody>
<tr><td>Ledger candidates</td><td class="num">{{count .Totals.LedgerCandidates}}</td></tr>
<tr><td>External candidates</td><td class="num">{{count .Totals.ExternalCandidates}}</td></tr>
<tr><td>Matched</td><td class="num">{{count .Totals.Matched}}</td></tr>
<tr><td>Unmatched external</td><td class="num">{{count .Totals.UnmatchedExternal}}</td></tr>
<tr><td>Unmatched ledger</td><td class="num">{{count .Totals.UnmatchedLedger}}</td></tr>
</tbody>
</table>

<h2>Match rate</h2>
<dl class="facts">
<dt>Matched</dt><dd>{{count .MatchRate.Matched}}</dd>
<dt>External candidates</dt><dd>{{count .MatchRate.Denominator}}</dd>
<dt>Rate</dt><dd>{{rate .MatchRate.BPS}}</dd>
</dl>
{{if not .MatchRate.BPS}}<p class="note">No external candidates: the rate is undefined (n/a), not zero.</p>{{end}}

<h2>By cause (break side)</h2>
<table>
<thead><tr><th>Side</th><th class="num">Detected on date</th><th class="num">Open now</th><th class="num">In case now</th></tr></thead>
<tbody>
{{- range .Causes}}
<tr><td>{{.Side}}</td><td class="num">{{count .Detected}}</td><td class="num">{{count .Open}}</td><td class="num">{{count .InCase}}</td></tr>
{{- end}}
<tr class="total"><td>Total</td><td class="num">{{count .CauseTotal.Detected}}</td><td class="num">{{count .CauseTotal.Open}}</td><td class="num">{{count .CauseTotal.InCase}}</td></tr>
</tbody>
</table>

<h2>Aging</h2>
<table>
<thead><tr><th>Bucket (days)</th><th class="num">Breaks</th><th class="num">Amount (minor)</th></tr></thead>
<tbody>
{{- range .Aging.Buckets}}
<tr><td>{{.Label}}</td><td class="num">{{count .Count}}</td><td class="num">{{minor .AmountMinor}}</td></tr>
{{- end}}
<tr class="total"><td>Total</td><td class="num">{{count .Aging.Total.Count}}</td><td class="num">{{minor .Aging.Total.AmountMinor}}</td></tr>
</tbody>
</table>

<h2>Agent actions</h2>
<table>
<thead><tr><th>Category</th><th class="num">Proposals</th></tr></thead>
<tbody>
<tr><td>Auto-applied</td><td class="num">{{count .AgentActions.AutoApplied}}</td></tr>
<tr><td>Human-approved</td><td class="num">{{count .AgentActions.HumanApproved}}</td></tr>
<tr><td>Rejected</td><td class="num">{{count .AgentActions.Rejected}}</td></tr>
<tr><td>Proposed</td><td class="num">{{count .AgentActions.Proposed}}</td></tr>
</tbody>
</table>

<h2>Pending approvals</h2>
<dl class="facts">
<dt>Pending now</dt><dd>{{count .PendingApprovals.Count}}</dd>
<dt>Oldest age</dt><dd>{{hours .PendingApprovals.OldestAgeHours}}</dd>
</dl>
<table>
<thead><tr><th>Age bucket</th><th class="num">Proposals</th></tr></thead>
<tbody>
{{- range .PendingApprovals.Buckets}}
<tr><td>{{.Label}}</td><td class="num">{{count .Count}}</td></tr>
{{- end}}
</tbody>
</table>
{{if .PendingApprovals.Rows}}
<table>
<thead><tr><th>Proposal</th><th>Case</th><th>Status</th><th class="num">Age (hours)</th></tr></thead>
<tbody>
{{- range .PendingApprovals.Rows}}
<tr><td>{{.ProposalID}}</td><td>{{.CaseID}}</td><td>{{.Status}}</td><td class="num">{{count .AgeHours}}</td></tr>
{{- end}}
</tbody>
</table>
{{- end}}
{{if gt .PendingApprovals.Truncated 0}}<p class="note">and {{.PendingApprovals.Truncated}} more</p>{{end}}

<h2>Notable exceptions</h2>
{{if .Exceptions.Items}}
<ul class="plain">
{{- range .Exceptions.Items}}
<li>{{.Label}}{{if .Ref}} ({{.Ref}}){{end}}</li>
{{- end}}
</ul>
{{if gt .Exceptions.Truncated 0}}<p class="note">and {{.Exceptions.Truncated}} more</p>{{end}}
{{else}}
<p class="empty">No notable exceptions.</p>
{{end}}

<h2>Integrity</h2>
{{if eq .Integrity.Status "missing"}}
<p class="empty">No integrity run row exists for {{.IntegrityDate}}.</p>
{{else}}
<dl class="facts">
<dt>Status</dt><dd>{{.Integrity.Status}}</dd>
<dt>Run date</dt><dd>{{.Integrity.RunDate}}</dd>
<dt>Checks</dt><dd>{{.Integrity.CheckCount}} ({{.Integrity.FailureCount}} failed)</dd>
</dl>
<table>
<thead><tr><th>Check</th><th>Status</th><th class="num">Checked</th><th class="num">Skipped</th><th class="num">Problems</th></tr></thead>
<tbody>
{{- range .Integrity.Checks}}
<tr><td>{{.Name}}</td><td>{{.Status}}</td><td class="num">{{count .Checked}}</td><td class="num">{{count .Skipped}}</td><td class="num">{{count .ProblemCount}}</td></tr>
{{- end}}
</tbody>
</table>
{{end}}

<h2>Tie-out</h2>
{{if eq .Tieout.Status "missing"}}
<p class="empty">No tie-out check is available.</p>
{{else}}
<dl class="facts">
<dt>Status</dt><dd>{{.Tieout.Status}}</dd>
<dt>Checked</dt><dd>{{count .Tieout.Checked}}</dd>
<dt>Skipped</dt><dd>{{count .Tieout.Skipped}}</dd>
<dt>Problems</dt><dd>{{count .Tieout.ProblemCount}}</dd>
</dl>
{{if .Tieout.CoverageNote}}<p class="note">coverage: {{.Tieout.CoverageNote}}</p>{{end}}
{{end}}
</main>
</body>
</html>
`
