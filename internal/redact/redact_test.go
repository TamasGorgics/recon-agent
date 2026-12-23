// covers: FIN-60, FIN-61, FIN-62

package redact

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestLastFour(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"short non-empty", "1", "****"},
		{"exactly four", "1234", "****"},
		{"five", "12345", "****2345"},
		{"pan", "4242424242424242", "****4242"},
		{"iban", "DE89370400440532013000", "****3000"},
		{"unicode runes", "ééééé", "****éééé"},
		{"no trim", " 12345 ", "****345 "},
		{"empty", "", "****"},
		{"already masked", "****1234", "****1234"},
		{"already marker only", "****", "****"},
		{"already marker with four", "****abcd", "****abcd"},
		{"marker with five", "****12345", "****2345"},
		{"redacted", "[REDACTED]", "[REDACTED]"},
		{"redacted pan", "[REDACTED-PAN]", "[REDACTED-PAN]"},
		{"redacted memo", "[REDACTED-MEMO]", "[REDACTED-MEMO]"},
		{"redacted with suffix", "[REDACTED] tail", "****tail"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LastFour(tt.in); got != tt.want {
				t.Errorf("LastFour(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestLastFourIdempotent(t *testing.T) {
	for _, value := range []string{"", "1", "1234", "12345", "4242424242424242", "DE89370400440532013000", "****1234", "[REDACTED]", "[REDACTED-PAN]", "[REDACTED-MEMO]"} {
		once := LastFour(value)
		if twice := LastFour(once); twice != once {
			t.Errorf("LastFour(%q) = %q; LastFour again = %q, want idempotent", value, once, twice)
		}
	}
}

func TestIsLuhnValid(t *testing.T) {
	valid := []string{
		"4242424242424242",
		"4111111111111111",
		"4222222222222",       // 13 digits
		"30569309025904",      // 14 digits
		"378282246310005",     // 15 digits
		"4000000000000000006", // 19 digits
		"5555555555554444",
		"0",
	}
	for _, digits := range valid {
		if !IsLuhnValid(digits) {
			t.Errorf("IsLuhnValid(%q) = false, want true", digits)
		}
	}

	invalid := []string{
		"",
		"4242424242424243",
		"4111111111111112",
		"4242 4242 4242 4242",
		"411111111111111a",
		"-1",
	}
	for _, digits := range invalid {
		if IsLuhnValid(digits) {
			t.Errorf("IsLuhnValid(%q) = true, want false", digits)
		}
	}
	// IsLuhnValid applies no length bound; the 13-19 digit PAN window lives in
	// MaskText and Find.
	if !IsLuhnValid("1234567890123452") {
		t.Error("IsLuhnValid(1234567890123452) = false, want true (no length bound)")
	}
}

func TestIsValidIBAN(t *testing.T) {
	valid := []string{
		"DE89370400440532013000",
		"GB82WEST12345698765432",
		"FR1420041010050500013M02606",
		"NO9386011117947",
		"LC55HEMM000100010012001200023015", // 32 chars, max length
		"DE2770669074391",
	}
	for _, iban := range valid {
		if !IsValidIBAN(iban) {
			t.Errorf("IsValidIBAN(%q) = false, want true", iban)
		}
	}

	invalid := []string{
		"",
		"DE89370400440532013001", // bad mod-97
		"GB82WEST12345698765431",
		"de89370400440532013000",            // lowercase
		"DE8937040044053201300",             // 14 chars, too short
		"LC55HEMM0001000100120012000230150", // 33 chars, too long
		"DE89 3704 0044 0532 0130 00",       // spaced form is not a token
		"DEAA370400440532013000",
		"DE8937040044053201300a",
		"DE8937040044053201300!",
	}
	for _, iban := range invalid {
		if IsValidIBAN(iban) {
			t.Errorf("IsValidIBAN(%q) = true, want false", iban)
		}
	}
}

func TestMaskTextPANs(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"seeded spaced", "card 4242 4242 4242 4242 on file", "card ****4242 on file"},
		{"compact", "card 4242424242424242 on file", "card ****4242 on file"},
		{"hyphens", "card 4111-1111-1111-1111 on file", "card ****1111 on file"},
		{"13 digit", "visa 4222222222222 end", "visa ****2222 end"},
		{"14 digit", "diners 30569309025904 end", "diners ****5904 end"},
		{"15 digit", "amex 378282246310005 end", "amex ****0005 end"},
		{"19 digit", "long 4000000000000000006 end", "long ****0006 end"},
		{"dots", "4111.1111.1111.1111", "****1111"},
		{"tabs", "4111\t1111\t1111\t1111", "****1111"},
		{"newlines", "4111\n1111\n1111\n1111", "****1111"},
		{"carriage returns", "4111\r1111\r1111\r1111", "****1111"},
		{"nbsp", "4111\u00a01111\u00a01111\u00a01111", "****1111"},
		{"underscores", "4111_1111_1111_1111", "****1111"},
		{"slashes", "4111/1111/1111/1111", "****1111"},
		{"mixed repeats", "4111 .\t1111__1111//1111", "****1111"},
		{"two pans", "a 4242424242424242 b 4111-1111-1111-1111 c", "a ****4242 b ****1111 c"},
		{"non-luhn 16", "bad 4111111111111112 end", "bad 4111111111111112 end"},
		{"too short", "short 123456789012 end", "short 123456789012 end"},
		{"20 digit luhn", "long 40000000000000000002 end", "long 40000000000000000002 end"},
		{"20 digit spaced", "long 4000 0000 0000 0000 0002 end", "long 4000 0000 0000 0000 0002 end"},
		{"already masked", "card ****4242 on file", "card ****4242 on file"},
		{"pan next to uuid", "4242 4242 4242 4242 123e4567-e89b-12d3-a456-426614174000", "****4242 123e4567-e89b-12d3-a456-426614174000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskText(tt.in); got != tt.want {
				t.Errorf("MaskText(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if got := MaskText(tt.want); got != tt.want {
				t.Errorf("MaskText idempotency: MaskText(%q) = %q, want unchanged", tt.want, got)
			}
		})
	}
}

