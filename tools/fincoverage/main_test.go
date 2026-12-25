package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func newCompleteFixture(t *testing.T, ids ...string) *fixtureRepo {
	t.Helper()
	r := newFixtureRepo(t)
	r.writeCommonFiles(ids...)
	for _, id := range ids {
		r.writeCoveringTest("pkg/"+strings.ToLower(id)+"_test.go", id)
	}
	return r
}

func TestCLICheckWriteLifecycle(t *testing.T) {
	r := newCompleteFixture(t, "FIN-01", "FIN-02")

	code, stdout, stderr := runFinCoverage(t, "--root", r.root)
	if code != 1 {
		t.Fatalf("missing doc check exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "fin-coverage: missing generated doc; run go run ./tools/fincoverage --write") {
		t.Errorf("stderr = %q, want missing generated doc message", stderr)
	}

	code, stdout, stderr = runFinCoverage(t, "--root", r.root, "--write")
	if code != 0 {
		t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if want := "fin-coverage: OK requirements=2 covered=2 waived=0 tests=2 wrote=docs/requirements-coverage.md\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	docPath := filepath.Join(r.root, "docs", "requirements-coverage.md")
	info, err := os.Stat(docPath)
	if err != nil {
		t.Fatalf("stat generated doc: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Errorf("doc mode = %o, want 644", got)
	}
	doc := r.read("docs/requirements-coverage.md")
	for _, want := range []string{
		"Summary: 2 requirements — covered: 2, waived: 0, uncovered: 0.",
		"| FIN-01 | Requirement text for FIN-01. | covered | `pkg/fin-01_test.go` |",
		"| FIN-02 | Requirement text for FIN-02. | covered | `pkg/fin-02_test.go` |",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("doc missing %q\n%s", want, doc)
		}
	}
	if strings.Index(doc, "| FIN-01 |") > strings.Index(doc, "| FIN-02 |") {
		t.Errorf("rows are not in numeric order")
	}
	for _, forbidden := range []string{r.root, "2026", "Generated at", "commit "} {
		if strings.Contains(doc, forbidden) {
			t.Errorf("doc contains forbidden machine data %q", forbidden)
		}
	}

	code, stdout, stderr = runFinCoverage(t, "--root", r.root)
	if code != 0 {
		t.Fatalf("check exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if want := "fin-coverage: OK requirements=2 covered=2 waived=0 tests=2\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}

	// Drift fails check mode with the regenerate instruction.
	r.write("docs/requirements-coverage.md", doc+"drift\n")
	code, stdout, stderr = runFinCoverage(t, "--root", r.root)
	if code != 1 {
		t.Fatalf("stale check exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "fin-coverage: stale generated doc; run go run ./tools/fincoverage --write") {
		t.Errorf("stderr = %q, want stale generated doc message", stderr)
	}

	// --write repairs drift; a second --write is byte-identical.
	code, stdout, stderr = runFinCoverage(t, "--root", r.root, "--write")
	if code != 0 {
		t.Fatalf("repair --write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if got := r.read("docs/requirements-coverage.md"); got != doc {
		t.Fatalf("repaired doc differs")
	}
	code, stdout, stderr = runFinCoverage(t, "--root", r.root, "--write")
	if code != 0 {
		t.Fatalf("second --write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if got := r.read("docs/requirements-coverage.md"); got != doc {
		t.Fatalf("second --write changed doc bytes")
	}
	code, _, stderr = runFinCoverage(t, "--root", r.root)
	if code != 0 {
		t.Fatalf("final check exit = %d, stderr=%q; want 0", code, stderr)
	}
}

func TestCLIHelpAndUsage(t *testing.T) {
	for _, flagName := range []string{"--help", "-h"} {
		code, stdout, stderr := runFinCoverage(t, flagName)
		if code != 0 {
			t.Fatalf("%s exit = %d, stdout=%q stderr=%q; want 0", flagName, code, stdout, stderr)
		}
		if stderr != "" {
			t.Errorf("%s stderr = %q, want empty", flagName, stderr)
		}
		for _, want := range []string{"usage: fin-coverage", "--root", "--write", "Exit codes:"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("%s stdout missing %q:\n%s", flagName, want, stdout)
			}
		}
	}

	usageErrors := []struct {
		name string
		args []string
	}{
		{name: "unknown flag", args: []string{"--bogus"}},
		{name: "unsupported check flag", args: []string{"--check"}},
		{name: "unsupported stdout flag", args: []string{"--stdout"}},
		{name: "positional argument", args: []string{"extra"}},
		{name: "positional after root", args: []string{"--root", t.TempDir(), "extra"}},
		{name: "empty root", args: []string{"--root", ""}},
		{name: "whitespace root", args: []string{"--root", "   "}},
		{name: "root missing value", args: []string{"--root"}},
		{name: "invalid write value", args: []string{"--write=maybe"}},
	}
	for _, tc := range usageErrors {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runFinCoverage(t, tc.args...)
			if code != 2 {
				t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(stderr, "fin-coverage:") || !strings.Contains(stderr, "usage: fin-coverage") {
				t.Errorf("stderr = %q, want error and usage", stderr)
			}
		})
	}

	t.Run("nonexistent root", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "missing")
		code, stdout, stderr := runFinCoverage(t, "--root", root)
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.HasPrefix(stderr, "fin-coverage: ") {
			t.Errorf("stderr = %q, want fin-coverage prefix", stderr)
		}
	})
}

func TestCLIFailClosedWrite(t *testing.T) {
	t.Run("uncovered gap", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01", "FIN-02")
		r.writeCoveringTest("pkg/fin01_test.go", "FIN-01")
		r.write("docs/requirements-coverage.md", "sentinel\n")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
		if code != 1 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "FIN-02") || !strings.Contains(stderr, "uncovered") {
			t.Errorf("stderr = %q, want uncovered FIN-02", stderr)
		}
		if got := r.read("docs/requirements-coverage.md"); got != "sentinel\n" {
			t.Errorf("doc changed on failed --write: %q", got)
		}
	})

	t.Run("invalid spec", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01")
		r.write("docs/spec.md", specDocWithRows("| FIN-1 | malformed |"))
		r.write("docs/requirements-coverage.md", "sentinel\n")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if got := r.read("docs/requirements-coverage.md"); got != "sentinel\n" {
			t.Errorf("doc changed on failed --write: %q", got)
		}
	})

	t.Run("unknown annotation", func(t *testing.T) {
		r := newCompleteFixture(t, "FIN-01")
		r.writeCoveringTest("pkg/fin01_test.go", "FIN-01")
		r.write("pkg/unknown_test.go", "package pkg\n\n// covers: FIN-99\n")
		r.write("docs/requirements-coverage.md", "sentinel\n")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
		if code != 1 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if got := r.read("docs/requirements-coverage.md"); got != "sentinel\n" {
			t.Errorf("doc changed on failed --write: %q", got)
		}
	})

	t.Run("invalid waiver schema", func(t *testing.T) {
		r := newCompleteFixture(t, "FIN-01")
		r.write("docs/waivers.yaml", "schema: [bad\n")
		r.write("docs/requirements-coverage.md", "sentinel\n")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if got := r.read("docs/requirements-coverage.md"); got != "sentinel\n" {
			t.Errorf("doc changed on failed --write: %q", got)
		}
	})
}

