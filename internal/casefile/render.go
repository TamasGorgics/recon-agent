package casefile

import (
	"bytes"
	"fmt"
	"html/template"
	"time"
)

// RenderHTML renders the self-contained HTML document. Rendering is pure and
// deterministic for a fixed CaseFile: inline CSS only, no scripts, no external
// assets, and html/template auto-escaping for every value.
func RenderHTML(file CaseFile) ([]byte, error) {
	var buffer bytes.Buffer
	if err := caseFileTemplate.Execute(&buffer, file); err != nil {
		return nil, fmt.Errorf("casefile: render HTML: %w", err)
	}
	return buffer.Bytes(), nil
}

var caseFileTemplate = template.Must(template.New("case-file").Funcs(template.FuncMap{
	"ts":  formatTimestamp,
	"tsp": formatTimestampPtr,
}).Parse(caseFileTemplateSource))

func formatTimestamp(value time.Time) string {
	if value.IsZero() {
		return "not recorded"
	}
	return value.UTC().Format(time.RFC3339)
}

func formatTimestampPtr(value *time.Time) string {
	if value == nil {
		return "not recorded"
	}
	return formatTimestamp(*value)
}

const caseFileTemplateSource = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Case file {{.Case.ID}}</title>
<style>
:root { color-scheme: light; }
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
       margin: 0; padding: 32px; color: #1f2933; background: #ffffff; line-height: 1.45; }
