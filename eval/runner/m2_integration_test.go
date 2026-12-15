//go:build integration

package runner_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/eval/runner"
)

// TestM2SuiteReplaysCommittedCassettes is the positive selector contract: the
// fixed fixture loads in a disposable sandbox, all 12 committed cassettes are
// replayed, and the summary line carries the demo's required tokens.
func TestM2SuiteReplaysCommittedCassettes(t *testing.T) {
	root, err := runner.FindModuleRoot()
	if err != nil {
		t.Fatalf("find module root: %v", err)
	}
	opts := runner.Options{
		Suite:       runner.SuiteM2,
		LLM:         runner.LLMCassette,
		CassetteDir: filepath.Join(root, "eval", "cassettes"),
	}
	runner.ApplyDefaults(&opts)
	summary, err := runner.Run(context.Background(), opts, runner.Deps{
		AdminDSN: os.Getenv("TEST_DATABASE_URL"),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatalf("m2 run: %v", err)
	}
	if summary.M2 == nil {
		t.Fatalf("summary.M2 = nil, want M2 summary: %+v", summary)
	}
	if summary.M2.Cassettes != 12 {
		t.Fatalf("cassettes = %d, want 12", summary.M2.Cassettes)
	}
	if summary.M2.Steps != 12 {
		t.Fatalf("steps = %d, want one per cassette (12)", summary.M2.Steps)
	}
	if got, want := strings.Join(summary.M2.Scenarios, ","), "fee_variance,reference_typo,duplicate_charge"; got != want {
		t.Fatalf("scenarios = %q, want %q", got, want)
	}
	text := summary.String()
	for _, phrase := range []string{
		"suite=m2",
		"scenarios=fee_variance,reference_typo,duplicate_charge",
		"cassettes=12",
		"llm=cassette",
		"live_calls=0",
	} {
		if !strings.Contains(text, phrase) {
			t.Fatalf("summary %q is missing %q", text, phrase)
		}
	}
}
