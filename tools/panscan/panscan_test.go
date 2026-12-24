// covers: FIN-60, FIN-61, FIN-62

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/casefile"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/redact"
)

const (
	fixtureDir     = "testdata"
	seededLogPath  = "testdata/seeded.log"
	cleanLogPath   = "testdata/clean.log"
	fakeAPIKey     = "oc_sk_" + "synthetic_fixture_do_not_use"
	fakeBearer     = "synthetic-" + "bearer-fixture-do-not-use"
	fakeSession    = "ses_" + "synthetic_fixture_session"
	cleanUUID      = "550e8400-e29b-41d4-a716-446655440000"
	cleanHex32     = "0123456789abcdef0123456789abcdef"
	cleanAccount   = "psp_clearing_usd"
	cleanTimestamp = "2026-12-22T10:15:30Z"
	cleanIBAN      = "NL91ABNA0417164300"
)

func syntheticPAN() string {
	return "4242 " + "4242 " + "4242 " + "4242"
}

func compactPAN() string {
	return "4242" + "4242" + "4242" + "4242"
}

func syntheticNonLuhn() string {
	return "4242 " + "4242 " + "4242 " + "4241"
}

func compactNonLuhn() string {
	return "4242" + "4242" + "4242" + "4241"
}

func readFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(data)
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func runScanner(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runPanscan(args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func assertNoRawValues(t *testing.T, output string) {
	t.Helper()
	for _, raw := range []string{
		syntheticPAN(),
		compactPAN(),
		fakeAPIKey,
		fakeBearer,
		fakeSession,
	} {
		if strings.Contains(output, raw) {
			t.Errorf("output leaked a full PAN or secret value")
		}
	}
}

type humanFinding struct {
	file   string
	line   int
	column int
	kind   string
	masked string
}

var humanFindingPattern = regexp.MustCompile(`^(.+?):(\d+):(\d+): kind=([^ ]+) masked=([^ ]+)$`)

func parseHumanFindings(t *testing.T, output string) []humanFinding {
	t.Helper()
	trimmed := strings.TrimSuffix(output, "\n")
	if trimmed == "" {
		return nil
	}
	lines := strings.Split(trimmed, "\n")
	findings := make([]humanFinding, 0, len(lines))
	for _, line := range lines {
		match := humanFindingPattern.FindStringSubmatch(line)
		if match == nil {
			t.Fatalf("human output line %q does not match path:line:col kind/masked format", line)
		}
		lineNo, err := strconv.Atoi(match[2])
		if err != nil {
			t.Fatalf("parse line %q: %v", match[2], err)
		}
		column, err := strconv.Atoi(match[3])
		if err != nil {
			t.Fatalf("parse column %q: %v", match[3], err)
		}
		findings = append(findings, humanFinding{
			file:   match[1],
			line:   lineNo,
			column: column,
			kind:   match[4],
			masked: match[5],
		})
	}
	return findings
}

type jsonFinding struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Kind   string `json:"kind"`
	Masked string `json:"masked"`
}

type jsonReport struct {
	Findings     []jsonFinding `json:"findings"`
	FilesScanned int           `json:"files_scanned"`
}

func parseJSONReport(t *testing.T, output string) jsonReport {
	t.Helper()
	if !json.Valid([]byte(output)) {
		t.Fatalf("scanner output is not valid JSON: %q", output)
	}
	var report jsonReport
	if err := json.Unmarshal([]byte(output), &report); err != nil {
		t.Fatalf("decode scanner JSON: %v", err)
	}
	return report
}

type errorReader struct {
	err error
}

func (r errorReader) Read([]byte) (int, error) { return 0, r.err }

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("synthetic write failure")
}

func TestScanBytesCore(t *testing.T) {
	if !redact.IsLuhnValid(compactPAN()) {
		t.Fatalf("seeded synthetic PAN is not Luhn valid")
	}
	if redact.IsLuhnValid(compactNonLuhn()) {
		t.Fatal("non-Luhn 16-digit run reported as Luhn valid")
	}

	lines := []string{
		"line one card " + syntheticPAN() + " ok",
		"line two non-luhn " + syntheticNonLuhn() + " ok",
		"line three api " + fakeAPIKey,
		"line four Authorization: Bearer " + fakeBearer,
		"line five x-opencode-session: " + fakeSession,
		"line six uuid " + cleanUUID + " hash " + cleanHex32 +
			" ts " + cleanTimestamp + " minor 1299 account " + cleanAccount,
	}
	input := strings.Join(lines, "\n")
	findings := scanBytes("inline.log", []byte(input))
	if len(findings) != 5 {
		t.Fatalf("scanBytes returned %d findings, want 5: %+v", len(findings), findings)
	}

	want := []struct {
		line   int
		column int
		kind   string
		masked string
	}{
		{1, strings.Index(lines[0], syntheticPAN()) + 1, "pan", "****4242"},
		{3, strings.Index(lines[2], fakeAPIKey) + 1, "secret:api_key", "[REDACTED]"},
		{4, strings.Index(lines[3], "Bearer "+fakeBearer) + 1, "secret:authorization", "[REDACTED]"},
		{4, strings.Index(lines[3], "Bearer "+fakeBearer) + 1, "secret:bearer", "[REDACTED]"},
		{5, strings.Index(lines[4], fakeSession) + 1, "secret:session_id", "[REDACTED]"},
	}
	for index, expected := range want {
		got := findings[index]
		if got.File != "inline.log" || got.Line != expected.line || got.Column != expected.column ||
			got.Kind != expected.kind || got.Masked != expected.masked {
			t.Errorf("finding %d = %+v, want file=inline.log line=%d column=%d kind=%s masked=%s",
				index, got, expected.line, expected.column, expected.kind, expected.masked)
		}
	}
	assertNoRawValues(t, fmt.Sprintf("%+v", findings))
}

