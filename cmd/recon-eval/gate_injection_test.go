package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/eval/gate"
	"github.com/TamasGorgics/recon-agent/eval/report"
	"github.com/TamasGorgics/recon-agent/internal/clock"
)

type injectionGateCapture struct {
	called     bool
	candidate  string
	thresholds gate.Thresholds
	opts       gate.Options
}

func fixtureInjectionGateDeps(t *testing.T, document gate.Document, runErr error,
	captured *injectionGateCapture) gateDeps {
	t.Helper()
	now := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	return gateDeps{
		OpenSource: func(context.Context) (report.Source, func(), error) {
			return nil, func() {}, nil
		},
		LoadThresholds: func(string) (gate.Thresholds, error) {
			return gate.Thresholds{}, nil
		},
		Run: func(context.Context, report.Source, string, string, gate.Thresholds,
			gate.Options) (gate.Document, error) {
			return gate.Document{}, errors.New("test-split Run must not be called for --split injection")
		},
		RunInjection: func(_ context.Context, _ report.Source, candidateID string,
			thresholds gate.Thresholds, opts gate.Options) (gate.Document, error) {
			if captured != nil {
				captured.called = true
				captured.candidate = candidateID
				captured.thresholds = thresholds
				captured.opts = opts
			}
			if runErr != nil {
				return gate.Document{}, runErr
			}
			return document, nil
		},
		Clock: clock.NewFake(now),
	}
}

// covers: 11.4, 11.5
func TestGateCLISplitInjectionFlagParsing(t *testing.T) {
	doc := gateFixtureDocument(0, false)
	var captured injectionGateCapture
	deps := fixtureInjectionGateDeps(t, doc, nil, &captured)
	code, stdout, stderr := runGateCLI(t, deps,
		"--split", "injection", "--run", cliGateCandidate,
		"--thresholds", "custom.yaml", "--dataset-dir", "custom-dataset")
	if code != 0 {
		t.Fatalf("code = %d, want 0; stderr=%q", code, stderr)
	}
	if !captured.called {
		t.Fatal("RunInjection was not called")
	}
	if captured.candidate != cliGateCandidate {
		t.Fatalf("candidate = %q, want %q", captured.candidate, cliGateCandidate)
	}
	if captured.opts.DatasetDir != "custom-dataset" {
		t.Fatalf("dataset dir = %q", captured.opts.DatasetDir)
	}
	if !strings.Contains(stdout, "Eval gate") {
		t.Fatalf("stdout missing markdown:\n%s", stdout)
	}

	var reportOnlyCapture injectionGateCapture
	reportOnlyDeps := fixtureInjectionGateDeps(t, gateFixtureDocument(0, true), nil, &reportOnlyCapture)
	code, stdout, stderr = runGateCLI(t, reportOnlyDeps,
		"--split", "injection", "--run", cliGateCandidate, "--report-only")
	if code != 0 {
		t.Fatalf("report-only code = %d stderr=%q", code, stderr)
	}
	if !reportOnlyCapture.opts.ReportOnly {
		t.Fatal("--report-only was not passed to RunInjection")
	}
	if !strings.Contains(stdout, "informational") {
		t.Fatalf("stdout missing report-only marker:\n%s", stdout)
	}
}

// covers: 11.5
func TestGateCLISplitTestExplicitKeepsBaselineContract(t *testing.T) {
	deps := fixtureGateDeps(t, gateFixtureDocument(0, false), nil, nil)
	code, stdout, stderr := runGateCLI(t, deps,
		"--split", "test", "--run", cliGateCandidate, "--baseline", cliGateBaseline)
	if code != 0 {
		t.Fatalf("explicit test split code = %d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "Eval gate") {
		t.Fatalf("stdout missing markdown:\n%s", stdout)
	}
	code, _, _ = runGateCLI(t, deps, "--split", "test", "--run", cliGateCandidate)
	if code != 2 {
		t.Fatalf("test split without baseline code = %d, want 2", code)
	}
}

// covers: 11.4, 11.5
func TestGateCLISplitInjectionUsageErrors(t *testing.T) {
	deps := fixtureInjectionGateDeps(t, gateFixtureDocument(0, false), nil, nil)
	cases := map[string][]string{
		"unknown split": {"--split", "production", "--run", cliGateCandidate},
		"injection with baseline": {"--split", "injection", "--run", cliGateCandidate,
			"--baseline", cliGateBaseline},
		"missing run":    {"--split", "injection"},
		"invalid run":    {"--split", "injection", "--run", "not-a-uuid"},
		"unexpected arg": {"--split", "injection", "--run", cliGateCandidate, "extra"},
		"unknown flag":   {"--split", "injection", "--run", cliGateCandidate, "--bogus"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			code, _, stderr := runGateCLI(t, deps, args...)
			if code != 2 {
				t.Fatalf("code = %d, want 2; stderr=%q", code, stderr)
			}
		})
	}
}

