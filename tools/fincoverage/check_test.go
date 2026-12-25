package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var realFINIDs = []string{
	"FIN-01", "FIN-02", "FIN-03", "FIN-04", "FIN-05", "FIN-06",
	"FIN-10", "FIN-11", "FIN-12", "FIN-13", "FIN-14",
	"FIN-20", "FIN-21", "FIN-22", "FIN-23", "FIN-24", "FIN-25",
	"FIN-30", "FIN-31", "FIN-32", "FIN-33", "FIN-34",
	"FIN-40", "FIN-41", "FIN-42", "FIN-43",
	"FIN-50", "FIN-51", "FIN-52", "FIN-53", "FIN-54", "FIN-55", "FIN-56", "FIN-57",
	"FIN-60", "FIN-61", "FIN-62",
}

// spec37Doc builds a spec fixture with all 37 real requirement IDs spread
// over sections 4.1-4.7 (intentionally unsorted within and across sections),
// custom markdown text including an escaped pipe, and decoys that must be
// excluded (fenced code, section 4.8, later sections and tables).
func spec37Doc() string {
	sectionIDs := []struct {
		heading string
		ids     []string
	}{
		{"### 4.1 Money representation", []string{"FIN-02", "FIN-01", "FIN-03", "FIN-04", "FIN-05", "FIN-06"}},
		{"### 4.2 Ledger integrity", []string{"FIN-14", "FIN-10", "FIN-11", "FIN-12", "FIN-13"}},
		{"### 4.3 Transactionality and concurrency", []string{"FIN-25", "FIN-20", "FIN-21", "FIN-22", "FIN-23", "FIN-24"}},
		{"### 4.4 Auditability", []string{"FIN-34", "FIN-30", "FIN-31", "FIN-32", "FIN-33"}},
		{"### 4.5 Time handling", []string{"FIN-43", "FIN-40", "FIN-41", "FIN-42"}},
		{"### 4.6 Control totals, tie-outs, and period close", []string{"FIN-57", "FIN-50", "FIN-51", "FIN-52", "FIN-53", "FIN-54", "FIN-55", "FIN-56"}},
		{"### 4.7 Data protection and retention", []string{"FIN-62", "FIN-60", "FIN-61"}},
	}
	texts := map[string]string{
		"FIN-01": "No floating-point types; use `int64` *minor units* and **bold**.",
		"FIN-02": "Escaped \\| pipe stays inside the cell; see `code`.",
	}
	var b strings.Builder
	b.WriteString("# Spec fixture\n\n## 4. Financial Correctness and Control Requirements\n\n")
	for i, section := range sectionIDs {
		b.WriteString(section.heading + "\n\n")
		b.WriteString("| ID | Requirement |\n|---|---|\n")
		for _, id := range section.ids {
			text := texts[id]
			if text == "" {
				text = fmt.Sprintf("Requirement for %s with `code` and *emphasis*.", id)
			}
			fmt.Fprintf(&b, "| %s | %s |\n", id, text)
		}
		if i == 0 {
			b.WriteString("\n```\n| FIN-77 | fenced code decoy |\n```\n")
			b.WriteString("\n| Note | Not a requirement row |\n|---|---|\n| info | ignored |\n\n")
		} else {
			b.WriteString("\n")
		}
	}
	b.WriteString("### 4.8 Verification\n\n| Requirement(s) | How verified |\n|---|---|\n")
	b.WriteString("| FIN-01, 02, 05 | decoy |\n| FIN-20 to 25 | decoy |\n\n")
	b.WriteString("## Appendix Z\n\n| ID | Requirement |\n|---|---|\n| FIN-96 | appendix decoy |\n\n")
	b.WriteString("## 5. Matching Engine\n\n| ID | Requirement |\n|---|---|\n| FIN-95 | outside section decoy |\n")
	return b.String()
}

func TestSpecExtractionFullFixture(t *testing.T) {
	r := newFixtureRepo(t)
	r.write("docs/spec.md", spec37Doc())
	reqs, err := loadSpec(r.root)
	if err != nil {
		t.Fatalf("loadSpec: %v", err)
	}
	if len(reqs) != 37 {
		t.Fatalf("len(reqs) = %d, want 37", len(reqs))
	}
	gotIDs := make([]string, len(reqs))
	for i, req := range reqs {
		gotIDs[i] = req.id
	}
	if !reflect.DeepEqual(gotIDs, realFINIDs) {
		t.Fatalf("IDs = %v, want %v", gotIDs, realFINIDs)
	}
	if got, want := reqs[0].text, "No floating-point types; use `int64` *minor units* and **bold**."; got != want {
		t.Errorf("FIN-01 text = %q, want %q", got, want)
	}
	if got, want := reqs[1].text, "Escaped \\| pipe stays inside the cell; see `code`."; got != want {
		t.Errorf("FIN-02 text = %q, want %q", got, want)
	}
	for _, req := range reqs {
		for _, decoy := range []string{"FIN-77", "FIN-88", "FIN-95", "FIN-96", "decoy"} {
			if strings.Contains(req.text, decoy) {
				t.Errorf("%s text contains decoy %q: %q", req.id, decoy, req.text)
			}
		}
	}
}

