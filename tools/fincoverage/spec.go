package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// requirement is one FIN row extracted from docs/spec.md sections 4.1-4.7.
type requirement struct {
	id     string
	text   string
	number int
}

var (
	finIDRe        = regexp.MustCompile(`^FIN-[0-9]{2}$`)
	finDigitsRe    = regexp.MustCompile(`^[0-9]{2}$`)
	sectionStartRe = regexp.MustCompile(`^###\s+4\.([1-7])(?:\s|$)`)
	headingRe      = regexp.MustCompile(`^(#{1,6})\s+`)
	appendixHeadRe = regexp.MustCompile(`^##\s+Appendix A(?:\s|$)`)
	separatorRe    = regexp.MustCompile(`^:?-+:?$`)
)

func finNumber(id string) int {
	if len(id) > 4 {
		if n, err := strconv.Atoi(id[4:]); err == nil {
			return n
		}
	}
	return 1 << 30
}

func headingLevel(trimmed string) int {
	match := headingRe.FindStringSubmatch(trimmed)
	if match == nil {
		return 0
	}
	return len(match[1])
}

// fenceState tracks a fenced code block across successive lines.
type fenceState struct {
	char byte
	n    int
}

// consume processes one line and reports whether the line is part of a fenced
// code block (including the opening and closing fence lines).
func (f *fenceState) consume(line string) bool {
	trimmed := strings.TrimSpace(line)
	if f.char == 0 {
		if len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			c := trimmed[0]
			n := 0
			for n < len(trimmed) && trimmed[n] == c {
				n++
			}
			if n >= 3 {
				f.char = c
				f.n = n
				return true
			}
		}
		return false
	}
	if len(trimmed) >= f.n && allByte(trimmed, f.char) {
		f.char = 0
		f.n = 0
	}
	return true
}

func allByte(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != b {
			return false
		}
	}
	return true
}

// splitTableRow splits a markdown table row on unescaped pipes and returns
// trimmed cells. The row must start with a pipe; a trailing pipe is optional.
// Escaped pipes (an odd number of preceding backslashes) stay content.
func splitTableRow(line string) ([]string, bool) {
	s := strings.TrimSpace(line)
	if !strings.HasPrefix(s, "|") {
		return nil, false
	}
	cells := make([]string, 0, 2)
	start := 1
	for i := 1; i < len(s); i++ {
		if s[i] != '|' {
			continue
		}
		backslashes := 0
		for j := i - 1; j >= start && s[j] == '\\'; j-- {
			backslashes++
		}
		if backslashes%2 == 1 {
			continue
		}
		cells = append(cells, strings.TrimSpace(s[start:i]))
		start = i + 1
	}
	if tail := strings.TrimSpace(s[start:]); tail != "" {
		cells = append(cells, tail)
	}
	return cells, true
}