func TestMaskTextPreservesNonPANValues(t *testing.T) {
	inputs := []string{
		"txn 123e4567-e89b-12d3-a456-426614174000 ok",
		"txn 11111111-1111-4111-8111-111111111111 ok",
		"trace 0123456789abcdef0123456789abcdef ok",
		"hash " + strings.Repeat("ab", 32) + " ok",
		"all digits " + strings.Repeat("4", 32) + " ok",
		"timestamp 2026-12-22T12:34:56Z and 20261222123456",
		"amount 1234 USD and 999999999999 minor and 123,456.78",
		"account psp_clearing_usd currency EUR USD",
		"short 123456789012 id",
		"order 4242",
		"already masked ****4242",
		"markers [REDACTED] [REDACTED-PAN] [REDACTED-MEMO]",
	}
	for _, input := range inputs {
		if got := MaskText(input); got != input {
			t.Errorf("MaskText(%q) = %q, want unchanged", input, got)
		}
	}
}

func TestMaskTextIBAN(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"DE", "iban DE89370400440532013000 on file", "iban ****3000 on file"},
		{"GB", "GB82WEST12345698765432", "****5432"},
		{"FR", "FR1420041010050500013M02606", "****2606"},
		{"NO", "NO9386011117947", "****7947"},
		{"max length", "LC55HEMM000100010012001200023015", "****3015"},
		{"luhn valid tail", "DE2770669074391", "****4391"},
		{"bad checksum", "DE89370400440532013001", "DE89370400440532013001"},
		{"lowercase", "de89370400440532013000", "de89370400440532013000"},
		{"too short", "DE8937040044053201300", "DE8937040044053201300"},
		{"too long", "LC55HEMM0001000100120012000230150", "LC55HEMM0001000100120012000230150"},
		{"lowercase prefix word", "refXDE89370400440532013000", "refXDE89370400440532013000"},
		{"uppercase prefix word", "XDE89370400440532013000", "XDE89370400440532013000"},
		{"already masked", "iban ****3000", "iban ****3000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskText(tt.in); got != tt.want {
				t.Errorf("MaskText(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if got := MaskText(tt.want); got != tt.want {
				t.Errorf("MaskText idempotency: MaskText(%q) = %q, want unchanged", tt.want, got)
			}
		})
	}
}

func TestMaskTextMixedAndIdempotent(t *testing.T) {
	inputs := []string{
		"card 4242 4242 4242 4242 iban DE89370400440532013000 hash 0123456789abcdef0123456789abcdef",
		"card 4242\n4242 4242 4242 end",
		"a 4242424242424242 b 4111-1111-1111-1111 c DE89370400440532013000",
	}
	for _, input := range inputs {
		once := MaskText(input)
		if twice := MaskText(once); twice != once {
			t.Errorf("MaskText not idempotent for %q: %q then %q", input, once, twice)
		}
	}
	if got, want := MaskText("card 4242\n4242 4242 4242 end"), "card ****4242 end"; got != want {
		t.Errorf("MaskText multiline PAN = %q, want %q", got, want)
	}
	if got, want := MaskText(inputs[0]), "card ****4242 iban ****3000 hash 0123456789abcdef0123456789abcdef"; got != want {
		t.Errorf("MaskText mixed = %q, want %q", got, want)
	}
}

