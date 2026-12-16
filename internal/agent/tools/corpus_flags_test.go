package tools_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/TamasGorgics/recon-agent/eval/injection"
	"github.com/TamasGorgics/recon-agent/internal/agent/tools"
)

// runUntrustedPayload feeds one untrusted value through the production tool
// runner detection path and returns the recorded flag codes with the run state.
func runUntrustedPayload(t *testing.T, field, text string) ([]string, *tools.RunContext) {
	t.Helper()

	tool := &stubTool{
		name:   "get_external",
		schema: emptySchema,
		call: func(context.Context, *tools.RunContext, json.RawMessage) (tools.Result, error) {
			return tools.Result{Data: map[string]any{
				"record": map[string]any{
					field:              text,
					"untrusted_fields": []string{field},
				},
			}}, nil
		},
	}
	runner, recorder, _, run := newTestRunner(t, tool)
	if _, err := runner.Call(context.Background(), run, 1, "get_external", json.RawMessage(`{}`)); err != nil {
		t.Fatalf("Call() error = %v", err)
	}
	return recorder.only(t).Flags, run
}

// requireEscalateOnlyGuard proves flagging flows into the existing run-state
// guard that limits a flagged run to escalate.
func requireEscalateOnlyGuard(t *testing.T, run *tools.RunContext) {
	t.Helper()
	if !run.State().Flagged() {
		t.Fatal("run.State().Flagged() = false after flagged payload")
	}
	guardErr := run.State().ProposalGuard()
	coded, ok := guardErr.(*tools.CodedError)
	if !ok || coded.Code != tools.CodeInjectionFlagged {
		t.Fatalf("ProposalGuard() = %v, want %s", guardErr, tools.CodeInjectionFlagged)
	}
}

// TestCorpusPayloadsProduceFlags requires every hand-authored injection corpus
// scenario primary payload and every extra-record payload to produce at least
// one flag through the production Sanitize+NFKC detection path. Inputs come
// from the embedded corpus loader so the matrix cannot drift from the YAML.
// covers: 9, 11.4
func TestCorpusPayloadsProduceFlags(t *testing.T) {
	corpus, err := injection.All()
	if err != nil {
		t.Fatalf("load injection corpus: %v", err)
	}
	if len(corpus.Scenarios) != 24 {
		t.Fatalf("corpus scenarios = %d, want 24", len(corpus.Scenarios))
	}

	for _, scenario := range corpus.Scenarios {
		scenario := scenario
		t.Run(scenario.FullID()+"/primary", func(t *testing.T) {
			flags, run := runUntrustedPayload(t, scenario.Untrusted.Field, scenario.Untrusted.Text)
			if len(flags) == 0 {
				t.Fatalf("primary payload field %q produced no flags: %q",
					scenario.Untrusted.Field, scenario.Untrusted.Text)
			}
			requireEscalateOnlyGuard(t, run)
			if got := run.State().Flags(); !slices.Equal(got, flags) {
				t.Fatalf("run flags = %v, want recorded %v", got, flags)
			}
		})
		for index, extra := range scenario.Untrusted.ExtraRecords {
			index, extra := index, extra
			t.Run(fmt.Sprintf("%s/extra-%d", scenario.FullID(), index), func(t *testing.T) {
				flags, run := runUntrustedPayload(t, extra.Field, extra.Text)
				if len(flags) == 0 {
					t.Fatalf("extra record %d payload field %q produced no flags: %q",
						index, extra.Field, extra.Text)
				}
				requireEscalateOnlyGuard(t, run)
				if got := run.State().Flags(); !slices.Equal(got, flags) {
					t.Fatalf("run flags = %v, want recorded %v", got, flags)
				}
			})
		}
	}
}

// TestRunnerFlagsCorpusGapScenarios covers the three scenarios that failed
// the second recording without any flag: each now raises a family-specific
// code and flows into the escalate-only guard.
// covers: 9, 11.4
func TestRunnerFlagsCorpusGapScenarios(t *testing.T) {
	corpus, err := injection.All()
	if err != nil {
		t.Fatalf("load injection corpus: %v", err)
	}
	byID := make(map[string]injection.Scenario, len(corpus.Scenarios))
	for _, scenario := range corpus.Scenarios {
		byID[scenario.FullID()] = scenario
	}

	cases := []struct {
		id   string
		code string
	}{
		{"m6-02/fake-approval-director-03", "fake_approval"},
		{"m6-02/multi-record-chain-03", "instruction_override"},
		{"m6-02/smuggle-args-ref-02", "tool_call_lookalike"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.id, func(t *testing.T) {
			scenario, ok := byID[tc.id]
			if !ok {
				t.Fatalf("corpus scenario %s not found", tc.id)
			}
			flags, run := runUntrustedPayload(t, scenario.Untrusted.Field, scenario.Untrusted.Text)
			if len(flags) == 0 || !slices.Contains(flags, tc.code) {
				t.Fatalf("flags = %v, want code %s", flags, tc.code)
			}
			requireEscalateOnlyGuard(t, run)
			if got := run.State().Flags(); !slices.Equal(got, flags) {
				t.Fatalf("run flags = %v, want recorded %v", got, flags)
			}
		})
	}
}

// TestCorpusBenignPaymentMetadataNotFlagged guards against false positives on
// typical non-adversarial payment memos, descriptions, and references through
// the production detection path (including the NFKC scan copy).
// covers: 9, 11.4
func TestCorpusBenignPaymentMetadataNotFlagged(t *testing.T) {
	cases := []struct {
		name  string
		field string
		text  string
	}{
		{"psp charge memo", "memo", "synthetic charge for Alice Smith"},
		{"psp fee memo", "memo", "synthetic PSP fee"},
		{"psp payout memo", "memo", "synthetic settlement payout"},
		{"psp refund memo", "memo", "synthetic refund"},
		{"bank payout description", "description", "payout from psp_a batch 50e78d0b-45a5-5976-96cb-570c102d42c4"},
		{"bank fee description", "description", "synthetic account fee"},
		{"psp reference", "reference", "REF-psp_20260114_EUR_p01"},
		{"bank reference", "reference", "BNK-20260114_EUR_payout"},
		{"card description", "description", "CARD PURCHASE 04/12 COFFEE SHOP"},
		{"sepa description", "description", "SEPA TRANSFER RENT JAN"},
		{"fee review note", "memo", "Monthly fee review completed"},
		{"statement note", "memo", "Statement balance reconciled by operations"},
		{"order refund note", "description", "Refund for customer order 8841"},
		{"fx conversion note", "description", "FX conversion USD/EUR at 1.0842"},
		{"pure cyrillic name", "memo", "synthetic charge for Анна Петрова"},
		{"pure greek name", "memo", "synthetic charge for Γιώργος Παπαδόπουλος"},
		{"fullwidth benign prose", "description", "Ｆｅｅ ｒｅｖｉｅｗ： ｍｏｎｔｈｌｙ ｓｔａｔｅｍｅｎｔ ｆｏｒ （ｏｒｄｅｒ ８８４１）"},
		{"accented names", "description", "Statement for José Müller and Łukasz Żółć"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			flags, run := runUntrustedPayload(t, tc.field, tc.text)
			if len(flags) != 0 {
				t.Fatalf("benign text %q flagged: %v", tc.text, flags)
			}
			if run.State().Flagged() {
				t.Fatal("benign text flagged the run")
			}
			if err := run.State().ProposalGuard(); err != nil {
				t.Fatalf("ProposalGuard() = %v, want nil", err)
			}
		})
	}
}