func TestScanBytesHandlesBinaryAndInvalidUTF8(t *testing.T) {
	data := append([]byte{0xff, 0x00, 0xfe, 'c', 'a', 'r', 'd', ' '}, []byte(syntheticPAN())...)
	data = append(data, 0x00)
	findings := scanBytes("binary.bin", data)
	if len(findings) != 1 {
		t.Fatalf("binary scan returned %d findings, want 1: %+v", len(findings), findings)
	}
	if findings[0].Kind != "pan" || findings[0].Masked != "****4242" || findings[0].Line != 1 {
		t.Fatalf("binary scan finding = %+v, want pan/****4242/line 1", findings[0])
	}
	if got := scanBytes("binary.bin", []byte{0x00, 0xff, 0x10, 0x20}); len(got) != 0 {
		t.Fatalf("binary scan without PAN returned findings: %+v", got)
	}
}

func TestRunPanscanSeededLogHuman(t *testing.T) {
	code, stdout, stderr := runScanner(t, "", seededLogPath)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr=%q stdout=%q", code, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	findings := parseHumanFindings(t, stdout)
	if len(findings) != 5 {
		t.Fatalf("stdout reported %d findings, want 5:\n%s", len(findings), stdout)
	}

	seededLines := strings.Split(readFixture(t, "seeded.log"), "\n")
	wantKinds := []string{
		"pan",
		"secret:api_key",
		"secret:authorization",
		"secret:bearer",
		"secret:session_id",
	}
	wantMasked := []string{"****4242", "[REDACTED]", "[REDACTED]", "[REDACTED]", "[REDACTED]"}
	wantLines := []int{2, 3, 4, 4, 5}
	wantColumns := []int{
		strings.Index(seededLines[1], syntheticPAN()) + 1,
		strings.Index(seededLines[2], fakeAPIKey) + 1,
		strings.Index(seededLines[3], "Bearer "+fakeBearer) + 1,
		strings.Index(seededLines[3], "Bearer "+fakeBearer) + 1,
		strings.Index(seededLines[4], fakeSession) + 1,
	}
	for index, got := range findings {
		if got.file != seededLogPath || got.kind != wantKinds[index] || got.masked != wantMasked[index] ||
			got.line != wantLines[index] || got.column != wantColumns[index] {
			t.Errorf("finding %d = %+v, want file=%s line=%d column=%d kind=%s masked=%s",
				index, got, seededLogPath, wantLines[index], wantColumns[index], wantKinds[index], wantMasked[index])
		}
	}
	assertNoRawValues(t, stdout+stderr)
}

