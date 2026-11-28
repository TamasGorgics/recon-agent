package reports

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoDirectWallClock enforces the domain clock convention: production
// files in this package use the injected clock, never time.Now/time.Since or
// an uninjected sleep.
func TestNoDirectWallClock(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob package files: %v", err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		text := string(source)
		for _, forbidden := range []string{"time.Now(", "time.Since(", "time.Sleep("} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s contains %s; use the injected clock", file, forbidden)
			}
		}
	}
}

// TestGolangciForbidigoAllowlistIncludesReports proves the lint allowlist
// cannot silently drop this package's clock guard.
func TestGolangciForbidigoAllowlistIncludesReports(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".golangci.yml"))
	if err != nil {
		t.Fatalf("read .golangci.yml: %v", err)
	}
	if !strings.Contains(string(data), "audit|agent|reports") {
		t.Fatal(".golangci.yml forbidigo path-except does not include reports")
	}
}
