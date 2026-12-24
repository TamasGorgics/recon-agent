package redact

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/TamasGorgics/recon-agent/internal/llm"
)

// LastFourMarker prefixes every last-four masked value. A masked value is the
// marker followed by at most the original value's last four runes.
const LastFourMarker = "****"

const (
	markerRedacted     = "[REDACTED]"
	markerRedactedPAN  = "[REDACTED-PAN]"
	markerRedactedMemo = "[REDACTED-MEMO]"
)

const (
	minPANDigits = 13
	maxPANDigits = 19
)

// LastFour masks value to LastFourMarker plus its last four runes. It trims
// nothing. Values that already carry a mask (LastFourMarker followed by at
// most four runes) or one of the existing redaction markers are returned
// unchanged, so repeated calls are idempotent. A non-empty value of four or
// fewer runes becomes LastFourMarker alone; the empty value also becomes
// LastFourMarker.
func LastFour(value string) string {
	switch value {
	case markerRedacted, markerRedactedPAN, markerRedactedMemo:
		return value
	}
	if rest, ok := strings.CutPrefix(value, LastFourMarker); ok && utf8.RuneCountInString(rest) <= 4 {
		return value
	}
	runes := []rune(value)
	if len(runes) <= 4 {
		return LastFourMarker
	}
	return LastFourMarker + string(runes[len(runes)-4:])
}

