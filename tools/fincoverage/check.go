package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const docRelPath = "docs/requirements-coverage.md"

func fatal(stderr io.Writer, err error) int {
	_, _ = fmt.Fprintf(stderr, "fin-coverage: %v\n", err)
	return 2
}

func printGateErrors(stderr io.Writer, gates []string) {
	for _, gate := range gates {
		_, _ = fmt.Fprintf(stderr, "fin-coverage: %s\n", gate)
	}
}

// runCheck implements check mode and --write mode. Exit codes: 0 all
// requirements covered/validly waived, annotations and waivers valid, Appendix
// A parity holds, and the generated doc matches (or was written); 1 gate
// failure; 2 usage/IO/parse/schema/write failure.
func runCheck(root string, write bool, stdout, stderr io.Writer) int {
	reqs, err := loadSpec(root)
	if err != nil {
		return fatal(stderr, err)
	}
	known := make(map[string]bool, len(reqs))
	for _, req := range reqs {
		known[req.id] = true
	}

	appendixIDs, err := loadAppendixA(root)
	if err != nil {
		return fatal(stderr, err)
	}

	var gates []string
	gates = append(gates, appendixParity(reqs, appendixIDs)...)

	coverage, annotationProblems, err := scanAnnotations(root, known)
	if err != nil {
		return fatal(stderr, err)
	}
	gates = append(gates, annotationProblems...)

	waivers, waiverProblems, err := loadWaivers(root, reqs, coverage)
	if err != nil {
		return fatal(stderr, err)
	}
	gates = append(gates, waiverProblems...)

	rows := buildRows(reqs, coverage, waivers)
	for _, row := range rows {
		if row.status == "uncovered" {
			gates = append(gates, fmt.Sprintf(
				"uncovered requirement %s: add a // covers: annotation in a *_test.go file or a waiver in docs/waivers.yaml",
				row.id))
		}
	}

	rendered := renderDoc(reqs, coverage, waivers)

	if write {
		if len(gates) > 0 {
			printGateErrors(stderr, gates)
			return 1
		}
		if err := writeAtomic(filepath.Join(root, "docs", "requirements-coverage.md"), []byte(rendered), 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "fin-coverage: write %s: %v\n", docRelPath, err)
			return 2
		}
		_, _ = fmt.Fprintf(stdout, "%s wrote=%s\n", summaryLine(rows, coverage), docRelPath)
		return 0
	}

	data, err := os.ReadFile(filepath.Join(root, "docs", "requirements-coverage.md"))
	switch {
	case err == nil:
		if string(data) != rendered {
			gates = append(gates, "stale generated doc; run go run ./tools/fincoverage --write")
		}
	case errors.Is(err, fs.ErrNotExist):
		gates = append(gates, "missing generated doc; run go run ./tools/fincoverage --write")
	default:
		_, _ = fmt.Fprintf(stderr, "fin-coverage: read %s: %v\n", docRelPath, err)
		return 2
	}
	if len(gates) > 0 {
		printGateErrors(stderr, gates)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, summaryLine(rows, coverage))
	return 0
}

// writeAtomic writes data to a temporary file in the destination directory,
// chmods it, closes it, and renames it into place. On failure no partial
// destination file is left and the temp file is removed.
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".requirements-coverage-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	return nil
}
