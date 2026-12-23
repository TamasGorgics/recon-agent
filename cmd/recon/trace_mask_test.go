// covers: FIN-60, FIN-61, FIN-62

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const (
	traceMaskPAN  = "4111 1111 1111 1111"
	traceMaskIBAN = "NL91ABNA0417164300"
	traceMaskUUID = "550e8400-e29b-41d4-a716-446655440000"
	traceMaskHex  = "12345678901234567890123456789012"
)

func TestTraceJSONMasksPANAndIBANToLastFour(t *testing.T) {
	trace := traceFixtureTrace(t)
	chain := &trace.Chains[0]
	hexTraceID := traceMaskHex
	chain.AgentRun.TraceID = &hexTraceID
	chain.Verification = json.RawMessage(`{"schema_version":1,"passed":false,` +
		`"memo":"card ` + traceMaskPAN + ` iban ` + traceMaskIBAN + `",` +
		`"uuid":"` + traceMaskUUID + `","value_minor":500}`)

	var out bytes.Buffer
	if err := writeTraceJSON(&out, trace); err != nil {
		t.Fatalf("writeTraceJSON: %v", err)
	}
	text := out.String()
	if !json.Valid([]byte(text)) {
		t.Fatalf("masked trace JSON is invalid: %s", text)
	}
	for _, forbidden := range []string{
		traceMaskPAN, "4111111111111111", traceMaskIBAN,
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("trace JSON leaked %q: %s", forbidden, text)
		}
	}
	for _, want := range []string{
		"****1111", "****4300", traceMaskUUID, traceMaskHex,
		`"schema_version":1`, `"value_minor":500`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("trace JSON missing %q: %s", want, text)
		}
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		t.Fatalf("decode masked trace JSON: %v", err)
	}
	if len(decoded) != 4 {
		t.Fatalf("top-level fields = %d, want 4", len(decoded))
	}
	var schemaVersion int
	if err := json.Unmarshal(decoded["schema_version"], &schemaVersion); err != nil || schemaVersion != 1 {
		t.Fatalf("schema_version = %d, err %v, want 1", schemaVersion, err)
	}
	var chains []struct {
		Case struct {
			ValueMinor int64 `json:"value_minor"`
		} `json:"case"`
		AgentRun struct {
			TraceID string `json:"trace_id"`
		} `json:"agent_run"`
	}
	if err := json.Unmarshal(decoded["chains"], &chains); err != nil {
		t.Fatalf("decode masked chains: %v", err)
	}
	if len(chains) != 1 || chains[0].Case.ValueMinor != 500 {
		t.Fatalf("masked chains = %+v, want value_minor 500", chains)
	}
	if chains[0].AgentRun.TraceID != traceMaskHex {
		t.Fatalf("trace_id = %q, want 32-hex trace id preserved", chains[0].AgentRun.TraceID)
	}
}

func TestTraceHumanMasksPANAndIBANPerLine(t *testing.T) {
	trace := traceFixtureTrace(t)
	chain := &trace.Chains[0]
	configYAML := "schema_version: 1\n" +
		"iban: " + traceMaskIBAN + "\n" +
		"card: " + traceMaskPAN + "\n" +
		"uuid_ref: " + traceMaskUUID + "\n" +
		"amount_minor: 500\n"
	hexTraceID := traceMaskHex
	chain.AgentRun.TraceID = &hexTraceID
	chain.Policy.ConfigYAML = &configYAML
	chain.Verification = json.RawMessage(`{"schema_version":1,"passed":false,` +
		`"memo":"card ` + traceMaskPAN + `","trace_id":"` + traceMaskHex + `"}`)
	chain.Approvals[0].Approver.DisplayName = "Alice " + traceMaskIBAN

	var out bytes.Buffer
	if err := writeTraceHuman(&out, trace); err != nil {
		t.Fatalf("writeTraceHuman: %v", err)
	}
	text := out.String()
	for _, forbidden := range []string{
		traceMaskPAN, "4111111111111111", traceMaskIBAN,
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("human trace output leaked %q:\n%s", forbidden, text)
		}
	}
	for _, want := range []string{
		"****1111", "****4300",
		"trace: ledger txn 11111111-1111-4111-8111-111111111111",
		"amount_minor=500",
		"value_minor=500",
		"trace_id=" + traceMaskHex,
		"uuid_ref: " + traceMaskUUID,
		"schema_version: 1",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("human trace output missing %q:\n%s", want, text)
		}
	}
}

// TestTraceHumanDoesNotJoinDigitsAcrossLines pins per-line masking: a digit
// run ending one rendered line and another starting the next are not joined
// into a synthetic PAN.
func TestTraceHumanDoesNotJoinDigitsAcrossLines(t *testing.T) {
	trace := traceFixtureTrace(t)
	chain := &trace.Chains[0]
	configYAML := "first: 4111 1111\n1111 1111 end\n"
	chain.Policy.ConfigYAML = &configYAML

	var out bytes.Buffer
	if err := writeTraceHuman(&out, trace); err != nil {
		t.Fatalf("writeTraceHuman: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "first: 4111 1111") || !strings.Contains(text, "1111 1111 end") {
		t.Fatalf("per-line masking changed values that only form a PAN across lines:\n%s", text)
	}
}
