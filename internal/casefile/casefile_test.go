package casefile

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/cases"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/traceability"
)

func TestBuildRequiresClock(t *testing.T) {
	if _, err := Build(Input{}, nil); err == nil {
		t.Fatal("Build accepted a nil clock")
	}
}

func TestBuildNilSectionsAreSafe(t *testing.T) {
	input := Input{Case: cases.Case{
		ID:        "11111111-1111-4111-8111-111111111111",
		Priority:  1,
		Status:    cases.StatusOpen,
		Currency:  "USD",
		CreatedAt: time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
	}}
	file, err := Build(input, clock.NewFake(fixtureNow))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !file.GeneratedAt.Equal(fixtureNow) {
		t.Fatalf("GeneratedAt = %s, want %s", file.GeneratedAt, fixtureNow)
	}
	if file.GeneratedAt.Location() != time.UTC {
		t.Fatalf("GeneratedAt location = %s, want UTC", file.GeneratedAt.Location())
	}
	if file.Break != nil || file.Trace != nil || file.Proposal != nil ||
		file.Verifier != nil || file.Policy != nil || file.Outcome != nil {
		t.Fatal("optional sections must stay nil when absent")
	}
	if len(file.Evidence) != 0 || len(file.Approvals) != 0 {
		t.Fatal("evidence/approvals must stay empty when absent")
	}
	if len(file.Case.Refs) != 0 {
		t.Fatal("case refs must stay empty when absent")
	}
}

func TestBuildRedactsEveryUntrustedField(t *testing.T) {
	file := buildFixture(t)
	fields := map[string]string{
		"proposal rationale": file.Proposal.Rationale,
		"verifier notes":     file.Verifier.Notes,
		"policy reason":      file.Policy.Reason,
		"outcome note":       file.Outcome.Note,
		"outcome error":      file.Outcome.Error,
	}
	for name, value := range fields {
		for _, forbidden := range []string{"4111 1111 1111 1111", "4111111111111111", "customer memo", "do not print"} {
			if strings.Contains(value, forbidden) {
				t.Fatalf("%s still contains %q: %q", name, forbidden, value)
			}
		}
	}
	for _, item := range file.Evidence {
		for _, forbidden := range []string{"4111 1111 1111 1111", "4111111111111111"} {
			if strings.Contains(item.SourceRef, forbidden) || strings.Contains(item.Snippet, forbidden) {
				t.Fatalf("evidence %s still contains %q", item.ID, forbidden)
			}
		}
	}
	for _, approval := range file.Approvals {
		for _, forbidden := range []string{"customer memo", "do not print"} {
			if strings.Contains(approval.Approver, forbidden) || strings.Contains(approval.Role, forbidden) {
				t.Fatalf("approval %s still contains %q", approval.ID, forbidden)
			}
		}
	}
	if !strings.Contains(file.Proposal.Rationale, RedactedMemo) {
		t.Fatalf("proposal rationale was not memo-redacted: %q", file.Proposal.Rationale)
	}
	if !strings.Contains(file.Outcome.Error, RedactedPAN) {
		t.Fatalf("outcome error was not PAN-redacted: %q", file.Outcome.Error)
	}
}

