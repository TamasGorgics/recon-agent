// covers: FIN-60, FIN-61, FIN-62

package casefile

import (
	"strings"
	"testing"
)

const (
	lastFourIBAN = "NL91ABNA0417164300"
	lastFourPAN  = "4111 1111 1111 1111"
)

// TestRedactTextMasksIBANToLastFour pins IBAN last-four masking at the shared
// case-file/Slack choke point. Typical IBANs contain 13+ contiguous digits, so
// MaskIBANs must run before the full-PAN scanner: the whole token becomes
// ****last4 with no prefix or suffix leakage, while non-IBAN long digit runs
// still become [REDACTED-PAN].
func TestRedactTextMasksIBANToLastFour(t *testing.T) {
	tests := []struct {
		name      string
		iban      string
		want      string
		forbidden []string
	}{
		{"DE typical", "DE89370400440532013000", "****3000", []string{"DE89", "370400440532013000"}},
		{"FR typical", "FR1420041010050500013M02606", "****2606", []string{"FR14", "M02606", "20041010050500013"}},
		{"GB typical", "GB82WEST12345698765432", "****5432", []string{"GB82WEST", "12345698765432"}},
		{"NL short digit runs", lastFourIBAN, "****4300", []string{"NL91ABNA"}},
		{"MT short digit runs", "MT84MALT011000012345MTLCAST001S", "****001S", []string{"MT84MALT"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := "pay to " + test.iban + " today"
			want := "pay to " + test.want + " today"
			got := RedactText(input)
			if got != want {
				t.Fatalf("RedactText(%q) = %q, want %q", input, got, want)
			}
			if strings.Contains(got, test.iban) {
				t.Fatalf("RedactText(%q) = %q still contains the full IBAN", input, got)
			}
			for _, forbidden := range test.forbidden {
				if strings.Contains(got, forbidden) {
					t.Fatalf("RedactText(%q) = %q leaked IBAN fragment %q", input, got, forbidden)
				}
			}
			if strings.Contains(got, RedactedPAN) {
				t.Fatalf("RedactText(%q) = %q redacted a valid IBAN as a PAN", input, got)
			}
			if again := RedactText(got); again != got {
				t.Fatalf("RedactText is not idempotent: %q then %q", got, again)
			}
		})
	}
}

// TestRedactTextMasksAdjacentIBANAndPAN pins the blocker regression at the
// shared case-file/Slack choke point: an IBAN immediately followed by a PAN
// separated by space, tab, newline or hyphen may be over-masked into a hybrid
// marker, but no raw PAN or IBAN fragment may survive.
func TestRedactTextMasksAdjacentIBANAndPAN(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		forbidden []string
	}{
		{
			name:      "DE space",
			input:     "pay DE89370400440532013000 4242424242424242 today",
			forbidden: []string{"4242424242424242", "DE89370400440532013000", "DE89"},
		},
		{
			name:      "DE tab",
			input:     "pay DE89370400440532013000\t4242424242424242 today",
			forbidden: []string{"4242424242424242", "DE89370400440532013000", "DE89"},
		},
		{
			name:      "DE newline",
			input:     "pay DE89370400440532013000\n4242424242424242 today",
			forbidden: []string{"4242424242424242", "DE89370400440532013000", "DE89"},
		},
		{
			name:      "DE hyphen",
			input:     "pay DE89370400440532013000-4242424242424242 today",
			forbidden: []string{"4242424242424242", "DE89370400440532013000", "DE89"},
		},
		{
			name:      "DE spaced PAN",
			input:     "pay DE89370400440532013000 4111 1111 1111 1111 today",
			forbidden: []string{"4111 1111 1111 1111", "4111111111111111", "4111", "DE89370400440532013000", "DE89"},
		},
		{
			name:      "GB space",
			input:     "pay GB82WEST12345698765432 4242424242424242 today",
			forbidden: []string{"4242424242424242", "GB82WEST12345698765432", "GB82WEST"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := RedactText(test.input)
			for _, forbidden := range test.forbidden {
				if strings.Contains(got, forbidden) {
					t.Fatalf("RedactText(%q) = %q leaked %q", test.input, got, forbidden)
				}
			}
			if !strings.Contains(got, RedactedPAN) && !strings.Contains(got, "****4242") && !strings.Contains(got, "****1111") {
				t.Fatalf("RedactText(%q) = %q has no masked PAN marker", test.input, got)
			}
			if !strings.Contains(got, "****") {
				t.Fatalf("RedactText(%q) = %q has no last-four marker", test.input, got)
			}
			if again := RedactText(got); again != got {
				t.Fatalf("RedactText is not idempotent: %q then %q", got, again)
			}
		})
	}
}