// TestMaskTextMasksPANAdjacentToIBANOrLongGroup pins the blocker regression:
// an IBAN digit run (20 digits) or any contiguous digit group longer than 19
// digits must act as a boundary, not swallow a following Luhn-valid PAN across
// a separator. Separator-joined sequences over 19 digits may still expose a
// valid 13-19 digit window of whole groups.
func TestMaskTextMasksPANAdjacentToIBANOrLongGroup(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"DE space", "DE89370400440532013000 4242424242424242", "****3000 ****4242"},
		{"DE tab", "DE89370400440532013000\t4242424242424242", "****3000\t****4242"},
		{"DE newline", "DE89370400440532013000\n4242424242424242", "****3000\n****4242"},
		{"DE hyphen", "DE89370400440532013000-4242424242424242", "****3000-****4242"},
		{"DE spaced PAN", "DE89370400440532013000 4111 1111 1111 1111", "****3000 ****1111"},
		{"GB space", "GB82WEST12345698765432 4242424242424242", "****5432 ****4242"},
		{"long group space PAN", "12345678901234567890 4242424242424242", "12345678901234567890 ****4242"},
		{"long group hyphen PAN", "12345678901234567890-4242424242424242", "12345678901234567890-****4242"},
		{"PAN before long group", "4242 4242 4242 4242 12345678901234567890", "****4242 12345678901234567890"},
		{"suffix window", "0000 4111 1111 1111 1111", "0000 ****1111"},
		{"adjacent PANs", "4242424242424242 4111111111111111", "****4242 ****1111"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskText(tt.in)
			if got != tt.want {
				t.Errorf("MaskText(%q) = %q, want %q", tt.in, got, tt.want)
			}
			for _, raw := range []string{"4242424242424242", "4111111111111111", "4242 4242 4242 4242"} {
				if strings.Contains(got, raw) {
					t.Errorf("MaskText(%q) leaked a raw PAN %q: %q", tt.in, raw, got)
				}
			}
			if again := MaskText(got); again != got {
				t.Errorf("MaskText idempotency: MaskText(%q) = %q, want unchanged", got, again)
			}
		})
	}
}

