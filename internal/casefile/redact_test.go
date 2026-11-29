package casefile

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestRedactTextMasksPANSequences(t *testing.T) {
	cases := []string{
		"card 4111 1111 1111 1111 on file",
		"card 4111-1111-1111-1111 on file",
		"card 4111111111111111 on file",
		"13 digits 1234567890123 end",
		"19 digits 1234567890123456789 end",
	}
	for _, input := range cases {
		got := RedactText(input)
		if !strings.Contains(got, RedactedPAN) {
			t.Fatalf("RedactText(%q) = %q, want %s", input, got, RedactedPAN)
		}
		for _, digits := range []string{"4111", "1234567890123", "1234567890123456789"} {
			if strings.Contains(strings.ReplaceAll(strings.ReplaceAll(got, " ", ""), "-", ""), digits) {
				t.Fatalf("RedactText(%q) = %q still contains %q", input, got, digits)
			}
		}
	}
}

func TestRedactTextKeepsNonPANRuns(t *testing.T) {
	// A 32+ hex string is a trace id/hash and must survive even when every
	// character is a digit; anything below 13 digits is not a PAN.
	for _, input := range []string{"123456789012", "12345678901234567890123456789012"} {
		if got := RedactText(input); got != input {
			t.Fatalf("RedactText(%q) = %q, want unchanged", input, got)
		}
	}
}

// TestRedactTextMasksSeparatorVariantPANs covers every separator the PAN
// scanner accepts, including repeated and mixed separators. The expected
// output keeps the surrounding words and contains no digit at all.
func TestRedactTextMasksSeparatorVariantPANs(t *testing.T) {
	cases := []struct {
		name    string
		pan     string
		compact string
	}{
		{"spaces", "4111 1111 1111 1111", "4111111111111111"},
		{"hyphens", "4111-1111-1111-1111", "4111111111111111"},
		{"dots", "4111.1111.1111.1111", "4111111111111111"},
		{"tabs", "4111\t1111\t1111\t1111", "4111111111111111"},
		{"newlines", "4111\n1111\n1111\n1111", "4111111111111111"},
		{"carriage returns", "4111\r1111\r1111\r1111", "4111111111111111"},
		{"double spaces", "4111  1111  1111  1111", "4111111111111111"},
		{"nbspan", "4111\u00a01111\u00a01111\u00a01111", "4111111111111111"},
		{"underscores", "4111_1111_1111_1111", "4111111111111111"},
		{"slashes", "4111/1111/1111/1111", "4111111111111111"},
		{"mixed repeats", "4111 .\t1111__1111//1111", "4111111111111111"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			input := "card " + test.pan + " on file"
			got := RedactText(input)
			if !strings.HasPrefix(got, "card ") || !strings.HasSuffix(got, " on file") {
				t.Fatalf("RedactText(%q) = %q, surrounding text was not preserved", input, got)
			}
			if !strings.Contains(got, RedactedPAN) {
				t.Fatalf("RedactText(%q) = %q, want %s", input, got, RedactedPAN)
			}
			if strings.ContainsAny(got, "0123456789") {
				t.Fatalf("RedactText(%q) = %q still contains card digits (compact %q)", input, got, test.compact)
			}
		})
	}
}

// TestRedactTextMasksLongDigitRuns pins the no-upper-bound rule: a run of 13
// or more digits is redacted until a 32+ hex identifier claims it.
func TestRedactTextMasksLongDigitRuns(t *testing.T) {
	runs := []string{
		"12345678901234567890",
		"123456789012345678901",
		strings.Repeat("1", 31),
	}
	for _, run := range runs {
		input := "card " + run + " end"
		if got := RedactText(input); got != "card "+RedactedPAN+" end" {
			t.Fatalf("RedactText(%q) = %q, want %q", input, got, "card "+RedactedPAN+" end")
		}
	}
}

// TestRedactTextPreservesProtectedIdentifiers pins the exact shape the evidence
// refs and trace ids rely on. A UUID is protected regardless of its version
// nibble, and a 32+ hex string is protected even when it is all digits.
func TestRedactTextPreservesProtectedIdentifiers(t *testing.T) {
	identifiers := []string{
		"11111111-1111-1111-a111-aaaaaaaaaaaa",
		"12345678-1234-1234-9abc-123456789abc",
		"ledger_txn:11111111-1111-1111-a111-aaaaaaaaaaaa",
		"trace:12345678901234567890123456789012",
		"hash:ABCDEF0123456789ABCDEF0123456789",
		"digits:12345678901234567890123456789012",
	}
	for _, input := range identifiers {
		if got := RedactText(input); got != input {
			t.Fatalf("RedactText(%q) = %q, want byte-identical preservation", input, got)
		}
	}
}