func TestRunPanscanCleanLogHuman(t *testing.T) {
	code, stdout, stderr := runScanner(t, "", cleanLogPath)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr=%q stdout=%q", code, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if want := "panscan: OK files_scanned=1\n"; stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestRunPanscanJSONOutput(t *testing.T) {
	code, stdout, stderr := runScanner(t, "", "--json", seededLogPath)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr=%q stdout=%q", code, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if strings.Count(stdout, "\n") != 1 || !strings.HasSuffix(stdout, "\n") {
		t.Fatalf("--json output must be one line ending in a newline: %q", stdout)
	}

	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &top); err != nil {
		t.Fatalf("decode top-level JSON: %v", err)
	}
	if len(top) != 2 {
		t.Fatalf("top-level keys = %d, want 2 (findings, files_scanned)", len(top))
	}
	if _, ok := top["findings"]; !ok {
		t.Fatal("JSON output is missing findings")
	}
	if _, ok := top["files_scanned"]; !ok {
		t.Fatal("JSON output is missing files_scanned")
	}
	var rawFindings []map[string]json.RawMessage
	if err := json.Unmarshal(top["findings"], &rawFindings); err != nil {
		t.Fatalf("decode findings: %v", err)
	}
	for index, raw := range rawFindings {
		if len(raw) != 5 {
			t.Fatalf("finding %d has %d keys, want 5 (file,line,column,kind,masked)", index, len(raw))
		}
		for _, key := range []string{"file", "line", "column", "kind", "masked"} {
			if _, ok := raw[key]; !ok {
				t.Fatalf("finding %d is missing key %q", index, key)
			}
		}
	}

	report := parseJSONReport(t, stdout)
	if report.FilesScanned != 1 {
		t.Fatalf("files_scanned = %d, want 1", report.FilesScanned)
	}
	if len(report.Findings) != 5 {
		t.Fatalf("findings = %d, want 5: %+v", len(report.Findings), report.Findings)
	}
	first := report.Findings[0]
	seededLines := strings.Split(readFixture(t, "seeded.log"), "\n")
	wantColumn := strings.Index(seededLines[1], syntheticPAN()) + 1
	if first.File != seededLogPath || first.Line != 2 || first.Column != wantColumn ||
		first.Kind != "pan" || first.Masked != "****4242" {
		t.Errorf("first finding = %+v, want pan ****4242 at %s:2:%d", first, seededLogPath, wantColumn)
	}
	for index, finding := range report.Findings[1:] {
		if finding.Masked != "[REDACTED]" {
			t.Errorf("secret finding %d masked = %q, want [REDACTED]", index+1, finding.Masked)
		}
	}
	assertNoRawValues(t, stdout+stderr)

	t.Run("clean", func(t *testing.T) {
		code, stdout, stderr := runScanner(t, "", "--json", cleanLogPath)
		if code != 0 || stderr != "" {
			t.Fatalf("exit=%d stderr=%q, want exit 0 and empty stderr", code, stderr)
		}
		if want := "{\"findings\":[],\"files_scanned\":1}\n"; stdout != want {
			t.Fatalf("stdout = %q, want %q (empty findings array, not null)", stdout, want)
		}
	})
}

