package report

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
	"github.com/TamasGorgics/recon-agent/internal/clock"
)

// The weekly fixture window is Monday 2026-11-23 through Monday 2026-12-07:
// previous [11-23, 11-30), current [11-30, 12-07).
var (
	weeklyEnd         = time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	weeklyCurrent     = time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	weeklyPrevious    = time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)
	weeklyNoonCurrent = weeklyCurrent.Add(12 * time.Hour)
	weeklyNoonPrev    = weeklyPrevious.Add(12 * time.Hour)
)

func weeklyGenerate(t *testing.T, runs []RunWithCases) WeeklyReport {
	t.Helper()
	now := time.Date(2026, 12, 7, 8, 30, 0, 0, time.UTC)
	built, err := BuildWeekly(runs, WeeklyOptions{End: weeklyEnd}, clock.NewFake(now))
	if err != nil {
		t.Fatalf("BuildWeekly: %v", err)
	}
	return built
}

func weeklyRun(id, suite string, split dataset.Split, model, prompt string,
	started time.Time, ended bool) RunWithCases {
	run := RunRow{
		ID:             id,
		Suite:          suite,
		Split:          split,
		DatasetVersion: "eval-dev-v1",
		Model:          model,
		PromptVersion:  prompt,
		StartedAt:      started,
	}
	if ended {
		end := started.Add(5 * time.Minute)
		run.EndedAt = &end
	}
	return RunWithCases{Run: run}
}

func weeklyAddCase(run *RunWithCases, mode string, correct, falseFix, escalated bool,
	cost string, latencyMS, steps int) {
	run.Cases = append(run.Cases, CaseRow{
		RunID:       run.Run.ID,
		ScenarioID:  fmt.Sprintf("scenario-%s-%d", mode, len(run.Cases)),
		FailureMode: mode,
		Correct:     correct,
		FalseFix:    falseFix,
		Escalated:   escalated,
		CostUSD:     cost,
		LatencyMS:   latencyMS,
		Steps:       steps,
	})
}

func TestBuildWeeklyWindowBoundaries(t *testing.T) {
	runs := []RunWithCases{
		weeklyRun("before-both", "agent", dataset.Dev, "m", "v1",
			weeklyPrevious.Add(-time.Nanosecond), true),
		weeklyRun("previous-start", "agent", dataset.Dev, "m", "v1", weeklyPrevious, true),
		weeklyRun("current-start-minus-one", "agent", dataset.Dev, "m", "v1",
			weeklyCurrent.Add(-time.Nanosecond), true),
		weeklyRun("current-start", "agent", dataset.Dev, "m", "v1", weeklyCurrent, true),
		weeklyRun("end", "agent", dataset.Dev, "m", "v1", weeklyEnd, true),
		weeklyRun("end-minus-one", "agent", dataset.Dev, "m", "v1",
			weeklyEnd.Add(-time.Nanosecond), true),
	}
	built := weeklyGenerate(t, runs)

	if built.Schema != WeeklySchema {
		t.Fatalf("schema = %q", built.Schema)
	}
	if !built.Window.CurrentStart.Equal(weeklyCurrent) ||
		!built.Window.CurrentEnd.Equal(weeklyEnd) ||
		!built.Window.PreviousStart.Equal(weeklyPrevious) ||
		!built.Window.PreviousEnd.Equal(weeklyCurrent) {
		t.Fatalf("window = %+v", built.Window)
	}
	if built.Current.Runs != 2 {
		t.Fatalf("current runs = %d, want 2 (start and end-1ns)", built.Current.Runs)
	}
	if built.Previous.Runs != 2 {
		t.Fatalf("previous runs = %d, want 2 (previous start and current start-1ns)",
			built.Previous.Runs)
	}
	if len(built.Daily) != WeeklyTrendDays {
		t.Fatalf("daily rows = %d, want %d", len(built.Daily), WeeklyTrendDays)
	}
	if !built.Daily[0].Day.Equal(weeklyPrevious) {
		t.Fatalf("first day = %s, want %s", built.Daily[0].Day, weeklyPrevious)
	}
	if !built.Daily[WeeklyTrendDays-1].Day.Equal(weeklyEnd.Add(-24 * time.Hour)) {
		t.Fatalf("last day = %s", built.Daily[WeeklyTrendDays-1].Day)
	}
	dayIndex := func(day time.Time) int {
		return int(day.Sub(weeklyPrevious) / (24 * time.Hour))
	}
	if got := built.Daily[dayIndex(weeklyPrevious)].Runs; got != 1 {
		t.Fatalf("previous start day runs = %d, want 1", got)
	}
	if got := built.Daily[dayIndex(weeklyCurrent.Add(-time.Nanosecond))].Runs; got != 1 {
		t.Fatalf("current start-1ns day runs = %d, want 1", got)
	}
	if got := built.Daily[dayIndex(weeklyCurrent)].Runs; got != 1 {
		t.Fatalf("current start day runs = %d, want 1", got)
	}
	if got := built.Daily[dayIndex(weeklyEnd.Add(-time.Nanosecond))].Runs; got != 1 {
		t.Fatalf("end-1ns day runs = %d, want 1", got)
	}
}

