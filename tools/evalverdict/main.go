// Command eval-verdict computes the M6-08 derived repeat-group threshold
// verdict from committed eval-report/v1 JSON and eval/thresholds.yaml.
//
// It is a pure offline helper: no database, no network, no gate changes. It
// emits deterministic eval-verdict/v1 verdict.json and verdict.md files and
// labels the result as a derived repeat-group verdict rather than a
// recon-eval gate result (the gate rejects repeat groups and needs database
// rows; Q-115).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const usage = `usage: eval-verdict [--root DIR] [--combo-a PATH] [--combo-b PATH]
                    [--baseline PATH] [--thresholds PATH] [--out-dir DIR]

Computes the M6-08 derived repeat-group threshold verdict (eval-verdict/v1)
from two complete k=3 repeat-group eval-report/v1 JSON reports, the k=1
baseline report, and eval/thresholds.yaml. Writes deterministic verdict.json
and verdict.md. This is a derived repeat-group verdict, not a recon-eval gate
result: recon-eval gate rejects repeat groups and requires database rows.

Flags:
  --root DIR        repository root (default ".")
  --combo-a PATH    combo A report.json
                    (default eval/results/m6-08/combo-a-deepseek-v4.1-flash-v1/report.json)
  --combo-b PATH    combo B report.json
                    (default eval/results/m6-08/combo-b-glm-5.3-flash-v1/report.json)
  --baseline PATH   baseline k=1 report.json
                    (default eval/baselines/m3-09-test/report.json)
  --thresholds PATH thresholds YAML (default eval/thresholds.yaml)
  --out-dir DIR     directory for verdict.json and verdict.md
                    (default eval/results/m6-08)
  -h, --help        show this help

Relative paths resolve against --root. Exit codes:
  0  all applicable thresholds pass (or only not_applicable/informational)
  1  at least one applicable threshold fails (verdict files are still written)
  2  usage, I/O, schema, or incomplete/inconsistent input error (nothing written)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("eval-verdict", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	rootFlag := flags.String("root", ".", "repository root")
	comboAFlag := flags.String("combo-a", "", "combo A report.json path")
	comboBFlag := flags.String("combo-b", "", "combo B report.json path")
	baselineFlag := flags.String("baseline", "", "baseline k=1 report.json path")
	thresholdsFlag := flags.String("thresholds", "", "thresholds YAML path")
	outDirFlag := flags.String("out-dir", "", "output directory for verdict.json and verdict.md")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			if _, writeErr := io.WriteString(stdout, usage); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "eval-verdict: write usage: %v\n", writeErr)
				return 2
			}
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "eval-verdict: %v\n", err)
		return 2
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: unexpected argument(s): %s\n", strings.Join(flags.Args(), " "))
		return 2
	}
	if strings.TrimSpace(*rootFlag) == "" {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: --root must not be empty\n")
		return 2
	}
	root, err := filepath.Abs(*rootFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: resolve --root %q: %v\n", *rootFlag, err)
		return 2
	}
	info, err := os.Stat(root)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: --root %q: %v\n", *rootFlag, err)
		return 2
	}
	if !info.IsDir() {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: --root %q is not a directory\n", *rootFlag)
		return 2
	}

	resolve := func(value, defaultRel string) string {
		if strings.TrimSpace(value) == "" {
			return filepath.Join(root, filepath.FromSlash(defaultRel))
		}
		if filepath.IsAbs(value) {
			return filepath.Clean(value)
		}
		return filepath.Join(root, value)
	}
	thresholdsPath := resolve(*thresholdsFlag, "eval/thresholds.yaml")
	baselinePath := resolve(*baselineFlag, "eval/baselines/m3-09-test/report.json")
	comboAPath := resolve(*comboAFlag, "eval/results/m6-08/combo-a-deepseek-v4.1-flash-v1/report.json")
	comboBPath := resolve(*comboBFlag, "eval/results/m6-08/combo-b-glm-5.3-flash-v1/report.json")
	outDir := resolve(*outDirFlag, "eval/results/m6-08")

	readInput := func(label, path string) (inputFile, error) {
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return inputFile{}, fmt.Errorf("read %s %s: %w", label, path, readErr)
		}
		return inputFile{Path: displayPath(root, path), Data: data}, nil
	}
	thresholdsInput, err := readInput("thresholds", thresholdsPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: %v\n", err)
		return 2
	}
	baselineInput, err := readInput("baseline", baselinePath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: %v\n", err)
		return 2
	}
	comboAInput, err := readInput("combo-a", comboAPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: %v\n", err)
		return 2
	}
	comboBInput, err := readInput("combo-b", comboBPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: %v\n", err)
		return 2
	}

	document, err := BuildVerdict(verdictInput{
		Thresholds: thresholdsInput,
		Baseline:   baselineInput,
		ComboA:     comboAInput,
		ComboB:     comboBInput,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: %v\n", err)
		return 2
	}
	jsonBytes, err := RenderJSON(document)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: render JSON: %v\n", err)
		return 2
	}
	markdown := RenderMarkdown(document)

	outInfo, err := os.Stat(outDir)
	switch {
	case err == nil && !outInfo.IsDir():
		_, _ = fmt.Fprintf(stderr, "eval-verdict: --out-dir %q is not a directory\n", outDir)
		return 2
	case err != nil && !os.IsNotExist(err):
		_, _ = fmt.Fprintf(stderr, "eval-verdict: --out-dir %q: %v\n", outDir, err)
		return 2
	case os.IsNotExist(err):
		if mkErr := os.MkdirAll(outDir, 0o755); mkErr != nil {
			_, _ = fmt.Fprintf(stderr, "eval-verdict: --out-dir %q: %v\n", outDir, mkErr)
			return 2
		}
	}
	jsonPath := filepath.Join(outDir, "verdict.json")
	markdownPath := filepath.Join(outDir, "verdict.md")
	if err := os.WriteFile(jsonPath, jsonBytes, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: write %s: %v\n", jsonPath, err)
		return 2
	}
	if err := os.WriteFile(markdownPath, markdown, 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "eval-verdict: write %s: %v\n", markdownPath, err)
		return 2
	}
	if document.Verdict == statusFail {
		return 1
	}
	return 0
}

func displayPath(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err == nil && relative != "." && relative != ".." &&
		!filepath.IsAbs(relative) &&
		!strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(relative)
	}
	return filepath.Base(path)
}