func TestRunPanscanStdin(t *testing.T) {
	seeded := readFixture(t, "seeded.log")

	code, stdout, stderr := runScanner(t, seeded, "-")
	if code != 1 || stderr != "" {
		t.Fatalf("human stdin exit=%d stderr=%q, want exit 1 and empty stderr", code, stderr)
	}
	findings := parseHumanFindings(t, stdout)
	if len(findings) != 5 {
		t.Fatalf("human stdin findings = %d, want 5", len(findings))
	}
	for index, finding := range findings {
		if finding.file != "-" {
			t.Errorf("stdin finding %d file = %q, want -", index, finding.file)
		}
	}
	if findings[0].kind != "pan" || findings[0].masked != "****4242" {
		t.Errorf("stdin first finding = %+v, want pan ****4242", findings[0])
	}
	assertNoRawValues(t, stdout+stderr)

	code, stdout, stderr = runScanner(t, seeded, "--json", "-")
	if code != 1 || stderr != "" {
		t.Fatalf("JSON stdin exit=%d stderr=%q, want exit 1 and empty stderr", code, stderr)
	}
	report := parseJSONReport(t, stdout)
	if report.FilesScanned != 1 || len(report.Findings) != 5 {
		t.Fatalf("JSON stdin report = files_scanned %d findings %d, want 1 and 5", report.FilesScanned, len(report.Findings))
	}
	for index, finding := range report.Findings {
		if finding.File != "-" {
			t.Errorf("JSON stdin finding %d file = %q, want -", index, finding.File)
		}
	}
	assertNoRawValues(t, stdout+stderr)

	clean := readFixture(t, "clean.log")
	code, stdout, stderr = runScanner(t, clean, "-")
	if code != 0 || stderr != "" || stdout != "panscan: OK files_scanned=1\n" {
		t.Fatalf("clean human stdin exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	code, stdout, stderr = runScanner(t, clean, "--json", "-")
	if code != 0 || stderr != "" || stdout != "{\"findings\":[],\"files_scanned\":1}\n" {
		t.Fatalf("clean JSON stdin exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
}

func TestRunPanscanReportsPANAfterIBAN(t *testing.T) {
	const iban = "DE89370400440532013000"
	pan := compactPAN()
	const wantColumn = len(iban) + 2 // separator after the 22-character IBAN
	tests := []struct {
		name    string
		content string
	}{
		{"tsv", iban + "\t" + pan + "\n"},
		{"space", iban + " " + pan + "\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "iban_pan.log")
			writeTestFile(t, path, test.content)

			code, stdout, stderr := runScanner(t, "", "--json", path)
			if code != 1 || stderr != "" {
				t.Fatalf("exit=%d stderr=%q stdout=%q, want exit 1 and empty stderr", code, stderr, stdout)
			}
			report := parseJSONReport(t, stdout)
			if report.FilesScanned != 1 || len(report.Findings) != 1 {
				t.Fatalf("report = %+v, want 1 file and 1 finding", report)
			}
			finding := report.Findings[0]
			if finding.File != path || finding.Line != 1 || finding.Column != wantColumn ||
				finding.Kind != "pan" || finding.Masked != "****4242" {
				t.Fatalf("finding = %+v, want %s:1:%d pan ****4242", finding, path, wantColumn)
			}
			for _, forbidden := range []string{pan, iban} {
				if strings.Contains(stdout, forbidden) {
					t.Errorf("scanner output leaked %q: %s", forbidden, stdout)
				}
			}
		})
	}

	code, stdout, stderr := runScanner(t, iban+"\t"+pan+"\n", "-")
	if code != 1 || stderr != "" {
		t.Fatalf("human stdin exit=%d stderr=%q, want exit 1 and empty stderr", code, stderr)
	}
	findings := parseHumanFindings(t, stdout)
	if len(findings) != 1 || findings[0].kind != "pan" || findings[0].masked != "****4242" ||
		findings[0].line != 1 || findings[0].column != wantColumn {
		t.Fatalf("human stdin findings = %+v, want one pan/****4242 at 1:%d", findings, wantColumn)
	}
	for _, forbidden := range []string{pan, iban} {
		if strings.Contains(stdout+stderr, forbidden) {
			t.Errorf("human scanner output leaked %q: %s", forbidden, stdout+stderr)
		}
	}
}

func TestRunPanscanReportsPANInShortDigitSequence(t *testing.T) {
	pan := compactPAN()
	const amex = "378282246310005"
	tests := []struct {
		name    string
		content string
		col     int
		masked  string
	}{
		{"space after short token", "100 " + pan + "\n", 5, "****4242"},
		{"space before short token", pan + " 100\n", 1, "****4242"},
		{"tsv after short token", "100\t" + pan + "\n", 5, "****4242"},
		{"tsv before short token", pan + "\t100\n", 1, "****4242"},
		{"amex after short token tab", "100\t" + amex + "\n", 5, "****0005"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "short_sequence.log")
			writeTestFile(t, path, test.content)

			code, stdout, stderr := runScanner(t, "", "--json", path)
			if code != 1 || stderr != "" {
				t.Fatalf("exit=%d stderr=%q stdout=%q, want exit 1 and empty stderr", code, stderr, stdout)
			}
			report := parseJSONReport(t, stdout)
			if report.FilesScanned != 1 || len(report.Findings) != 1 {
				t.Fatalf("report = %+v, want 1 file and 1 finding", report)
			}
			finding := report.Findings[0]
			if finding.File != path || finding.Line != 1 || finding.Column != test.col ||
				finding.Kind != "pan" || finding.Masked != test.masked {
				t.Fatalf("finding = %+v, want %s:1:%d pan %s", finding, path, test.col, test.masked)
			}
			for _, forbidden := range []string{pan, amex} {
				if strings.Contains(stdout, forbidden) {
					t.Errorf("scanner output leaked %q: %s", forbidden, stdout)
				}
			}
		})
	}

	code, stdout, stderr := runScanner(t, "100\t"+pan+"\n", "-")
	if code != 1 || stderr != "" {
		t.Fatalf("human stdin exit=%d stderr=%q, want exit 1 and empty stderr", code, stderr)
	}
	findings := parseHumanFindings(t, stdout)
	if len(findings) != 1 || findings[0].kind != "pan" || findings[0].masked != "****4242" ||
		findings[0].line != 1 || findings[0].column != 5 {
		t.Fatalf("human stdin findings = %+v, want one pan/****4242 at 1:5", findings)
	}
	for _, forbidden := range []string{pan} {
		if strings.Contains(stdout+stderr, forbidden) {
			t.Errorf("human scanner output leaked %q: %s", forbidden, stdout+stderr)
		}
	}

	cleanPath := filepath.Join(t.TempDir(), "short_sequence_clean.log")
	writeTestFile(t, cleanPath, "4242 100\n")
	code, stdout, stderr = runScanner(t, "", cleanPath)
	if code != 0 || stderr != "" || stdout != "panscan: OK files_scanned=1\n" {
		t.Fatalf("clean exit=%d stderr=%q stdout=%q, want exit 0 OK", code, stderr, stdout)
	}
}

func TestRunPanscanStdinReadError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runPanscan([]string{"-"},
		errorReader{err: errors.New("synthetic stdin failure")}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty on input error", stdout.String())
	}
	if !strings.Contains(stderr.String(), "synthetic stdin failure") {
		t.Fatalf("stderr = %q, want stdin read error", stderr.String())
	}
}

