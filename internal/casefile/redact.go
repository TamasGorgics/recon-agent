package casefile

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TamasGorgics/recon-agent/internal/redact"
)

// RedactedPAN replaces a detected primary account number.
const RedactedPAN = "[REDACTED-PAN]"

// RedactedMemo replaces a whole line carrying a known memo marker.
const RedactedMemo = "[REDACTED-MEMO]"

// MaxRedactedRunes bounds every redacted free-text field.
const MaxRedactedRunes = 4000

const truncationSuffix = " [truncated]"

// memoMarkers are the synthetic and production markers that identify a line as
// memo text. Matching is case-insensitive; the whole line is dropped so the
// marker and everything it introduces cannot leak.
var memoMarkers = []string{
	"customer memo:",
	"card memo:",
	"internal memo:",
	"memo:",
	"note to self:",
	"do not print",
}

// RedactText removes known memo lines, masks mod-97-valid IBAN tokens to
// last-four before full-PAN redaction, replaces remaining 13+ digit PAN runs
// with RedactedPAN, strips control characters, applies shared last-four
// masking to anything still unmasked, and bounds the result. It is applied
// inside Build to every untrusted string, so no caller or renderer can bypass
// the hook.
func RedactText(value string) string {
	return redactMax(value, MaxRedactedRunes)
}

func redactMax(value string, max int) string {
	if max <= 0 {
		return ""
	}
	value = stripControl(value)
	value = redactMemoLines(value)
	value = redact.MaskIBANs(value)
	value = redactPANs(value)
	value = redact.MaskText(value)
	value = strings.TrimSpace(value)
	return truncateRunes(value, max)
}

func stripControl(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, value)
}

func redactMemoLines(value string) string {
	lines := strings.Split(value, "\n")
	for index, line := range lines {
		lower := strings.ToLower(line)
		for _, marker := range memoMarkers {
			if strings.Contains(lower, marker) {
				lines[index] = RedactedMemo
				break
			}
		}
	}
	return strings.Join(lines, "\n")
}

// protectedIdentifierPattern matches values that must survive PAN masking
// byte-for-byte: a UUID with any version nibble, and a 32+ hex trace id or
// hash (including an all-digit one). The UUID alternative is first so the
// scanner never sees the digits inside one as a card run.
var protectedIdentifierPattern = regexp.MustCompile(
	`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|[0-9a-fA-F]{32,}`)

// redactPANs masks every run of 13 or more digits joined by PAN separators,
// with no upper digit bound, and copies protected identifiers verbatim. A
// protected span terminates a run, so a UUID is never split or masked.
//
// The 32+ hex protection deliberately wins over PAN masking for all-digit
// strings: the same free-text fields carry trace ids, config hashes and
// signatures, and corrupting those breaks evidence traceability.
func redactPANs(value string) string {
	protected := protectedIdentifierSpans(value)
	var builder strings.Builder
	builder.Grow(len(value))
	span := 0
	for index := 0; index < len(value); {
		if span < len(protected) && index == protected[span][0] {
			builder.WriteString(value[index:protected[span][1]])
			index = protected[span][1]
			span++
			continue
		}
		if !isASCIIDigit(value[index]) {
			builder.WriteByte(value[index])
			index++
			continue
		}
		start := index
		digits := 0
		lastDigit := index - 1
		for index < len(value) {
			if span < len(protected) && index == protected[span][0] {
				break
			}
			if isASCIIDigit(value[index]) {
				digits++
				lastDigit = index
				index++
				continue
			}
			next := skipPANSeparators(value, index)
			if next == index || next >= len(value) || !isASCIIDigit(value[next]) {
				break
			}
			if span < len(protected) && next == protected[span][0] {
				break
			}
			index = next
		}
		if digits >= 13 {
			builder.WriteString(RedactedPAN)
		} else {
			builder.WriteString(value[start : lastDigit+1])
		}
		index = lastDigit + 1
	}
	return builder.String()
}