func TestCLISummaryTestCounts(t *testing.T) {
	r := newFixtureRepo(t)
	r.writeCommonFiles("FIN-01", "FIN-02")
	r.writeCoveringTest("pkg/a_test.go", "FIN-01", "FIN-02")
	r.write("pkg/b_test.go", "package pkg\n\n// covers: FIN-01\n// covers: FIN-01, FIN-01\n")
	r.write("pkg/c_test.go", "package pkg\n\n// covers: 11.4, 9\n")
	r.write("pkg/d_test.go", "package pkg\n\n// covers: FIN-M5-05-33\n")
	r.write("pkg/e_test.go", "package pkg\n\nfunc TestNoAnnotation() {}\n")

	code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
	if code != 0 {
		t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if want := "fin-coverage: OK requirements=2 covered=2 waived=0 tests=2 wrote=docs/requirements-coverage.md\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	doc := r.read("docs/requirements-coverage.md")
	for _, want := range []string{
		"| FIN-01 | Requirement text for FIN-01. | covered | `pkg/a_test.go`, `pkg/b_test.go` |",
		"| FIN-02 | Requirement text for FIN-02. | covered | `pkg/a_test.go` |",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("doc missing %q\n%s", want, doc)
		}
	}
	code, stdout, stderr = runFinCoverage(t, "--root", r.root)
	if code != 0 {
		t.Fatalf("check exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if want := "fin-coverage: OK requirements=2 covered=2 waived=0 tests=2\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCLIWriteAndReadFailuresExitTwo(t *testing.T) {
	t.Run("write failure leaves no temp file", func(t *testing.T) {
		r := newCompleteFixture(t, "FIN-01")
		docPath := filepath.Join(r.root, "docs", "requirements-coverage.md")
		if err := os.MkdirAll(docPath, 0o755); err != nil {
			t.Fatalf("mkdir doc path as dir: %v", err)
		}
		code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "fin-coverage: write docs/requirements-coverage.md") {
			t.Errorf("stderr = %q, want write failure", stderr)
		}
		entries, err := os.ReadDir(filepath.Join(r.root, "docs"))
		if err != nil {
			t.Fatalf("read docs dir: %v", err)
		}
		for _, entry := range entries {
			if strings.Contains(entry.Name(), ".tmp") {
				t.Errorf("leftover temp file %q", entry.Name())
			}
		}
	})

	t.Run("read failure on doc path", func(t *testing.T) {
		r := newCompleteFixture(t, "FIN-01")
		docPath := filepath.Join(r.root, "docs", "requirements-coverage.md")
		if err := os.MkdirAll(docPath, 0o755); err != nil {
			t.Fatalf("mkdir doc path as dir: %v", err)
		}
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "fin-coverage: read docs/requirements-coverage.md") {
			t.Errorf("stderr = %q, want read failure", stderr)
		}
	})
}

func TestFatalErrorBeatsGateFailure(t *testing.T) {
	r := newFixtureRepo(t)
	r.writeCommonFiles("FIN-01", "FIN-02")
	r.writeCoveringTest("pkg/fin01_test.go", "FIN-01")
	r.write("pkg/unknown_test.go", "package pkg\n\n// covers: FIN-99\n")
	r.write("docs/waivers.yaml", "schema: [bad\n")
	code, stdout, stderr := runFinCoverage(t, "--root", r.root)
	if code != 2 {
		t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.HasPrefix(stderr, "fin-coverage: ") {
		t.Errorf("stderr = %q, want fin-coverage prefix", stderr)
	}
}

func TestRealRepositoryCoverage(t *testing.T) {
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "docs", "spec.md")); err != nil {
		t.Fatalf("locate repo root from package dir: %v", err)
	}

	reqs, err := loadSpec(root)
	if err != nil {
		t.Fatalf("loadSpec(real repo): %v", err)
	}
	if len(reqs) != 37 {
		t.Fatalf("real repo requirements = %d, want 37", len(reqs))
	}
	ids := make([]string, len(reqs))
	for i, req := range reqs {
		ids[i] = req.id
	}
	if !reflect.DeepEqual(ids, realFINIDs) {
		t.Fatalf("real repo IDs = %v, want %v", ids, realFINIDs)
	}

	code, stdout, stderr := runFinCoverage(t, "--root", root)
	if code != 0 {
		t.Fatalf("real repo check exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if stderr != "" {
		t.Errorf("real repo stderr = %q, want empty", stderr)
	}
	summaryRe := regexp.MustCompile(`^fin-coverage: OK requirements=37 covered=37 waived=0 tests=([1-9][0-9]*)\n$`)
	if !summaryRe.MatchString(stdout) {
		t.Fatalf("real repo stdout = %q, want 37/37/0 summary", stdout)
	}

	known := make(map[string]bool, len(reqs))
	for _, req := range reqs {
		known[req.id] = true
	}
	coverage, problems, err := scanAnnotations(root, known)
	if err != nil {
		t.Fatalf("scanAnnotations(real repo): %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("real repo annotation problems: %v", problems)
	}
	if len(coverage) != 37 {
		t.Fatalf("real repo covered IDs = %d, want 37", len(coverage))
	}
	for _, req := range reqs {
		if len(coverage[req.id]) == 0 {
			t.Errorf("real repo requirement %s has no covering test file", req.id)
		}
	}
	waivers, waiverProblems, err := loadWaivers(root, reqs, coverage)
	if err != nil {
		t.Fatalf("loadWaivers(real repo): %v", err)
	}
	if len(waiverProblems) != 0 {
		t.Fatalf("real repo waiver problems: %v", waiverProblems)
	}
	if len(waivers) != 0 {
		t.Fatalf("real repo waivers = %d, want 0", len(waivers))
	}

	rendered := renderDoc(reqs, coverage, waivers)
	committed, err := os.ReadFile(filepath.Join(root, "docs", "requirements-coverage.md"))
	if err != nil {
		t.Fatalf("read committed coverage doc: %v", err)
	}
	if string(committed) != rendered {
		t.Fatalf("committed docs/requirements-coverage.md differs from rendered output; run go run ./tools/fincoverage --write")
	}
	if rows := strings.Count(string(committed), "\n| FIN-"); rows != 37 {
		t.Errorf("committed doc rows = %d, want 37", rows)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		t.Fatalf("abs repo root: %v", err)
	}
	if strings.Contains(string(committed), absRoot) {
		t.Errorf("committed doc contains absolute repo path %q", absRoot)
	}

	waiverBytes, err := os.ReadFile(filepath.Join(root, "docs", "waivers.yaml"))
	if err != nil {
		t.Fatalf("read docs/waivers.yaml: %v", err)
	}
	for _, want := range []string{"schema: coverage-waivers/v1", "waivers: []"} {
		if !strings.Contains(string(waiverBytes), want) {
			t.Errorf("docs/waivers.yaml missing %q", want)
		}
	}
}
