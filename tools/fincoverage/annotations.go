package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	coverageLineRe = regexp.MustCompile(`^\s*covers:\s*(.+?)\s*$`)
	finTokenRe     = regexp.MustCompile(`FIN-[0-9]+`)
)

var skippedDirs = map[string]struct{}{
	".git":         {},
	".team":        {},
	"node_modules": {},
	"tmp":          {},
	"vendor":       {},
}

type annotationIssue struct {
	file   string
	line   int
	column int
	token  string
}

func (a annotationIssue) String() string {
	return fmt.Sprintf("%s:%d: unknown/malformed FIN annotation %s", a.file, a.line, a.token)
}

// scanAnnotations walks root for *_test.go files (skipping generated/vendor
// trees), parses each with go/parser so string-literal text never counts, and
// maps each known FIN ID to its sorted unique repo-relative test paths.
// Unknown or malformed numeric FIN tokens are returned as deterministic gate
// diagnostics. Fatal read/parse errors are returned as errors (exit 2).
func scanAnnotations(root string, known map[string]bool) (map[string][]string, []string, error) {
	coveredSets := make(map[string]map[string]struct{})
	var issues []annotationIssue
	var fatal error
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path == root {
				return nil
			}
			if _, skip := skippedDirs[entry.Name()]; skip {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			fatal = fmt.Errorf("read %s: %w", rel, readErr)
			return fatal
		}
		fileIssues, ids, parseErr := annotationsInFile(rel, data, known)
		if parseErr != nil {
			fatal = fmt.Errorf("parse %s: %w", rel, parseErr)
			return fatal
		}
		for _, id := range ids {
			if coveredSets[id] == nil {
				coveredSets[id] = make(map[string]struct{})
			}
			coveredSets[id][rel] = struct{}{}
		}
		issues = append(issues, fileIssues...)
		return nil
	})
	if walkErr != nil {
		if fatal != nil {
			return nil, nil, fatal
		}
		return nil, nil, fmt.Errorf("walk coverage root: %w", walkErr)
	}
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].file != issues[j].file {
			return issues[i].file < issues[j].file
		}
		if issues[i].line != issues[j].line {
			return issues[i].line < issues[j].line
		}
		return issues[i].column < issues[j].column
	})
	problemStrings := make([]string, len(issues))
	for i, issue := range issues {
		problemStrings[i] = issue.String()
	}
	out := make(map[string][]string, len(coveredSets))
	for id, files := range coveredSets {
		list := make([]string, 0, len(files))
		for file := range files {
			list = append(list, file)
		}
		sort.Strings(list)
		out[id] = list
	}
	return out, problemStrings, nil
}

// annotationsInFile scans only // line comments in a parsed Go file. Block
// comments are ignored. A covers annotation with no clean numeric FIN token is
// ignored entirely; every clean FIN token must name a known requirement.
func annotationsInFile(rel string, data []byte, known map[string]bool) ([]annotationIssue, []string, error) {
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, rel, data, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}
	seen := make(map[string]struct{})
	var ids []string
	var issues []annotationIssue
	for _, group := range parsed.Comments {
		for _, comment := range group.List {
			if !strings.HasPrefix(comment.Text, "//") {
				continue
			}
			body := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
			match := coverageLineRe.FindStringSubmatch(body)
			if match == nil {
				continue
			}
			rhs := match[1]
			pos := fset.Position(comment.Pos())
			for _, loc := range finTokenRe.FindAllStringIndex(rhs, -1) {
				token := rhs[loc[0]:loc[1]]
				if !cleanFINBoundary(rhs, loc[0], loc[1]) {
					continue
				}
				if known[token] && finIDRe.MatchString(token) {
					if _, dup := seen[token]; !dup {
						seen[token] = struct{}{}
						ids = append(ids, token)
					}
					continue
				}
				issues = append(issues, annotationIssue{
					file:   rel,
					line:   pos.Line,
					column: pos.Column,
					token:  token,
				})
			}
		}
	}
	sort.Strings(ids)
	return issues, ids, nil
}

func cleanFINBoundary(s string, start, end int) bool {
	if start > 0 && isFINBoundaryByte(s[start-1]) {
		return false
	}
	if end < len(s) && isFINBoundaryByte(s[end]) {
		return false
	}
	return true
}

func isFINBoundaryByte(b byte) bool {
	return b == '_' || b == '-' ||
		(b >= '0' && b <= '9') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= 'a' && b <= 'z')
}
