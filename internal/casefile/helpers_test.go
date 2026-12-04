package casefile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
)

// fixtureNow is the injected clock used by every golden/unit fixture. It is
// fixed so no test depends on the wall clock.
var fixtureNow = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// loadFixture decodes the full e2e-style case snapshot. All free-text fields
// carry synthetic PAN/memo/script markers; no production data is present.
func loadFixture(t *testing.T) Input {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "casefile", "full_case.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var input Input
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return input
}

func newFixtureClock() clock.Clock { return clock.NewFake(fixtureNow) }

func buildFixture(t *testing.T) CaseFile {
	t.Helper()
	file, err := Build(loadFixture(t), newFixtureClock())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return file
}

func reverse[T any](values []T) {
	for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
		values[i], values[j] = values[j], values[i]
	}
}
