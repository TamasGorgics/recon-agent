package slack

import "github.com/TamasGorgics/recon-agent/internal/casefile"

// redactFreeText applies the one shared case-file redactor to untrusted Slack
// free text before mrkdwn escaping and truncation. The approval request and
// update messages reuse the same PAN/memo boundary as the case file, so a
// rationale, evidence ref, policy rule, verifier reason, pattern, side,
// approver, source, or decision reason cannot carry a PAN or a memo line into
// a Slack payload.
//
// It is deliberately not applied to structurally validated identifiers,
// statuses, currencies, or the server-owned case-file URL: those are bounded
// ASCII values, and the redactor's PAN scanner must not reinterpret a hex
// segment as card digits.
func redactFreeText(value string) string {
	return sanitize(casefile.RedactText(value))
}
