// covers: FIN-60, FIN-61, FIN-62

package ingest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/TamasGorgics/recon-agent/internal/config"
)

type capturedExec struct {
	sql  string
	args []any
}

// captureTx records Exec calls without a database. Only Exec is exercised by
// insertRecords; the embedded nil pgx.Tx satisfies the rest of the interface.
type captureTx struct {
	pgx.Tx
	calls []capturedExec
}

func (tx *captureTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	copied := make([]any, len(args))
	copy(copied, args)
	tx.calls = append(tx.calls, capturedExec{sql: sql, args: copied})
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func TestInsertRecordsMasksRawAndKeepsOriginalRawHash(t *testing.T) {
	const (
		uuid = "550e8400-e29b-41d4-a716-446655440000"
		hash = "12345678901234567890123456789012"
		pan  = "4111 1111 1111 1111"
		iban = "NL91ABNA0417164300"
	)
	originalRaw := []byte(`{` +
		`"pan":"` + pan + `",` +
		`"account_number":"` + iban + `",` +
		`"memo":"card ` + pan + ` iban ` + iban + `",` +
		`"reference":"` + uuid + `",` +
		`"trace_id":"` + hash + `",` +
		`"non_luhn":"1234567890123456",` +
		`"amount_minor":123456,` +
		`"fee_minor":25,` +
		`"currency":"USD",` +
		`"settled":true,` +
		`"note":null` +
		`}`)

	calendar, err := NewCalendar("psp_a", config.SourceConfig{
		Timezone: "America/New_York", Cutoff: "17:00",
	})
	if err != nil {
		t.Fatalf("NewCalendar: %v", err)
	}
	prepared, err := prepareRecord(Record{
		SourceRecordID: "rec-1",
		Kind:           KindCharge,
		AmountMinor:    123456,
		Currency:       "USD",
		OccurredAt:     time.Date(2026, 6, 15, 15, 0, 0, 0, time.UTC),
		Raw:            originalRaw,
	}, calendar)
	if err != nil {
		t.Fatalf("prepareRecord: %v", err)
	}
	originalSum := sha256.Sum256(originalRaw)
	originalHash := hex.EncodeToString(originalSum[:])
	if prepared.rawHash != originalHash {
		t.Fatalf("prepareRecord raw_hash = %q, want sha256 of original raw %q",
			prepared.rawHash, originalHash)
	}

	tx := &captureTx{}
	ing := &Ingester{}
	inserted, err := ing.insertRecords(context.Background(), tx, "psp_a", "batch-1",
		[]preparedRecord{prepared})
	if err != nil {
		t.Fatalf("insertRecords: %v", err)
	}
	if inserted != 1 {
		t.Fatalf("inserted = %d, want 1", inserted)
	}
	if len(tx.calls) != 1 {
		t.Fatalf("Exec calls = %d, want 1", len(tx.calls))
	}
	args := tx.calls[0].args
	if len(args) != 13 {
		t.Fatalf("insert args = %d, want 13", len(args))
	}
	storedRaw, ok := args[11].(string)
	if !ok {
		t.Fatalf("raw arg type = %T, want string", args[11])
	}
	storedHash, ok := args[12].(string)
	if !ok {
		t.Fatalf("raw_hash arg type = %T, want string", args[12])
	}
	if storedHash != originalHash {
		t.Fatalf("stored raw_hash = %q, want original raw hash %q", storedHash, originalHash)
	}
	maskedSum := sha256.Sum256([]byte(storedRaw))
	if storedHash == hex.EncodeToString(maskedSum[:]) && storedRaw != string(originalRaw) {
		t.Fatalf("stored raw_hash was recomputed over the masked raw: %q", storedHash)
	}
	if storedRaw == string(originalRaw) {
		t.Fatal("stored raw was not masked")
	}
	for _, forbidden := range []string{pan, "4111", "4111111111111111", iban} {
		if strings.Contains(storedRaw, forbidden) {
			t.Fatalf("stored raw leaked %q: %s", forbidden, storedRaw)
		}
	}

	decoder := json.NewDecoder(bytes.NewReader([]byte(storedRaw)))
	decoder.UseNumber()
	var decoded map[string]any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("stored raw is not valid JSON: %v: %s", err, storedRaw)
	}
	if len(decoded) != 11 {
		t.Fatalf("stored raw keys = %d, want 11 preserved: %v", len(decoded), decoded)
	}
	wantValues := map[string]any{
		"pan":            "****1111",
		"account_number": "****4300",
		"memo":           "card ****1111 iban ****4300",
		"reference":      uuid,
		"trace_id":       hash,
		"non_luhn":       "1234567890123456",
		"amount_minor":   json.Number("123456"),
		"fee_minor":      json.Number("25"),
		"currency":       "USD",
		"settled":        true,
		"note":           nil,
	}
	for key, want := range wantValues {
		got, present := decoded[key]
		if !present {
			t.Fatalf("stored raw dropped key %q: %s", key, storedRaw)
		}
		if got != want {
			t.Fatalf("stored raw[%q] = %#v (%T), want %#v (%T)", key, got, got, want, want)
		}
	}
}