func TestRunPanscanDirectory(t *testing.T) {
	t.Run("fixtures", func(t *testing.T) {
		code, stdout, stderr := runScanner(t, "", "--json", fixtureDir)
		if code != 1 {
			t.Fatalf("exit code = %d, want 1; stderr=%q", code, stderr)
		}
		if stderr != "" {
			t.Fatalf("stderr = %q, want empty", stderr)
		}
		report := parseJSONReport(t, stdout)
		if report.FilesScanned != 6 {
			t.Fatalf("files_scanned = %d, want 6", report.FilesScanned)
		}
		seededFiles := map[string]bool{
			filepath.Join(fixtureDir, "seeded.log"):         false,
			filepath.Join(fixtureDir, "seeded_trace.json"):  false,
			filepath.Join(fixtureDir, "seeded_report.html"): false,
			filepath.Join(fixtureDir, "seeded_dump.sql"):    false,
		}
		cleanFile := filepath.Join(fixtureDir, "clean.log")
		lastFile := ""
		for _, finding := range report.Findings {
			if finding.File == cleanFile {
				t.Errorf("clean fixture produced a finding: %+v", finding)
			}
			if finding.File < lastFile {
				t.Errorf("findings not in deterministic sorted file order: %q after %q", finding.File, lastFile)
			}
			lastFile = finding.File
			if finding.Kind == "pan" {
				if finding.Masked != "****4242" {
					t.Errorf("PAN finding masked = %q, want ****4242", finding.Masked)
				}
				if _, ok := seededFiles[finding.File]; ok {
					seededFiles[finding.File] = true
				}
			} else if finding.Masked != "[REDACTED]" {
				t.Errorf("secret finding masked = %q, want [REDACTED]", finding.Masked)
			}
		}
		for file, found := range seededFiles {
			if !found {
				t.Errorf("directory scan did not report the seeded PAN for %s", file)
			}
		}
		assertNoRawValues(t, stdout+stderr)

		codeAgain, stdoutAgain, stderrAgain := runScanner(t, "", "--json", fixtureDir)
		if codeAgain != code || stdoutAgain != stdout || stderrAgain != stderr {
			t.Fatalf("directory scan output is not deterministic")
		}
	})

	t.Run("sorted and skips git and team", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, filepath.Join(root, "b.log"), "card "+syntheticPAN()+"\n")
		writeTestFile(t, filepath.Join(root, "clean.log"), "non-luhn "+syntheticNonLuhn()+"\n")
		writeTestFile(t, filepath.Join(root, "sub", "a.log"), "card "+syntheticPAN()+"\n")
		writeTestFile(t, filepath.Join(root, ".git", "hidden.log"), "card "+syntheticPAN()+"\n")
		writeTestFile(t, filepath.Join(root, ".team", "hidden.log"), "card "+syntheticPAN()+"\n")
		writeTestFile(t, filepath.Join(root, "sub", ".git", "hidden.log"), "card "+syntheticPAN()+"\n")

		code, stdout, stderr := runScanner(t, "", "--json", root)
		if code != 1 || stderr != "" {
			t.Fatalf("exit=%d stderr=%q, want exit 1 and empty stderr", code, stderr)
		}
		report := parseJSONReport(t, stdout)
		if report.FilesScanned != 3 {
			t.Fatalf("files_scanned = %d, want 3 (b.log, clean.log, sub/a.log)", report.FilesScanned)
		}
		wantFiles := []string{filepath.Join(root, "b.log"), filepath.Join(root, "sub", "a.log")}
		if len(report.Findings) != len(wantFiles) {
			t.Fatalf("findings = %d, want %d: %+v", len(report.Findings), len(wantFiles), report.Findings)
		}
		for index, want := range wantFiles {
			if report.Findings[index].File != want {
				t.Errorf("finding %d file = %q, want %q", index, report.Findings[index].File, want)
			}
		}
		for _, finding := range report.Findings {
			if strings.Contains(finding.File, ".git") || strings.Contains(finding.File, ".team") {
				t.Errorf("walk scanned a skipped directory: %q", finding.File)
			}
		}
		assertNoRawValues(t, stdout+stderr)

		cleanRoot := t.TempDir()
		writeTestFile(t, filepath.Join(cleanRoot, "clean.log"), readFixture(t, "clean.log"))
		code, stdout, stderr = runScanner(t, "", cleanRoot)
		if code != 0 || stderr != "" || stdout != "panscan: OK files_scanned=1\n" {
			t.Fatalf("clean directory exit=%d stderr=%q stdout=%q", code, stderr, stdout)
		}
	})
}