// loadSpec extracts FIN requirements from docs/spec.md under root.
func loadSpec(root string) ([]requirement, error) {
	const rel = "docs/spec.md"
	data, err := os.ReadFile(filepath.Join(root, "docs", "spec.md"))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	reqs, err := parseSpec(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	return reqs, nil
}

// parseSpec scans only sections 4.1-4.7 of docs/spec.md, skipping fenced code
// blocks and stopping at section 4.8 or any other top-level heading. It never
// reads section 4.8 verification rows or appendices as requirements.
func parseSpec(data []byte) ([]requirement, error) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	inSection := false
	var fence fenceState
	seen := make(map[string]int)
	var reqs []requirement
	for i, line := range lines {
		lineNo := i + 1
		if fence.consume(line) {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if level := headingLevel(trimmed); level > 0 {
			if level == 3 && sectionStartRe.MatchString(trimmed) {
				inSection = true
			} else if level <= 3 {
				inSection = false
			}
			continue
		}
		if !inSection || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells, ok := splitTableRow(trimmed)
		if !ok {
			continue
		}
		first := ""
		if len(cells) > 0 {
			first = cells[0]
		}
		if !strings.HasPrefix(first, "FIN") {
			continue
		}
		if !finIDRe.MatchString(first) {
			return nil, fmt.Errorf("line %d: malformed requirement ID %q (want FIN-xx with two digits)", lineNo, first)
		}
		if len(cells) != 2 {
			return nil, fmt.Errorf("line %d: requirement %s must have exactly two unescaped-pipe cells, got %d", lineNo, first, len(cells))
		}
		if cells[1] == "" {
			return nil, fmt.Errorf("line %d: requirement %s has empty text", lineNo, first)
		}
		if firstLine, dup := seen[first]; dup {
			return nil, fmt.Errorf("line %d: duplicate requirement ID %s (first seen on line %d)", lineNo, first, firstLine)
		}
		seen[first] = lineNo
		number, _ := strconv.Atoi(first[4:])
		reqs = append(reqs, requirement{id: first, text: cells[1], number: number})
	}
	if len(reqs) == 0 {
		return nil, fmt.Errorf("no FIN requirements found in sections 4.1-4.7")
	}
	sort.Slice(reqs, func(i, j int) bool {
		if reqs[i].number != reqs[j].number {
			return reqs[i].number < reqs[j].number
		}
		return reqs[i].id < reqs[j].id
	})
	return reqs, nil
}

// loadAppendixA reads the first-column requirement IDs from docs/ROADMAP.md
// Appendix A for parity checking against docs/spec.md.
func loadAppendixA(root string) ([]string, error) {
	const rel = "docs/ROADMAP.md"
	data, err := os.ReadFile(filepath.Join(root, "docs", "ROADMAP.md"))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	ids, err := parseAppendixA(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	return ids, nil
}

func parseAppendixA(data []byte) ([]string, error) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	type tableLine struct {
		lineNo int
		text   string
	}
	var fence fenceState
	found := false
	var section []tableLine
	for i, line := range lines {
		if fence.consume(line) {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if !found {
			if appendixHeadRe.MatchString(trimmed) {
				found = true
			}
			continue
		}
		if level := headingLevel(trimmed); level > 0 && level <= 2 {
			break
		}
		section = append(section, tableLine{lineNo: i + 1, text: trimmed})
	}
	if !found {
		return nil, fmt.Errorf("missing ## Appendix A section")
	}
	start := -1
	for i, tl := range section {
		if strings.HasPrefix(tl.text, "|") {
			start = i
			break
		}
	}
	if start == -1 {
		return nil, fmt.Errorf("missing Appendix A requirement table")
	}
	var table []tableLine
	for _, tl := range section[start:] {
		if !strings.HasPrefix(tl.text, "|") {
			break
		}
		table = append(table, tl)
	}
	if len(table) < 3 {
		return nil, fmt.Errorf("line %d: unparseable Appendix A table: expected header, separator, and at least one requirement row", table[0].lineNo)
	}
	headerCells, ok := splitTableRow(table[0].text)
	if !ok || len(headerCells) == 0 || !strings.EqualFold(headerCells[0], "Requirement") {
		return nil, fmt.Errorf("line %d: unexpected Appendix A table header", table[0].lineNo)
	}
	separatorCells, ok := splitTableRow(table[1].text)
	if !ok || len(separatorCells) == 0 || !isSeparatorRow(separatorCells) {
		return nil, fmt.Errorf("line %d: malformed Appendix A table separator", table[1].lineNo)
	}
	idSet := make(map[string]struct{})
	for _, tl := range table[2:] {
		cells, ok := splitTableRow(tl.text)
		if !ok || len(cells) == 0 || cells[0] == "" {
			return nil, fmt.Errorf("line %d: unparseable Appendix A requirement cell", tl.lineNo)
		}
		ids, err := expandAppendixCell(cells[0])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", tl.lineNo, err)
		}
		for _, id := range ids {
			idSet[id] = struct{}{}
		}
	}
	if len(idSet) == 0 {
		return nil, fmt.Errorf("no requirement rows in Appendix A table")
	}
	out := make([]string, 0, len(idSet))
	for id := range idSet {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := finNumber(out[i]), finNumber(out[j])
		if a != b {
			return a < b
		}
		return out[i] < out[j]
	})
	return out, nil
}

func isSeparatorRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		if !separatorRe.MatchString(strings.TrimSpace(cell)) {
			return false
		}
	}
	return true
}

// expandAppendixCell expands a first-column cell such as "FIN-02, 03, 04, 06"
// into full FIN IDs. Ranges and wildcards are rejected.
func expandAppendixCell(cell string) ([]string, error) {
	parts := strings.Split(cell, ",")
	ids := make([]string, 0, len(parts))
	for i, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			return nil, fmt.Errorf("empty item in Appendix A requirement list %q", cell)
		}
		switch {
		case finIDRe.MatchString(item):
			ids = append(ids, item)
		case i > 0 && finDigitsRe.MatchString(item):
			ids = append(ids, "FIN-"+item)
		default:
			return nil, fmt.Errorf("invalid Appendix A requirement item %q in %q: expected comma-separated FIN-xx IDs (ranges and wildcards are not supported)", item, cell)
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("empty Appendix A requirement list")
	}
	return ids, nil
}

// appendixParity returns a gate diagnostic when the Appendix A ID set differs
// from the spec requirement set.
func appendixParity(reqs []requirement, appendixIDs []string) []string {
	appSet := make(map[string]bool, len(appendixIDs))
	for _, id := range appendixIDs {
		appSet[id] = true
	}
	specSet := make(map[string]bool, len(reqs))
	var missing []string
	for _, req := range reqs {
		specSet[req.id] = true
		if !appSet[req.id] {
			missing = append(missing, req.id)
		}
	}
	var extra []string
	for _, id := range appendixIDs {
		if !specSet[id] {
			extra = append(extra, id)
		}
	}
	sort.Slice(extra, func(i, j int) bool {
		a, b := finNumber(extra[i]), finNumber(extra[j])
		if a != b {
			return a < b
		}
		return extra[i] < extra[j]
	})
	if len(missing) == 0 && len(extra) == 0 {
		return nil
	}
	var parts []string
	if len(missing) > 0 {
		parts = append(parts, "missing "+strings.Join(missing, ", "))
	}
	if len(extra) > 0 {
		parts = append(parts, "extra "+strings.Join(extra, ", "))
	}
	return []string{"Appendix A parity mismatch in docs/ROADMAP.md: " + strings.Join(parts, "; ")}
}