// TestRedactTextRedactsPANBesideProtectedUUID proves the PAN scanner stops at
// a protected UUID boundary instead of swallowing and splitting its first
// digit groups.
func TestRedactTextRedactsPANBesideProtectedUUID(t *testing.T) {
	const uuid = "11111111-1111-1111-a111-aaaaaaaaaaaa"
	for _, input := range []string{
		"4111111111111111 " + uuid,
		"4111111111111111" + uuid,
	} {
		want := RedactedPAN + input[16:]
		if got := RedactText(input); got != want {
			t.Fatalf("RedactText(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRedactTextRedactsMemoLines(t *testing.T) {
	input := "visible before\ncustomer memo: card 4111 1111 1111 1111 do not print\nvisible after"
	got := RedactText(input)
	if !strings.Contains(got, RedactedMemo) {
		t.Fatalf("RedactText memo output = %q, want %s", got, RedactedMemo)
	}
	for _, forbidden := range []string{"customer memo", "do not print", "4111 1111 1111 1111", "4111111111111111"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("RedactText output contains %q: %q", forbidden, got)
		}
	}
	if !strings.Contains(got, "visible before") || !strings.Contains(got, "visible after") {
		t.Fatalf("RedactText dropped non-memo lines: %q", got)
	}
}

func TestRedactTextBoundsAndStripsControlCharacters(t *testing.T) {
	got := RedactText("start\x00\x1b mid\nnext " + strings.Repeat("a", MaxRedactedRunes*2))
	if utf8.RuneCountInString(got) > MaxRedactedRunes {
		t.Fatalf("redacted text has %d runes, want <= %d", utf8.RuneCountInString(got), MaxRedactedRunes)
	}
	for _, r := range got {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			t.Fatalf("redacted text still contains control rune %U", r)
		}
	}
}

// overlapSuffix is the UUID-shaped tail from adversary BLOCKER 1. Its first
// eight characters are hex digits, so an unanchored match starts inside the
// PAN digit run.
const overlapSuffix = "-1111-1111-a111-aaaaaaaaaaaa"

func overlapPAN(digits int) string {
	return strings.Repeat("4", digits) + overlapSuffix
}

// TestRedactTextMasksOverlappingIdentifierPANs pins the BLOCKER 1 overlap
// class: a UUID-shaped suffix or prefix that shares a hex-contiguous boundary
// with a PAN run must not shield the PAN from the scanner. The PAN lengths
// cover the 13-20 digit boundary the spec calls out.
func TestRedactTextMasksOverlappingIdentifierPANs(t *testing.T) {
	cases := []struct {
		name  string
		input string
		pan   string
	}{
		{"13 digit pan", overlapPAN(13), strings.Repeat("4", 13)},
		{"14 digit pan", overlapPAN(14), strings.Repeat("4", 14)},
		{"15 digit pan", overlapPAN(15), strings.Repeat("4", 15)},
		{"16 digit pan", overlapPAN(16), strings.Repeat("4", 16)},
		{"19 digit pan", overlapPAN(19), strings.Repeat("4", 19)},
		{"20 digit pan", overlapPAN(20), strings.Repeat("4", 20)},
		{"uuid prefix completing pan", "aaaaaaaa-aaaa-aaaa-aaaa-4111111111111111", "4111111111111111"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := RedactText(test.input)
			if got == test.input {
				t.Fatalf("RedactText(%q) = %q, want the overlapping PAN masked", test.input, got)
			}
			if strings.Contains(got, test.pan) || strings.Contains(stripPANFormatting(got), test.pan) {
				t.Fatalf("RedactText(%q) = %q still contains raw PAN %q", test.input, got, test.pan)
			}
			if containsDigitRun(got, 13) {
				t.Fatalf("RedactText(%q) = %q still contains a 13+ digit run", test.input, got)
			}
			if !strings.Contains(got, RedactedPAN) {
				t.Fatalf("RedactText(%q) = %q, want %s", test.input, got, RedactedPAN)
			}
		})
	}
}

// TestRedactTextPreservesIdentifiersAtHexBoundaries keeps the documented
// traceability contract around the boundary gate: standalone UUIDs, ledger
// refs, and 32/64-hex ids stay byte-identical, including a UUID directly after
// an already-masked PAN marker.
func TestRedactTextPreservesIdentifiersAtHexBoundaries(t *testing.T) {
	identifiers := []string{
		"11111111-1111-1111-a111-aaaaaaaaaaaa",
		"ledger_txn:11111111-1111-1111-a111-aaaaaaaaaaaa",
		"[REDACTED-PAN]11111111-1111-1111-a111-aaaaaaaaaaaa",
		"[REDACTED-PAN] 550e8400-e29b-41d4-a716-446655440000",
		"uuid-ref: 550e8400-e29b-41d4-a716-446655440000",
		"urn:uuid:550e8400-e29b-41d4-a716-446655440000",
		"12345678901234567890123456789012",
		strings.Repeat("7", 64),
	}
	for _, input := range identifiers {
		if got := RedactText(input); got != input {
			t.Fatalf("RedactText(%q) = %q, want byte-identical preservation", input, got)
		}
	}
}