// IsLuhnValid reports whether digits is a non-empty string of ASCII digits
// with a valid Luhn check digit. It applies no length bound.
func IsLuhnValid(digits string) bool {
	if digits == "" {
		return false
	}
	sum := 0
	double := false
	for index := len(digits) - 1; index >= 0; index-- {
		value := digits[index]
		if value < '0' || value > '9' {
			return false
		}
		digit := int(value - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}
	return sum%10 == 0
}

// ibanPattern is the ISO 13616 shape: two upper-case country letters, two
// check digits, and 11 to 30 upper-case alphanumerics (15 to 32 characters).
var ibanPattern = regexp.MustCompile(`^[A-Z]{2}[0-9]{2}[A-Z0-9]{11,30}$`)

// IsValidIBAN reports whether s matches the IBAN shape and passes the ISO
// 13616 mod-97 check. The input is not trimmed or case-folded: lower-case or
// spaced forms are rejected.
func IsValidIBAN(s string) bool {
	if !ibanPattern.MatchString(s) {
		return false
	}
	// Move the first four characters to the end (implicitly, by iterating
	// s[4:] then s[:4]) and expand A..Z to 10..35 while reducing mod 97.
	remainder := 0
	for index := 4; index < len(s); index++ {
		remainder = ibanMod97Step(remainder, s[index])
	}
	for index := 0; index < 4; index++ {
		remainder = ibanMod97Step(remainder, s[index])
	}
	return remainder == 1
}

func ibanMod97Step(remainder int, char byte) int {
	if char >= '0' && char <= '9' {
		return (remainder*10 + int(char-'0')) % 97
	}
	return (remainder*100 + int(char-'A') + 10) % 97
}

// MaskText returns s with Luhn-valid 13-19 digit PAN runs and mod-97-valid
// IBAN tokens replaced by LastFourMarker plus their last four digits or
// characters. Runs are joined by the PAN separators accepted by
// internal/casefile (space, tab, LF, CR, NBSP, '.', '-', '_', '/'). A
// contiguous digit group longer than 19 digits is never part of a PAN and acts
// as a boundary, so it cannot swallow a preceding or following PAN. Every
// separator-joined sequence of digit groups is searched for Luhn-valid 13-19
// digit windows of whole groups (non-overlapping, selected right to left so a
// trailing window is preferred and the longest window wins for the same end),
// whether the sequence totals 13 or more than 19 digits; a valid PAN group
// next to other digits is therefore masked too. Protected identifiers
// (UUIDs and 32+ hex strings) are copied verbatim and never scanned.
// Everything else is left unchanged, and the function is idempotent.
func MaskText(s string) string {
	return applySpans(s, maskSpans(s))
}

// MaskIBANs returns s with every mod-97-valid IBAN token replaced by
// LastFourMarker plus its last four characters. Token boundaries and protected
// identifiers follow MaskText: UUIDs and 32+ hex strings are copied verbatim
// and never scanned, only contiguous ASCII alphanumeric tokens that pass
// IsValidIBAN are masked, and everything else (including PAN runs) is left
// unchanged. The function is idempotent.
func MaskIBANs(s string) string {
	ibans := scanIBANs(s, protectedIdentifierSpans(s))
	if len(ibans) == 0 {
		return s
	}
	spans := make([]textSpan, len(ibans))
	for index, iban := range ibans {
		spans[index] = textSpan{start: iban.start, end: iban.end, replacement: iban.masked}
	}
	return applySpans(s, spans)
}

func applySpans(s string, spans []textSpan) string {
	if len(spans) == 0 {
		return s
	}
	var builder strings.Builder
	builder.Grow(len(s))
	last := 0
	for _, span := range spans {
		builder.WriteString(s[last:span.start])
		builder.WriteString(span.replacement)
		last = span.end
	}
	builder.WriteString(s[last:])
	return builder.String()
}

// MaskJSON deep-walks map[string]any and []any values. Keys and non-string
// scalars (numbers, booleans, nil) are preserved. For each string value, an
// account-like key (lower-cased, with '_' and '-' stripped, in the fixed set
// pan, primaryaccountnumber, cardnumber, accountnumber, bankaccount,
// bankaccountnumber, iban, routingnumber, sortcode, customeraccount) is
// masked with LastFour; every other string value goes through MaskText. The
// input value is not mutated: a changed container is returned as a copy.
// The boolean result reports whether any string value changed.
func MaskJSON(value any) (any, bool) {
	switch typed := value.(type) {
	case string:
		masked := MaskText(typed)
		return masked, masked != typed
	case map[string]any:
		var out map[string]any
		for key, child := range typed {
			masked, changed := maskJSONChild(key, child)
			if !changed {
				continue
			}
			if out == nil {
				out = make(map[string]any, len(typed))
				for originalKey, originalValue := range typed {
					out[originalKey] = originalValue
				}
			}
			out[key] = masked
		}
		if out == nil {
			return typed, false
		}
		return out, true
	case []any:
		var out []any
		for index, child := range typed {
			masked, changed := maskJSONChild("", child)
			if !changed {
				continue
			}
			if out == nil {
				out = make([]any, len(typed))
				copy(out, typed)
			}
			out[index] = masked
		}
		if out == nil {
			return typed, false
		}
		return out, true
	default:
		return value, false
	}
}

func maskJSONChild(key string, value any) (any, bool) {
	if text, ok := value.(string); ok {
		var masked string
		if isAccountLikeKey(key) {
			masked = LastFour(text)
		} else {
			masked = MaskText(text)
		}
		return masked, masked != text
	}
	return MaskJSON(value)
}

// accountLikeKeys is the fixed key set masked with LastFour. Keys are compared
// after lower-casing and stripping '_' and '-'.
var accountLikeKeys = map[string]struct{}{
	"pan":                  {},
	"primaryaccountnumber": {},
	"cardnumber":           {},
	"accountnumber":        {},
	"bankaccount":          {},
	"bankaccountnumber":    {},
	"iban":                 {},
	"routingnumber":        {},
	"sortcode":             {},
	"customeraccount":      {},
}

func isAccountLikeKey(key string) bool {
	if key == "" {
		return false
	}
	var builder strings.Builder
	builder.Grow(len(key))
	for _, r := range strings.ToLower(key) {
		if r == '_' || r == '-' {
			continue
		}
		builder.WriteRune(r)
	}
	_, ok := accountLikeKeys[builder.String()]
	return ok
}

// MaskJSONBytes parses raw as one JSON value, applies MaskJSON, and encodes
// the result as compact JSON. Numbers keep their original literal form (via
// json.Number), and HTML characters are not escaped. Invalid JSON (including
// trailing non-whitespace data) returns an error. The boolean result is the
// MaskJSON change flag, not a raw-input byte comparison.
func MaskJSONBytes(raw []byte) ([]byte, bool, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, false, fmt.Errorf("redact: parse JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, false, errors.New("redact: parse JSON: multiple top-level values")
		}
		return nil, false, fmt.Errorf("redact: parse JSON: %w", err)
	}
	masked, changed := MaskJSON(value)
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(masked); err != nil {
		return nil, false, fmt.Errorf("redact: encode JSON: %w", err)
	}
	out := bytes.TrimSuffix(buffer.Bytes(), []byte("\n"))
	return out, changed, nil
}

