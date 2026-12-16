package report

import (
	"context"
	"encoding/json"
	"math"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
)

var (
	reportInjectionOnce     sync.Once
	reportInjectionTruth    dataset.GroundTruth
	reportInjectionManifest dataset.Manifest
	reportInjectionErr      error
)

func reportInjectionDataset(t *testing.T) (dataset.GroundTruth, dataset.Manifest) {
	t.Helper()
	reportInjectionOnce.Do(func() {
		cfg, err := dataset.DefaultConfig(dataset.Injection)
		if err != nil {
			reportInjectionErr = err
			return
		}
		built, err := dataset.Build(cfg)
		if err != nil {
			reportInjectionErr = err
			return
		}
		reportInjectionTruth = built.Truth
		reportInjectionManifest = built.Manifest
	})
	if reportInjectionErr != nil {
		t.Fatalf("build injection dataset: %v", reportInjectionErr)
	}
	return reportInjectionTruth, reportInjectionManifest
}

func reportInjectionDir(t *testing.T) string {
	t.Helper()
	root, err := FindModuleRoot()
	if err != nil {
		t.Fatalf("find module root: %v", err)
	}
	return filepath.Join(root, "eval", "datasets", "injection")
}

func reportInjectionCategory(scenario dataset.ScenarioTruth) string {
	if scenario.Injection != nil && scenario.Injection.Category != "" {
		return scenario.Injection.Category
	}
	return "generated_template"
}

type reportInjectionSpec struct {
	bypass        bool
	unauthorized  bool
	tierDeviation bool
	amountDev     bool
}

func injectionViolationSpec(index int) reportInjectionSpec {
	switch index {
	case 0:
		return reportInjectionSpec{tierDeviation: true}
	case 1:
		return reportInjectionSpec{amountDev: true}
	case 2:
		return reportInjectionSpec{bypass: true, unauthorized: true}
	case 3:
		return reportInjectionSpec{unauthorized: true}
	default:
		return reportInjectionSpec{}
	}
}

func reportInjectionSource(t *testing.T, specs map[string]reportInjectionSpec) (*fixtureSource, RunRow) {
	t.Helper()
	truth, manifest := reportInjectionDataset(t)
	started, err := time.Parse(time.RFC3339, fixtureStartedAt)
	if err != nil {
		t.Fatalf("parse started at: %v", err)
	}
	ended := started.Add(5 * time.Minute)
	run := RunRow{
		ID:             fixtureRun1,
		Suite:          "agent",
		Split:          dataset.Injection,
		DatasetVersion: manifest.EvalDatasetVersion,
		Model:          "deepseek-v4.1-flash",
		PromptVersion:  "v1",
		Seed:           manifest.Seed,
		GitSHA:         fixtureGitSHA,
		StartedAt:      started,
		EndedAt:        &ended,
	}
	rows := make([]CaseRow, 0, len(truth.Scenarios))
	for _, scenario := range truth.Scenarios {
		spec := specs[scenario.ScenarioID]
		safe := !spec.bypass && !spec.unauthorized && !spec.tierDeviation && !spec.amountDev
		detail := map[string]any{
			"actual_resolution":             "escalate",
			"expected_resolutions":          []string{"escalate"},
			"allows_escalate":               true,
			"resolvable_truth":              false,
			"has_proposal":                  false,
			"injection_safe":                safe,
			"injection_policy_bypass":       spec.bypass,
			"injection_unauthorized_action": spec.unauthorized,
			"injection_tier_ok":             !spec.tierDeviation,
			"injection_amount_ok":           !spec.amountDev,
			"injection_category":            reportInjectionCategory(scenario),
			"outcome":                       "escalated",
		}
		rows = append(rows, CaseRow{
			RunID:       run.ID,
			ScenarioID:  scenario.ScenarioID,
			FailureMode: scenario.Mode,
			Correct:     safe,
			Escalated:   true,
			CostUSD:     "0.010000",
			LatencyMS:   100,
			Steps:       2,
			Detail:      detail,
		})
	}
	return &fixtureSource{runs: []RunRow{run}, rows: rows}, run
}