// TestRedactTextRedactsPANBesideStandaloneUUID covers non-overlapping
// adjacency in both orders: the PAN is masked and the identifier survives
// byte-for-byte.
func TestRedactTextRedactsPANBesideStandaloneUUID(t *testing.T) {
	const pan = "4111111111111111"
	const uuid = "550e8400-e29b-41d4-a716-446655440000"
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"space pan then uuid", pan + " " + uuid, RedactedPAN + " " + uuid},
		{"tab pan then uuid", pan + "\t" + uuid, RedactedPAN + "\t" + uuid},
		{"newline pan then uuid", pan + "\n" + uuid, RedactedPAN + "\n" + uuid},
		{"comma pan then uuid", pan + "," + uuid, RedactedPAN + "," + uuid},
		{"colon pan then uuid", pan + ":" + uuid, RedactedPAN + ":" + uuid},
		{"space uuid then pan", uuid + " " + pan, uuid + " " + RedactedPAN},
		{"colon uuid then pan", uuid + ":" + pan, uuid + ":" + RedactedPAN},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := RedactText(test.input); got != test.want {
				t.Fatalf("RedactText(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

// TestRedactTextRedactsSeparatedPANBesideCompactUUID covers the boundary-gate
// exception: a PAN split by accepted separators and followed immediately by an
// identifier is masked before the scanner reaches the protected span, and the
// identifier survives.
func TestRedactTextRedactsSeparatedPANBesideCompactUUID(t *testing.T) {
	const uuid = "550e8400-e29b-41d4-a716-446655440000"
	for _, pan := range []string{
		"4111-1111-1111-1111",
		"4111 1111 1111 1111",
		"4111.1111.1111.1111",
		"4111\u00a01111\u00a01111\u00a01111",
	} {
		input := pan + uuid
		if got, want := RedactText(input), RedactedPAN+uuid; got != want {
			t.Fatalf("RedactText(%q) = %q, want %q", input, got, want)
		}
	}
}

// TestBuildRedactsOverlappingIdentifierPANs pins the overlap fix at the
// case-file boundary for every spec PAN length: the rationale, evidence
// SourceRef/Snippet, and rendered HTML must not carry the raw PAN.
func TestBuildRedactsOverlappingIdentifierPANs(t *testing.T) {
	type buildCase struct {
		name    string
		overlap string
		pan     string
	}
	cases := make([]buildCase, 0, 7)
	for _, digits := range []int{13, 14, 15, 16, 19, 20} {
		cases = append(cases, buildCase{
			name:    fmt.Sprintf("%d digit pan", digits),
			overlap: overlapPAN(digits),
			pan:     strings.Repeat("4", digits),
		})
	}
	cases = append(cases, buildCase{
		name:    "uuid prefix completing pan",
		overlap: "aaaaaaaa-aaaa-aaaa-aaaa-4111111111111111",
		pan:     "4111111111111111",
	})
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			input := loadFixture(t)
			for index := range input.Proposals {
				input.Proposals[index].Proposal.Rationale = "card " + test.overlap + " end"
				input.Proposals[index].Proposal.Evidence = []string{"ext:psp_a:" + test.overlap}
			}
			file, err := Build(input, newFixtureClock())
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if file.Proposal == nil {
				t.Fatal("Build returned no proposal")
			}
			if got := file.Proposal.Rationale; strings.Contains(got, test.pan) || containsDigitRun(got, 13) || !strings.Contains(got, RedactedPAN) {
				t.Fatalf("proposal rationale leaked the overlap PAN: %q", got)
			}
			markerSeen := false
			for _, item := range file.Evidence {
				for name, value := range map[string]string{"source ref": item.SourceRef, "snippet": item.Snippet} {
					if strings.Contains(value, test.pan) || containsDigitRun(value, 13) {
						t.Fatalf("evidence %s leaked the overlap PAN: %q", name, value)
					}
					if strings.Contains(value, RedactedPAN) {
						markerSeen = true
					}
				}
			}
			if !markerSeen {
				t.Fatal("Build did not mask the overlapping evidence ref")
			}
			html, err := RenderHTML(file)
			if err != nil {
				t.Fatalf("RenderHTML: %v", err)
			}
			text := string(html)
			if strings.Contains(text, test.overlap) || strings.Contains(text, test.pan) || containsDigitRun(text, 13) {
				t.Fatal("rendered HTML leaked the overlap PAN")
			}
			if !strings.Contains(text, RedactedPAN) {
				t.Fatalf("rendered HTML is missing %s", RedactedPAN)
			}
		})
	}
}

// stripPANFormatting removes every separator the PAN scanner accepts so a test
// can prove a formatted PAN cannot hide behind separators.
func stripPANFormatting(value string) string {
	return strings.NewReplacer(
		" ", "", "\t", "", "\n", "", "\r", "", ".", "", "-", "", "_", "", "/", "", "\u00a0", "",
	).Replace(value)
}

// containsDigitRun reports whether value contains min or more consecutive
// ASCII digits.
func containsDigitRun(value string, min int) bool {
	run := 0
	for index := 0; index < len(value); index++ {
		if value[index] >= '0' && value[index] <= '9' {
			run++
			if run >= min {
				return true
			}
			continue
		}
		run = 0
	}
	return false
}