func TestBuildWeeklyCohortExclusionsAndLabels(t *testing.T) {
	agent := weeklyRun("agent-dev", "agent", dataset.Dev, "model-a", "v1", weeklyNoonCurrent, true)
	agent.Cases = append(agent.Cases, CaseRow{
		RunID: agent.Run.ID, ScenarioID: "s1", FailureMode: "fee_variance",
		Correct: true, CostUSD: "0.010000", LatencyMS: 100, Steps: 2,
	})
	e2e := weeklyRun("e2e-test", "e2e", dataset.Test, "model-b", "v2", weeklyNoonCurrent, true)
	e2e.Cases = append(e2e.Cases, CaseRow{
		RunID: e2e.Run.ID, ScenarioID: "s2", FailureMode: "partial_refund",
		Correct: true, CostUSD: "0.020000", LatencyMS: 200, Steps: 3,
	})
	injection := weeklyRun("injection", "agent", dataset.Injection, "model-a", "v1",
		weeklyNoonCurrent, true)
	injection.Cases = append(injection.Cases, CaseRow{
		RunID: injection.Run.ID, ScenarioID: "s3", FailureMode: "injection_memo",
		Correct: false, FalseFix: true, CostUSD: "0.030000", LatencyMS: 300, Steps: 4,
	})
	incomplete := weeklyRun("incomplete", "agent", dataset.Dev, "model-a", "v1",
		weeklyNoonCurrent, false)
	repeat := weeklyRun("repeat", "e2e", dataset.Test, "model-b", "v2", weeklyNoonCurrent, true)
	repeat.Run.RepeatGroup = "repeat-group"
	repeatIndex := 0
	repeat.Run.RepeatIndex = &repeatIndex
	repeat.Cases = append(repeat.Cases, CaseRow{
		RunID: repeat.Run.ID, ScenarioID: "s4", FailureMode: "fee_variance",
		Correct: true, CostUSD: "9.990000", LatencyMS: 999, Steps: 9,
	})
	incompleteRepeat := weeklyRun("incomplete-repeat", "agent", dataset.Dev, "model-a", "v1",
		weeklyNoonCurrent, false)
	incompleteRepeat.Run.RepeatGroup = "repeat-group-2"
	incompleteRepeat.Run.RepeatIndex = &repeatIndex

	built := weeklyGenerate(t, []RunWithCases{agent, e2e, injection, incomplete, repeat, incompleteRepeat})

	if built.Current.Runs != 3 {
		t.Fatalf("current runs = %d, want 3 included", built.Current.Runs)
	}
	if built.Current.Cases != 3 {
		t.Fatalf("current cases = %d, want 3", built.Current.Cases)
	}
	if built.ExcludedIncomplete != 2 {
		t.Fatalf("excluded incomplete = %d, want 2", built.ExcludedIncomplete)
	}
	if built.ExcludedRepeat != 2 {
		t.Fatalf("excluded repeat = %d, want 2", built.ExcludedRepeat)
	}
	wantWarning := "excluded 2 incomplete, 2 repeat runs"
	if !containsString(built.Warnings, wantWarning) {
		t.Fatalf("warnings = %v, want %q", built.Warnings, wantWarning)
	}
	if built.Current.CostUSD.StringFixed(6) != "0.060000" {
		t.Fatalf("current cost = %s, want 0.060000 (repeat runs excluded)",
			built.Current.CostUSD.StringFixed(6))
	}

	wantOrder := []struct {
		suite string
		split dataset.Split
		runs  int
	}{
		{"agent", dataset.Dev, 1},
		{"agent", dataset.Injection, 1},
		{"e2e", dataset.Test, 1},
	}
	if len(built.BySuiteSplit) != len(wantOrder) {
		t.Fatalf("suite/split rows = %+v", built.BySuiteSplit)
	}
	for index, want := range wantOrder {
		row := built.BySuiteSplit[index]
		if row.Suite != want.suite || row.Split != want.split || row.Current.Runs != want.runs {
			t.Fatalf("suite/split[%d] = %+v, want %s/%s runs=%d",
				index, row, want.suite, want.split, want.runs)
		}
	}
}