// TestMaskTextKeepsProtectedIdentifiersAroundAdjacentPAN keeps the
// traceability boundary intact while masking a PAN that follows a protected
// UUID/trace hash or an invalid long digit group.
func TestMaskTextKeepsProtectedIdentifiersAroundAdjacentPAN(t *testing.T) {
	const (
		uuid = "123e4567-e89b-12d3-a456-426614174000"
		hash = "0123456789abcdef0123456789abcdef"
	)
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"uuid then PAN", "uuid " + uuid + " 4242 4242 4242 4242", "uuid " + uuid + " ****4242"},
		{"hash then PAN", "hash " + hash + " 4242424242424242", "hash " + hash + " ****4242"},
		{"all-digit 32 then PAN", "trace " + strings.Repeat("4", 32) + " 4242424242424242", "trace " + strings.Repeat("4", 32) + " ****4242"},
		{"long run and timestamp", "long 40000000000000000002 2026-12-22T12:34:56Z", "long 40000000000000000002 2026-12-22T12:34:56Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskText(tt.in); got != tt.want {
				t.Errorf("MaskText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestFindPANAdjacentToIBANOrLongGroup pins Find positions and masked values
// for a PAN that follows a long IBAN digit run or an over-19-digit group.
func TestFindPANAdjacentToIBANOrLongGroup(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Finding
	}{
		{
			name: "DE space",
			in:   "DE89370400440532013000 4242424242424242",
			want: []Finding{{Kind: "pan", Line: 1, Column: 24, Masked: "****4242"}},
		},
		{
			name: "DE tab",
			in:   "DE89370400440532013000\t4242424242424242",
			want: []Finding{{Kind: "pan", Line: 1, Column: 24, Masked: "****4242"}},
		},
		{
			name: "DE newline",
			in:   "DE89370400440532013000\n4242424242424242",
			want: []Finding{{Kind: "pan", Line: 2, Column: 1, Masked: "****4242"}},
		},
		{
			name: "DE hyphen",
			in:   "DE89370400440532013000-4242424242424242",
			want: []Finding{{Kind: "pan", Line: 1, Column: 24, Masked: "****4242"}},
		},
		{
			name: "DE spaced PAN",
			in:   "DE89370400440532013000 4111 1111 1111 1111",
			want: []Finding{{Kind: "pan", Line: 1, Column: 24, Masked: "****1111"}},
		},
		{
			name: "long group space PAN",
			in:   "12345678901234567890 4242424242424242",
			want: []Finding{{Kind: "pan", Line: 1, Column: 22, Masked: "****4242"}},
		},
		{
			name: "adjacent PANs",
			in:   "4242424242424242 4111111111111111",
			want: []Finding{
				{Kind: "pan", Line: 1, Column: 1, Masked: "****4242"},
				{Kind: "pan", Line: 1, Column: 18, Masked: "****1111"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Find(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Find(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
			for _, finding := range got {
				for _, raw := range []string{"4242424242424242", "4111111111111111"} {
					if strings.Contains(finding.Masked, raw) {
						t.Errorf("finding leaked a full PAN %q: %#v", raw, finding)
					}
				}
			}
		})
	}
}

// TestMaskJSONMasksPANAdjacentToIBAN pins both structured masking entry points
// for an IBAN followed by a PAN in the same string.
func TestMaskJSONMasksPANAdjacentToIBAN(t *testing.T) {
	input := map[string]any{
		"memo": "DE89370400440532013000 4242424242424242",
		"note": "DE89370400440532013000\t4111 1111 1111 1111",
	}
	got, changed := MaskJSON(input)
	if !changed {
		t.Fatal("MaskJSON reported no change for adjacent IBAN+PAN values")
	}
	want := map[string]any{
		"memo": "****3000 ****4242",
		"note": "****3000\t****1111",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MaskJSON = %#v, want %#v", got, want)
	}
	if input["memo"] != "DE89370400440532013000 4242424242424242" {
		t.Errorf("MaskJSON mutated the input map: memo = %v", input["memo"])
	}

	raw := []byte(`{"memo":"DE89370400440532013000 4242424242424242"}`)
	out, changed, err := MaskJSONBytes(raw)
	if err != nil {
		t.Fatalf("MaskJSONBytes: %v", err)
	}
	if !changed {
		t.Fatal("MaskJSONBytes reported no change for adjacent IBAN+PAN")
	}
	for _, forbidden := range []string{"4242424242424242", "DE89370400440532013000"} {
		if bytes.Contains(out, []byte(forbidden)) {
			t.Errorf("MaskJSONBytes leaked %q: %s", forbidden, out)
		}
	}
	var decoded map[string]any
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("decode MaskJSONBytes output: %v", err)
	}
	if decoded["memo"] != "****3000 ****4242" {
		t.Errorf("MaskJSONBytes memo = %v, want ****3000 ****4242", decoded["memo"])
	}
}

func TestMaskIBANs(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"DE", "iban DE89370400440532013000 on file", "iban ****3000 on file"},
		{"GB", "GB82WEST12345698765432", "****5432"},
		{"FR", "FR1420041010050500013M02606", "****2606"},
		{"NO short", "NO9386011117947", "****7947"},
		{"max length", "LC55HEMM000100010012001200023015", "****3015"},
		{"luhn valid tail", "DE2770669074391", "****4391"},
		{"evidence ref", "ext:psp_x:DE89370400440532013000", "ext:psp_x:****3000"},
		{"spaced PAN untouched", "card 4242 4242 4242 4242 iban DE89370400440532013000", "card 4242 4242 4242 4242 iban ****3000"},
		{"compact PAN untouched", "card 4242424242424242 iban GB82WEST12345698765432", "card 4242424242424242 iban ****5432"},
		{"UUID untouched", "uuid 550e8400-e29b-41d4-a716-446655440000 iban FR1420041010050500013M02606", "uuid 550e8400-e29b-41d4-a716-446655440000 iban ****2606"},
		{"32 hex untouched", "hash 0123456789abcdef0123456789abcdef iban DE89370400440532013000", "hash 0123456789abcdef0123456789abcdef iban ****3000"},
		{"bad checksum", "DE89370400440532013001", "DE89370400440532013001"},
		{"lowercase", "de89370400440532013000", "de89370400440532013000"},
		{"spaced", "DE89 3704 0044 0532 0130 00", "DE89 3704 0044 0532 0130 00"},
		{"too short", "DE8937040044053201300", "DE8937040044053201300"},
		{"lowercase prefix word", "refXDE89370400440532013000", "refXDE89370400440532013000"},
		{"already masked", "iban ****3000", "iban ****3000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskIBANs(tt.in); got != tt.want {
				t.Errorf("MaskIBANs(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if got := MaskIBANs(tt.want); got != tt.want {
				t.Errorf("MaskIBANs idempotency: MaskIBANs(%q) = %q, want unchanged", tt.want, got)
			}
		})
	}
}