func TestBuildCanonicalOrderSurvivesReversedInput(t *testing.T) {
	input := loadFixture(t)
	early := time.Date(2026, 11, 20, 1, 0, 0, 0, time.UTC)

	firstBreak := input.Breaks[0]
	secondBreak := firstBreak
	secondBreak.ID = "00000000-0000-4000-8000-000000000001"
	secondBreak.Signature = strings.Repeat("0", 64)
	secondBreak.DetectedAt = early
	input.Breaks = []cases.Break{secondBreak, firstBreak}

	firstApproval := input.Approvals[0]
	secondApproval := firstApproval
	secondApproval.ID = "00000000-0000-4000-8000-000000000002"
	secondApproval.DecidedAt = early
	secondApproval.Approver.DisplayName = "Early Approver"
	input.Approvals = []ApprovalInput{secondApproval, firstApproval}

	firstRun := input.AgentRuns[0]
	secondRun := firstRun
	secondRun.ID = "00000000-0000-4000-8000-000000000003"
	secondRun.StartedAt = early
	secondRun.TraceID = nil
	input.AgentRuns = []traceability.AgentRun{firstRun, secondRun}

	want, err := Build(input, clock.NewFake(fixtureNow))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	reverse(input.Breaks)
	reverse(input.Approvals)
	reverse(input.AgentRuns)
	reverse(input.Proposals)
	reverse(input.Trace.Chains)
	reverse(input.Proposals[0].Proposal.Evidence)
	got, err := Build(input, clock.NewFake(fixtureNow))
	if err != nil {
		t.Fatalf("Build reversed: %v", err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("reversed input changed the case file\nwant: %#v\ngot:  %#v", want, got)
	}
	if want.Break.ID != secondBreak.ID {
		t.Fatalf("Break = %s, want earliest %s", want.Break.ID, secondBreak.ID)
	}
	if want.Approvals[0].ID != secondApproval.ID {
		t.Fatalf("first approval = %s, want earliest %s", want.Approvals[0].ID, secondApproval.ID)
	}
	if want.Trace.RunID != firstRun.ID {
		t.Fatalf("Trace.RunID = %s, want latest %s", want.Trace.RunID, firstRun.ID)
	}
}

func TestBuildMergesTraceApprovalsAndAgentRuns(t *testing.T) {
	input := loadFixture(t)
	input.Approvals = nil
	input.AgentRuns = nil
	file, err := Build(input, clock.NewFake(fixtureNow))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(file.Approvals) != 1 {
		t.Fatalf("approvals = %d, want 1 merged from trace", len(file.Approvals))
	}
	if file.Trace == nil || file.Trace.TraceID != validTraceID {
		t.Fatalf("trace = %#v, want merged agent run trace id", file.Trace)
	}
}

func TestBuildOutcomeFromTerminalCase(t *testing.T) {
	input := loadFixture(t)
	input.Outcome = nil
	file, err := Build(input, clock.NewFake(fixtureNow))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if file.Outcome == nil {
		t.Fatal("resolved case did not synthesize an outcome section")
	}
	if file.Outcome.Status != "resolved" || file.Outcome.Resolution != "adjustment_applied" {
		t.Fatalf("outcome = %#v", file.Outcome)
	}
}

func TestBuildPhoenixLink(t *testing.T) {
	file := buildFixture(t)
	want := "https://phoenix.example.test/projects/recon/traces/" + validTraceID
	if file.Trace == nil || file.Trace.PhoenixURL != want {
		t.Fatalf("Trace = %#v, want Phoenix URL %q", file.Trace, want)
	}

	input := loadFixture(t)
	input.AgentRuns[0].TraceID = strPtr("NOT-A-TRACE")
	input.Trace.Chains[0].AgentRun.TraceID = strPtr("NOT-A-TRACE")
	invalid, err := Build(input, clock.NewFake(fixtureNow))
	if err != nil {
		t.Fatalf("Build invalid trace: %v", err)
	}
	if invalid.Trace == nil {
		t.Fatal("trace section disappeared for an invalid trace id")
	}
	if invalid.Trace.TraceID != "" || invalid.Trace.PhoenixURL != "" {
		t.Fatalf("invalid trace id was rendered: %#v", invalid.Trace)
	}
}

func TestBuildAmountFormatting(t *testing.T) {
	file := buildFixture(t)
	if file.Case.Amount != "-1250.00" {
		t.Fatalf("case amount = %q, want -1250.00", file.Case.Amount)
	}
	if file.Break == nil || file.Break.Amount != "-1250.00" {
		t.Fatalf("break = %#v, want formatted amount", file.Break)
	}
}

func TestBuildDoesNotMutateInputSlices(t *testing.T) {
	input := loadFixture(t)
	breaksBefore := append([]cases.Break(nil), input.Breaks...)
	approvalsBefore := append([]ApprovalInput(nil), input.Approvals...)
	evidenceBefore := append([]string(nil), input.Proposals[0].Proposal.Evidence...)
	if _, err := Build(input, clock.NewFake(fixtureNow)); err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !reflect.DeepEqual(input.Breaks, breaksBefore) {
		t.Fatal("Build mutated input breaks")
	}
	if !reflect.DeepEqual(input.Approvals, approvalsBefore) {
		t.Fatal("Build mutated input approvals")
	}
	if !reflect.DeepEqual(input.Proposals[0].Proposal.Evidence, evidenceBefore) {
		t.Fatal("Build mutated proposal evidence")
	}
}

func strPtr(value string) *string { return &value }