// TestBuildMasksAdjacentIBANAndPAN drives the Build/RenderHTML path with an
// IBAN immediately followed by a PAN and asserts no raw value reaches the
// rendered report.
func TestBuildMasksAdjacentIBANAndPAN(t *testing.T) {
	const (
		iban = "DE89370400440532013000"
		pan  = "4242424242424242"
	)
	input := loadFixture(t)
	for index := range input.Proposals {
		input.Proposals[index].Proposal.Rationale = "please pay " + iban + " " + pan + " now"
	}
	file, err := Build(input, newFixtureClock())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if file.Proposal == nil {
		t.Fatal("Build returned no proposal")
	}
	if got, want := file.Proposal.Rationale, "please pay ****[REDACTED-PAN] now"; got != want {
		t.Fatalf("proposal rationale = %q, want %q", got, want)
	}
	for _, forbidden := range []string{iban, pan, "DE89"} {
		if strings.Contains(file.Proposal.Rationale, forbidden) {
			t.Fatalf("proposal rationale leaked %q: %q", forbidden, file.Proposal.Rationale)
		}
	}
	html, err := RenderHTML(file)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	text := string(html)
	for _, forbidden := range []string{iban, pan, "DE89"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("rendered case file leaked %q", forbidden)
		}
	}
	if !strings.Contains(text, "[REDACTED-PAN]") {
		t.Fatal("rendered case file is missing the masked PAN marker")
	}
}

// TestRedactTextKeepsPANAsRedactedPANMarker proves the existing pinned
// full-PAN behavior wins over last-four masking.
func TestRedactTextKeepsPANAsRedactedPANMarker(t *testing.T) {
	for _, pan := range []string{lastFourPAN, "4111111111111111"} {
		input := "card " + pan + " iban " + lastFourIBAN
		got := RedactText(input)
		if !strings.Contains(got, RedactedPAN) {
			t.Fatalf("RedactText(%q) = %q, want %s", input, got, RedactedPAN)
		}
		if strings.Contains(got, "****1111") {
			t.Fatalf("RedactText(%q) = %q downgraded a PAN to last-four", input, got)
		}
		for _, forbidden := range []string{"4111", "1111 1111", "1111111111111111"} {
			if strings.Contains(got, forbidden) {
				t.Fatalf("RedactText(%q) = %q leaked PAN fragment %q", input, got, forbidden)
			}
		}
		if !strings.Contains(got, "****4300") {
			t.Fatalf("RedactText(%q) = %q did not mask the IBAN to last-four", input, got)
		}
	}
}

// TestRedactTextLastFourPreservesIdentifiersAmountsAndAccountCodes keeps the
// traceability and ledger boundaries intact around the new masking step.
func TestRedactTextLastFourPreservesIdentifiersAmountsAndAccountCodes(t *testing.T) {
	const (
		uuid = "550e8400-e29b-41d4-a716-446655440000"
		hash = "12345678901234567890123456789012"
	)
	input := strings.Join([]string{
		"uuid=" + uuid,
		"hash=" + hash,
		"amount=123456.78",
		"minor=500",
		"at=2026-11-19T12:00:00Z",
		"account=psp_clearing_usd",
	}, " ")
	if got := RedactText(input); got != input {
		t.Fatalf("RedactText changed preserved fields:\n got %q\nwant %q", got, input)
	}
}