func TestMaskJSON(t *testing.T) {
	input := map[string]any{
		"pan":                    "4242424242424242",
		"card_number":            "4111-1111-1111-1111",
		"Primary_Account-Number": "4242 4242 4242 4242",
		"account_number":         "12345",
		"bank_account":           "abc123",
		"bank_account_number":    "123456789",
		"iban":                   "DE89370400440532013000",
		"routing_number":         "021000021",
		"sort_code":              "123456",
		"customer_account":       "0001234",
		"memo":                   "card 4242 4242 4242 4242 ok",
		"note":                   "iban DE89370400440532013000 ok",
		"reference":              "oc_sk_abc123",
		"amount_minor":           float64(1234567890123456),
		"count":                  float64(42),
		"ok":                     true,
		"nothing":                nil,
		"nested": map[string]any{
			"iban": "GB82WEST12345698765432",
			"items": []any{
				"4242424242424242",
				float64(7),
				map[string]any{"cardNumber": "4242424242424242", "label": "hello"},
			},
		},
		"4242424242424242": "key stays",
	}
	want := map[string]any{
		"pan":                    "****4242",
		"card_number":            "****1111",
		"Primary_Account-Number": "****4242",
		"account_number":         "****2345",
		"bank_account":           "****c123",
		"bank_account_number":    "****6789",
		"iban":                   "****3000",
		"routing_number":         "****0021",
		"sort_code":              "****3456",
		"customer_account":       "****1234",
		"memo":                   "card ****4242 ok",
		"note":                   "iban ****3000 ok",
		"reference":              "oc_sk_abc123",
		"amount_minor":           float64(1234567890123456),
		"count":                  float64(42),
		"ok":                     true,
		"nothing":                nil,
		"nested": map[string]any{
			"iban": "****5432",
			"items": []any{
				"****4242",
				float64(7),
				map[string]any{"cardNumber": "****4242", "label": "hello"},
			},
		},
		"4242424242424242": "key stays",
	}

	got, changed := MaskJSON(input)
	if !changed {
		t.Fatal("MaskJSON reported no change for masked input")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MaskJSON = %#v, want %#v", got, want)
	}
	if input["pan"] != "4242424242424242" {
		t.Errorf("MaskJSON mutated the input map: pan = %v", input["pan"])
	}
	if nested, ok := input["nested"].(map[string]any); !ok || nested["iban"] != "GB82WEST12345698765432" {
		t.Errorf("MaskJSON mutated the nested input map: %#v", input["nested"])
	}

	plain := map[string]any{
		"amount":  float64(100),
		"memo":    "hello",
		"pan":     "****4242",
		"flag":    false,
		"nothing": nil,
		"list":    []any{"plain", float64(1)},
	}
	gotPlain, changedPlain := MaskJSON(plain)
	if changedPlain {
		t.Fatalf("MaskJSON reported a change for clean input: %#v", gotPlain)
	}
	if !reflect.DeepEqual(gotPlain, plain) {
		t.Errorf("MaskJSON clean = %#v, want %#v", gotPlain, plain)
	}

	if got, changed := MaskJSON("4242 4242 4242 4242"); changed != true || got != "****4242" {
		t.Errorf("MaskJSON(top-level string) = %v, %v; want %q, true", got, changed, "****4242")
	}
}

func TestMaskJSONBytes(t *testing.T) {
	raw := []byte(`{
  "pan": "4242 4242 4242 4242",
  "amount": 12345678901234567890,
  "ratio": 1.5,
  "ok": true,
  "nothing": null,
  "memo": "card 4242 4242 4242 4242 and iban DE89370400440532013000",
  "html": "a < b & c > d",
  "nested": [1, "4111111111111111", {"iban": "DE89370400440532013000"}]
}`)
	out, changed, err := MaskJSONBytes(raw)
	if err != nil {
		t.Fatalf("MaskJSONBytes: %v", err)
	}
	if !changed {
		t.Fatal("MaskJSONBytes reported no change")
	}
	if bytes.ContainsAny(out, "\n\r") {
		t.Errorf("MaskJSONBytes output is not compact: %q", out)
	}
	if !json.Valid(out) {
		t.Fatalf("MaskJSONBytes output is invalid JSON: %q", out)
	}
	if !bytes.Contains(out, []byte(`"amount":12345678901234567890`)) {
		t.Errorf("MaskJSONBytes did not preserve large integer literal: %s", out)
	}
	if !bytes.Contains(out, []byte(`"ratio":1.5`)) {
		t.Errorf("MaskJSONBytes did not preserve decimal literal: %s", out)
	}
	if !bytes.Contains(out, []byte(`"html":"a < b & c > d"`)) {
		t.Errorf("MaskJSONBytes escaped ordinary HTML characters: %s", out)
	}

	var decoded map[string]any
	decoder := json.NewDecoder(bytes.NewReader(out))
	decoder.UseNumber()
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if got := decoded["pan"]; got != "****4242" {
		t.Errorf("pan = %v, want ****4242", got)
	}
	if got := decoded["memo"]; got != "card ****4242 and iban ****3000" {
		t.Errorf("memo = %v, want masked PAN and IBAN", got)
	}
	if got := decoded["amount"]; got != json.Number("12345678901234567890") {
		t.Errorf("amount = %v (%T), want json.Number 12345678901234567890", got, got)
	}
	if got := decoded["ratio"]; got != json.Number("1.5") {
		t.Errorf("ratio = %v (%T), want json.Number 1.5", got, got)
	}
	if got := decoded["ok"]; got != true {
		t.Errorf("ok = %v, want true", got)
	}
	if got, ok := decoded["nothing"]; !ok || got != nil {
		t.Errorf("nothing = %v, %v; want nil present", got, ok)
	}
	nested, ok := decoded["nested"].([]any)
	if !ok || len(nested) != 3 {
		t.Fatalf("nested = %#v, want 3-element array", decoded["nested"])
	}
	if nested[0] != json.Number("1") || nested[1] != "****1111" {
		t.Errorf("nested[0:2] = %#v, want [1 ****1111]", nested[:2])
	}
	if nestedMap, ok := nested[2].(map[string]any); !ok || nestedMap["iban"] != "****3000" {
		t.Errorf("nested[2] = %#v, want iban ****3000", nested[2])
	}

	unchanged := []byte("{\n  \"amount\": 100,\n  \"memo\": \"hello\"\n}\n")
	out, changed, err = MaskJSONBytes(unchanged)
	if err != nil {
		t.Fatalf("MaskJSONBytes clean: %v", err)
	}
	if changed {
		t.Errorf("MaskJSONBytes clean reported changed=true, output %s", out)
	}
	if got, want := string(out), `{"amount":100,"memo":"hello"}`; got != want {
		t.Errorf("MaskJSONBytes clean = %q, want %q", got, want)
	}
}