// TestInsertRecordsMasksPANAdjacentToIBAN pins the ingest call site: raw JSON
// containing an IBAN followed by a PAN is masked for both identifiers while
// raw_hash remains the SHA-256 of the original source payload.
func TestInsertRecordsMasksPANAdjacentToIBAN(t *testing.T) {
	const (
		iban = "DE89370400440532013000"
		pan  = "4242424242424242"
	)
	raw := []byte(`{"memo":"` + iban + ` ` + pan + `","tab":"` + iban + `\t` + pan + `"}`)
	originalHash := sha256Hex(raw)
	prepared := preparedRecord{
		record: Record{
			SourceRecordID: "rec-adjacent",
			Raw:            raw,
		},
		valueDate: time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		raw:       raw,
		rawHash:   originalHash,
	}
	tx := &captureTx{}
	ing := &Ingester{}
	if _, err := ing.insertRecords(context.Background(), tx, "psp_a", "batch-1",
		[]preparedRecord{prepared}); err != nil {
		t.Fatalf("insertRecords: %v", err)
	}
	if len(tx.calls) != 1 {
		t.Fatalf("Exec calls = %d, want 1", len(tx.calls))
	}
	args := tx.calls[0].args
	storedRaw, ok := args[11].(string)
	if !ok {
		t.Fatalf("raw arg type = %T, want string", args[11])
	}
	if args[12] != originalHash {
		t.Fatalf("stored raw_hash = %v, want original raw hash %q", args[12], originalHash)
	}
	for _, forbidden := range []string{pan, iban, "DE89"} {
		if strings.Contains(storedRaw, forbidden) {
			t.Fatalf("stored raw leaked %q: %s", forbidden, storedRaw)
		}
	}
	decoder := json.NewDecoder(bytes.NewReader([]byte(storedRaw)))
	decoder.UseNumber()
	var decoded map[string]any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("stored raw is not valid JSON: %v: %s", err, storedRaw)
	}
	if decoded["memo"] != "****3000 ****4242" {
		t.Errorf("stored raw memo = %v, want ****3000 ****4242", decoded["memo"])
	}
	if decoded["tab"] != "****3000\t****4242" {
		t.Errorf("stored raw tab = %v, want ****3000\\t****4242", decoded["tab"])
	}
}