func TestRedactTextLastFourIsIdempotent(t *testing.T) {
	input := "card " + lastFourPAN + " iban " + lastFourIBAN +
		" uuid 550e8400-e29b-41d4-a716-446655440000"
	once := RedactText(input)
	if !strings.Contains(once, RedactedPAN) || !strings.Contains(once, "****4300") {
		t.Fatalf("RedactText(%q) = %q, want both PAN and IBAN markers", input, once)
	}
	if twice := RedactText(once); twice != once {
		t.Fatalf("RedactText is not idempotent: %q then %q", once, twice)
	}
}

// TestBuildRedactsIBANToLastFour drives the case-file report call path through
// Build and RenderHTML rather than only the free-text helper, including
// typical IBANs whose digit runs exceed the full-PAN scanner threshold.
func TestBuildRedactsIBANToLastFour(t *testing.T) {
	tests := []struct {
		name      string
		iban      string
		want      string
		forbidden []string
	}{
		{"NL short digit runs", lastFourIBAN, "****4300", []string{"NL91ABNA"}},
		{"DE typical", "DE89370400440532013000", "****3000", []string{"DE89", "370400440532013000"}},
		{"FR typical", "FR1420041010050500013M02606", "****2606", []string{"FR14", "M02606", "20041010050500013"}},
		{"GB typical", "GB82WEST12345698765432", "****5432", []string{"GB82WEST", "12345698765432"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := loadFixture(t)
			for index := range input.Proposals {
				input.Proposals[index].Proposal.Rationale = "please pay " + test.iban + " now"
				input.Proposals[index].Proposal.Evidence = append(
					input.Proposals[index].Proposal.Evidence, "ext:psp_x:"+test.iban)
			}
			file, err := Build(input, newFixtureClock())
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if file.Proposal == nil {
				t.Fatal("Build returned no proposal")
			}
			if got, want := file.Proposal.Rationale, "please pay "+test.want+" now"; got != want {
				t.Fatalf("proposal rationale = %q, want %q", got, want)
			}
			maskedRef := "ext:psp_x:" + test.want
			foundRef := false
			for _, item := range file.Evidence {
				if item.SourceRef == maskedRef || item.ID == maskedRef {
					foundRef = true
				}
				if item.SourceRef == maskedRef && item.ID != maskedRef {
					t.Fatalf("evidence ID = %q, want masked ref %q", item.ID, maskedRef)
				}
				for field, value := range map[string]string{
					"id": item.ID, "source ref": item.SourceRef, "snippet": item.Snippet,
				} {
					if strings.Contains(value, test.iban) {
						t.Fatalf("evidence %s leaked the full IBAN: %q", field, value)
					}
					for _, forbidden := range test.forbidden {
						if strings.Contains(value, forbidden) {
							t.Fatalf("evidence %s leaked IBAN fragment %q: %q", field, forbidden, value)
						}
					}
				}
			}
			if !foundRef {
				t.Fatalf("Build did not keep the masked IBAN evidence ref %q", maskedRef)
			}
			html, err := RenderHTML(file)
			if err != nil {
				t.Fatalf("RenderHTML: %v", err)
			}
			text := string(html)
			if strings.Contains(text, test.iban) {
				t.Fatalf("rendered case file leaked the full IBAN %q", test.iban)
			}
			for _, forbidden := range test.forbidden {
				if strings.Contains(text, forbidden) {
					t.Fatalf("rendered case file leaked IBAN fragment %q", forbidden)
				}
			}
			if !strings.Contains(text, test.want) {
				t.Fatalf("rendered case file is missing the last-four IBAN marker %q", test.want)
			}
			if !strings.Contains(text, input.Case.ID) {
				t.Fatalf("rendered case file lost the case UUID %q", input.Case.ID)
			}
		})
	}
}
