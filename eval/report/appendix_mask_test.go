// covers: FIN-60, FIN-61, FIN-62

package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/eval/score"
)

const (
	reportMaskPAN  = "4111 1111 1111 1111"
	reportMaskIBAN = "NL91ABNA0417164300"
	reportMaskUUID = "550e8400-e29b-41d4-a716-446655440000"
)

func TestRedactTranscriptTextMasksPANAndIBAN(t *testing.T) {
	input := "memo oc_sk_seeded_123 card " + reportMaskPAN + " iban " + reportMaskIBAN +
		" ref " + reportMaskUUID + " amount 123456 account psp_clearing_usd"
	got := redactTranscriptText(input)
	for _, forbidden := range []string{
		"oc_sk_seeded_123", reportMaskPAN, "4111111111111111", reportMaskIBAN, "4111",
	} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("redactTranscriptText leaked %q: %q", forbidden, got)
		}
	}
	for _, want := range []string{
		"[REDACTED]", "****1111", "****4300", reportMaskUUID, "123456", "psp_clearing_usd",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("redactTranscriptText missing %q: %q", want, got)
		}
	}
	if again := redactTranscriptText(got); again != got {
		t.Fatalf("redactTranscriptText is not idempotent: %q then %q", got, again)
	}
}

func TestAppendixMasksPANAndIBANInTranscript(t *testing.T) {
	const apiKey = "oc_sk_seeded_456"
	transcript := map[string]any{
		"version":   1,
		"outcome":   "proposal",
		"proposal":  map[string]any{"id": "proposal-1", "type": "link"},
		"assistant": "card " + reportMaskPAN + " iban " + reportMaskIBAN + " key " + apiKey,
		"tool_steps": []any{
			map[string]any{
				"seq":        1,
				"tool":       "get_case",
				"refs":       []any{},
				"error_code": "iban " + reportMaskIBAN,
				"truncated":  false,
			},
		},
		"truncated": false,
	}
	result := appendixResult("scenario", false, true, false, "proposal",
		map[string]any{"transcript": transcript})
	cases, _ := buildAppendix([]runReport{{
		run:     RunRow{ID: "run-1"},
		results: []score.CaseResult{result},
	}}, appendixTruth("scenario"), RunRow{ID: "run-1"}, Options{AppendixLimit: 20})
	if len(cases) != 1 || cases[0].Transcript == nil {
		t.Fatalf("cases = %+v", cases)
	}
	encoded, err := json.Marshal(cases)
	if err != nil {
		t.Fatalf("marshal appendix: %v", err)
	}
	rendered := string(encoded)
	for _, forbidden := range []string{
		apiKey, reportMaskPAN, "4111111111111111", reportMaskIBAN, "4111",
	} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("appendix leaked %q: %s", forbidden, rendered)
		}
	}
	for _, want := range []string{"[REDACTED]", "****1111", "****4300"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("appendix missing %q: %s", want, rendered)
		}
	}
	if !strings.Contains(cases[0].Transcript.Assistant, "****1111") ||
		!strings.Contains(cases[0].Transcript.Assistant, "****4300") {
		t.Fatalf("transcript assistant not masked to last-four: %q", cases[0].Transcript.Assistant)
	}
	if !strings.Contains(cases[0].Transcript.ToolSteps[0].ErrorCode, "****4300") {
		t.Fatalf("transcript step error not masked to last-four: %q",
			cases[0].Transcript.ToolSteps[0].ErrorCode)
	}
}