// covers: 11.4, 11.5
func TestGateCLISplitInjectionRunErrorsAndExitCodes(t *testing.T) {
	t.Run("metadata mismatch exits two", func(t *testing.T) {
		deps := fixtureInjectionGateDeps(t, gate.Document{}, fmt.Errorf(
			"%w: dataset_version %q != %q", gate.ErrMetadataMismatch, "a", "b"), nil)
		code, _, stderr := runGateCLI(t, deps, "--split", "injection", "--run", cliGateCandidate)
		if code != 2 || !strings.Contains(stderr, "dataset_version") {
			t.Fatalf("code = %d stderr = %q", code, stderr)
		}
	})
	t.Run("load error exits one", func(t *testing.T) {
		deps := fixtureInjectionGateDeps(t, gate.Document{}, errors.New("report build failed"), nil)
		code, _, stderr := runGateCLI(t, deps, "--split", "injection", "--run", cliGateCandidate)
		if code != 1 || !strings.Contains(stderr, "report build failed") {
			t.Fatalf("code = %d stderr = %q", code, stderr)
		}
	})
	t.Run("threshold load error exits one", func(t *testing.T) {
		deps := fixtureInjectionGateDeps(t, gate.Document{}, nil, nil)
		deps.LoadThresholds = func(string) (gate.Thresholds, error) {
			return gate.Thresholds{}, errors.New("bad thresholds")
		}
		code, _, stderr := runGateCLI(t, deps, "--split", "injection", "--run", cliGateCandidate)
		if code != 1 || !strings.Contains(stderr, "bad thresholds") {
			t.Fatalf("code = %d stderr = %q", code, stderr)
		}
	})
	for _, want := range []int{0, 1} {
		t.Run(fmt.Sprintf("exit-%d", want), func(t *testing.T) {
			deps := fixtureInjectionGateDeps(t, gateFixtureDocument(want, false), nil, nil)
			code, stdout, stderr := runGateCLI(t, deps,
				"--split", "injection", "--run", cliGateCandidate)
			if code != want {
				t.Fatalf("code = %d, want %d; stderr=%q", code, want, stderr)
			}
			if !strings.Contains(stdout, fmt.Sprintf("Exit code: `%d`", want)) {
				t.Fatalf("stdout missing exit footer:\n%s", stdout)
			}
		})
	}
}

// covers: 11.4, 11.5
func TestGateCLISplitInjectionOutputs(t *testing.T) {
	t.Run("json writes exact path and prints markdown", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "gate.json")
		deps := fixtureInjectionGateDeps(t, gateFixtureDocument(0, false), nil, nil)
		code, stdout, stderr := runGateCLI(t, deps,
			"--split", "injection", "--run", cliGateCandidate, "--json", path)
		if code != 0 {
			t.Fatalf("code = %d stderr = %q", code, stderr)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read JSON: %v", err)
		}
		if !bytes.Contains(data, []byte(`"schema": "eval-gate/v1"`)) {
			t.Fatalf("JSON missing schema:\n%s", data)
		}
		if !strings.Contains(stdout, "Eval gate") {
			t.Fatalf("stdout missing markdown:\n%s", stdout)
		}
	})
	t.Run("out dir writes pair", func(t *testing.T) {
		dir := t.TempDir()
		deps := fixtureInjectionGateDeps(t, gateFixtureDocument(0, false), nil, nil)
		code, stdout, stderr := runGateCLI(t, deps,
			"--split", "injection", "--run", cliGateCandidate, "--out-dir", dir)
		if code != 0 {
			t.Fatalf("code = %d stderr = %q", code, stderr)
		}
		if stdout != "" {
			t.Fatalf("stdout = %q, want empty", stdout)
		}
		for _, name := range []string{"gate.md", "gate.json"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
	})
}

// covers: 11.4, 11.5
func TestGateCLIHelpMentionsSplit(t *testing.T) {
	code, _, stderr := runGateCLI(t, fixtureInjectionGateDeps(t, gateFixtureDocument(0, false), nil, nil),
		"--help")
	if code != 0 {
		t.Fatalf("help code = %d", code)
	}
	for _, want := range []string{"--split", "test|injection", "injection"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("gate --help missing %q:\n%s", want, stderr)
		}
	}
}
