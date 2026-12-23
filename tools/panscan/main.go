// Command panscan scans files, directories, or stdin for Luhn-valid PANs and
// secret classes using internal/redact.Find. It prints only masked findings.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/TamasGorgics/recon-agent/internal/redact"
)

// stdinLabel is the file label reported for the "-" stdin target.
const stdinLabel = "-"

const panscanUsage = `usage: panscan [--json] <path|dir|->...

Scans files, directories (recursively), or stdin ("-") for Luhn-valid 13-19
digit PANs and secret classes using internal/redact.Find. Output carries only
masked findings; full PANs and secrets are never printed. Directories named
.git and .team are skipped when walking.

Exit codes:
  0   no findings
  1   findings reported
  2   usage, input, or output error
`

// finding is one scanner finding, including the input label and 1-based
// line/column position. Masked is "****" plus the last four PAN digits or
// "[REDACTED]" for a secret; raw values are never stored here.
type finding struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Kind   string `json:"kind"`
	Masked string `json:"masked"`
}

// scanReport is the --json output schema. Findings is always non-nil so an
// empty result encodes as [] rather than null.
type scanReport struct {
	Findings     []finding `json:"findings"`
	FilesScanned int       `json:"files_scanned"`
}

func main() {
	os.Exit(runPanscan(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// runPanscan implements the panscan CLI and returns the process exit code: 0
// clean, 1 findings, 2 usage/input/output error. When any target fails to read,
// errors are printed to stderr and no findings are written to stdout.
func runPanscan(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("panscan", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	asJSON := flags.Bool("json", false, "print one JSON object")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			if _, writeErr := io.WriteString(stdout, panscanUsage); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "panscan: write usage: %v\n", writeErr)
				return 2
			}
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "panscan: %v\n%s", err, panscanUsage)
		return 2
	}

	targets := flags.Args()
	if len(targets) == 0 {
		_, _ = fmt.Fprintf(stderr, "panscan: at least one <path|dir|-> target is required\n%s", panscanUsage)
		return 2
	}

	var findings []finding
	filesScanned := 0
	var errs []error
	for _, target := range targets {
		if target == stdinLabel {
			data, err := io.ReadAll(stdin)
			if err != nil {
				errs = append(errs, fmt.Errorf("read stdin: %w", err))
				continue
			}
			findings = append(findings, scanBytes(stdinLabel, data)...)
			filesScanned++
			continue
		}
		info, err := os.Stat(target)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		switch {
		case info.IsDir():
			dirFindings, dirFiles, dirErrs := scanDirectory(target)
			findings = append(findings, dirFindings...)
			filesScanned += dirFiles
			errs = append(errs, dirErrs...)
		case info.Mode().IsRegular():
			data, readErr := os.ReadFile(target)
			if readErr != nil {
				errs = append(errs, readErr)
				continue
			}
			findings = append(findings, scanBytes(target, data)...)
			filesScanned++
		default:
			errs = append(errs, fmt.Errorf("%s: not a regular file or directory", target))
		}
	}

	if len(errs) > 0 {
		for _, err := range errs {
			_, _ = fmt.Fprintf(stderr, "panscan: %v\n", err)
		}
		return 2
	}

	if findings == nil {
		findings = []finding{}
	}
	report := scanReport{Findings: findings, FilesScanned: filesScanned}
	if *asJSON {
		if err := writeJSONReport(stdout, report); err != nil {
			_, _ = fmt.Fprintf(stderr, "panscan: write output: %v\n", err)
			return 2
		}
	} else if err := writeHumanReport(stdout, report); err != nil {
		_, _ = fmt.Fprintf(stderr, "panscan: write output: %v\n", err)
		return 2
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}

// scanBytes converts data to text for redact.Find. Invalid UTF-8 and NUL bytes
// are preserved as Go string bytes; the scanner only matches ASCII digits and
// patterns, so binary input cannot panic or leak raw content. The returned
// findings carry only masked values.
func scanBytes(file string, data []byte) []finding {
	raw := redact.Find(string(data))
	if len(raw) == 0 {
		return nil
	}
	findings := make([]finding, 0, len(raw))
	for _, item := range raw {
		findings = append(findings, finding{
			File:   file,
			Line:   item.Line,
			Column: item.Column,
			Kind:   item.Kind,
			Masked: item.Masked,
		})
	}
	return findings
}

// scanDirectory walks root in lexical order (filepath.WalkDir sorts entries),
// scanning regular files and skipping .git and .team subdirectories. Errors
// are returned so the caller can exit 2 without writing partial findings.
func scanDirectory(root string) ([]finding, int, []error) {
	var findings []finding
	filesScanned := 0
	var errs []error
	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			errs = append(errs, err)
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if path != root && (entry.Name() == ".git" || entry.Name() == ".team") {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			errs = append(errs, readErr)
			return nil
		}
		findings = append(findings, scanBytes(path, data)...)
		filesScanned++
		return nil
	})
	if walkErr != nil {
		errs = append(errs, walkErr)
	}
	return findings, filesScanned, errs
}

func writeJSONReport(out io.Writer, report scanReport) error {
	encoded, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	if _, err := fmt.Fprintf(out, "%s\n", encoded); err != nil {
		return err
	}
	return nil
}

func writeHumanReport(out io.Writer, report scanReport) error {
	if len(report.Findings) == 0 {
		_, err := fmt.Fprintf(out, "panscan: OK files_scanned=%d\n", report.FilesScanned)
		return err
	}
	for _, item := range report.Findings {
		if _, err := fmt.Fprintf(out, "%s:%d:%d: kind=%s masked=%s\n",
			item.File, item.Line, item.Column, item.Kind, item.Masked); err != nil {
			return err
		}
	}
	return nil
}
