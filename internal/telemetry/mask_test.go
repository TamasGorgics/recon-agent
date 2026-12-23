// covers: FIN-60, FIN-61, FIN-62

package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"

	"github.com/TamasGorgics/recon-agent/internal/llm"
)

const (
	maskTestPAN  = "4111 1111 1111 1111"
	maskTestIBAN = "NL91ABNA0417164300"
	maskTestUUID = "550e8400-e29b-41d4-a716-446655440000"
)

func TestSafePayloadMasksSecretsPANAndIBAN(t *testing.T) {
	raw := []byte(`{"api_key":"oc_sk_live_123","authorization":"Bearer topsecret",` +
		`"memo":"card ` + maskTestPAN + ` iban ` + maskTestIBAN + `",` +
		`"uuid":"` + maskTestUUID + `","non_luhn":"1234567890123456","amount_minor":123456}`)

	got := SafePayload(raw)
	if !json.Valid([]byte(got)) {
		t.Fatalf("SafePayload produced invalid JSON: %s", got)
	}
	for _, forbidden := range []string{
		"oc_sk_live_123", "topsecret", maskTestPAN, "4111111111111111", maskTestIBAN, "4111",
	} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("SafePayload leaked %q: %s", forbidden, got)
		}
	}
	for _, want := range []string{
		"[REDACTED]", "****1111", "****4300", maskTestUUID, "1234567890123456", `"amount_minor":123456`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("SafePayload output missing %q: %s", want, got)
		}
	}
	if again := SafePayload([]byte(got)); again != got {
		t.Fatalf("SafePayload is not idempotent: %q then %q", got, again)
	}
}

// TestSafePayloadNeverLeaksBoundaryPANOrIBAN proves masking happens before
// truncation, so a PAN or IBAN crossing the 2 KiB boundary cannot leak digits.
func TestSafePayloadNeverLeaksBoundaryPANOrIBAN(t *testing.T) {
	panRaw := []byte(strings.Repeat("x", DefaultPayloadLimit-12) + " " +
		maskTestPAN + " " + strings.Repeat("b", 100))
	panGot := SafePayload(panRaw)
	if strings.Contains(panGot, "4111") || strings.Contains(panGot, "1111 1111") {
		t.Fatalf("boundary PAN leaked: %s", panGot)
	}
	if !strings.Contains(panGot, "****1111") {
		t.Fatalf("boundary PAN was not masked to last-four: %s", panGot)
	}
	if !strings.Contains(panGot, truncationMarker(panRaw)) {
		t.Fatalf("missing truncation marker: %s", panGot)
	}

	ibanRaw := []byte(strings.Repeat("x", DefaultPayloadLimit-12) + " " +
		maskTestIBAN + " " + strings.Repeat("b", 100))
	ibanGot := SafePayload(ibanRaw)
	if strings.Contains(ibanGot, maskTestIBAN) || strings.Contains(ibanGot, "NL91ABNA04") {
		t.Fatalf("boundary IBAN leaked: %s", ibanGot)
	}
	if !strings.Contains(ibanGot, "****4300") {
		t.Fatalf("boundary IBAN was not masked to last-four: %s", ibanGot)
	}
	if !strings.Contains(ibanGot, truncationMarker(ibanRaw)) {
		t.Fatalf("missing truncation marker: %s", ibanGot)
	}
}

// TestSafePayloadExistingFixturesStayByteIdentical preserves the pinned
// behavior for payloads without Luhn-PAN or mod-97-IBAN content.
func TestSafePayloadExistingFixturesStayByteIdentical(t *testing.T) {
	for _, raw := range [][]byte{
		[]byte(`{"authorization":"Bearer hidden","memo":"hello"}`),
		[]byte(`{"result":"ok","authorization":"Bearer secret"}`),
	} {
		if got, want := SafePayload(raw), llm.Redact(string(raw)); got != want {
			t.Fatalf("SafePayload(%s) = %q, want plain llm.Redact %q", raw, got, want)
		}
	}
}

func TestRedactAndTruncateMasksPANAndIBAN(t *testing.T) {
	input := "card " + maskTestPAN + " iban " + maskTestIBAN + " key oc_sk_live_123"
	got := RedactAndTruncate(input, MaxErrorTextBytes)
	for _, forbidden := range []string{maskTestPAN, "4111111111111111", maskTestIBAN, "oc_sk_live_123", "4111"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("RedactAndTruncate leaked %q: %q", forbidden, got)
		}
	}
	for _, want := range []string{"****1111", "****4300", "[REDACTED]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("RedactAndTruncate output missing %q: %q", want, got)
		}
	}

	// Masking before truncation keeps a boundary-crossing PAN prefix out.
	boundary := RedactAndTruncate(strings.Repeat("a", 10)+maskTestPAN, 18)
	if strings.Contains(boundary, "4111") {
		t.Fatalf("truncated error leaked PAN prefix: %q", boundary)
	}
	if boundary != strings.Repeat("a", 10)+"****1111" {
		t.Fatalf("truncated error = %q, want masked PAN retained", boundary)
	}
}