func TestRunPanscanMultipleTargetsAndErrors(t *testing.T) {
	t.Run("multiple targets", func(t *testing.T) {
		code, stdout, stderr := runScanner(t, "", "--json", seededLogPath, cleanLogPath)
		if code != 1 || stderr != "" {
			t.Fatalf("exit=%d stderr=%q, want exit 1 and empty stderr", code, stderr)
		}
		report := parseJSONReport(t, stdout)
		if report.FilesScanned != 2 {
			t.Fatalf("files_scanned = %d, want 2", report.FilesScanned)
		}
		if len(report.Findings) != 5 {
			t.Fatalf("findings = %d, want 5", len(report.Findings))
		}
		for _, finding := range report.Findings {
			if finding.File != seededLogPath {
				t.Errorf("finding file = %q, want %q", finding.File, seededLogPath)
			}
		}
		assertNoRawValues(t, stdout+stderr)
	})

	t.Run("missing target", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "does-not-exist.log")
		code, stdout, stderr := runScanner(t, "", missing)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
		if stdout != "" {
			t.Fatalf("stdout = %q, want empty on missing target", stdout)
		}
		if !strings.Contains(stderr, missing) {
			t.Fatalf("stderr = %q, want missing path %q", stderr, missing)
		}

		code, stdout, stderr = runScanner(t, "", seededLogPath, missing)
		if code != 2 || stdout != "" {
			t.Fatalf("multiple targets with missing one: exit=%d stdout=%q, want exit 2 and empty stdout", code, stdout)
		}
		if !strings.Contains(stderr, missing) {
			t.Fatalf("stderr = %q, want missing path %q", stderr, missing)
		}
		assertNoRawValues(t, stdout+stderr)

		code, stdout, stderr = runScanner(t, "", "--json", missing)
		if code != 2 || stdout != "" {
			t.Fatalf("JSON missing target: exit=%d stdout=%q, want exit 2 and empty stdout", code, stdout)
		}
		if !strings.Contains(stderr, missing) {
			t.Fatalf("stderr = %q, want missing path %q", stderr, missing)
		}
	})

	t.Run("unreadable file", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can read mode 000 files")
		}
		path := filepath.Join(t.TempDir(), "unreadable.log")
		writeTestFile(t, path, "card "+syntheticPAN()+"\n")
		if err := os.Chmod(path, 0o000); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
		code, stdout, stderr := runScanner(t, "", path)
		if code != 2 || stdout != "" {
			t.Fatalf("exit=%d stdout=%q, want exit 2 and empty stdout", code, stdout)
		}
		if !strings.Contains(stderr, path) {
			t.Fatalf("stderr = %q, want path %q", stderr, path)
		}
		assertNoRawValues(t, stdout+stderr)
	})
}

func TestRunPanscanUsage(t *testing.T) {
	t.Run("no targets", func(t *testing.T) {
		code, stdout, stderr := runScanner(t, "")
		if code != 2 || stdout != "" {
			t.Fatalf("exit=%d stdout=%q, want exit 2 and empty stdout", code, stdout)
		}
		if !strings.Contains(stderr, "usage: panscan") {
			t.Fatalf("stderr = %q, want usage text", stderr)
		}
	})

	t.Run("unknown flag", func(t *testing.T) {
		code, stdout, stderr := runScanner(t, "", "--unknown", cleanLogPath)
		if code != 2 || stdout != "" || stderr == "" {
			t.Fatalf("exit=%d stdout=%q stderr=%q, want exit 2, empty stdout, stderr diagnostic", code, stdout, stderr)
		}
	})

	t.Run("help", func(t *testing.T) {
		code, stdout, stderr := runScanner(t, "", "--help")
		if code != 0 || stderr != "" {
			t.Fatalf("exit=%d stderr=%q, want exit 0 and empty stderr", code, stderr)
		}
		if !strings.Contains(stdout, "usage: panscan") {
			t.Fatalf("stdout = %q, want usage text", stdout)
		}
	})
}