func TestSpecParseErrorsExitTwo(t *testing.T) {
	cases := []struct {
		name string
		spec string
	}{
		{
			name: "zero requirements",
			spec: "## 4. Financial Correctness and Control Requirements\n\n" +
				"### 4.1 Money representation\n\n| ID | Requirement |\n|---|---|\n\n" +
				"### 4.8 Verification\n\n| Requirement(s) | How verified |\n|---|---|\n| FIN-01 | decoy |\n",
		},
		{
			name: "only fenced row",
			spec: "## 4. Financial Correctness and Control Requirements\n\n### 4.1 Money representation\n\n" +
				"```\n| FIN-01 | fenced row |\n```\n\n" +
				"### 4.8 Verification\n\n| Requirement(s) | How verified |\n|---|---|\n| FIN-01 | decoy |\n",
		},
		{name: "duplicate ID", spec: specDocWithRows("| FIN-01 | first text |", "| FIN-01 | second text |")},
		{name: "malformed FIN-1", spec: specDocWithRows("| FIN-1 | text |")},
		{name: "malformed FIN-100", spec: specDocWithRows("| FIN-100 | text |")},
		{name: "malformed FIN bare", spec: specDocWithRows("| FIN | text |")},
		{name: "extra third cell", spec: specDocWithRows("| FIN-01 | text | extra |")},
		{name: "missing second cell", spec: specDocWithRows("| FIN-01 |")},
		{name: "empty text", spec: specDocWithRows("| FIN-01 |   |")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newFixtureRepo(t)
			r.write("docs/spec.md", tc.spec)
			r.write("docs/ROADMAP.md", roadmapForIDs("FIN-01"))
			r.write("docs/waivers.yaml", emptyWaiversYAML)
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
		})
	}
}

func TestAppendixAParityExpansionAndLoad(t *testing.T) {
	ids := []string{"FIN-01", "FIN-02", "FIN-03", "FIN-04", "FIN-06", "FIN-10", "FIN-11", "FIN-14"}
	r := newFixtureRepo(t)
	r.write("docs/spec.md", standardSpecDoc(ids...))
	r.write("docs/ROADMAP.md", roadmapDoc("FIN-02, 03, 04, 06", "FIN-01", "FIN-10, 11, 14"))
	r.write("docs/waivers.yaml", emptyWaiversYAML)
	r.writeCoveringTest("pkg/all_test.go", ids...)

	gotIDs, err := loadAppendixA(r.root)
	if err != nil {
		t.Fatalf("loadAppendixA: %v", err)
	}
	if !reflect.DeepEqual(gotIDs, ids) {
		t.Fatalf("loadAppendixA = %v, want %v", gotIDs, ids)
	}

	// Explicit FIN- prefix on later comma-list items is accepted too.
	r.write("docs/ROADMAP.md", roadmapDoc("FIN-01", "FIN-02, FIN-03, FIN-04, FIN-06", "FIN-10, FIN-11, FIN-14"))
	gotIDs, err = loadAppendixA(r.root)
	if err != nil {
		t.Fatalf("loadAppendixA explicit prefix: %v", err)
	}
	if !reflect.DeepEqual(gotIDs, ids) {
		t.Fatalf("loadAppendixA explicit prefix = %v, want %v", gotIDs, ids)
	}

	code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
	if code != 0 {
		t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	code, stdout, stderr = runFinCoverage(t, "--root", r.root)
	if code != 0 {
		t.Fatalf("check exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if want := "fin-coverage: OK requirements=8 covered=8 waived=0 tests=1\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestAppendixADriftExitOne(t *testing.T) {
	t.Run("missing ID", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01", "FIN-02")
		r.write("docs/ROADMAP.md", roadmapDoc("FIN-01"))
		r.writeCoveringTest("pkg/all_test.go", "FIN-01", "FIN-02")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 1 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		for _, want := range []string{"Appendix A", "missing", "FIN-02"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want %q", stderr, want)
			}
		}
	})

	t.Run("extra ID", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01")
		r.write("docs/ROADMAP.md", roadmapDoc("FIN-01", "FIN-99"))
		r.writeCoveringTest("pkg/all_test.go", "FIN-01")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 1 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		for _, want := range []string{"Appendix A", "extra", "FIN-99"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want %q", stderr, want)
			}
		}
	})

	t.Run("missing and extra", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01", "FIN-02")
		r.write("docs/ROADMAP.md", roadmapDoc("FIN-01", "FIN-99"))
		r.writeCoveringTest("pkg/all_test.go", "FIN-01", "FIN-02")
		code, _, stderr := runFinCoverage(t, "--root", r.root)
		if code != 1 {
			t.Fatalf("exit = %d, stderr=%q; want 1", code, stderr)
		}
		for _, want := range []string{"FIN-02", "FIN-99", "missing", "extra"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want %q", stderr, want)
			}
		}
	})
}