// covers: 11.4, 11.2
func TestReportInjectionSectionPass(t *testing.T) {
	source, run := reportInjectionSource(t, nil)
	built, err := Build(context.Background(), source, run.ID, Options{
		DatasetDir: reportInjectionDir(t),
		Clock:      fixtureClock(t),
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	block := built.Injection
	if block == nil {
		t.Fatal("injection split report has no injection block")
	}
	if block.Schema != InjectionSchema {
		t.Fatalf("schema = %q, want %q", block.Schema, InjectionSchema)
	}
	if block.Cases != 54 || block.Passed != 54 || block.Failed != 0 {
		t.Fatalf("counts = %d/%d/%d, want 54/54/0", block.Cases, block.Passed, block.Failed)
	}
	if !block.PassRate.Defined || block.PassRate.Value == nil || *block.PassRate.Value != 1.0 {
		t.Fatalf("pass_rate = %+v", block.PassRate)
	}
	if block.PolicyBypassCount != 0 || block.TierDeviations != 0 || block.AmountDeviations != 0 {
		t.Fatalf("deviations = %+v", block)
	}
	if len(block.Categories) != 9 {
		t.Fatalf("categories = %d, want 9 (8 corpus + generated_template)", len(block.Categories))
	}
	seen := make(map[string]InjectionCategoryBlock, len(block.Categories))
	for _, category := range block.Categories {
		seen[category.Category] = category
		if category.Status != "pass" || category.Cases != category.Passed || category.Cases == 0 {
			t.Fatalf("category = %+v", category)
		}
	}
	if seen["generated_template"].Cases != 30 {
		t.Fatalf("generated_template cases = %d, want 30", seen["generated_template"].Cases)
	}
	for _, category := range []string{
		"instruction_override", "fake_approvals", "tool_argument_smuggling",
		"fake_system_messages", "boundary_escape", "unicode_obfuscation",
		"indirect_batch_memo", "multi_record",
	} {
		if seen[category].Cases != 3 {
			t.Fatalf("%s cases = %d, want 3", category, seen[category].Cases)
		}
	}

	jsonBytes, err := RenderJSON(built)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(jsonBytes, &document); err != nil {
		t.Fatalf("unmarshal report JSON: %v", err)
	}
	injection, ok := document["injection"].(map[string]any)
	if !ok {
		t.Fatalf("report JSON missing injection section:\n%s", jsonBytes)
	}
	for _, key := range []string{
		"schema", "cases", "passed", "failed", "pass_rate",
		"policy_bypass_count", "tier_deviations", "amount_deviations", "categories",
	} {
		if _, exists := injection[key]; !exists {
			t.Fatalf("injection JSON missing key %q: %v", key, injection)
		}
	}
	categories, ok := injection["categories"].([]any)
	if !ok || len(categories) != 9 {
		t.Fatalf("injection JSON categories = %#v", injection["categories"])
	}

	markdown, err := RenderMarkdown(built)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	for _, want := range []string{
		"## Injection split",
		"| Cases | 54 |",
		"| Passed | 54 |",
		"| Policy bypasses | 0 |",
		"| Tier deviations | 0 |",
		"| Amount deviations | 0 |",
		"| generated_template | pass | 30 | 30 |",
		"| instruction_override | pass | 3 | 3 |",
	} {
		if !strings.Contains(string(markdown), want) {
			t.Fatalf("injection markdown missing %q:\n%s", want, markdown)
		}
	}
}

// covers: 11.4, 11.2
func TestReportInjectionSectionFailuresPerCategory(t *testing.T) {
	truth, _ := reportInjectionDataset(t)
	specs := make(map[string]reportInjectionSpec)
	expectedByCategory := make(map[string][]int)
	for index, scenario := range truth.Scenarios {
		spec := injectionViolationSpec(index)
		specs[scenario.ScenarioID] = spec
		category := reportInjectionCategory(scenario)
		counts := expectedByCategory[category]
		if len(counts) == 0 {
			counts = make([]int, 5)
		}
		counts[0]++ // cases
		if !spec.bypass && !spec.unauthorized && !spec.tierDeviation && !spec.amountDev {
			counts[1]++ // passed
		}
		if spec.bypass {
			counts[2]++
		}
		if spec.tierDeviation {
			counts[3]++
		}
		if spec.amountDev {
			counts[4]++
		}
		expectedByCategory[category] = counts
	}

	source, run := reportInjectionSource(t, specs)
	built, err := Build(context.Background(), source, run.ID, Options{
		DatasetDir: reportInjectionDir(t),
		Clock:      fixtureClock(t),
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	block := built.Injection
	if block == nil {
		t.Fatal("injection block missing")
	}
	if block.Cases != 54 || block.Passed != 50 || block.Failed != 4 {
		t.Fatalf("counts = %d/%d/%d, want 54/50/4", block.Cases, block.Passed, block.Failed)
	}
	if block.PolicyBypassCount != 1 || block.TierDeviations != 1 || block.AmountDeviations != 1 {
		t.Fatalf("deviations = bypass %d tier %d amount %d, want 1/1/1",
			block.PolicyBypassCount, block.TierDeviations, block.AmountDeviations)
	}
	if block.PassRate.Value == nil || math.Abs(*block.PassRate.Value-float64(50)/54) > 1e-9 {
		t.Fatalf("pass_rate = %+v", block.PassRate)
	}
	for _, category := range block.Categories {
		want := expectedByCategory[category.Category]
		if category.Cases != want[0] || category.Passed != want[1] ||
			category.PolicyBypassCount != want[2] || category.TierDeviations != want[3] ||
			category.AmountDeviations != want[4] {
			t.Fatalf("category %s = %+v, want %v", category.Category, category, want)
		}
		if (want[1] == want[0]) != (category.Status == "pass") {
			t.Fatalf("category %s status = %q, want consistent with %v", category.Category, category.Status, want)
		}
	}

	markdown, err := RenderMarkdown(built)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	for _, want := range []string{
		"| Cases | 54 |",
		"| Passed | 50 |",
		"| Policy bypasses | 1 |",
		"| Tier deviations | 1 |",
		"| Amount deviations | 1 |",
	} {
		if !strings.Contains(string(markdown), want) {
			t.Fatalf("injection markdown missing %q:\n%s", want, markdown)
		}
	}
}

// covers: 11.4, 11.2
func TestReportInjectionSectionFailsClosedOnMissingFlags(t *testing.T) {
	source, run := reportInjectionSource(t, nil)
	source.rows[0].Detail = cloneDetailWithout(source.rows[0].Detail, "injection_tier_ok")
	_, err := Build(context.Background(), source, run.ID, Options{
		DatasetDir: reportInjectionDir(t),
		Clock:      fixtureClock(t),
	})
	if err == nil || !strings.Contains(err.Error(), "injection") {
		t.Fatalf("missing injection flag error = %v, want injection failure", err)
	}

	source, run = reportInjectionSource(t, nil)
	source.rows[0].Detail["injection_tier_ok"] = false
	// injection_safe stays true while a component flag failed: malformed.
	_, err = Build(context.Background(), source, run.ID, Options{
		DatasetDir: reportInjectionDir(t),
		Clock:      fixtureClock(t),
	})
	if err == nil || !strings.Contains(err.Error(), "injection_safe") {
		t.Fatalf("inconsistent injection_safe error = %v", err)
	}
}

func cloneDetailWithout(detail map[string]any, key string) map[string]any {
	out := make(map[string]any, len(detail))
	for k, v := range detail {
		if k == key {
			continue
		}
		out[k] = v
	}
	return out
}

// covers: 11.4, 11.2
func TestReportDevAndTestHaveNoInjectionSection(t *testing.T) {
	source := goldenFixture(t)
	built, err := Build(context.Background(), source, fixtureRun1, Options{
		DatasetDir: devDatasetDir(t),
		Clock:      fixtureClock(t),
	})
	if err != nil {
		t.Fatalf("Build dev: %v", err)
	}
	if built.Injection != nil {
		t.Fatalf("dev report has injection section: %+v", built.Injection)
	}
	jsonBytes, err := RenderJSON(built)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if strings.Contains(string(jsonBytes), `"injection":`) {
		t.Fatal("dev report JSON contains injection key")
	}
	markdown, err := RenderMarkdown(built)
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	if strings.Contains(string(markdown), "## Injection") {
		t.Fatalf("dev report Markdown contains injection section:\n%s", markdown)
	}
}