func TestRunPanscanOutputWriteError(t *testing.T) {
	var stderr bytes.Buffer
	code := runPanscan([]string{cleanLogPath}, strings.NewReader(""), failingWriter{}, &stderr)
	if code != 2 {
		t.Fatalf("clean write failure exit = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "synthetic write failure") {
		t.Fatalf("stderr = %q, want write failure detail", stderr.String())
	}

	var stderrJSON bytes.Buffer
	code = runPanscan([]string{"--json", seededLogPath}, strings.NewReader(""), failingWriter{}, &stderrJSON)
	if code != 2 {
		t.Fatalf("JSON write failure exit = %d, want 2", code)
	}
	if !strings.Contains(stderrJSON.String(), "synthetic write failure") {
		t.Fatalf("stderr = %q, want write failure detail", stderrJSON.String())
	}
}

func TestFixturesSyntheticAndClasses(t *testing.T) {
	seeded := readFixture(t, "seeded.log")
	if !strings.Contains(seeded, syntheticPAN()) {
		t.Fatal("seeded.log is missing the synthetic PAN")
	}
	for _, token := range []string{fakeAPIKey, "Bearer " + fakeBearer, fakeSession} {
		if !strings.Contains(seeded, token) {
			t.Fatalf("seeded.log is missing a synthetic secret token")
		}
	}
	logFindings := scanBytes(seededLogPath, []byte(seeded))
	wantKinds := []string{
		"pan",
		"secret:api_key",
		"secret:authorization",
		"secret:bearer",
		"secret:session_id",
	}
	if len(logFindings) != len(wantKinds) {
		t.Fatalf("seeded.log findings = %d, want %d: %+v", len(logFindings), len(wantKinds), logFindings)
	}
	for index, kind := range wantKinds {
		if logFindings[index].Kind != kind {
			t.Errorf("seeded.log finding %d kind = %q, want %q", index, logFindings[index].Kind, kind)
		}
		if kind == "pan" {
			if logFindings[index].Masked != "****4242" {
				t.Errorf("seeded.log PAN masked = %q, want ****4242", logFindings[index].Masked)
			}
		} else if logFindings[index].Masked != "[REDACTED]" {
			t.Errorf("seeded.log secret masked = %q, want [REDACTED]", logFindings[index].Masked)
		}
	}

	trace := readFixture(t, "seeded_trace.json")
	if !json.Valid([]byte(trace)) {
		t.Fatal("seeded_trace.json is not valid JSON")
	}
	assertSingleMissingPanFinding(t, "seeded_trace.json", trace)

	report := readFixture(t, "seeded_report.html")
	if !strings.Contains(report, "<!DOCTYPE html>") {
		t.Fatal("seeded_report.html is not HTML-shaped")
	}
	assertSingleMissingPanFinding(t, "seeded_report.html", report)

	dump := readFixture(t, "seeded_dump.sql")
	if !strings.Contains(dump, "INSERT INTO external_records") || !strings.Contains(dump, "INSERT INTO ledger_txns") {
		t.Fatal("seeded_dump.sql is not database-dump-shaped")
	}
	assertSingleMissingPanFinding(t, "seeded_dump.sql", dump)

	clean := readFixture(t, "clean.log")
	for _, want := range []string{
		compactNonLuhn(),
		syntheticNonLuhn(),
		cleanUUID,
		cleanHex32,
		cleanTimestamp,
		"amount_minor=1299",
		cleanAccount,
		"****4242",
	} {
		if !strings.Contains(clean, want) {
			t.Fatalf("clean.log is missing negative fixture value %q", want)
		}
	}
	if findings := scanBytes(cleanLogPath, []byte(clean)); len(findings) != 0 {
		t.Fatalf("clean.log produced findings: %+v", findings)
	}

	readme := readFixture(t, "README.md")
	lowerReadme := strings.ToLower(readme)
	if !strings.Contains(lowerReadme, "synthetic") {
		t.Fatal("README.md does not label the fixtures as synthetic")
	}
	for _, name := range []string{
		"seeded.log", "seeded_trace.json", "seeded_report.html", "seeded_dump.sql", "clean.log",
	} {
		if !strings.Contains(readme, name) {
			t.Errorf("README.md does not document %s", name)
		}
	}
}

func assertSingleMissingPanFinding(t *testing.T, name, content string) {
	t.Helper()
	findings := scanBytes(name, []byte(content))
	if len(findings) != 1 {
		t.Fatalf("%s findings = %d, want 1: %+v", name, len(findings), findings)
	}
	if findings[0].Kind != "pan" || findings[0].Masked != "****4242" || findings[0].File != name {
		t.Fatalf("%s finding = %+v, want pan ****4242", name, findings[0])
	}
}

func TestRunPanscanSeededFixtureClasses(t *testing.T) {
	for _, name := range []string{"seeded.log", "seeded_trace.json", "seeded_report.html", "seeded_dump.sql"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(fixtureDir, name)
			code, stdout, stderr := runScanner(t, "", path)
			if code != 1 {
				t.Fatalf("exit code = %d, want 1; stderr=%q stdout=%q", code, stderr, stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			findings := parseHumanFindings(t, stdout)
			foundPAN := false
			for _, finding := range findings {
				if finding.file != path {
					t.Errorf("finding file = %q, want %q", finding.file, path)
				}
				if finding.kind == "pan" && finding.masked == "****4242" {
					foundPAN = true
				}
			}
			if !foundPAN {
				t.Fatalf("scanner output for %s missing pan masked=****4242:\n%s", name, stdout)
			}
			assertNoRawValues(t, stdout+stderr)

			code, stdout, stderr = runScanner(t, "", "--json", path)
			if code != 1 || stderr != "" {
				t.Fatalf("JSON exit=%d stderr=%q, want exit 1 and empty stderr", code, stderr)
			}
			report := parseJSONReport(t, stdout)
			if report.FilesScanned != 1 {
				t.Errorf("files_scanned = %d, want 1", report.FilesScanned)
			}
			foundPAN = false
			for _, finding := range report.Findings {
				if finding.File != path {
					t.Errorf("JSON finding file = %q, want %q", finding.File, path)
				}
				if finding.Kind == "pan" && finding.Masked == "****4242" {
					foundPAN = true
				}
			}
			if !foundPAN {
				t.Fatalf("JSON output for %s missing pan ****4242", name)
			}
			assertNoRawValues(t, stdout+stderr)
		})
	}
}

func TestGeneratedCaseFileReportScansClean(t *testing.T) {
	fixturePath := filepath.Join("..", "..", "internal", "casefile", "testdata", "casefile", "full_case.json")
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read casefile fixture: %v", err)
	}
	var input casefile.Input
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatalf("decode casefile fixture: %v", err)
	}
	if len(input.Proposals) == 0 {
		t.Fatal("casefile fixture has no proposals")
	}
	input.Proposals[0].Proposal.Rationale = "please pay " + cleanIBAN + " and card " + syntheticPAN() + " now"
	file, err := casefile.Build(input, clock.NewFake(time.Date(2026, 12, 22, 10, 15, 30, 0, time.UTC)))
	if err != nil {
		t.Fatalf("casefile.Build: %v", err)
	}

	html, err := casefile.RenderHTML(file)
	if err != nil {
		t.Fatalf("casefile.RenderHTML: %v", err)
	}
	htmlText := string(html)
	for _, raw := range []string{syntheticPAN(), compactPAN(), cleanIBAN} {
		if strings.Contains(htmlText, raw) {
			t.Errorf("rendered case-file report leaked a full PAN or IBAN")
		}
	}
	if !strings.Contains(htmlText, casefile.RedactedPAN) {
		t.Error("rendered case-file report is missing [REDACTED-PAN]")
	}
	if !strings.Contains(htmlText, "****4300") {
		t.Error("rendered case-file report is missing the last-four IBAN marker")
	}
	if findings := scanBytes("casefile-report.html", html); len(findings) != 0 {
		t.Errorf("rendered case-file report produced scanner findings: %+v", findings)
	}
}

