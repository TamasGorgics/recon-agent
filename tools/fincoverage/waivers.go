package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

const waiverSchema = "coverage-waivers/v1"

type waiverEntryRaw struct {
	requirement string
	reason      string
}

// loadWaivers reads docs/waivers.yaml strictly (single document, exact schema,
// exact keys and string scalar types). Schema/IO/parse errors are fatal (exit
// 2); semantic errors (bad requirement, bad reason, duplicates, stale waivers
// for covered requirements) are returned as deterministic gate diagnostics
// (exit 1). valid maps only uncovered requirements with a valid waiver to
// their trimmed reason.
func loadWaivers(root string, reqs []requirement, covered map[string][]string) (map[string]string, []string, error) {
	const rel = "docs/waivers.yaml"
	data, err := os.ReadFile(filepath.Join(root, "docs", "waivers.yaml"))
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", rel, err)
	}
	entries, err := parseWaiversStrict(data)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", rel, err)
	}

	specSet := make(map[string]bool, len(reqs))
	for _, req := range reqs {
		specSet[req.id] = true
	}

	type diag struct {
		num int
		req string
		idx int
		msg string
	}
	var diags []diag
	valid := make(map[string]string)
	seen := make(map[string]bool)
	for idx, entry := range entries {
		reqID := entry.requirement
		label := reqID
		if !finIDRe.MatchString(reqID) {
			label = fmt.Sprintf("%q", reqID)
		}
		ok := true
		add := func(format string, args ...any) {
			ok = false
			diags = append(diags, diag{num: finNumber(reqID), req: reqID, idx: idx, msg: fmt.Sprintf(format, args...)})
		}

		formatValid := finIDRe.MatchString(reqID)
		knownID := formatValid && specSet[reqID]
		if !formatValid {
			add("invalid waiver requirement %s: must be an exact FIN-xx ID from docs/spec.md (wildcards and ranges are not allowed)", label)
		} else if !knownID {
			add("waiver for unknown requirement %s: not present in docs/spec.md", label)
		}
		if seen[reqID] {
			add("duplicate waiver for requirement %s", label)
		} else {
			seen[reqID] = true
		}

		trimmedReason := strings.TrimSpace(entry.reason)
		if reasonProblem := waiverReasonProblem(entry.reason); reasonProblem != "" {
			add("waiver %s: %s", label, reasonProblem)
		}

		if knownID && len(covered[reqID]) > 0 {
			add("waiver for %s is stale: requirement is already covered by tests; remove the waiver", label)
		}

		if ok && knownID {
			valid[reqID] = trimmedReason
		}
	}

	sort.SliceStable(diags, func(i, j int) bool {
		if diags[i].num != diags[j].num {
			return diags[i].num < diags[j].num
		}
		if diags[i].req != diags[j].req {
			return diags[i].req < diags[j].req
		}
		return diags[i].idx < diags[j].idx
	})
	problems := make([]string, len(diags))
	for i, d := range diags {
		problems[i] = d.msg
	}
	return valid, problems, nil
}

func waiverReasonProblem(raw string) string {
	if strings.ContainsAny(raw, "\r\n") {
		return "reason must be a single line"
	}
	trimmed := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(trimmed)
	switch {
	case n == 0:
		return "reason must not be empty"
	case n < 10:
		return fmt.Sprintf("reason must be at least 10 characters (got %d)", n)
	case n > 500:
		return fmt.Sprintf("reason must be at most 500 characters (got %d)", n)
	default:
		return ""
	}
}

// parseWaiversStrict decodes exactly one YAML document with yaml.Decoder and
// walks the node tree so unknown keys, duplicate keys, missing keys, non-string
// scalars, wrong containers, and trailing documents all fail. KnownFields is
// enabled for parity with struct decoding; the node walk is used because
// yaml.v3 coerces numeric scalars to strings when decoding into struct fields.
func parseWaiversStrict(data []byte) ([]waiverEntryRaw, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("waivers file is empty")
		}
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("multiple YAML documents are not allowed")
		}
		return nil, fmt.Errorf("parse trailing YAML: %w", err)
	}
	return strictWaiverEntries(&doc)
}

