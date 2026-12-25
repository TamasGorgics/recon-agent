package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const emptyWaiversYAML = "# Coverage waivers (schema: coverage-waivers/v1).\n" +
	"# Waive only a real gap with a specific single-line reason; remove once covered.\n" +
	"schema: coverage-waivers/v1\n" +
	"waivers: []\n"

// writeFixtureFile writes rel under root, creating parent directories.
func writeFixtureFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

// fixtureRepo is a hermetic repository root under t.TempDir().
type fixtureRepo struct {
	t    *testing.T
	root string
}

func newFixtureRepo(t *testing.T) *fixtureRepo {
	t.Helper()
	return &fixtureRepo{t: t, root: t.TempDir()}
}

func (r *fixtureRepo) write(rel, content string) {
	r.t.Helper()
	writeFixtureFile(r.t, r.root, rel, content)
}

func (r *fixtureRepo) remove(rel string) {
	r.t.Helper()
	if err := os.RemoveAll(filepath.Join(r.root, filepath.FromSlash(rel))); err != nil {
		r.t.Fatalf("remove %s: %v", rel, err)
	}
}

func (r *fixtureRepo) read(rel string) string {
	r.t.Helper()
	data, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(rel)))
	if err != nil {
		r.t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

// specDocWithRows builds a spec whose requirement rows live in section 4.1
// and includes decoys in a fenced code block, section 4.8, and a later section.
func specDocWithRows(rows ...string) string {
	var b strings.Builder
	b.WriteString("# Spec fixture\n\n")
	b.WriteString("## 4. Financial Correctness and Control Requirements\n\n")
	b.WriteString("### 4.1 Money representation\n\n")
	b.WriteString("| ID | Requirement |\n|---|---|\n")
	for _, row := range rows {
		b.WriteString(row)
		if !strings.HasSuffix(row, "\n") {
			b.WriteString("\n")
		}
	}
	b.WriteString("\n```\n| FIN-77 | fenced code decoy |\n```\n\n")
	b.WriteString("| Note | Not a requirement row |\n|---|---|\n| info | ignored |\n\n")
	b.WriteString("### 4.8 Verification\n\n| Requirement(s) | How verified |\n|---|---|\n")
	b.WriteString("| FIN-01, 02, 05 | range and comma decoy |\n")
	b.WriteString("| FIN-20 to 25 | range decoy |\n\n")
	b.WriteString("## 5. Matching Engine\n\n| ID | Requirement |\n|---|---|\n")
	b.WriteString("| FIN-88 | outside section decoy |\n")
	return b.String()
}

// standardSpecDoc builds a valid spec with one row per id in section 4.1.
func standardSpecDoc(ids ...string) string {
	rows := make([]string, len(ids))
	for i, id := range ids {
		rows[i] = fmt.Sprintf("| %s | Requirement text for %s. |", id, id)
	}
	return specDocWithRows(rows...)
}

// roadmapDoc builds a minimal ROADMAP with an Appendix A table whose first
// column cells are exactly the supplied cells.
func roadmapDoc(cells ...string) string {
	var b strings.Builder
	b.WriteString("# Roadmap fixture\n\n")
	b.WriteString("## Appendix A · Requirement to task map\n\n")
	b.WriteString("| Requirement | Built in | Verified in |\n|---|---|---|\n")
	for _, cell := range cells {
		fmt.Fprintf(&b, "| %s | M1-01 | M1-01 |\n", cell)
	}
	b.WriteString("\nM6-07 checks this table mechanically.\n")
	return b.String()
}

// roadmapForIDs builds an Appendix A table with one ID per row.
func roadmapForIDs(ids ...string) string {
	return roadmapDoc(ids...)
}

// goTestFile builds a valid _test.go file with the given `// covers:`
// annotation payloads at the file header.
func goTestFile(annotations ...string) string {
	var b strings.Builder
	for _, annotation := range annotations {
		b.WriteString("// covers: " + annotation + "\n")
	}
	b.WriteString("\npackage fixture\n\nimport \"testing\"\n\nfunc TestFixture(t *testing.T) {}\n")
	return b.String()
}

// writeCoveringTest writes one test file covering ids.
func (r *fixtureRepo) writeCoveringTest(rel string, ids ...string) {
	r.t.Helper()
	r.write(rel, goTestFile(strings.Join(ids, ", ")))
}

// writeCommonFiles writes valid spec, matching Appendix A, and empty waivers.
func (r *fixtureRepo) writeCommonFiles(ids ...string) {
	r.t.Helper()
	r.write("docs/spec.md", standardSpecDoc(ids...))
	r.write("docs/ROADMAP.md", roadmapForIDs(ids...))
	r.write("docs/waivers.yaml", emptyWaiversYAML)
}

func runFinCoverage(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}
