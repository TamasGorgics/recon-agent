package llm

import (
	"encoding/json"
	"testing"
)

// TestCanonicalRequestHashSanitizesMalformedHistoryArguments covers the repair
// request the agent loop builds after a model returns invalid tool-call JSON.
// The next request carries that assistant message in its transcript, so the
// canonical hash must handle the unrepresentable raw arguments without failing
// or mutating the live request.
func TestCanonicalRequestHashSanitizesMalformedHistoryArguments(t *testing.T) {
	malformed := json.RawMessage(`{"case_id":"11111111-1111-4111-8111-111111111111`)
	req := cassetteRequest()
	req.Messages = []Message{
		{Role: RoleUser, Content: "Investigate reconciliation case"},
		{Role: RoleAssistant, ToolCalls: []ToolCall{{
			ID: "call_1", Name: "read_thing", Arguments: malformed,
		}}},
		{Role: RoleTool, ToolCallID: "call_1", Content: `{"error":{"code":"invalid_arguments"}}`},
		{Role: RoleUser, Content: "Your tool call arguments were not valid JSON."},
	}
	sanitized := req
	sanitized.Messages = append([]Message(nil), req.Messages...)
	sanitized.Messages[1].ToolCalls = []ToolCall{{
		ID: "call_1", Name: "read_thing", Arguments: nil,
	}}

	got, err := CanonicalRequestHash(ProviderOpenCodeGo, DefaultBaseURL, req)
	if err != nil {
		t.Fatalf("CanonicalRequestHash: %v", err)
	}
	want, err := CanonicalRequestHash(ProviderOpenCodeGo, DefaultBaseURL, sanitized)
	if err != nil {
		t.Fatalf("CanonicalRequestHash(sanitized): %v", err)
	}
	if got != want {
		t.Fatalf("hash with malformed history = %q, want sanitized hash %q", got, want)
	}
	if string(req.Messages[1].ToolCalls[0].Arguments) != string(malformed) {
		t.Fatalf("live request arguments mutated to %q", req.Messages[1].ToolCalls[0].Arguments)
	}
}