func strictWaiverEntries(doc *yaml.Node) ([]waiverEntryRaw, error) {
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return nil, fmt.Errorf("expected a single YAML mapping document")
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("top level must be a mapping with schema and waivers")
	}
	var schemaNode, waiversNode *yaml.Node
	seenKeys := make(map[string]bool)
	for i := 0; i+1 < len(root.Content); i += 2 {
		keyNode := root.Content[i]
		valNode := root.Content[i+1]
		if keyNode.Kind != yaml.ScalarNode || keyNode.ShortTag() != "!!str" {
			return nil, fmt.Errorf("line %d: top-level key must be a string", keyNode.Line)
		}
		key := keyNode.Value
		if seenKeys[key] {
			return nil, fmt.Errorf("line %d: duplicate top-level key %q", keyNode.Line, key)
		}
		seenKeys[key] = true
		switch key {
		case "schema":
			schemaNode = valNode
		case "waivers":
			waiversNode = valNode
		default:
			return nil, fmt.Errorf("line %d: unknown top-level field %q", keyNode.Line, key)
		}
	}
	if schemaNode == nil {
		return nil, fmt.Errorf("missing required top-level field \"schema\"")
	}
	if schemaNode.Kind != yaml.ScalarNode || schemaNode.ShortTag() != "!!str" {
		return nil, fmt.Errorf("schema must be a string")
	}
	if schemaNode.Value != waiverSchema {
		return nil, fmt.Errorf("unsupported schema %q (want %q)", schemaNode.Value, waiverSchema)
	}
	if waiversNode == nil {
		return nil, fmt.Errorf("missing required top-level field \"waivers\"")
	}
	if waiversNode.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("waivers must be a list")
	}
	entries := make([]waiverEntryRaw, 0, len(waiversNode.Content))
	for idx, item := range waiversNode.Content {
		entry, err := parseWaiverEntry(item)
		if err != nil {
			return nil, fmt.Errorf("waivers[%d] (line %d): %w", idx, item.Line, err)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func parseWaiverEntry(item *yaml.Node) (waiverEntryRaw, error) {
	if item.Kind != yaml.MappingNode {
		return waiverEntryRaw{}, fmt.Errorf("entry must be a mapping with requirement and reason")
	}
	var requirementNode, reasonNode *yaml.Node
	seenKeys := make(map[string]bool)
	for i := 0; i+1 < len(item.Content); i += 2 {
		keyNode := item.Content[i]
		valNode := item.Content[i+1]
		if keyNode.Kind != yaml.ScalarNode || keyNode.ShortTag() != "!!str" {
			return waiverEntryRaw{}, fmt.Errorf("line %d: key must be a string", keyNode.Line)
		}
		key := keyNode.Value
		if seenKeys[key] {
			return waiverEntryRaw{}, fmt.Errorf("line %d: duplicate key %q", keyNode.Line, key)
		}
		seenKeys[key] = true
		switch key {
		case "requirement":
			requirementNode = valNode
		case "reason":
			reasonNode = valNode
		default:
			return waiverEntryRaw{}, fmt.Errorf("line %d: unknown field %q", keyNode.Line, key)
		}
	}
	if requirementNode == nil {
		return waiverEntryRaw{}, fmt.Errorf("missing required field \"requirement\"")
	}
	if requirementNode.Kind != yaml.ScalarNode || requirementNode.ShortTag() != "!!str" {
		return waiverEntryRaw{}, fmt.Errorf("requirement must be a string")
	}
	if reasonNode == nil {
		return waiverEntryRaw{}, fmt.Errorf("missing required field \"reason\"")
	}
	if reasonNode.Kind != yaml.ScalarNode || reasonNode.ShortTag() != "!!str" {
		return waiverEntryRaw{}, fmt.Errorf("reason must be a string")
	}
	return waiverEntryRaw{
		requirement: requirementNode.Value,
		reason:      reasonNode.Value,
	}, nil
}