func TestTraceShapedOutputAfterMaskingScansClean(t *testing.T) {
	rawTrace := `{"schema_version":1,"ledger_txn":{"id":"88888888-8888-4888-8888-888888888888",` +
		`"seq":42,"kind":"payment","value_date":"2026-12-22","amount_minor":1299,"currency":"USD"},` +
		`"chains":[{"agent_run":{"id":"44444444-4444-4444-8444-444444444444",` +
		`"model":"synthetic-model","trace_id":"` + cleanHex32 + `"},` +
		`"verification":{"schema_version":1,"passed":true,"memo":"card ` + syntheticPAN() + `"},` +
		`"policy":{"rule":"amount_mismatch","config_yaml":"iban: ` + cleanIBAN + `\naccount: ` + cleanAccount + `"}}],` +
		`"missing":[]}`
	if !json.Valid([]byte(rawTrace)) {
		t.Fatal("raw trace-shaped JSON is not valid")
	}
	// cmd/recon's writeTraceJSON masks the marshaled JSON line with
	// redact.MaskText; apply the same pass here because the renderer is
	// unexported in package main.
	masked := redact.MaskText(rawTrace)
	for _, raw := range []string{syntheticPAN(), compactPAN(), cleanIBAN} {
		if strings.Contains(masked, raw) {
			t.Errorf("masked trace-shaped output leaked a full PAN or IBAN")
		}
	}
	for _, want := range []string{
		"****4242",
		"****4300",
		cleanHex32,
		"88888888-8888-4888-8888-888888888888",
		`"amount_minor":1299`,
		`"value_date":"2026-12-22"`,
	} {
		if !strings.Contains(masked, want) {
			t.Errorf("masked trace-shaped output is missing preserved value %q", want)
		}
	}
	if !json.Valid([]byte(masked)) {
		t.Fatal("masked trace-shaped output is not valid JSON")
	}
	if findings := scanBytes("trace.json", []byte(masked)); len(findings) != 0 {
		t.Errorf("masked trace-shaped output produced scanner findings: %+v", findings)
	}
	code, stdout, stderr := runScanner(t, masked, "--json", "-")
	if code != 0 || stderr != "" {
		t.Fatalf("scanner on masked trace-shaped stdin: exit=%d stderr=%q", code, stderr)
	}
	report := parseJSONReport(t, stdout)
	if report.FilesScanned != 1 || len(report.Findings) != 0 {
		t.Fatalf("masked trace-shaped stdin report = %+v, want 0 findings", report)
	}
}