main { max-width: 960px; margin: 0 auto; }
h1 { font-size: 24px; margin: 0 0 4px 0; }
h2 { font-size: 15px; text-transform: uppercase; letter-spacing: 0.06em;
     margin: 28px 0 8px 0; padding-bottom: 4px; border-bottom: 1px solid #d9e2ec; }
p.meta { color: #52606d; margin: 2px 0; font-size: 13px; }
p.empty { font-size: 13px; color: #52606d; font-style: italic; }
dl.facts { display: grid; grid-template-columns: max-content 1fr; gap: 4px 16px;
           font-size: 13px; margin: 0; }
dl.facts dt { color: #52606d; }
dl.facts dd { margin: 0; overflow-wrap: anywhere; }
table { width: 100%; border-collapse: collapse; font-size: 13px; margin-top: 8px; }
th, td { text-align: left; padding: 5px 8px; border-bottom: 1px solid #e4e7eb;
         vertical-align: top; overflow-wrap: anywhere; }
th { background: #f5f7fa; font-weight: 600; }
a { color: #0b6e99; }
footer { margin-top: 32px; padding-top: 8px; border-top: 1px solid #d9e2ec;
         color: #52606d; font-size: 12px; }
</style>
</head>
<body>
<main>
<h1>Case file</h1>
<p class="meta">Case {{if .Case.ID}}{{.Case.ID}}{{else}}not recorded{{end}}</p>

<section>
<h2>Identity and status</h2>
<dl class="facts">
<dt>Status</dt><dd>{{if .Case.Status}}{{.Case.Status}}{{else}}not recorded{{end}}</dd>
<dt>Priority</dt><dd>P{{.Case.Priority}}</dd>
<dt>Value</dt><dd>{{if .Case.Amount}}{{.Case.Amount}} {{.Case.Currency}}{{else}}not recorded{{end}}</dd>
<dt>Opened</dt><dd>{{ts .Case.OpenedAt}}</dd>
<dt>Closed</dt><dd>{{tsp .Case.ClosedAt}}</dd>
<dt>References</dt><dd>{{if .Case.Refs}}{{range .Case.Refs}}<span>{{.}}</span> {{end}}{{else}}not recorded{{end}}</dd>
</dl>
</section>

<section>
<h2>Break and evidence</h2>
{{if .Break}}
<dl class="facts">
<dt>Break</dt><dd>{{.Break.Title}}</dd>
<dt>Detected</dt><dd>{{ts .Break.DetectedAt}}</dd>
<dt>Amount</dt><dd>{{if .Break.Amount}}{{.Break.Amount}} {{.Break.Currency}}{{else}}not recorded{{end}}</dd>
<dt>Summary</dt><dd>{{.Break.Summary}}</dd>
</dl>
{{else}}
<p class="empty">not recorded</p>
{{end}}
{{if .Evidence}}
<table>
<thead><tr><th>Kind</th><th>Label</th><th>Source ref</th><th>Snippet</th></tr></thead>
<tbody>
{{- range .Evidence}}
<tr><td>{{.Kind}}</td><td>{{.Label}}</td><td>{{.SourceRef}}</td><td>{{if .Snippet}}{{.Snippet}}{{else}}not recorded{{end}}</td></tr>
{{- end}}
</tbody>
</table>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Trace summary</h2>
{{if .Trace}}
<dl class="facts">
<dt>Agent run</dt><dd>{{if .Trace.RunID}}{{.Trace.RunID}}{{else}}not recorded{{end}}</dd>
<dt>Proposal</dt><dd>{{if .Trace.ProposalID}}{{.Trace.ProposalID}}{{else}}not recorded{{end}}</dd>
<dt>Trace id</dt><dd>{{if .Trace.TraceID}}{{.Trace.TraceID}}{{else}}trace unavailable{{end}}</dd>
<dt>Audit trace id</dt><dd>{{if .Trace.AuditTraceID}}{{.Trace.AuditTraceID}}{{else}}not recorded{{end}}</dd>
<dt>Spans</dt><dd>{{.Trace.SpanSummary}}</dd>
<dt>Phoenix</dt><dd>{{if .Trace.PhoenixURL}}<a href="{{.Trace.PhoenixURL}}" rel="noopener noreferrer">Open trace in Phoenix</a>{{else}}trace unavailable{{end}}</dd>
</dl>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Proposal</h2>
{{if .Proposal}}
<dl class="facts">
<dt>Type</dt><dd>{{if .Proposal.Type}}{{.Proposal.Type}}{{else}}not recorded{{end}}</dd>
<dt>Status</dt><dd>{{if .Proposal.Status}}{{.Proposal.Status}}{{else}}not recorded{{end}}</dd>
<dt>Risk tier</dt><dd>{{if .Proposal.RiskTier}}{{.Proposal.RiskTier}}{{else}}not recorded{{end}}</dd>
<dt>Rationale</dt><dd>{{if .Proposal.Rationale}}{{.Proposal.Rationale}}{{else}}not recorded{{end}}</dd>
</dl>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Verifier</h2>
{{if .Verifier}}
<dl class="facts">
<dt>Verdict</dt><dd>{{.Verifier.Verdict}}</dd>
<dt>Notes</dt><dd>{{if .Verifier.Notes}}{{.Verifier.Notes}}{{else}}not recorded{{end}}</dd>
</dl>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Policy decision</h2>
{{if .Policy}}
<dl class="facts">
<dt>Decision</dt><dd>{{if .Policy.Decision}}{{.Policy.Decision}}{{else}}not recorded{{end}}</dd>
<dt>Rule</dt><dd>{{if .Policy.Rule}}{{.Policy.Rule}}{{else}}not recorded{{end}}</dd>
<dt>Config version</dt><dd>{{if .Policy.Version}}{{.Policy.Version}}{{else}}not recorded{{end}}</dd>
<dt>Reasons</dt><dd>{{if .Policy.Reason}}{{.Policy.Reason}}{{else}}not recorded{{end}}</dd>
</dl>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Approvers and decisions</h2>
{{if .Approvals}}
<table>
<thead><tr><th>Approver</th><th>Role</th><th>Decision</th><th>Channel</th><th>Decided</th></tr></thead>
<tbody>
{{- range .Approvals}}
<tr><td>{{if .Approver}}{{.Approver}}{{else}}not recorded{{end}}</td><td>{{if .Role}}{{.Role}}{{else}}not recorded{{end}}</td><td>{{.Decision}}</td><td>{{.Channel}}</td><td>{{ts .DecidedAt}}</td></tr>
{{- end}}
</tbody>
</table>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<section>
<h2>Outcome and resolution</h2>
{{if .Outcome}}
<dl class="facts">
<dt>Status</dt><dd>{{if .Outcome.Status}}{{.Outcome.Status}}{{else}}not recorded{{end}}</dd>
<dt>Resolution</dt><dd>{{if .Outcome.Resolution}}{{.Outcome.Resolution}}{{else}}not recorded{{end}}</dd>
<dt>Note</dt><dd>{{if .Outcome.Note}}{{.Outcome.Note}}{{else}}not recorded{{end}}</dd>
<dt>Error</dt><dd>{{if .Outcome.Error}}{{.Outcome.Error}}{{else}}not recorded{{end}}</dd>
</dl>
{{else}}
<p class="empty">not recorded</p>
{{end}}
</section>

<footer>Generated at {{ts .GeneratedAt}} · case {{if .Case.ID}}{{.Case.ID}}{{else}}not recorded{{end}}</footer>
</main>
</body>
</html>
`