// protectedIdentifierSpans returns the identifier spans the PAN scanner must
// copy verbatim. A candidate is protected only when it does not merge with a
// hex run on either side; otherwise the separator-tolerant PAN scanner owns the
// whole overlapping digit run and masks it.
//
// The one exception is a candidate immediately preceded by a run of 13 or more
// digits (possibly PAN-separated): the scanner masks that complete run before
// reaching the span, which is the documented PAN-next-to-identifier adjacency
// (<pan><uuid>). Without the exception, dropping the span would let the PAN
// scanner swallow the identifier's leading digit groups.
func protectedIdentifierSpans(value string) [][]int {
	spans := protectedIdentifierPattern.FindAllStringIndex(value, -1)
	protected := make([][]int, 0, len(spans))
	for _, span := range spans {
		if protectedSpanValid(value, span[0], span[1]) {
			protected = append(protected, span)
		}
	}
	return protected
}

// protectedSpanValid reports whether the span [start,end) starts and ends on a
// hex-token boundary. A hex byte at either boundary means the match overlaps a
// digit run that the PAN scanner must own; the span is dropped so the scanner
// masks the whole run.
func protectedSpanValid(value string, start, end int) bool {
	if start > 0 && isHexByte(value[start-1]) {
		if !isASCIIDigit(value[start-1]) || maskableDigitsBefore(value, start) < 13 {
			return false
		}
	}
	if end < len(value) && isHexByte(value[end]) {
		return false
	}
	return true
}

// maskableDigitsBefore counts the digits the PAN scanner would see in the run
// that ends exactly at start. It walks back over digits and accepted PAN
// separators, so a separated PAN is recognised the same way the forward scan
// recognises it.
func maskableDigitsBefore(value string, start int) int {
	digits := 0
	index := start
	for index > 0 {
		if isASCIIDigit(value[index-1]) {
			digits++
			index--
			continue
		}
		previous := index
		for previous > 0 {
			width := panSeparatorWidthBefore(value, previous)
			if width == 0 {
				break
			}
			previous -= width
		}
		if previous == index || previous == 0 || !isASCIIDigit(value[previous-1]) {
			break
		}
		index = previous
	}
	return digits
}

// panSeparatorWidthBefore reports the byte width of an accepted PAN separator
// ending immediately before index.
func panSeparatorWidthBefore(value string, index int) int {
	if index <= 0 {
		return 0
	}
	switch value[index-1] {
	case ' ', '\t', '\n', '\r', '.', '-', '_', '/':
		return 1
	}
	if index >= 2 && value[index-2] == 0xc2 && value[index-1] == 0xa0 {
		return 2
	}
	return 0
}

// skipPANSeparators advances over any run of accepted PAN separators. It
// returns the input index unchanged when the next byte is not a separator.
func skipPANSeparators(value string, index int) int {
	for index < len(value) {
		width := panSeparatorWidth(value, index)
		if width == 0 {
			return index
		}
		index += width
	}
	return index
}

// panSeparatorWidth reports the byte width of an accepted PAN separator at
// index: space, tab, newline, carriage return, NBSP, dot, hyphen, underscore
// or slash. Repeated separators are consumed by skipPANSeparators.
func panSeparatorWidth(value string, index int) int {
	switch value[index] {
	case ' ', '\t', '\n', '\r', '.', '-', '_', '/':
		return 1
	}
	if strings.HasPrefix(value[index:], "\u00a0") {
		return len("\u00a0")
	}
	return 0
}

func isASCIIDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func isHexByte(value byte) bool {
	return isASCIIDigit(value) || (value >= 'a' && value <= 'f') || (value >= 'A' && value <= 'F')
}

func truncateRunes(value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	suffix := []rune(truncationSuffix)
	if max <= len(suffix) {
		return string(runes[:max])
	}
	return string(runes[:max-len(suffix)]) + truncationSuffix
}