// Finding is one masked scan result. Line and Column are 1-based (Column
// counts runes from the start of Line). Masked never contains a full PAN or
// secret: it is LastFourMarker plus the last four digits for a PAN, or
// "[REDACTED]" for a secret.
type Finding struct {
	Kind   string `json:"kind"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Masked string `json:"masked"`
}

// Find returns masked findings for text, sorted by line, column, and kind.
// Kinds are "pan" for Luhn-valid 13-19 digit PAN runs or whole-group windows
// in separator-joined digit sequences (protected UUID and 32+ hex spans
// excluded, same separators and long-group boundary/window rules as MaskText)
// and "secret:<class>" for the internal/llm secret classes
// (api_key, bearer, authorization, session_id). Full PANs and secret values
// are never returned.
func Find(text string) []Finding {
	findings := make([]Finding, 0)
	findings = append(findings, findPANs(text)...)
	findings = append(findings, findSecrets(text)...)
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		if findings[i].Column != findings[j].Column {
			return findings[i].Column < findings[j].Column
		}
		return findings[i].Kind < findings[j].Kind
	})
	deduped := findings[:0]
	for _, finding := range findings {
		if len(deduped) > 0 && deduped[len(deduped)-1] == finding {
			continue
		}
		deduped = append(deduped, finding)
	}
	if len(deduped) == 0 {
		return nil
	}
	return deduped
}

func findPANs(text string) []Finding {
	protected := protectedIdentifierSpans(text)
	pans := scanPANs(text, protected)
	if len(pans) == 0 {
		return nil
	}
	ibans := scanIBANs(text, protected)
	findings := make([]Finding, 0, len(pans))
	for _, pan := range pans {
		if overlapsSpan(pan.start, pan.end, ibans) {
			continue
		}
		line, column := lineColumn(text, pan.start)
		findings = append(findings, Finding{
			Kind:   "pan",
			Line:   line,
			Column: column,
			Masked: LastFourMarker + pan.digits[len(pan.digits)-4:],
		})
	}
	return findings
}

// lineColumn converts a byte offset in text to a 1-based line number and a
// 1-based rune column within that line.
func lineColumn(text string, offset int) (line, column int) {
	if offset > len(text) {
		offset = len(text)
	}
	line = 1
	lineStart := 0
	for index := 0; index < offset; index++ {
		if text[index] == '\n' {
			line++
			lineStart = index + 1
		}
	}
	column = utf8.RuneCountInString(text[lineStart:offset]) + 1
	return line, column
}

// Secret locator patterns mirror the classes in internal/llm/redact.go. The
// class set applied to each line is still decided by llm.RedactWithClasses;
// these patterns only locate candidate spans for reporting line and column.
var (
	findAPIKeyPattern    = regexp.MustCompile(`oc_sk_[A-Za-z0-9_-]+`)
	findSessionIDPattern = regexp.MustCompile(`ses_[A-Za-z0-9_-]+`)
	findBearerPattern    = regexp.MustCompile(
		`(?i)\bBearer\s+(?:\\"(?:[^"\\]|\\.)*\\"|"(?:[^"\\]|\\.)*"|[A-Za-z0-9._~+/_=-]+)`)
	findAuthorizationPrefixPattern = regexp.MustCompile(
		`(?i)\b(?:proxy[-_]?)?authorization\\{0,3}["']?\s*\\{0,3}["']?\s*[:=]\s*`)
	findSessionHeaderPrefixPattern = regexp.MustCompile(
		`(?i)\bx-opencode-session\\{0,3}["']?\s*\\{0,3}["']?\s*[:=]\s*`)
)

type secretSpan struct {
	start int
	class string
}

func findSecrets(text string) []Finding {
	var findings []Finding
	for index, line := range strings.Split(text, "\n") {
		findings = append(findings, findSecretsInLine(line, index+1)...)
	}
	return findings
}

func findSecretsInLine(line string, lineNumber int) []Finding {
	if line == "" {
		return nil
	}
	redacted, classes := llm.RedactWithClasses(line)
	if len(classes) == 0 || redacted == line {
		return nil
	}
	classSet := make(map[string]struct{}, len(classes))
	for _, class := range classes {
		classSet[class] = struct{}{}
	}

	var spans []secretSpan
	addMatches := func(pattern *regexp.Regexp, class string, start func([]int) int) {
		if _, ok := classSet[class]; !ok {
			return
		}
		for _, match := range pattern.FindAllStringIndex(line, -1) {
			index := match[0]
			if start != nil {
				index = start(match)
			}
			if index >= len(line) {
				continue
			}
			// Already-redacted header values are skipped so re-scanning a
			// masked line does not report them again.
			if isRedactedValue(line[index:]) {
				continue
			}
			spans = append(spans, secretSpan{start: index, class: class})
		}
	}
	addMatches(findAPIKeyPattern, llm.RedactionAPIKey, nil)
	addMatches(findBearerPattern, llm.RedactionBearer, nil)
	addMatches(findAuthorizationPrefixPattern, llm.RedactionAuthorization, valueStart)
	addMatches(findSessionHeaderPrefixPattern, llm.RedactionSessionID, valueStart)
	addMatches(findSessionIDPattern, llm.RedactionSessionID, nil)

	if len(spans) == 0 {
		// Fallback: llm detected a class this locator could not pin to a span.
		// Report the line start with the first class, never the value.
		return []Finding{{
			Kind:   "secret:" + classes[0],
			Line:   lineNumber,
			Column: 1,
			Masked: markerRedacted,
		}}
	}
	sort.SliceStable(spans, func(i, j int) bool {
		if spans[i].start != spans[j].start {
			return spans[i].start < spans[j].start
		}
		return spans[i].class < spans[j].class
	})
	findings := make([]Finding, 0, len(spans))
	last := secretSpan{start: -1}
	for index, span := range spans {
		if index > 0 && span == last {
			continue
		}
		last = span
		findings = append(findings, Finding{
			Kind:   "secret:" + span.class,
			Line:   lineNumber,
			Column: utf8.RuneCountInString(line[:span.start]) + 1,
			Masked: markerRedacted,
		})
	}
	return findings
}

func valueStart(match []int) int { return match[1] }

func isRedactedValue(value string) bool {
	trimmed := strings.TrimLeft(value, "\"'\\")
	return strings.HasPrefix(trimmed, markerRedacted)
}

// protectedIdentifierPattern matches values that must survive PAN masking
// byte-for-byte: a UUID with any version nibble, and a 32+ hex trace id or
// hash (including an all-digit one). This is the same rule internal/casefile
// uses so renderers can share the boundary behavior.
var protectedIdentifierPattern = regexp.MustCompile(
	`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}|[0-9a-fA-F]{32,}`)

// protectedIdentifierSpans returns the identifier spans the scanner must copy
// verbatim. A candidate is protected only when it does not merge with a hex
// run on either side; otherwise the separator-tolerant scanner owns the whole
// overlapping digit run and masks it. A candidate immediately preceded by a
// run of 13 or more digits (possibly PAN-separated) stays protected, mirroring
// the internal/casefile adjacency rule (<pan><uuid>).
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

func protectedSpanValid(value string, start, end int) bool {
	if start > 0 && isHexByte(value[start-1]) {
		if !isASCIIDigit(value[start-1]) || maskableDigitsBefore(value, start) < minPANDigits {
			return false
		}
	}
	if end < len(value) && isHexByte(value[end]) {
		return false
	}
	return true
}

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

type panCandidate struct {
	start  int
	end    int
	digits string
}

type digitGroup struct {
	start int
	end   int
}

// scanPANs walks value like internal/casefile's redactPANs, skipping
// protected identifier spans. It collects digit groups joined by accepted PAN
// separators. A contiguous digit group longer than 19 digits is never a PAN
// and acts as a boundary: it cannot swallow a preceding or following PAN.
// Every separator-joined sequence of digit groups with at least 13 digits is
// searched for non-overlapping Luhn-valid 13-19 digit windows of whole groups,
// whether or not the sequence exceeds 19 digits, preferring the rightmost
// window and, for the same end, the longest window.
func scanPANs(value string, protected [][]int) []panCandidate {
	var candidates []panCandidate
	span := 0
	for index := 0; index < len(value); {
		for span < len(protected) && index >= protected[span][1] {
			span++
		}
		if span < len(protected) && index == protected[span][0] {
			index = protected[span][1]
			span++
			continue
		}
		if !isASCIIDigit(value[index]) {
			index++
			continue
		}
		groups := make([]digitGroup, 0, 4)
		pos := index
		for {
			groupStart := pos
			for pos < len(value) && isASCIIDigit(value[pos]) {
				if span < len(protected) && pos == protected[span][0] {
					break
				}
				pos++
			}
			if pos == groupStart {
				break
			}
			if pos-groupStart > maxPANDigits {
				// A contiguous digit group longer than a PAN is never a PAN
				// candidate and cannot join a neighboring group across a
				// separator; skip past it as a boundary.
				break
			}
			groups = append(groups, digitGroup{start: groupStart, end: pos})
			next := skipPANSeparators(value, pos)
			if next == pos || next >= len(value) || !isASCIIDigit(value[next]) {
				break
			}
			if span < len(protected) && next == protected[span][0] {
				break
			}
			pos = next
		}
		index = pos
		candidates = append(candidates, panCandidatesForGroups(value, groups)...)
	}
	return candidates
}

// panCandidatesForGroups selects non-overlapping Luhn-valid 13-19 digit
// windows over whole digit groups for every separator-joined sequence, as
// long as the sequence contains at least 13 digits in total. Windows are
// chosen from right to left (trailing PAN preferred; longest window for the
// same end), so a valid PAN group adjacent to a short or otherwise invalid
// numeric token is still selected.
func panCandidatesForGroups(value string, groups []digitGroup) []panCandidate {
	if len(groups) == 0 {
		return nil
	}
	total := 0
	for _, group := range groups {
		total += group.end - group.start
	}
	if total < minPANDigits {
		return nil
	}
	type panWindow struct {
		first  int
		last   int
		digits string
	}
	var windows []panWindow
	for first := 0; first < len(groups); first++ {
		length := 0
		var compact strings.Builder
		for last := first; last < len(groups); last++ {
			group := groups[last]
			length += group.end - group.start
			if length > maxPANDigits {
				break
			}
			compact.WriteString(value[group.start:group.end])
			if length >= minPANDigits && IsLuhnValid(compact.String()) {
				windows = append(windows, panWindow{first: first, last: last, digits: compact.String()})
			}
		}
	}
	if len(windows) == 0 {
		return nil
	}
	// Select non-overlapping windows from right to left. Ordering by the end
	// group descending, then by the start group ascending, prefers a trailing
	// PAN and, when two windows end at the same group, the longest valid one.
	sort.SliceStable(windows, func(i, j int) bool {
		if windows[i].last != windows[j].last {
			return windows[i].last > windows[j].last
		}
		return windows[i].first < windows[j].first
	})
	chosen := make([]panWindow, 0, len(windows))
	limit := len(groups)
	for _, window := range windows {
		if window.last >= limit {
			continue
		}
		chosen = append(chosen, window)
		limit = window.first
	}
	candidates := make([]panCandidate, 0, len(chosen))
	for index := len(chosen) - 1; index >= 0; index-- {
		window := chosen[index]
		candidates = append(candidates, panCandidate{
			start:  groups[window.first].start,
			end:    groups[window.last].end,
			digits: window.digits,
		})
	}
	return candidates
}

type ibanCandidate struct {
	start  int
	end    int
	masked string
}

// scanIBANs finds maximal ASCII alphanumeric tokens outside protected spans
// that pass IsValidIBAN.
func scanIBANs(value string, protected [][]int) []ibanCandidate {
	var candidates []ibanCandidate
	span := 0
	for index := 0; index < len(value); {
		if span < len(protected) && index == protected[span][0] {
			index = protected[span][1]
			span++
			continue
		}
		if !isASCIIAlnum(value[index]) {
			index++
			continue
		}
		start := index
		for index < len(value) && isASCIIAlnum(value[index]) {
			if span < len(protected) && index == protected[span][0] {
				break
			}
			index++
		}
		token := value[start:index]
		if IsValidIBAN(token) {
			candidates = append(candidates, ibanCandidate{
				start:  start,
				end:    index,
				masked: LastFourMarker + token[len(token)-4:],
			})
		}
	}
	return candidates
}

type textSpan struct {
	start       int
	end         int
	replacement string
}

func overlapsSpan(start, end int, ibans []ibanCandidate) bool {
	for _, iban := range ibans {
		if start < iban.end && iban.start < end {
			return true
		}
	}
	return false
}

func maskSpans(value string) []textSpan {
	protected := protectedIdentifierSpans(value)
	pans := scanPANs(value, protected)
	ibans := scanIBANs(value, protected)
	spans := make([]textSpan, 0, len(pans)+len(ibans))
	for _, pan := range pans {
		if overlapsSpan(pan.start, pan.end, ibans) {
			// A valid IBAN token owns the whole account identifier; masking
			// the whole token also hides the embedded digit run.
			continue
		}
		spans = append(spans, textSpan{
			start:       pan.start,
			end:         pan.end,
			replacement: LastFourMarker + pan.digits[len(pan.digits)-4:],
		})
	}
	for _, iban := range ibans {
		spans = append(spans, textSpan{start: iban.start, end: iban.end, replacement: iban.masked})
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	return spans
}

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

func isASCIIAlnum(value byte) bool {
	return isASCIIDigit(value) || (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z')
}