func TestAppendixAParseErrorsExitTwo(t *testing.T) {
	cases := []struct {
		name     string
		roadmap  string
		removeIt bool
	}{
		{name: "missing file", removeIt: true},
		{name: "missing heading", roadmap: "# Roadmap\n\nNo appendix here.\n"},
		{name: "heading without table", roadmap: "# Roadmap\n\n## Appendix A · Requirement to task map\n\nProse only.\n"},
		{name: "table without header", roadmap: "## Appendix A · Requirement to task map\n\n| FIN-01 | M1-01 | M1-01 |\n"},
		{name: "wrong header", roadmap: "## Appendix A · Requirement to task map\n\n| Req | Built | Verified |\n|---|---|---|\n| FIN-01 | M1-01 | M1-01 |\n"},
		{name: "bad separator", roadmap: "## Appendix A · Requirement to task map\n\n| Requirement | Built | Verified |\n| xx | yy | zz |\n| FIN-01 | M1-01 | M1-01 |\n"},
		{name: "no data rows", roadmap: roadmapDoc()},
		{name: "range to", roadmap: roadmapDoc("FIN-01 to 25")},
		{name: "range dashes", roadmap: roadmapDoc("FIN-01-25")},
		{name: "wildcard", roadmap: roadmapDoc("FIN-*")},
		{name: "malformed FIN-1", roadmap: roadmapDoc("FIN-1")},
		{name: "malformed implicit one digit", roadmap: roadmapDoc("FIN-01, 2")},
		{name: "trailing comma", roadmap: roadmapDoc("FIN-01,")},
		{name: "empty cell", roadmap: roadmapDoc("")},
		{name: "next heading before table", roadmap: "## Appendix A · Requirement to task map\n\n## Next\n\n| Requirement | Built | Verified |\n|---|---|---|\n| FIN-01 | M | M |\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newFixtureRepo(t)
			r.writeCommonFiles("FIN-01")
			if tc.removeIt {
				r.remove("docs/ROADMAP.md")
			} else {
				r.write("docs/ROADMAP.md", tc.roadmap)
			}
			r.writeCoveringTest("pkg/fin01_test.go", "FIN-01")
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
		})
	}
}

func TestAnnotationScannerFileLevel(t *testing.T) {
	root := t.TempDir()
	writeFixtureFile(t, root, "pkg/a_test.go",
		"//go:build integration\n\n// covers: FIN-01, FIN-02\npackage pkg\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n")
	writeFixtureFile(t, root, "pkg/b_test.go",
		"package pkg\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n\n// covers: FIN-03\n")
	writeFixtureFile(t, root, "pkg/c_test.go",
		"package pkg\n\n// covers:FIN-02\nfunc c() {}\n")
	writeFixtureFile(t, root, "pkg/helper/helpers_test.go",
		"package helper\n\n//   covers:  FIN-04   FIN-01\n")
	writeFixtureFile(t, root, "pkg/d_test.go",
		"package pkg\n\n"+
			"// covers: 11.4, 9, M6-02 AC-3, prose, FIN-M5-05-14..18,24,33\n"+
			"const s = \"// covers: FIN-05\"\n"+
			"const raw = `// covers: FIN-05`\n"+
			"/* covers: FIN-05 */\n"+
			"func d() {}\n")
	writeFixtureFile(t, root, "pkg/plain.go", "package pkg\n\n// covers: FIN-06\n")
	writeFixtureFile(t, root, "pkg/comment_test.go",
		"package pkg\n\n// note covers: FIN-06\n// coversx: FIN-06\n//Covers: FIN-06\n")
	writeFixtureFile(t, root, "pkg/boundary_test.go",
		"package pkg\n\n// covers: FIN-01x, XFIN-01, FIN-01-02, FIN-01_FIN-02, FIN-M5-05-14\n")
	for _, dir := range []string{".git", ".team", "node_modules", "tmp", "vendor", "nested/vendor"} {
		writeFixtureFile(t, root, dir+"/x_test.go", "package x\n\n// covers: FIN-10, FIN-99\n")
	}

	known := map[string]bool{
		"FIN-01": true, "FIN-02": true, "FIN-03": true, "FIN-04": true,
		"FIN-05": true, "FIN-06": true, "FIN-10": true,
	}
	covered, problems, err := scanAnnotations(root, known)
	if err != nil {
		t.Fatalf("scanAnnotations: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %v, want none", problems)
	}
	want := map[string][]string{
		"FIN-01": {"pkg/a_test.go", "pkg/helper/helpers_test.go"},
		"FIN-02": {"pkg/a_test.go", "pkg/c_test.go"},
		"FIN-03": {"pkg/b_test.go"},
		"FIN-04": {"pkg/helper/helpers_test.go"},
	}
	if !reflect.DeepEqual(covered, want) {
		t.Fatalf("covered = %#v, want %#v", covered, want)
	}
}

