package agent

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/TamasGorgics/recon-agent/internal/llm"
)

func assertRawJSONString(t *testing.T, raw json.RawMessage, want string) {
	t.Helper()
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		t.Fatalf("raw value = %s, want JSON string", raw)
	}
	var got string
	if err := json.Unmarshal(trimmed, &got); err != nil {
		t.Fatalf("decode raw JSON string: %v", err)
	}
	if got != want {
		t.Fatalf("raw JSON string = %q, want %q", got, want)
	}
}

func TestResponseJSONKeepsValidRawMessagesByteIdentical(t *testing.T) {
	response := llm.Response{
		ID:             "resp_ok",
		Provider:       llm.ProviderOpenCodeGo,
		RequestedModel: "test-model",
		ActualModel:    "test-model-2026",
		Message: llm.Message{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{
			{ID: "call_1", Name: "read_thing", Arguments: json.RawMessage(`{"id":"a","amount_minor":12}`)},
			{ID: "call_2", Name: "read_thing", Arguments: json.RawMessage(`[]`)},
		}},
		StopReason: llm.StopToolCalls,
		Usage: llm.Usage{
			PromptTokens:     10,
			CompletionTokens: 5,
			TotalTokens:      15,
			CostUSD:          decimal.RequireFromString("0.0123"),
			Raw:              json.RawMessage(`{"prompt_tokens":10,"completion_tokens":5}`),
		},
		Raw: json.RawMessage(`{"id":"resp_ok","choices":[]}`),
	}

	wantResponse, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	gotResponse, err := responseJSON(response)
	if err != nil {
		t.Fatalf("responseJSON: %v", err)
	}
	if !bytes.Equal(gotResponse, wantResponse) {
		t.Fatalf("valid response changed:\n got %s\nwant %s", gotResponse, wantResponse)
	}

	wantUsage, err := json.Marshal(response.Usage)
	if err != nil {
		t.Fatalf("marshal usage: %v", err)
	}
	gotUsage, err := responseUsageJSON(response)
	if err != nil {
		t.Fatalf("responseUsageJSON: %v", err)
	}
	if !bytes.Equal(gotUsage, wantUsage) {
		t.Fatalf("valid usage changed:\n got %s\nwant %s", gotUsage, wantUsage)
	}
}

func TestResponseJSONSanitizesInvalidRawMessagesWithoutMutatingLiveResponse(t *testing.T) {
	const (
		validArgs   = `{"id":"ok"}`
		badArgs     = `{"case_id":"11111111-1111-4111-8111-111111111111`
		badRespRaw  = `{"id":"truncated"`
		badUsageRaw = `{"prompt_tokens":`
	)
	response := llm.Response{
		ID:             "resp_truncated",
		Provider:       llm.ProviderOpenCodeGo,
		RequestedModel: "test-model",
		ActualModel:    "test-model-2026",
		Message: llm.Message{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{
			{ID: "call_1", Name: "read_thing", Arguments: json.RawMessage(validArgs)},
			{ID: "call_2", Name: "read_thing", Arguments: json.RawMessage(badArgs)},
		}},
		StopReason: llm.StopLength,
		Usage: llm.Usage{
			PromptTokens:     2100,
			CompletionTokens: 2048,
			TotalTokens:      4148,
			CostUSD:          decimal.RequireFromString("0.0123"),
			Raw:              json.RawMessage(badUsageRaw),
		},
		Raw: json.RawMessage(badRespRaw),
	}

	body, err := responseJSON(response)
	if err != nil {
		t.Fatalf("responseJSON: %v", err)
	}
	if !json.Valid(body) {
		t.Fatalf("persisted response is not valid JSON: %s", body)
	}
	if got := string(response.Message.ToolCalls[0].Arguments); got != validArgs {
		t.Fatalf("valid live arguments mutated to %q", got)
	}
	if got := string(response.Message.ToolCalls[1].Arguments); got != badArgs {
		t.Fatalf("malformed live arguments mutated to %q", got)
	}
	if got := string(response.Raw); got != badRespRaw {
		t.Fatalf("live raw response mutated to %q", got)
	}
	if got := string(response.Usage.Raw); got != badUsageRaw {
		t.Fatalf("live raw usage mutated to %q", got)
	}

	var persisted llm.Response
	if err := json.Unmarshal(body, &persisted); err != nil {
		t.Fatalf("decode persisted response: %v", err)
	}
	if got := string(persisted.Message.ToolCalls[0].Arguments); got != validArgs {
		t.Fatalf("persisted valid arguments = %s, want unchanged %s", got, validArgs)
	}
	assertRawJSONString(t, persisted.Message.ToolCalls[1].Arguments, badArgs)
	assertRawJSONString(t, persisted.Raw, badRespRaw)
	assertRawJSONString(t, persisted.Usage.Raw, badUsageRaw)

	usageBody, err := responseUsageJSON(response)
	if err != nil {
		t.Fatalf("responseUsageJSON: %v", err)
	}
	if !json.Valid(usageBody) {
		t.Fatalf("persisted usage is not valid JSON: %s", usageBody)
	}
	var persistedUsage llm.Usage
	if err := json.Unmarshal(usageBody, &persistedUsage); err != nil {
		t.Fatalf("decode persisted usage: %v", err)
	}
	assertRawJSONString(t, persistedUsage.Raw, badUsageRaw)
	if got := string(response.Usage.Raw); got != badUsageRaw {
		t.Fatalf("live raw usage mutated to %q", got)
	}
}

func TestResponseJSONHandlesEmptyAndInvalidUTF8RawMessages(t *testing.T) {
	tests := []struct {
		name string
		args json.RawMessage
	}{
		{name: "nil arguments", args: nil},
		{name: "empty non-nil arguments", args: json.RawMessage{}},
		{name: "invalid utf8 arguments", args: json.RawMessage{0xff, '{'}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := llm.Response{
				Message: llm.Message{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{{
					ID: "call_1", Name: "read_thing", Arguments: tt.args,
				}}},
				Usage: llm.Usage{Raw: tt.args},
				Raw:   tt.args,
			}
			body, err := responseJSON(response)
			if err != nil {
				t.Fatalf("responseJSON: %v", err)
			}
			if !json.Valid(body) {
				t.Fatalf("persisted response is not valid JSON: %s", body)
			}
			usageBody, err := responseUsageJSON(response)
			if err != nil {
				t.Fatalf("responseUsageJSON: %v", err)
			}
			if !json.Valid(usageBody) {
				t.Fatalf("persisted usage is not valid JSON: %s", usageBody)
			}
		})
	}
}
