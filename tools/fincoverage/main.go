// Command fincoverage is the M6-07 requirement coverage checker. It extracts
// FIN requirements from docs/spec.md sections 4.1-4.7, maps file-level
// `// covers:` annotations in *_test.go files, validates docs/waivers.yaml,
// cross-checks docs/ROADMAP.md Appendix A for drift, and checks or regenerates
// docs/requirements-coverage.md. It never runs tests and needs no DB/network.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const finCoverageUsage = `usage: fin-coverage [--root DIR] [--write]

Checks FIN requirement coverage for docs/spec.md sections 4.1-4.7 against
// covers: annotations in *_test.go files, validates docs/waivers.yaml,
cross-checks docs/ROADMAP.md Appendix A, and checks or regenerates
docs/requirements-coverage.md. Coverage is file-level and the checker never
runs the tests.

  --root DIR   repository root (default ".")
  --write      regenerate docs/requirements-coverage.md after validation
  -h, --help   show this help

Exit codes:
  0   coverage complete and generated doc matches (or was written)
  1   gate failure: uncovered requirement, bad annotation, waiver error,
      Appendix A drift, or missing/stale generated doc
  2   usage, I/O, parse, or schema error
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run implements the CLI and returns the process exit code: 0 pass, 1 gate
// failure, 2 usage/IO/parse/schema error.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("fin-coverage", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	root := flags.String("root", ".", "repository root")
	write := flags.Bool("write", false, "regenerate docs/requirements-coverage.md")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			if _, writeErr := io.WriteString(stdout, finCoverageUsage); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "fin-coverage: write usage: %v\n", writeErr)
				return 2
			}
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "fin-coverage: %v\n%s", err, finCoverageUsage)
		return 2
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "fin-coverage: unexpected argument(s): %s\n%s", strings.Join(flags.Args(), " "), finCoverageUsage)
		return 2
	}
	if strings.TrimSpace(*root) == "" {
		_, _ = fmt.Fprintf(stderr, "fin-coverage: --root must not be empty\n%s", finCoverageUsage)
		return 2
	}
	return runCheck(*root, *write, stdout, stderr)
}