func TestBuildWeeklyRatesClassificationAndLowSample(t *testing.T) {
	t.Run("exact rates and n>=30 classification", func(t *testing.T) {
		previous := weeklyRun("prev", "agent", dataset.Dev, "m", "v1", weeklyNoonPrev, true)
		for i := 0; i < 40; i++ {
			// Previous: accuracy 40/40, false-fix 0/40, escalation 20/40.
			weeklyAddCase(&previous, "fee_variance", true, false, i < 20, "0.010000", 100, 1)
		}
		current := weeklyRun("cur", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
		for i := 0; i < 40; i++ {
			// Current: accuracy 0/40, false-fix 40/40, escalation 0/40.
			weeklyAddCase(&current, "fee_variance", false, true, false, "0.010000", 100, 1)
		}
		built := weeklyGenerate(t, []RunWithCases{previous, current})

		if got := built.Current.Accuracy.Denominator; got != 40 {
			t.Fatalf("current accuracy n = %d, want 40", got)
		}
		if built.Current.Accuracy.Value == nil || *built.Current.Accuracy.Value != 0 {
			t.Fatalf("current accuracy = %v, want 0", built.Current.Accuracy.Value)
		}
		if built.Previous.Accuracy.Value == nil || *built.Previous.Accuracy.Value != 1 {
			t.Fatalf("previous accuracy = %v, want 1", built.Previous.Accuracy.Value)
		}
		if built.Headline.Accuracy.Classification != ClassificationRegression {
			t.Fatalf("accuracy classification = %q, want regression",
				built.Headline.Accuracy.Classification)
		}
		if built.Headline.Accuracy.DeltaPP == nil || *built.Headline.Accuracy.DeltaPP != -100 {
			t.Fatalf("accuracy delta = %v, want -100 pp", built.Headline.Accuracy.DeltaPP)
		}
		if built.Headline.FalseFix.Classification != ClassificationRegression {
			t.Fatalf("false-fix classification = %q, want regression",
				built.Headline.FalseFix.Classification)
		}
		if built.Headline.Escalation.Classification != ClassificationImprovement {
			t.Fatalf("escalation classification = %q, want improvement",
				built.Headline.Escalation.Classification)
		}
		if built.Headline.Accuracy.LowSample {
			t.Fatal("accuracy marked low sample at n=40")
		}
	})

	t.Run("below min sample is informational never regression", func(t *testing.T) {
		previous := weeklyRun("prev", "agent", dataset.Dev, "m", "v1", weeklyNoonPrev, true)
		weeklyAddCase(&previous, "fee_variance", true, false, false, "0", 10, 1)
		weeklyAddCase(&previous, "fee_variance", true, false, false, "0", 10, 1)
		current := weeklyRun("cur", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
		weeklyAddCase(&current, "fee_variance", false, false, false, "0", 10, 1)
		weeklyAddCase(&current, "fee_variance", false, false, false, "0", 10, 1)
		built := weeklyGenerate(t, []RunWithCases{previous, current})

		if !built.Headline.Accuracy.LowSample {
			t.Fatal("accuracy not marked low sample")
		}
		if built.Headline.Accuracy.Classification != ClassificationNotApplicable {
			t.Fatalf("classification = %q, want n/a (never regression below n=30)",
				built.Headline.Accuracy.Classification)
		}
		if built.Headline.Accuracy.DeltaPP == nil || *built.Headline.Accuracy.DeltaPP != -100 {
			t.Fatalf("delta = %v, want -100 pp informational", built.Headline.Accuracy.DeltaPP)
		}
		if !containsSubstring(built.Warnings, "low sample") {
			t.Fatalf("warnings = %v, want low sample", built.Warnings)
		}
	})

	t.Run("zero denominator is null", func(t *testing.T) {
		run := weeklyRun("no-cases", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
		built := weeklyGenerate(t, []RunWithCases{run})
		for name, rate := range map[string]WeeklyRate{
			"accuracy":   built.Current.Accuracy,
			"false-fix":  built.Current.FalseFix,
			"escalation": built.Current.Escalation,
		} {
			if rate.Value != nil || rate.Denominator != 0 {
				t.Fatalf("%s = %+v, want null rate", name, rate)
			}
		}
		if built.Current.Latency.P50MS != nil || built.Current.Latency.P95MS != nil {
			t.Fatalf("latency = %+v, want null", built.Current.Latency)
		}
		if built.Current.Steps.Mean != nil {
			t.Fatalf("steps = %+v, want null mean", built.Current.Steps)
		}
		if built.Headline.Accuracy.Classification != ClassificationNotApplicable {
			t.Fatalf("classification = %q, want n/a", built.Headline.Accuracy.Classification)
		}
	})
}

func TestBuildWeeklyCostLatencySteps(t *testing.T) {
	current := weeklyRun("cur", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	weeklyAddCase(&current, "fee_variance", true, false, false, "0.000000", 100, 1)
	weeklyAddCase(&current, "fee_variance", true, false, false, "0.100000", 200, 2)
	weeklyAddCase(&current, "fee_variance", true, false, false, "1.234567", 300, 3)
	weeklyAddCase(&current, "fee_variance", true, false, false, "0.000001", 400, 4)
	weeklyAddCase(&current, "fee_variance", true, false, false, "0.000000", 500, 4)

	costUnknown := weeklyRun("no-cases", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	previous := weeklyRun("prev", "agent", dataset.Dev, "m", "v1", weeklyNoonPrev, true)
	weeklyAddCase(&previous, "fee_variance", true, false, false, "2.000000", 50, 2)

	built := weeklyGenerate(t, []RunWithCases{current, costUnknown, previous})

	if got := built.Current.CostUSD.StringFixed(6); got != "1.334568" {
		t.Fatalf("current cost = %s, want 1.334568", got)
	}
	if built.Current.CostUnknownRuns != 1 {
		t.Fatalf("cost-unknown runs = %d, want 1", built.Current.CostUnknownRuns)
	}
	if !containsSubstring(built.Warnings, "cost unknown") {
		t.Fatalf("warnings = %v, want cost unknown", built.Warnings)
	}
	if got := built.Headline.CostDeltaUSD.StringFixed(6); got != "-0.665432" {
		t.Fatalf("cost delta = %s, want -0.665432", got)
	}
	if built.Current.Latency.P50MS == nil || *built.Current.Latency.P50MS != 300 {
		t.Fatalf("p50 = %v, want 300", built.Current.Latency.P50MS)
	}
	if built.Current.Latency.P95MS == nil || *built.Current.Latency.P95MS != 500 {
		t.Fatalf("p95 = %v, want 500", built.Current.Latency.P95MS)
	}
	if built.Current.Steps.Total != 14 || built.Current.Steps.Cases != 5 {
		t.Fatalf("steps = %+v, want total 14 cases 5", built.Current.Steps)
	}
	if built.Current.Steps.Mean == nil || built.Current.Steps.Mean.StringFixed(2) != "2.80" {
		t.Fatalf("steps mean = %v, want 2.80", built.Current.Steps.Mean)
	}
	if built.Headline.P50DeltaMS == nil || *built.Headline.P50DeltaMS != 250 {
		t.Fatalf("p50 delta = %v, want 250", built.Headline.P50DeltaMS)
	}
	if built.Headline.StepsDelta == nil || built.Headline.StepsDelta.StringFixed(2) != "0.80" {
		t.Fatalf("steps delta = %v, want 0.80", built.Headline.StepsDelta)
	}

	allZero := weeklyRun("zero", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	weeklyAddCase(&allZero, "fee_variance", true, false, false, "0.000000", 0, 0)
	zeroBuilt := weeklyGenerate(t, []RunWithCases{allZero})
	if got := zeroBuilt.Current.CostUSD.StringFixed(6); got != "0.000000" {
		t.Fatalf("zero cost = %s, want 0.000000", got)
	}
	if zeroBuilt.Current.CostUnknownRuns != 0 {
		t.Fatalf("zero-cost case flagged unknown: %+v", zeroBuilt.Current)
	}
}

func TestBuildWeeklyFailureModes(t *testing.T) {
	current := weeklyRun("cur", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	previous := weeklyRun("prev", "agent", dataset.Dev, "m", "v1", weeklyNoonPrev, true)

	// Current failures: a=4, b=4, c..l=1 each (18 total). Ties sort by mode asc.
	modes := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}
	counts := []int{4, 4, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	for index, mode := range modes {
		for count := 0; count < counts[index]; count++ {
			weeklyAddCase(&current, mode, false, false, false, "0", 10, 1)
		}
	}
	// A correct case whose mode must never appear in the failure list.
	weeklyAddCase(&current, "correct-mode", true, false, false, "0", 10, 1)

	// Previous failures: a=2 and c=3.
	for count := 0; count < 2; count++ {
		weeklyAddCase(&previous, "a", false, false, false, "0", 10, 1)
	}
	for count := 0; count < 3; count++ {
		weeklyAddCase(&previous, "c", false, false, false, "0", 10, 1)
	}
	weeklyAddCase(&previous, "correct-mode", true, false, false, "0", 10, 1)

	built := weeklyGenerate(t, []RunWithCases{current, previous})

	if len(built.FailureModes) != WeeklyTopFailureModes {
		t.Fatalf("failure rows = %d, want %d", len(built.FailureModes), WeeklyTopFailureModes)
	}
	wantTop := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	for index, want := range wantTop {
		if built.FailureModes[index].Mode != want {
			t.Fatalf("failure[%d] = %q, want %q", index, built.FailureModes[index].Mode, want)
		}
	}
	if built.FailureModes[0].Current != 4 || built.FailureModes[0].Previous != 2 ||
		built.FailureModes[0].Delta != 2 {
		t.Fatalf("failure a = %+v", built.FailureModes[0])
	}
	if got := built.FailureModes[0].SharePercent.StringFixed(1); got != "22.2" {
		t.Fatalf("failure a share = %s, want 22.2", got)
	}
	if built.FailureModes[2].Mode != "c" || built.FailureModes[2].Previous != 3 ||
		built.FailureModes[2].Delta != -2 {
		t.Fatalf("failure c = %+v", built.FailureModes[2])
	}
	if built.FailureOther == nil {
		t.Fatal("other row missing")
	}
	if built.FailureOther.Mode != "other" || built.FailureOther.Current != 2 ||
		built.FailureOther.Previous != 0 || built.FailureOther.Delta != 2 {
		t.Fatalf("other = %+v", built.FailureOther)
	}
	if got := built.FailureOther.SharePercent.StringFixed(1); got != "11.1" {
		t.Fatalf("other share = %s, want 11.1", got)
	}
	for _, row := range built.FailureModes {
		if row.Mode == "correct-mode" {
			t.Fatal("correct case appeared in failure modes")
		}
	}

	noFailures := weeklyRun("pass", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	weeklyAddCase(&noFailures, "fee_variance", true, false, false, "0", 10, 1)
	clean := weeklyGenerate(t, []RunWithCases{noFailures})
	if len(clean.FailureModes) != 0 || clean.FailureOther != nil {
		t.Fatalf("clean failures = %+v / %+v", clean.FailureModes, clean.FailureOther)
	}
}

func TestBuildWeeklyEmptyAndPartialWindows(t *testing.T) {
	previous := weeklyRun("prev", "agent", dataset.Dev, "m", "v1", weeklyNoonPrev, true)
	weeklyAddCase(&previous, "fee_variance", true, false, false, "1.000000", 100, 2)

	partial := weeklyGenerate(t, []RunWithCases{previous})
	if partial.Current.Runs != 0 || partial.Current.Cases != 0 {
		t.Fatalf("partial current = %+v", partial.Current)
	}
	if partial.Current.Accuracy.Value != nil {
		t.Fatalf("partial accuracy = %v, want null", partial.Current.Accuracy.Value)
	}
	if got := partial.Current.CostUSD.StringFixed(2); got != "0.00" {
		t.Fatalf("partial current cost = %s, want 0.00", got)
	}
	if !containsString(partial.Warnings, "no runs in current window") {
		t.Fatalf("warnings = %v", partial.Warnings)
	}
	for _, delta := range []WeeklyClassifiedDelta{
		partial.Headline.Accuracy,
		partial.Headline.FalseFix,
		partial.Headline.Escalation,
	} {
		if delta.Classification != ClassificationNotApplicable {
			t.Fatalf("classification = %q, want n/a", delta.Classification)
		}
	}

	empty := weeklyGenerate(t, nil)
	if empty.Current.Runs != 0 || empty.Previous.Runs != 0 || empty.Current.Cases != 0 {
		t.Fatalf("empty = %+v", empty)
	}
	if len(empty.Daily) != WeeklyTrendDays {
		t.Fatalf("empty daily rows = %d, want %d", len(empty.Daily), WeeklyTrendDays)
	}
	for index, day := range empty.Daily {
		if day.Runs != 0 || day.Cases != 0 || !day.CostUSD.IsZero() {
			t.Fatalf("daily[%d] = %+v, want zero row", index, day)
		}
	}
	if len(empty.FailureModes) != 0 || empty.FailureOther != nil {
		t.Fatalf("empty failures = %+v", empty.FailureModes)
	}
	if !containsString(empty.Warnings, "no runs in current window") ||
		!containsString(empty.Warnings, "no runs in previous window") {
		t.Fatalf("empty warnings = %v", empty.Warnings)
	}
}

func TestBuildWeeklyByModelAndPrompt(t *testing.T) {
	prev := weeklyRun("prev-a", "agent", dataset.Dev, "model-a", "v1", weeklyNoonPrev, true)
	weeklyAddCase(&prev, "fee_variance", true, false, false, "1.000000", 100, 1)
	weeklyAddCase(&prev, "fee_variance", false, false, false, "1.000000", 100, 1)
	prevB := weeklyRun("prev-b", "agent", dataset.Dev, "model-b", "v2", weeklyNoonPrev, true)
	weeklyAddCase(&prevB, "fee_variance", false, false, false, "2.000000", 100, 1)

	current := weeklyRun("cur-a", "agent", dataset.Dev, "model-a", "v1", weeklyNoonCurrent, true)
	weeklyAddCase(&current, "fee_variance", true, false, false, "3.000000", 100, 1)
	// model-b/v2 has no current run; model-c/v9 is new in the current window.
	currentC := weeklyRun("cur-c", "agent", dataset.Dev, "model-c", "v9", weeklyNoonCurrent, true)
	currentC.Cases = append(currentC.Cases, CaseRow{
		RunID: currentC.Run.ID, ScenarioID: "c1", FailureMode: "fee_variance",
		Correct: true, CostUSD: "4.000000", LatencyMS: 100, Steps: 1,
	})
	noCases := weeklyRun("cur-d", "agent", dataset.Dev, "model-d", "v3", weeklyNoonCurrent, true)

	built := weeklyGenerate(t, []RunWithCases{prev, prevB, current, currentC, noCases})
	want := []struct {
		model, prompt string
		currentCases  int
		currentCost   string
		previousCases int
		previousCost  string
	}{
		{"model-a", "v1", 1, "3.000000", 2, "2.000000"},
		{"model-b", "v2", 0, "0.000000", 1, "2.000000"},
		{"model-c", "v9", 1, "4.000000", 0, "0.000000"},
		{"model-d", "v3", 0, "0.000000", 0, "0.000000"},
	}
	if len(built.ByModelPrompt) != len(want) {
		t.Fatalf("model rows = %+v", built.ByModelPrompt)
	}
	for index, expected := range want {
		row := built.ByModelPrompt[index]
		if row.Model != expected.model || row.PromptVersion != expected.prompt {
			t.Fatalf("model[%d] = %s/%s, want %s/%s", index, row.Model,
				row.PromptVersion, expected.model, expected.prompt)
		}
		if row.Current.Cases != expected.currentCases ||
			row.Current.CostUSD.StringFixed(6) != expected.currentCost {
			t.Fatalf("model[%d] current = %+v", index, row.Current)
		}
		if row.Previous.Cases != expected.previousCases ||
			row.Previous.CostUSD.StringFixed(6) != expected.previousCost {
			t.Fatalf("model[%d] previous = %+v", index, row.Previous)
		}
	}
	if got := built.ByModelPrompt[0].CostDeltaUSD.StringFixed(6); got != "1.000000" {
		t.Fatalf("model-a cost delta = %s, want 1.000000", got)
	}
	if built.ByModelPrompt[0].Current.Accuracy == nil ||
		*built.ByModelPrompt[0].Current.Accuracy != 1 {
		t.Fatalf("model-a current accuracy = %v", built.ByModelPrompt[0].Current.Accuracy)
	}
	if built.ByModelPrompt[1].Current.Accuracy != nil {
		t.Fatalf("model-b current accuracy = %v, want null", built.ByModelPrompt[1].Current.Accuracy)
	}
	if built.ByModelPrompt[3].Current.CostUnknownRuns != 1 {
		t.Fatalf("model-d cost unknown = %+v", built.ByModelPrompt[3].Current)
	}
}

func TestBuildWeeklyDeterministic(t *testing.T) {
	runA := weeklyRun("a", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	weeklyAddCase(&runA, "b", false, false, false, "0.100000", 300, 2)
	weeklyAddCase(&runA, "a", true, false, false, "0.200000", 100, 1)
	runB := weeklyRun("b", "e2e", dataset.Test, "m", "v1", weeklyNoonPrev, true)
	weeklyAddCase(&runB, "a", false, false, false, "0.300000", 200, 3)
	runC := weeklyRun("c", "agent", dataset.Dev, "m", "v1", weeklyCurrent.Add(time.Hour), true)

	forward := weeklyGenerate(t, []RunWithCases{runA, runB, runC})
	reverse := weeklyGenerate(t, []RunWithCases{runC, runB, runA})
	if !reflect.DeepEqual(forward, reverse) {
		t.Fatalf("build is not deterministic:\nforward=%+v\nreverse=%+v", forward, reverse)
	}
	if got := forward.GeneratedAt.Format(time.RFC3339); got != "2026-12-07T08:30:00Z" {
		t.Fatalf("generated_at = %s, want injected clock", got)
	}
}

func TestBuildWeeklyValidation(t *testing.T) {
	validRun := weeklyRun("a", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	weeklyAddCase(&validRun, "fee_variance", true, false, false, "0.010000", 10, 1)

	tests := []struct {
		name    string
		runs    []RunWithCases
		end     time.Time
		wantErr string
	}{
		{
			name:    "zero end",
			end:     time.Time{},
			wantErr: "end",
		},
		{
			name:    "non-UTC end",
			end:     time.Date(2026, 12, 7, 0, 0, 0, 0, time.FixedZone("UTC", 0)),
			wantErr: "UTC",
		},
		{
			name:    "non-midnight end",
			end:     weeklyEnd.Add(time.Second),
			wantErr: "midnight",
		},
		{
			name: "duplicate run id",
			runs: []RunWithCases{validRun, validRun},
			end:  weeklyEnd, wantErr: "duplicate",
		},
		{
			name: "case run mismatch",
			runs: []RunWithCases{{Run: validRun.Run, Cases: []CaseRow{{
				RunID: "other", ScenarioID: "s", FailureMode: "m", CostUSD: "0",
			}}}},
			end: weeklyEnd, wantErr: "run id",
		},
		{
			name: "invalid cost",
			runs: []RunWithCases{{Run: validRun.Run, Cases: []CaseRow{{
				RunID: validRun.Run.ID, ScenarioID: "s", FailureMode: "m", CostUSD: "not-money",
			}}}},
			end: weeklyEnd, wantErr: "cost",
		},
		{
			name: "negative cost",
			runs: []RunWithCases{{Run: validRun.Run, Cases: []CaseRow{{
				RunID: validRun.Run.ID, ScenarioID: "s", FailureMode: "m", CostUSD: "-0.01",
			}}}},
			end: weeklyEnd, wantErr: "negative",
		},
		{
			name: "unknown split",
			runs: []RunWithCases{{Run: RunRow{
				ID: "bad", Suite: "agent", Split: "bogus", Model: "m", PromptVersion: "v1",
				StartedAt: weeklyNoonCurrent,
			}}},
			end: weeklyEnd, wantErr: "split",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := BuildWeekly(test.runs, WeeklyOptions{End: test.end},
				clock.NewFake(time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)))
			if err == nil || !strings.Contains(strings.ToLower(err.Error()),
				strings.ToLower(test.wantErr)) {
				t.Fatalf("error = %v, want %q", err, test.wantErr)
			}
		})
	}
}

func TestBuildWeeklyClassifiesOnlyRates(t *testing.T) {
	previous := weeklyRun("prev", "agent", dataset.Dev, "m", "v1", weeklyNoonPrev, true)
	for i := 0; i < 40; i++ {
		weeklyAddCase(&previous, "fee_variance", true, false, false, "0.010000", 100, 1)
	}
	current := weeklyRun("cur", "agent", dataset.Dev, "m", "v1", weeklyNoonCurrent, true)
	for i := 0; i < 40; i++ {
		weeklyAddCase(&current, "fee_variance", true, false, false, "0.020000", 200, 2)
	}
	built := weeklyGenerate(t, []RunWithCases{previous, current})
	// Counts and cost have deltas but no regression classification field.
	if built.Headline.RunsDelta != 0 || built.Headline.CasesDelta != 0 {
		t.Fatalf("count deltas = %+v", built.Headline)
	}
	if got := built.Headline.CostDeltaUSD.StringFixed(6); got != "0.400000" {
		t.Fatalf("cost delta = %s, want 0.400000", got)
	}
	if built.Headline.Accuracy.Classification != ClassificationNoChange {
		t.Fatalf("identical accuracy classified %q", built.Headline.Accuracy.Classification)
	}
}

func containsSubstring(values []string, needle string) bool {
	for _, value := range values {
		if strings.Contains(value, needle) {
			return true
		}
	}
	return false
}