func newMaskTestProvider(t *testing.T) (*Provider, *recordingExporter) {
	t.Helper()
	exporter := &recordingExporter{}
	provider, err := New(context.Background(), Config{},
		WithExporter(exporter), WithSyncer())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })
	return provider, exporter
}

func TestSpanAttributesHaveNoRawPANWithCaptureOff(t *testing.T) {
	t.Setenv(EnvCapturePayloads, "")
	provider, exporter := newMaskTestProvider(t)
	raw := []byte(`{"memo":"card ` + maskTestPAN + ` iban ` + maskTestIBAN + `"}`)

	_, span := StartSpan(context.Background(), provider.Tracer("mask-test"), "tool.call",
		attribute.String(AttrCaseID, maskTestUUID))
	if attr, ok := SafePayloadAttribute(AttrPayload, raw); ok {
		span.SetAttributes(attr)
		t.Fatalf("capture-off returned payload attribute %v", attr)
	}
	span.End()

	spans := exporter.recorded()
	if len(spans) != 1 {
		t.Fatalf("recorded %d spans, want 1", len(spans))
	}
	for _, attr := range spans[0].Attributes() {
		value := attr.Value.AsString()
		if string(attr.Key) == AttrPayload {
			t.Fatalf("capture-off span has %s attribute", AttrPayload)
		}
		if strings.Contains(value, maskTestPAN) || strings.Contains(value, maskTestIBAN) {
			t.Fatalf("capture-off span attribute %q leaked account data: %q", attr.Key, value)
		}
	}
	if value, ok := attributeValue(spans[0], AttrCaseID); !ok || value.AsString() != maskTestUUID {
		t.Fatalf("%s = %v, want the case UUID preserved", AttrCaseID, value.AsString())
	}
}

func TestSpanAttributesMaskPANAndIBANWithCaptureOn(t *testing.T) {
	t.Setenv(EnvCapturePayloads, "true")
	provider, exporter := newMaskTestProvider(t)
	raw := []byte(`{"api_key":"oc_sk_live_123","memo":"card ` + maskTestPAN +
		` iban ` + maskTestIBAN + `","uuid":"` + maskTestUUID + `"}`)

	_, span := StartSpan(context.Background(), provider.Tracer("mask-test"), "tool.call",
		attribute.String(AttrCaseID, maskTestUUID))
	payload, ok := SafePayloadAttribute(AttrPayload, raw)
	if !ok {
		t.Fatal("capture-on did not return a payload attribute")
	}
	response, ok := SafePayloadAttribute(AttrResponsePayload, raw)
	if !ok {
		t.Fatal("capture-on did not return a response payload attribute")
	}
	span.SetAttributes(payload, response)
	span.End()

	spans := exporter.recorded()
	if len(spans) != 1 {
		t.Fatalf("recorded %d spans, want 1", len(spans))
	}
	for _, key := range []string{AttrPayload, AttrResponsePayload} {
		value, ok := attributeValue(spans[0], key)
		if !ok {
			t.Fatalf("capture-on span missing %s", key)
		}
		got := value.AsString()
		for _, forbidden := range []string{
			"oc_sk_live_123", maskTestPAN, "4111111111111111", maskTestIBAN,
		} {
			if strings.Contains(got, forbidden) {
				t.Fatalf("%s leaked %q: %q", key, forbidden, got)
			}
		}
		for _, want := range []string{"[REDACTED]", "****1111", "****4300", maskTestUUID} {
			if !strings.Contains(got, want) {
				t.Fatalf("%s missing %q: %q", key, want, got)
			}
		}
	}
}

func TestRecordErrorMasksPANAndIBAN(t *testing.T) {
	provider, exporter := newMaskTestProvider(t)
	_, span := StartSpan(context.Background(), provider.Tracer("mask-test"), "llm.call")
	RecordError(span, errors.New("card "+maskTestPAN+" iban "+maskTestIBAN+
		" Authorization: Bearer verysecret"))
	span.End()

	spans := exporter.recorded()
	if len(spans) != 1 {
		t.Fatalf("recorded %d spans, want 1", len(spans))
	}
	description := spans[0].Status().Description
	for _, forbidden := range []string{
		maskTestPAN, "4111111111111111", maskTestIBAN, "verysecret",
	} {
		if strings.Contains(description, forbidden) {
			t.Fatalf("status description leaked %q: %q", forbidden, description)
		}
	}
	for _, want := range []string{"****1111", "****4300", "[REDACTED]"} {
		if !strings.Contains(description, want) {
			t.Fatalf("status description missing %q: %q", want, description)
		}
	}
	for _, event := range spans[0].Events() {
		for _, attr := range event.Attributes {
			value := attr.Value.AsString()
			for _, forbidden := range []string{maskTestPAN, maskTestIBAN, "verysecret"} {
				if strings.Contains(value, forbidden) {
					t.Fatalf("event attribute %q leaked %q: %q", attr.Key, forbidden, value)
				}
			}
		}
	}
}