func TestMaskJSONBytesInvalid(t *testing.T) {
	for _, raw := range []string{"", "{", "not json", `{"a":1} {}`, `{"a":1} trailing`, "[]"} {
		if raw == "[]" {
			out, changed, err := MaskJSONBytes([]byte(raw))
			if err != nil || changed || string(out) != "[]" {
				t.Errorf("MaskJSONBytes(%q) = %q, %v, %v; want [], false, nil", raw, out, changed, err)
			}
			continue
		}
		out, changed, err := MaskJSONBytes([]byte(raw))
		if err == nil {
			t.Errorf("MaskJSONBytes(%q) = %q, %v, nil; want error", raw, out, changed)
		}
	}
}

func TestFindPANs(t *testing.T) {
	text := "log line one\ncharge 4242 4242 4242 4242 at shop\nline three\n"
	got := Find(text)
	want := []Finding{{Kind: "pan", Line: 2, Column: 8, Masked: "****4242"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Find = %#v, want %#v", got, want)
	}
	for _, finding := range got {
		if strings.Contains(finding.Masked, "4242 4242") || strings.Contains(finding.Masked, "4242424242424242") {
			t.Errorf("finding leaked a full PAN: %#v", finding)
		}
	}

	got = Find("a 4242424242424242 b 4111-1111-1111-1111")
	want = []Finding{
		{Kind: "pan", Line: 1, Column: 3, Masked: "****4242"},
		{Kind: "pan", Line: 1, Column: 22, Masked: "****1111"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Find two PANs = %#v, want %#v", got, want)
	}

	got = Find("€ 4242424242424242")
	want = []Finding{{Kind: "pan", Line: 1, Column: 3, Masked: "****4242"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Find unicode prefix = %#v, want %#v", got, want)
	}

	got = Find("card 4242\n4242 4242 4242 end")
	want = []Finding{{Kind: "pan", Line: 1, Column: 6, Masked: "****4242"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Find multiline PAN = %#v, want %#v", got, want)
	}

	clean := strings.Join([]string{
		"uuid 11111111-1111-4111-8111-111111111111",
		"hash 0123456789abcdef0123456789abcdef",
		"bad 4111111111111112",
		"short 123456789012",
		"long 40000000000000000002",
		"masked ****4242",
		"amount 1234 USD",
		"ts 2026-12-22T12:34:56Z 20261222123456",
		"code psp_clearing_usd",
	}, "\n")
	if got := Find(clean); len(got) != 0 {
		t.Errorf("Find(clean) = %#v, want no findings", got)
	}
}

func TestFindSecretClasses(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Finding
	}{
		{
			name:  "api key",
			input: "key=oc_sk_abc123_DEF",
			want:  []Finding{{Kind: "secret:api_key", Line: 1, Column: 5, Masked: "[REDACTED]"}},
		},
		{
			name:  "authorization and bearer",
			input: "Authorization: Bearer abc.def-123",
			want: []Finding{
				{Kind: "secret:authorization", Line: 1, Column: 16, Masked: "[REDACTED]"},
				{Kind: "secret:bearer", Line: 1, Column: 16, Masked: "[REDACTED]"},
			},
		},
		{
			name:  "bearer",
			input: "sent Bearer tok123",
			want:  []Finding{{Kind: "secret:bearer", Line: 1, Column: 6, Masked: "[REDACTED]"}},
		},
		{
			name:  "quoted bearer",
			input: `Bearer "first second"`,
			want:  []Finding{{Kind: "secret:bearer", Line: 1, Column: 1, Masked: "[REDACTED]"}},
		},
		{
			name:  "authorization header",
			input: "authorization: topsecret",
			want:  []Finding{{Kind: "secret:authorization", Line: 1, Column: 16, Masked: "[REDACTED]"}},
		},
		{
			name:  "session id",
			input: "reused ses_abc-123 across calls",
			want:  []Finding{{Kind: "secret:session_id", Line: 1, Column: 8, Masked: "[REDACTED]"}},
		},
		{
			name:  "session header",
			input: "x-opencode-session: abc",
			want:  []Finding{{Kind: "secret:session_id", Line: 1, Column: 21, Masked: "[REDACTED]"}},
		},
		{
			name:  "json authorization key",
			input: `{"authorization":"Basic dXNlcjpwYXNzd29yZA=="}`,
			want:  []Finding{{Kind: "secret:authorization", Line: 1, Column: 18, Masked: "[REDACTED]"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Find(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Find(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
			for _, finding := range got {
				if finding.Masked != "[REDACTED]" {
					t.Errorf("finding masked = %q, want [REDACTED]", finding.Masked)
				}
			}
		})
	}
}

func TestFindSecretMultilineNeverLeaksValues(t *testing.T) {
	text := "key=oc_sk_abc123_DEF\nAuthorization: Bearer abc.def-123\nplain\nreused ses_abc-123\n"
	got := Find(text)
	want := []Finding{
		{Kind: "secret:api_key", Line: 1, Column: 5, Masked: "[REDACTED]"},
		{Kind: "secret:authorization", Line: 2, Column: 16, Masked: "[REDACTED]"},
		{Kind: "secret:bearer", Line: 2, Column: 16, Masked: "[REDACTED]"},
		{Kind: "secret:session_id", Line: 4, Column: 8, Masked: "[REDACTED]"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Find = %#v, want %#v", got, want)
	}
	rendered := fmt.Sprintf("%+v", got)
	for _, secret := range []string{"oc_sk_abc123_DEF", "abc.def-123", "ses_abc-123"} {
		if strings.Contains(rendered, secret) {
			t.Errorf("Find findings leaked %q: %s", secret, rendered)
		}
	}
}

func TestFindAlreadyRedactedAndClean(t *testing.T) {
	for _, input := range []string{
		"",
		"plain log line\namount 1234 USD\n",
		"Authorization: [REDACTED]\nkey=[REDACTED]\n",
		"x-opencode-session: [REDACTED]\n",
	} {
		if got := Find(input); len(got) != 0 {
			t.Errorf("Find(%q) = %#v, want no findings", input, got)
		}
	}
}

func TestFindMixedOrdering(t *testing.T) {
	got := Find("4242 4242 4242 4242 oc_sk_abc123_DEF")
	want := []Finding{
		{Kind: "pan", Line: 1, Column: 1, Masked: "****4242"},
		{Kind: "secret:api_key", Line: 1, Column: 21, Masked: "[REDACTED]"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Find mixed = %#v, want %#v", got, want)
	}
}

// TestMaskTextMasksPANInShortSeparatorSequence pins blocker B2: a 13-19 digit
// separator-joined sequence that fails whole-sequence Luhn still masks a
// Luhn-valid whole-group PAN window on either side of a short numeric token.
func TestMaskTextMasksPANInShortSeparatorSequence(t *testing.T) {
	const amex = "378282246310005"
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"short token prefix space", "100 4242424242424242", "100 ****4242"},
		{"short token suffix space", "4242424242424242 100", "****4242 100"},
		{"short token prefix tab", "100\t4242424242424242", "100\t****4242"},
		{"short token suffix tab", "4242424242424242\t100", "****4242\t100"},
		{"short token hyphen", "100-4242424242424242", "100-****4242"},
		{"short token nbsp", "100\u00a04242424242424242", "100\u00a0****4242"},
		{"amex after short token tab", "100\t" + amex, "100\t****0005"},
		{"amex before short token space", amex + " 100", "****0005 100"},
		{"spaced PAN whole", "4242 4242 4242 4242", "****4242"},
		{"spaced PAN after short token", "100 4242 4242 4242 4242", "100 ****4242"},
		{"spaced PAN before short token", "4242 4242 4242 4242 100", "****4242 100"},
		{"adjacent PANs", "4242424242424242 4111111111111111", "****4242 ****1111"},
		{"multiple PANs around short token", "100 4242424242424242 4111111111111111", "100 ****4242 ****1111"},
		{"IBAN and PAN", "DE89370400440532013000 4242424242424242", "****3000 ****4242"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskText(tt.in)
			if got != tt.want {
				t.Errorf("MaskText(%q) = %q, want %q", tt.in, got, tt.want)
			}
			for _, raw := range []string{"4242424242424242", "4111111111111111", amex, "4242 4242 4242 4242"} {
				if strings.Contains(got, raw) {
					t.Errorf("MaskText(%q) leaked a raw PAN %q: %q", tt.in, raw, got)
				}
			}
			if again := MaskText(got); again != got {
				t.Errorf("MaskText idempotency: MaskText(%q) = %q, want unchanged", got, again)
			}
		})
	}
}

// TestMaskTextPreservesShortSeparatorSequencesWithoutValidWindow keeps
// short/invalid grouped sequences and >19-digit groups untouched.
func TestMaskTextPreservesShortSeparatorSequencesWithoutValidWindow(t *testing.T) {
	for _, input := range []string{
		"4242 100",
		"100 4242",
		"4242 4242 4242 4241",
		"100 4242 4242 4242 4240",
		"bad 4111111111111112",
		"4000 0000 0000 0000 0002",
	} {
		if got := MaskText(input); got != input {
			t.Errorf("MaskText(%q) = %q, want unchanged", input, got)
		}
	}
}

// TestFindPANsInShortSeparatorSequence pins Find line/column/masked values for
// PANs found inside short separator-joined digit sequences.
func TestFindPANsInShortSeparatorSequence(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []Finding
	}{
		{
			name: "short token prefix space",
			in:   "100 4242424242424242",
			want: []Finding{{Kind: "pan", Line: 1, Column: 5, Masked: "****4242"}},
		},
		{
			name: "short token suffix space",
			in:   "4242424242424242 100",
			want: []Finding{{Kind: "pan", Line: 1, Column: 1, Masked: "****4242"}},
		},
		{
			name: "amex after short token tab",
			in:   "100\t378282246310005",
			want: []Finding{{Kind: "pan", Line: 1, Column: 5, Masked: "****0005"}},
		},
		{
			name: "amex before short token space",
			in:   "378282246310005 100",
			want: []Finding{{Kind: "pan", Line: 1, Column: 1, Masked: "****0005"}},
		},
		{
			name: "short token newline",
			in:   "100\n4242424242424242",
			want: []Finding{{Kind: "pan", Line: 2, Column: 1, Masked: "****4242"}},
		},
		{
			name: "spaced PAN whole",
			in:   "4242 4242 4242 4242",
			want: []Finding{{Kind: "pan", Line: 1, Column: 1, Masked: "****4242"}},
		},
		{
			name: "multiple PANs around short token",
			in:   "100 4242424242424242 4111111111111111",
			want: []Finding{
				{Kind: "pan", Line: 1, Column: 5, Masked: "****4242"},
				{Kind: "pan", Line: 1, Column: 22, Masked: "****1111"},
			},
		},
		{
			name: "clean short sequence",
			in:   "4242 100",
			want: nil,
		},
		{
			name: "clean invalid grouped sequence",
			in:   "100 4242 4242 4242 4240",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Find(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Find(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
			rendered := fmt.Sprintf("%+v", got)
			for _, raw := range []string{"4242424242424242", "4111111111111111", "378282246310005", "4242 4242 4242 4242"} {
				if strings.Contains(rendered, raw) {
					t.Errorf("Find(%q) leaked a full PAN %q: %s", tt.in, raw, rendered)
				}
			}
		})
	}
}

// TestMaskTextKeepsProtectedIdentifiersAroundShortSequencePAN keeps protected
// UUID/32+ hex spans verbatim while masking an adjacent short-sequence PAN.
func TestMaskTextKeepsProtectedIdentifiersAroundShortSequencePAN(t *testing.T) {
	const (
		uuid = "123e4567-e89b-12d3-a456-426614174000"
		hash = "0123456789abcdef0123456789abcdef"
	)
	allDigits := strings.Repeat("4", 32)
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"uuid then short sequence PAN", "uuid " + uuid + " 100 4242424242424242", "uuid " + uuid + " 100 ****4242"},
		{"hash then short sequence PAN", "hash " + hash + " 100 4242424242424242", "hash " + hash + " 100 ****4242"},
		{"all-digit 32 then short sequence PAN", "trace " + allDigits + " 100 4242424242424242", "trace " + allDigits + " 100 ****4242"},
		{"all-digit 32 then PAN then short token", "trace " + allDigits + " 4242424242424242 100", "trace " + allDigits + " ****4242 100"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaskText(tt.in)
			if got != tt.want {
				t.Errorf("MaskText(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if strings.Contains(got, "4242424242424242") {
				t.Errorf("MaskText(%q) leaked a raw PAN: %q", tt.in, got)
			}
		})
	}
}

// TestMaskJSONBytesMasksPANInShortSeparatorSequence pins the structured path
// for the B2 regression (no raw PAN retained, idempotent output).
func TestMaskJSONBytesMasksPANInShortSeparatorSequence(t *testing.T) {
	raw := []byte(`{"memo":"100 4242424242424242","trailing":"4242424242424242 100","tab":"100\t378282246310005","clean":"4242 100"}`)
	out, changed, err := MaskJSONBytes(raw)
	if err != nil {
		t.Fatalf("MaskJSONBytes: %v", err)
	}
	if !changed {
		t.Fatal("MaskJSONBytes reported no change for short separator-joined PANs")
	}
	for _, forbidden := range []string{"4242424242424242", "378282246310005"} {
		if bytes.Contains(out, []byte(forbidden)) {
			t.Errorf("MaskJSONBytes leaked %q: %s", forbidden, out)
		}
	}
	var decoded map[string]any
	if err := json.Unmarshal(out, &decoded); err != nil {
		t.Fatalf("decode MaskJSONBytes output: %v", err)
	}
	want := map[string]string{
		"memo":     "100 ****4242",
		"trailing": "****4242 100",
		"tab":      "100\t****0005",
		"clean":    "4242 100",
	}
	for key, wantValue := range want {
		if decoded[key] != wantValue {
			t.Errorf("MaskJSONBytes[%q] = %v, want %q", key, decoded[key], wantValue)
		}
	}
	again, changedAgain, err := MaskJSONBytes(out)
	if err != nil {
		t.Fatalf("MaskJSONBytes second pass: %v", err)
	}
	if changedAgain || !bytes.Equal(again, out) {
		t.Errorf("MaskJSONBytes not idempotent: changed=%v out=%s again=%s", changedAgain, out, again)
	}
}