// TestInsertRecordsMasksPANInShortDigitSequence pins the ingest call site for
// blocker B2: raw JSON containing a valid PAN joined to short numeric tokens
// in a separator sequence is masked while raw_hash remains the original
// SHA-256 of the source payload.
func TestInsertRecordsMasksPANInShortDigitSequence(t *testing.T) {
	const (
		pan  = "4242424242424242"
		amex = "378282246310005"
	)
	raw := []byte(`{"prefix":"100 ` + pan + `","suffix":"` + pan + ` 100","tab":"100\t` + amex + `","clean":"4242 100"}`)
	originalHash := sha256Hex(raw)
	prepared := preparedRecord{
		record: Record{
			SourceRecordID: "rec-short-sequence",
			Raw:            raw,
		},
		valueDate: time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		raw:       raw,
		rawHash:   originalHash,
	}
	tx := &captureTx{}
	ing := &Ingester{}
	if _, err := ing.insertRecords(context.Background(), tx, "psp_a", "batch-1",
		[]preparedRecord{prepared}); err != nil {
		t.Fatalf("insertRecords: %v", err)
	}
	if len(tx.calls) != 1 {
		t.Fatalf("Exec calls = %d, want 1", len(tx.calls))
	}
	args := tx.calls[0].args
	storedRaw, ok := args[11].(string)
	if !ok {
		t.Fatalf("raw arg type = %T, want string", args[11])
	}
	if args[12] != originalHash {
		t.Fatalf("stored raw_hash = %v, want original raw hash %q", args[12], originalHash)
	}
	for _, forbidden := range []string{pan, amex} {
		if strings.Contains(storedRaw, forbidden) {
			t.Fatalf("stored raw leaked %q: %s", forbidden, storedRaw)
		}
	}
	decoder := json.NewDecoder(bytes.NewReader([]byte(storedRaw)))
	decoder.UseNumber()
	var decoded map[string]any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("stored raw is not valid JSON: %v: %s", err, storedRaw)
	}
	wantValues := map[string]any{
		"prefix": "100 ****4242",
		"suffix": "****4242 100",
		"tab":    "100\t****0005",
		"clean":  "4242 100",
	}
	for key, want := range wantValues {
		if decoded[key] != want {
			t.Errorf("stored raw[%q] = %#v, want %#v", key, decoded[key], want)
		}
	}
}

func TestInsertRecordsLeavesExistingFixtureRawSemantics(t *testing.T) {
	const raw = `{"memo":"test"}`
	prepared := preparedRecord{
		record: Record{
			SourceRecordID: "rec-fixture",
			Kind:           KindCharge,
			AmountMinor:    1000,
			Currency:       "USD",
			OccurredAt:     time.Date(2026, 6, 15, 15, 0, 0, 0, time.UTC),
			Raw:            []byte(raw),
		},
		valueDate: time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		raw:       []byte(raw),
		rawHash:   sha256Hex([]byte(raw)),
	}
	tx := &captureTx{}
	ing := &Ingester{}
	if _, err := ing.insertRecords(context.Background(), tx, "psp_a", "batch-1",
		[]preparedRecord{prepared}); err != nil {
		t.Fatalf("insertRecords: %v", err)
	}
	storedRaw := tx.calls[0].args[11].(string)
	var got, want map[string]any
	if err := json.Unmarshal([]byte(storedRaw), &got); err != nil {
		t.Fatalf("stored fixture raw is invalid JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(raw), &want); err != nil {
		t.Fatalf("fixture raw is invalid JSON: %v", err)
	}
	if len(got) != len(want) || got["memo"] != want["memo"] {
		t.Fatalf("stored fixture raw = %v, want %v", got, want)
	}
	if tx.calls[0].args[12] != prepared.rawHash {
		t.Fatalf("raw_hash = %v, want %q", tx.calls[0].args[12], prepared.rawHash)
	}
}

func TestInsertRecordsRejectsInvalidRawJSON(t *testing.T) {
	prepared := preparedRecord{
		record:  Record{SourceRecordID: "rec-bad"},
		raw:     []byte("{"),
		rawHash: sha256Hex([]byte("{")),
	}
	tx := &captureTx{}
	ing := &Ingester{}
	if _, err := ing.insertRecords(context.Background(), tx, "psp_a", "batch-1",
		[]preparedRecord{prepared}); err == nil {
		t.Fatal("insertRecords accepted invalid raw JSON")
	}
	if len(tx.calls) != 0 {
		t.Fatalf("insertRecords executed %d statements for invalid raw JSON", len(tx.calls))
	}
}
