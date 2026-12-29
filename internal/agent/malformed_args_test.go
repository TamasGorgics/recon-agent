package agent_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/agent"
	"github.com/TamasGorgics/recon-agent/internal/llm"
)

// truncatedToolArgs is the provider shape observed when a model hits its
// completion limit inside a tool call: the arguments string is not valid JSON.
const truncatedToolArgs = `{"case_id":"11111111-1111-4111-8111-111111111111`

func persistedLLMResponse(t *testing.T, call agent.LLMCall) llm.Response {
	t.Helper()
	if !json.Valid(call.Response) {
		t.Fatalf("llm call seq %d response is not valid JSON: %s", call.Seq, call.Response)
	}
	var response llm.Response
	if err := json.Unmarshal(call.Response, &response); err != nil {
		t.Fatalf("llm call seq %d response: %v", call.Seq, err)
	}
	if !json.Valid(call.Usage) {
		t.Fatalf("llm call seq %d usage is not valid JSON: %s", call.Seq, call.Usage)
	}
	var usage llm.Usage
	if err := json.Unmarshal(call.Usage, &usage); err != nil {
		t.Fatalf("llm call seq %d usage: %v", call.Seq, err)
	}
	return response
}

// assertPersistedStringArg proves malformed provider arguments are stored as a
// valid JSON string that still carries the original bytes for diagnostics.
func assertPersistedStringArg(t *testing.T, raw json.RawMessage, want string) {
	t.Helper()
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		t.Fatalf("persisted malformed arguments = %s, want JSON string", raw)
	}
	var got string
	if err := json.Unmarshal(trimmed, &got); err != nil {
		t.Fatalf("decode persisted malformed arguments: %v", err)
	}
	if got != want {
		t.Fatalf("persisted malformed arguments = %q, want %q", got, want)
	}
}

func TestRunMalformedToolCallArgumentsRepairThenEscalate(t *testing.T) {
	truncated := toolResponse("call_1", "read_thing", truncatedToolArgs)
	truncated.StopReason = llm.StopLength
	truncated.Usage = usageWith(2100, 2048, "0.0123")
	valid := toolResponse("call_2", "escalate", `{}`)
	validBody, err := json.Marshal(valid)
	if err != nil {
		t.Fatalf("marshal valid response: %v", err)
	}

	h := newHarness(t, runnerOptions{steps: []llm.ScriptedStep{
		{Response: truncated},
		{Response: valid},
	}})

	result, err := h.runner.Run(context.Background(), testCaseID)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Outcome != agent.OutcomeEscalated || !result.RepairUsed {
		t.Fatalf("result = %+v, want escalated with repair used", result)
	}
	if got := h.scripted.Calls(); got != 2 {
		t.Fatalf("completions = %d, want 2", got)
	}

	requests := h.scripted.Requests()
	last := requests[1].Messages[len(requests[1].Messages)-1]
	if last.Role != llm.RoleUser || last.Content != repairBadArgs {
		t.Fatalf("repair message = %+v, want exact %q", last, repairBadArgs)
	}
	// The live response was not mutated for persistence: the repair request
	// still carries the original malformed arguments.
	assistant := requests[1].Messages[3]
	if assistant.Role != llm.RoleAssistant || len(assistant.ToolCalls) != 1 ||
		assistant.ToolCalls[0].Name != "read_thing" ||
		string(assistant.ToolCalls[0].Arguments) != truncatedToolArgs {
		t.Fatalf("repair request assistant message = %+v, want original malformed arguments", assistant)
	}

	recorded := h.recorder.recorded()
	if len(recorded) != 3 {
		t.Fatalf("recorded tool calls = %d, want seed + malformed + escalate", len(recorded))
	}
	if recorded[1].ToolName != "read_thing" || recorded[1].ErrorCode != "invalid_arguments" {
		t.Fatalf("malformed attempt = %+v, want read_thing invalid_arguments", recorded[1])
	}
	if recorded[2].ToolName != "escalate" || recorded[2].ErrorCode != "" {
		t.Fatalf("repaired attempt = %+v, want successful escalate", recorded[2])
	}

	calls := h.store.llmCalls()
	if len(calls) != 2 {
		t.Fatalf("llm_calls = %d, want 2", len(calls))
	}
	first := persistedLLMResponse(t, calls[0])
	if len(first.Message.ToolCalls) != 1 {
		t.Fatalf("persisted first response tool calls = %d, want 1", len(first.Message.ToolCalls))
	}
	assertPersistedStringArg(t, first.Message.ToolCalls[0].Arguments, truncatedToolArgs)

	second := persistedLLMResponse(t, calls[1])
	if len(second.Message.ToolCalls) != 1 || string(second.Message.ToolCalls[0].Arguments) != `{}` {
		t.Fatalf("persisted valid tool call = %+v, want untouched {}", second.Message.ToolCalls)
	}
	if !bytes.Equal(calls[1].Response, validBody) {
		t.Fatalf("valid response changed by persistence:\n got %s\nwant %s", calls[1].Response, validBody)
	}
}

func TestRunMalformedToolCallArgumentsTwiceFinalizesInvalidOutput(t *testing.T) {
	firstArgs := truncatedToolArgs
	secondArgs := `{"amount_minor":1250`
	h := newHarness(t, runnerOptions{steps: []llm.ScriptedStep{
		{Response: toolResponse("call_1", "read_thing", firstArgs)},
		{Response: toolResponse("call_2", "read_thing", secondArgs)},
	}})

	result, err := h.runner.Run(context.Background(), testCaseID)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Outcome != agent.OutcomeInvalidOutput || !result.RepairUsed {
		t.Fatalf("result = %+v, want invalid_output with repair used", result)
	}
	if got := h.scripted.Calls(); got != 2 {
		t.Fatalf("completions = %d, want 2", got)
	}
	requests := h.scripted.Requests()
	last := requests[1].Messages[len(requests[1].Messages)-1]
	if last.Role != llm.RoleUser || last.Content != repairBadArgs {
		t.Fatalf("repair message = %+v, want exact %q", last, repairBadArgs)
	}
	if got := string(requests[1].Messages[3].ToolCalls[0].Arguments); got != firstArgs {
		t.Fatalf("repair request arguments = %q, want %q", got, firstArgs)
	}

	recorded := h.recorder.recorded()
	if len(recorded) != 3 {
		t.Fatalf("recorded tool calls = %d, want seed + two malformed attempts", len(recorded))
	}
	for i, call := range recorded[1:] {
		if call.ToolName != "read_thing" || call.ErrorCode != "invalid_arguments" {
			t.Fatalf("malformed attempt %d = %+v, want invalid_arguments", i+1, call)
		}
	}
	if got := len(h.cases.transitionRequests()); got != 0 {
		t.Fatalf("invalid_output transitioned the case %d times, want 0", got)
	}
	finishes := h.store.finalizes()
	if len(finishes) != 1 || finishes[0].Outcome != agent.OutcomeInvalidOutput {
		t.Fatalf("finalize = %+v, want invalid_output", finishes)
	}

	calls := h.store.llmCalls()
	if len(calls) != 2 {
		t.Fatalf("llm_calls = %d, want 2", len(calls))
	}
	first := persistedLLMResponse(t, calls[0])
	assertPersistedStringArg(t, first.Message.ToolCalls[0].Arguments, firstArgs)
	second := persistedLLMResponse(t, calls[1])
	assertPersistedStringArg(t, second.Message.ToolCalls[0].Arguments, secondArgs)
}