func TestUnknownAnnotationsExitOne(t *testing.T) {
	cases := []struct {
		name       string
		annotation string
		wantToken  string
	}{
		{name: "unknown FIN-99", annotation: "FIN-99", wantToken: "FIN-99"},
		{name: "malformed FIN-1", annotation: "FIN-1", wantToken: "FIN-1"},
		{name: "malformed FIN-010", annotation: "FIN-010", wantToken: "FIN-010"},
		{name: "valid plus unknown", annotation: "FIN-01, FIN-99", wantToken: "FIN-99"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newFixtureRepo(t)
			r.writeCommonFiles("FIN-01", "FIN-02")
			r.write("pkg/unknown_test.go", "package pkg\n\n// covers: "+tc.annotation+"\n")
			code, stdout, stderr := runFinCoverage(t, "--root", r.root)
			if code != 1 {
				t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			want := "pkg/unknown_test.go:3: unknown/malformed FIN annotation " + tc.wantToken
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want substring %q", stderr, want)
			}
		})
	}
}

func TestAnnotationBoundaryTokensIgnored(t *testing.T) {
	r := newFixtureRepo(t)
	r.writeCommonFiles("FIN-01", "FIN-02")
	r.writeCoveringTest("pkg/ok_test.go", "FIN-01", "FIN-02")
	r.write("pkg/boundary_test.go",
		"package pkg\n\n// covers: FIN-01x, XFIN-01, FIN-01-02, FIN-01_FIN-02, FIN-M5-05-14, 11.4, 9, M6-02 AC-3\n")
	code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
	if code != 0 {
		t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if want := "fin-coverage: OK requirements=2 covered=2 waived=0 tests=1 wrote=docs/requirements-coverage.md\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	code, stdout, stderr = runFinCoverage(t, "--root", r.root)
	if code != 0 {
		t.Fatalf("check exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
	}
	if want := "fin-coverage: OK requirements=2 covered=2 waived=0 tests=1\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestUnknownAnnotationDiagnosticsSorted(t *testing.T) {
	root := t.TempDir()
	writeFixtureFile(t, root, "pkg/z_test.go", "package z\n\n// covers: FIN-99\n")
	writeFixtureFile(t, root, "pkg/a_test.go", "package a\n\n// covers: FIN-98\n\n// covers: FIN-97\n")
	known := map[string]bool{"FIN-01": true}
	_, problems, err := scanAnnotations(root, known)
	if err != nil {
		t.Fatalf("scanAnnotations: %v", err)
	}
	want := []string{
		"pkg/a_test.go:3: unknown/malformed FIN annotation FIN-98",
		"pkg/a_test.go:5: unknown/malformed FIN annotation FIN-97",
		"pkg/z_test.go:3: unknown/malformed FIN annotation FIN-99",
	}
	if !reflect.DeepEqual(problems, want) {
		t.Fatalf("problems = %#v, want %#v", problems, want)
	}
}

func TestAnnotationFatalErrorsExitTwo(t *testing.T) {
	t.Run("malformed Go file", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01")
		r.write("pkg/broken_test.go", "package pkg\n\nfunc Broken( {\n")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		for _, want := range []string{"fin-coverage: ", "pkg/broken_test.go"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want %q", stderr, want)
			}
		}
	})

	t.Run("unreadable test file", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01")
		r.writeCoveringTest("pkg/fin01_test.go", "FIN-01")
		link := filepath.Join(r.root, "pkg", "missing_test.go")
		if err := os.Symlink("does-not-exist", link); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "pkg/missing_test.go") {
			t.Errorf("stderr = %q, want path", stderr)
		}
	})

	t.Run("missing root", func(t *testing.T) {
		root := t.TempDir()
		code, stdout, stderr := runFinCoverage(t, "--root", filepath.Join(root, "does-not-exist"))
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

func newWaiverFixture(t *testing.T, ids, coveredIDs []string, waiversYAML string) *fixtureRepo {
	t.Helper()
	r := newFixtureRepo(t)
	r.write("docs/spec.md", standardSpecDoc(ids...))
	r.write("docs/ROADMAP.md", roadmapForIDs(ids...))
	if waiversYAML != "" {
		r.write("docs/waivers.yaml", waiversYAML)
	}
	for i, id := range coveredIDs {
		r.writeCoveringTest(fmt.Sprintf("pkg/cover%02d_test.go", i), id)
	}
	return r
}

func TestWaiversEmptyAndValidGap(t *testing.T) {
	t.Run("valid waiver satisfies uncovered gap", func(t *testing.T) {
		r := newWaiverFixture(t, []string{"FIN-01", "FIN-02"}, []string{"FIN-01"},
			"schema: coverage-waivers/v1\n"+
				"waivers:\n"+
				"  - requirement: FIN-02\n"+
				"    reason: \"  Pending external dependency tracked in Q-99  \"\n")
		code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
		if code != 0 {
			t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
		}
		wantOut := "fin-coverage: OK requirements=2 covered=1 waived=1 tests=1 wrote=docs/requirements-coverage.md\n"
		if stdout != wantOut {
			t.Fatalf("stdout = %q, want %q", stdout, wantOut)
		}
		if stderr != "" {
			t.Errorf("stderr = %q, want empty", stderr)
		}
		doc := r.read("docs/requirements-coverage.md")
		for _, want := range []string{
			"Summary: 2 requirements — covered: 1, waived: 1, uncovered: 0.",
			"| FIN-02 | Requirement text for FIN-02. | waived | waiver: Pending external dependency tracked in Q-99 |",
		} {
			if !strings.Contains(doc, want) {
				t.Errorf("doc missing %q\n%s", want, doc)
			}
		}
		code, stdout, stderr = runFinCoverage(t, "--root", r.root)
		if code != 0 {
			t.Fatalf("check exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
		}
		if want := "fin-coverage: OK requirements=2 covered=1 waived=1 tests=1\n"; stdout != want {
			t.Fatalf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("empty waivers file with comments", func(t *testing.T) {
		r := newWaiverFixture(t, []string{"FIN-01"}, []string{"FIN-01"}, emptyWaiversYAML)
		code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
		if code != 0 {
			t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "requirements=1 covered=1 waived=0 tests=1") {
			t.Errorf("stdout = %q", stdout)
		}
	})
}

func TestWaiverReasonBoundaries(t *testing.T) {
	pass := []struct {
		name   string
		reason string
	}{
		{name: "exactly 10 runes", reason: "0123456789"},
		{name: "exactly 500 runes", reason: strings.Repeat("a", 500)},
		{name: "10 unicode runes", reason: strings.Repeat("é", 10)},
		{name: "trimmed context", reason: "  valid enough reason  "},
	}
	for _, tc := range pass {
		t.Run("pass "+tc.name, func(t *testing.T) {
			yaml := "schema: coverage-waivers/v1\nwaivers:\n  - requirement: FIN-02\n    reason: " + yamlQuote(tc.reason) + "\n"
			r := newWaiverFixture(t, []string{"FIN-01", "FIN-02"}, []string{"FIN-01"}, yaml)
			code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
			if code != 0 {
				t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 0", code, stdout, stderr)
			}
			if !strings.Contains(stdout, "covered=1 waived=1") {
				t.Errorf("stdout = %q", stdout)
			}
		})
	}

	fail := []struct {
		name   string
		reason string
	}{
		{name: "empty", reason: ""},
		{name: "whitespace only", reason: "     "},
		{name: "short", reason: "too short"},
		{name: "9 runes", reason: "123456789"},
		{name: "9 unicode runes", reason: strings.Repeat("é", 9)},
		{name: "501 runes", reason: strings.Repeat("a", 501)},
		{name: "newline", reason: "line one is here\nline two is here"},
		{name: "carriage return", reason: "line one is here\rline two is here"},
	}
	for _, tc := range fail {
		t.Run("fail "+tc.name, func(t *testing.T) {
			yaml := "schema: coverage-waivers/v1\nwaivers:\n  - requirement: FIN-02\n    reason: " + yamlQuote(tc.reason) + "\n"
			r := newWaiverFixture(t, []string{"FIN-01", "FIN-02"}, []string{"FIN-01"}, yaml)
			code, stdout, stderr := runFinCoverage(t, "--root", r.root)
			if code != 1 {
				t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			for _, want := range []string{"FIN-02", "reason"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want %q", stderr, want)
				}
			}
		})
	}

	t.Run("fail multiline block scalar", func(t *testing.T) {
		yaml := "schema: coverage-waivers/v1\nwaivers:\n  - requirement: FIN-02\n    reason: |\n      Enough words on line one\n      and more on line two\n"
		r := newWaiverFixture(t, []string{"FIN-01", "FIN-02"}, []string{"FIN-01"}, yaml)
		code, _, stderr := runFinCoverage(t, "--root", r.root)
		if code != 1 {
			t.Fatalf("exit = %d, stderr=%q; want 1", code, stderr)
		}
		for _, want := range []string{"FIN-02", "reason"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want %q", stderr, want)
			}
		}
	})
}

// yamlQuote encodes s as a YAML double-quoted scalar.
func yamlQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func TestWaiverSemanticErrors(t *testing.T) {
	t.Run("unknown requirement", func(t *testing.T) {
		yaml := "schema: coverage-waivers/v1\nwaivers:\n  - requirement: FIN-99\n    reason: A sufficiently long reason\n"
		r := newWaiverFixture(t, []string{"FIN-01"}, []string{"FIN-01"}, yaml)
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 1 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "FIN-99") {
			t.Errorf("stderr = %q, want FIN-99", stderr)
		}
	})

	badRequirement := []struct {
		name string
		raw  string
	}{
		{name: "malformed FIN-1", raw: "FIN-1"},
		{name: "wildcard", raw: "FIN-*"},
		{name: "range", raw: "FIN-01..02"},
		{name: "comma list", raw: "\"FIN-01, FIN-02\""},
		{name: "empty quoted", raw: "\"\""},
		{name: "surrounding spaces", raw: "\" FIN-01 \""},
	}
	for _, tc := range badRequirement {
		t.Run("invalid requirement "+tc.name, func(t *testing.T) {
			yaml := "schema: coverage-waivers/v1\nwaivers:\n  - requirement: " + tc.raw + "\n    reason: A sufficiently long reason\n"
			r := newWaiverFixture(t, []string{"FIN-01"}, []string{"FIN-01"}, yaml)
			code, stdout, stderr := runFinCoverage(t, "--root", r.root)
			if code != 1 {
				t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(stderr, "waiver") {
				t.Errorf("stderr = %q, want waiver diagnostic", stderr)
			}
		})
	}

	t.Run("duplicate requirement", func(t *testing.T) {
		yaml := "schema: coverage-waivers/v1\nwaivers:\n" +
			"  - requirement: FIN-02\n    reason: First sufficiently long reason\n" +
			"  - requirement: FIN-02\n    reason: Second sufficiently long reason\n"
		r := newWaiverFixture(t, []string{"FIN-01", "FIN-02"}, []string{"FIN-01"}, yaml)
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 1 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		for _, want := range []string{"duplicate", "FIN-02"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want %q", stderr, want)
			}
		}
	})

	t.Run("uncovered without waiver", func(t *testing.T) {
		r := newWaiverFixture(t, []string{"FIN-01", "FIN-02"}, []string{"FIN-01"}, emptyWaiversYAML)
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 1 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "FIN-02") || !strings.Contains(stderr, "uncovered") {
			t.Errorf("stderr = %q, want uncovered FIN-02", stderr)
		}
		if strings.Contains(stderr, "uncovered requirement FIN-01") {
			t.Errorf("stderr = %q, FIN-01 is covered", stderr)
		}
	})
}

func TestWaiverStaleCoveredFails(t *testing.T) {
	yaml := "schema: coverage-waivers/v1\nwaivers:\n  - requirement: FIN-01\n    reason: A sufficiently long reason\n"
	r := newWaiverFixture(t, []string{"FIN-01", "FIN-02"}, []string{"FIN-01", "FIN-02"}, yaml)
	r.write("docs/requirements-coverage.md", "sentinel\n")
	code, stdout, stderr := runFinCoverage(t, "--root", r.root, "--write")
	if code != 1 {
		t.Fatalf("--write exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	for _, want := range []string{"FIN-01", "stale", "remove the waiver"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want %q", stderr, want)
		}
	}
	if got := r.read("docs/requirements-coverage.md"); got != "sentinel\n" {
		t.Errorf("doc changed on failed --write: %q", got)
	}
}

func TestWaiverSchemaErrorsExitTwo(t *testing.T) {
	entryPrefix := "schema: coverage-waivers/v1\nwaivers:\n  - requirement: FIN-02\n"
	cases := []struct {
		name     string
		content  string
		removeIt bool
	}{
		{name: "missing file", removeIt: true},
		{name: "empty file", content: ""},
		{name: "comments only", content: "# just a comment\n"},
		{name: "malformed YAML", content: "schema: [unterminated\nwaivers: []\n"},
		{name: "multi document", content: "schema: coverage-waivers/v1\nwaivers: []\n---\nschema: coverage-waivers/v1\nwaivers: []\n"},
		{name: "trailing empty document", content: "schema: coverage-waivers/v1\nwaivers: []\n---\n"},
		{name: "missing schema", content: "waivers: []\n"},
		{name: "missing waivers", content: "schema: coverage-waivers/v1\n"},
		{name: "wrong schema", content: "schema: coverage-waivers/v2\nwaivers: []\n"},
		{name: "schema wrong type", content: "schema: 123\nwaivers: []\n"},
		{name: "unknown top-level field", content: "schema: coverage-waivers/v1\nwaivers: []\nextra: true\n"},
		{name: "top-level list", content: "- schema: coverage-waivers/v1\n- waivers: []\n"},
		{name: "top-level scalar", content: "hello\n"},
		{name: "non-list waivers", content: "schema: coverage-waivers/v1\nwaivers: {}\n"},
		{name: "null waivers", content: "schema: coverage-waivers/v1\nwaivers:\n"},
		{name: "scalar waivers", content: "schema: coverage-waivers/v1\nwaivers: none\n"},
		{name: "non-mapping entry", content: "schema: coverage-waivers/v1\nwaivers:\n  - FIN-02\n"},
		{name: "sequence entry", content: "schema: coverage-waivers/v1\nwaivers:\n  - [FIN-02, sufficiently long reason]\n"},
		{name: "missing requirement", content: "schema: coverage-waivers/v1\nwaivers:\n  - reason: A sufficiently long reason\n"},
		{name: "missing reason", content: entryPrefix},
		{name: "unknown entry field", content: entryPrefix + "    reason: A sufficiently long reason\n    owner: bob\n"},
		{name: "requirement wrong type int", content: "schema: coverage-waivers/v1\nwaivers:\n  - requirement: 123\n    reason: A sufficiently long reason\n"},
		{name: "requirement wrong type list", content: "schema: coverage-waivers/v1\nwaivers:\n  - requirement: [FIN-02]\n    reason: A sufficiently long reason\n"},
		{name: "requirement null", content: "schema: coverage-waivers/v1\nwaivers:\n  - requirement:\n    reason: A sufficiently long reason\n"},
		{name: "reason wrong type int", content: entryPrefix + "    reason: 123\n"},
		{name: "reason wrong type bool", content: entryPrefix + "    reason: true\n"},
		{name: "reason null", content: entryPrefix + "    reason:\n"},
		{name: "reason list", content: entryPrefix + "    reason: [a, b]\n"},
		{name: "duplicate top-level key", content: "schema: coverage-waivers/v1\nschema: coverage-waivers/v1\nwaivers: []\n"},
		{name: "duplicate entry key", content: entryPrefix + "    requirement: FIN-02\n    reason: A sufficiently long reason\n"},
		{name: "non-string key", content: "schema: coverage-waivers/v1\nwaivers: []\n1: x\n"},
		{name: "trailing garbage", content: "schema: coverage-waivers/v1\nwaivers: []\nfoo\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newFixtureRepo(t)
			r.writeCommonFiles("FIN-01", "FIN-02")
			r.writeCoveringTest("pkg/all_test.go", "FIN-01", "FIN-02")
			if tc.removeIt {
				r.remove("docs/waivers.yaml")
			} else {
				r.write("docs/waivers.yaml", tc.content)
			}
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
		})
	}

	t.Run("unreadable waivers file", func(t *testing.T) {
		r := newFixtureRepo(t)
		r.writeCommonFiles("FIN-01")
		r.writeCoveringTest("pkg/all_test.go", "FIN-01")
		r.remove("docs/waivers.yaml")
		if err := os.Symlink("does-not-exist", filepath.Join(r.root, "docs", "waivers.yaml")); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		code, stdout, stderr := runFinCoverage(t, "--root", r.root)
		if code != 2 {
			t.Fatalf("exit = %d, stdout=%q stderr=%q; want 2", code, stdout, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, "docs/waivers.yaml") {
			t.Errorf("stderr = %q, want docs/waivers.yaml", stderr)
		}
	})
}

func TestCollectsAllGateFailures(t *testing.T) {
	r := newFixtureRepo(t)
	r.writeCommonFiles("FIN-01", "FIN-02", "FIN-03")
	r.write("docs/ROADMAP.md", roadmapDoc("FIN-01", "FIN-02", "FIN-99"))
	r.writeCoveringTest("pkg/fin01_test.go", "FIN-01")
	r.write("pkg/unknown_test.go", "package pkg\n\n// covers: FIN-98\n")
	r.write("docs/waivers.yaml", "schema: coverage-waivers/v1\nwaivers:\n"+
		"  - requirement: FIN-01\n    reason: A sufficiently long reason\n"+
		"  - requirement: FIN-02\n    reason: tiny\n"+
		"  - requirement: FIN-77\n    reason: A sufficiently long reason\n")
	code, stdout, stderr := runFinCoverage(t, "--root", r.root)
	if code != 1 {
		t.Fatalf("exit = %d, stdout=%q stderr=%q; want 1", code, stdout, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	for _, want := range []string{
		"Appendix A",
		"FIN-99",
		"FIN-03",
		"FIN-98",
		"unknown/malformed FIN annotation",
		"FIN-01",
		"remove the waiver",
		"FIN-02",
		"reason",
		"uncovered",
		"FIN-77",
		"missing generated doc",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q:\n%s", want, stderr)
		}
	}
	code2, _, stderr2 := runFinCoverage(t, "--root", r.root)
	if code2 != 1 || stderr2 != stderr {
		t.Errorf("second run not deterministic: code=%d\nfirst=%q\nsecond=%q", code2, stderr, stderr2)
	}
}

func TestRenderDocGolden(t *testing.T) {
	reqs := []requirement{
		{id: "FIN-01", text: "**Atomic** `apply` with a \\| escaped pipe.", number: 1},
		{id: "FIN-02", text: `Simple "quoted" text.`, number: 2},
		{id: "FIN-10", text: "Waived item.", number: 10},
		{id: "FIN-20", text: "Uncovered item.", number: 20},
	}
	coverage := map[string][]string{
		"FIN-01": {"internal/x_test.go", "cmd/a_test.go"}, // unsorted on purpose
		"FIN-02": {"pkg/b_test.go"},
	}
	waivers := map[string]string{
		"FIN-10": "Dependency on future task; tracked in Q-99",
		"FIN-02": "covered requirements are never masked",
	}
	got := renderDoc(reqs, coverage, waivers)
	want := "# Requirement coverage\n" +
		"\n" +
		"Generated by `go run ./tools/fincoverage --write`; do not edit this file by hand.\n" +
		"Regenerate after changing tests, waivers, or `docs/spec.md`.\n" +
		"\n" +
		"Coverage is file-level: a requirement is covered when any `_test.go` file in\n" +
		"the repository has a `// covers:` annotation naming its FIN ID anywhere in the\n" +
		"file (header, build-tagged file, helper, or test comment). Comments are parsed\n" +
		"with `go/parser`, so comment-like text inside string literals does not count,\n" +
		"and the checker never runs the tests.\n" +
		"\n" +
		"Waivers are read from `docs/waivers.yaml` (`schema: coverage-waivers/v1`). A\n" +
		"waiver applies only to an uncovered requirement and renders as `waived` with\n" +
		"its reason; covered requirements are always reported as covered.\n" +
		"\n" +
		"Summary: 4 requirements — covered: 2, waived: 1, uncovered: 1.\n" +
		"\n" +
		"| Requirement | Text | Status | Evidence |\n" +
		"|---|---|---|---|\n" +
		"| FIN-01 | **Atomic** `apply` with a \\| escaped pipe. | covered | `cmd/a_test.go`, `internal/x_test.go` |\n" +
		"| FIN-02 | Simple \"quoted\" text. | covered | `pkg/b_test.go` |\n" +
		"| FIN-10 | Waived item. | waived | waiver: Dependency on future task; tracked in Q-99 |\n" +
		"| FIN-20 | Uncovered item. | uncovered | — |\n"
	if got != want {
		t.Fatalf("renderDoc mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
	if !strings.HasSuffix(got, "\n") {
		t.Errorf("doc must end with newline")
	}
	if strings.Contains(got, "\r") {
		t.Errorf("doc contains CR")
	}
}

func TestRenderDocEscapingAndDeterminism(t *testing.T) {
	reqs := []requirement{
		{id: "FIN-01", text: "a | b and c \\| d\nsecond line\r\nthird", number: 1},
		{id: "FIN-02", text: "Uses `code` and *emphasis*.", number: 2},
	}
	waivers := map[string]string{"FIN-02": "uses | pipe"}
	got := renderDoc(reqs, nil, waivers)
	for _, want := range []string{
		"| FIN-01 | a \\| b and c \\| d second line third | uncovered | — |",
		"| FIN-02 | Uses `code` and *emphasis*. | waived | waiver: uses \\| pipe |",
		"Summary: 2 requirements — covered: 0, waived: 1, uncovered: 1.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("doc missing %q\n%s", want, got)
		}
	}
	if strings.Contains(got, "/Users/") || strings.Contains(got, "/tmp/") || strings.Contains(got, "/private/var/") {
		t.Errorf("doc contains absolute path")
	}

	coverageA := map[string][]string{"FIN-01": {"z_test.go", "a_test.go"}}
	coverageB := map[string][]string{"FIN-01": {"a_test.go", "z_test.go"}}
	first := renderDoc(reqs[:1], coverageA, nil)
	second := renderDoc(reqs[:1], coverageB, nil)
	if first != second {
		t.Errorf("renderDoc is not map-order deterministic:\n%s\n---\n%s", first, second)
	}
	if again := renderDoc(reqs[:1], coverageA, nil); again != first {
		t.Errorf("renderDoc repeat differs")
	}
	if !strings.Contains(first, "`a_test.go`, `z_test.go`") {
		t.Errorf("covered evidence paths not sorted:\n%s", first)
	}
}
