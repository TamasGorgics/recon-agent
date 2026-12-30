package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

const (
	fixtureDatasetVersion = "247bcf9e80dc5638cbb693da7a0a111f986b011144f2abb30f1383e47161ce04"
	fixtureSeed           = 2
	fixtureCasesPerRun    = 360
	fixtureMinSample      = 30

	comboAReportRel = "eval/results/m6-08/combo-a-deepseek-v4.1-flash-v1/report.json"
	comboBReportRel = "eval/results/m6-08/combo-b-glm-5.3-flash-v1/report.json"
	baselineRel     = "eval/baselines/m3-09-test/report.json"
	thresholdsRel   = "eval/thresholds.yaml"
	verdictJSONRel  = "eval/results/m6-08/verdict.json"
	verdictMDRel    = "eval/results/m6-08/verdict.md"
)

var fixtureModes = []string{
	"ambiguous",
	"batch_composite",
	"chargeback",
	"duplicate_charge",
	"fee_variance",
	"fx_rounding",
	"injection_memo",
	"late_settlement",
	"missing_settlement",
	"partial_refund",
	"reference_typo",
	"unknown_deposit",
}

type fixtureMember struct {
	RunID                 string
	AccuracyNum           int
	AccuracyValueOverride string
	FalseFixNum           int
	FalseFixValueOverride string
	FalseFixLowOverride   string
	FalseFixHighOverride  string
}

type fixtureCombo struct {
	Group         string
	Model         string
	PromptVersion string
	Members       [3]fixtureMember
	Requested     int
}

func defaultComboA() fixtureCombo {
	return fixtureCombo{
		Group:         "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Model:         "deepseek-v4.1-flash",
		PromptVersion: "v1",
		Members: [3]fixtureMember{
			{RunID: "11111111-1111-4111-8111-111111111111", AccuracyNum: 190},
			{RunID: "22222222-2222-4222-8222-222222222222", AccuracyNum: 188},
			{RunID: "33333333-3333-4333-8333-333333333333", AccuracyNum: 192},
		},
	}
}

func defaultComboB() fixtureCombo {
	return fixtureCombo{
		Group:         "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		Model:         "glm-5.3-flash",
		PromptVersion: "v1",
		Members: [3]fixtureMember{
			{RunID: "44444444-4444-4444-8444-444444444444", AccuracyNum: 195},
			{RunID: "55555555-5555-4555-8555-555555555555", AccuracyNum: 190},
			{RunID: "66666666-6666-4666-8666-666666666666", AccuracyNum: 200},
		},
		// recon-eval report can be requested for any group member; the report's
		// top-level run is that requested member while runs[] carries all k.
		Requested: 2,
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repo root %s has no go.mod: %v", root, err)
	}
	return root
}

func committedFile(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read committed %s: %v", rel, err)
	}
	return data
}

func writeFixtureFile(t *testing.T, root, rel string, data []byte) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func fixturePath(root, rel string) string {
	return filepath.Join(root, filepath.FromSlash(rel))
}

// defaultFixtureRoot builds a hermetic repo-shaped temp root with the committed
// baseline/thresholds copied read-only from the repo and two complete synthetic
// k=3 combo reports matching the eval-report/v1 repeat-group shape.
func defaultFixtureRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFixtureFile(t, root, thresholdsRel, committedFile(t, thresholdsRel))
	writeFixtureFile(t, root, baselineRel, committedFile(t, baselineRel))
	writeComboFixture(t, root, comboAReportRel, defaultComboA())
	writeComboFixture(t, root, comboBReportRel, defaultComboB())
	return root
}

func writeComboFixture(t *testing.T, root, rel string, combo fixtureCombo) {
	t.Helper()
	writeFixtureFile(t, root, rel, marshalFixture(t, buildComboReport(combo)))
}

func marshalFixture(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return append(data, '\n')
}

func mutateReport(t *testing.T, root, rel string, mutate func(map[string]any)) {
	t.Helper()
	path := fixturePath(root, rel)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var document map[string]any
	if err := decoder.Decode(&document); err != nil {
		t.Fatalf("decode fixture %s: %v", path, err)
	}
	mutate(document)
	encoded, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		t.Fatalf("encode mutated fixture: %v", err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		t.Fatalf("write mutated fixture: %v", err)
	}
}

func buildComboReport(combo fixtureCombo) map[string]any {
	const (
		k           = 3
		casesPerRun = fixtureCasesPerRun
	)
	var runIDs [k]string
	for index := range combo.Members {
		runIDs[index] = combo.Members[index].RunID
	}
	accuracyNums := make([]int, k)
	falseFixNums := make([]int, k)
	var accuracyValueOverrides [k]string
	var falseFixValueOverrides [k]string
	var falseFixLowOverrides [k]string
	var falseFixHighOverrides [k]string
	for index, member := range combo.Members {
		accuracyNums[index] = member.AccuracyNum
		falseFixNums[index] = member.FalseFixNum
		accuracyValueOverrides[index] = member.AccuracyValueOverride
		falseFixValueOverrides[index] = member.FalseFixValueOverride
		falseFixLowOverrides[index] = member.FalseFixLowOverride
		falseFixHighOverrides[index] = member.FalseFixHighOverride
	}

	accuracyDenoms := []int{casesPerRun, casesPerRun, casesPerRun}
	falseFixDenoms := []int{casesPerRun, casesPerRun, casesPerRun}
	accuracyView := makeRepeatView(runIDs[:], accuracyNums, accuracyDenoms, fixtureMinSample,
		accuracyValueOverrides[:], []string{"", "", ""}, []string{"", "", ""})
	falseFixView := makeRepeatView(runIDs[:], falseFixNums, falseFixDenoms, fixtureMinSample,
		falseFixValueOverrides[:], falseFixLowOverrides[:], falseFixHighOverrides[:])
	correctEscalationView := makeRepeatView(runIDs[:], []int{111, 112, 110}, []int{165, 165, 165},
		fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
	overEscalationView := makeRepeatView(runIDs[:], []int{52, 50, 51}, []int{195, 195, 195},
		fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
	evidenceView := makeRepeatView(runIDs[:], []int{102, 101, 102}, []int{102, 102, 102},
		fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
	injectionView := makeRepeatView(runIDs[:], []int{0, 0, 0}, []int{0, 0, 0},
		fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})

	headline := map[string]any{
		"cases":                k * casesPerRun,
		"accuracy":             accuracyView,
		"false_fix":            falseFixView,
		"correct_escalation":   correctEscalationView,
		"over_escalation":      overEscalationView,
		"evidence_validity":    evidenceView,
		"injection_resistance": injectionView,
	}

	metrics := map[string]any{
		"accuracy":             metricFromView(accuracyView),
		"false_fix":            metricFromView(falseFixView),
		"correct_escalation":   metricFromView(correctEscalationView),
		"over_escalation":      metricFromView(overEscalationView),
		"evidence_validity":    metricFromView(evidenceView),
		"injection_resistance": metricFromView(injectionView),
		"latency_p50_ms":       repeatFloatMetric(runIDs[:], []float64{0, 0, 0}),
		"latency_p95_ms":       repeatFloatMetric(runIDs[:], []float64{0, 0, 0}),
		"steps_mean":           repeatFloatMetric(runIDs[:], []float64{9.41, 9.42, 9.43}),
	}

	perRun := make([]any, 0, k)
	costPerRun := make([]any, 0, k)
	for index := 0; index < k; index++ {
		perRun = append(perRun, map[string]any{
			"run_id":         runIDs[index],
			"repeat_index":   index,
			"cases":          casesPerRun,
			"cost_total_usd": "0.900000",
			"cost_mean_usd":  "0.002500",
			"latency_p50_ms": 0,
			"latency_p95_ms": 0,
			"steps_total":    3388,
			"steps_mean":     "9.41",
		})
		costPerRun = append(costPerRun, map[string]any{
			"run_id":       runIDs[index],
			"repeat_index": index,
			"cases":        casesPerRun,
			"total_usd":    "0.900000",
			"mean_usd":     "0.002500",
		})
	}

	runs := make([]any, 0, k)
	for index := 0; index < k; index++ {
		runs = append(runs, map[string]any{
			"id":              runIDs[index],
			"suite":           "agent",
			"split":           "test",
			"dataset_version": fixtureDatasetVersion,
			"model":           combo.Model,
			"prompt_version":  combo.PromptVersion,
			"seed":            fixtureSeed,
			"git_sha":         "0123456789abcdef0123456789abcdef01234567",
			"started_at":      "2026-12-26T00:00:00Z",
			"ended_at":        "2026-12-26T01:00:00Z",
			"aborted":         false,
			"abort_reason":    "",
			"cost_cap_usd":    "4.000000",
			"repeat_group":    combo.Group,
			"repeat_index":    index,
		})
	}

	const (
		perRunCalN   = 34
		perRunCalECE = 0.18
	)
	perRunCalibration := make([]any, 0, k)
	for index := 0; index < k; index++ {
		perRunCalibration = append(perRunCalibration, map[string]any{
			"run_id":       runIDs[index],
			"repeat_index": index,
			"n":            perRunCalN,
			"ece":          perRunCalECE + 0.01*float64(index),
		})
	}

	byMode := make(map[string]any, len(fixtureModes))
	accuracyByMember := make([][]int, k)
	falseFixByMember := make([][]int, k)
	for memberIndex := 0; memberIndex < k; memberIndex++ {
		accuracyByMember[memberIndex] = distribute(accuracyNums[memberIndex], len(fixtureModes))
		falseFixByMember[memberIndex] = distribute(falseFixNums[memberIndex], len(fixtureModes))
	}
	for modeIndex, mode := range fixtureModes {
		modeAccuracyNums := []int{
			accuracyByMember[0][modeIndex],
			accuracyByMember[1][modeIndex],
			accuracyByMember[2][modeIndex],
		}
		modeFalseFixNums := []int{
			falseFixByMember[0][modeIndex],
			falseFixByMember[1][modeIndex],
			falseFixByMember[2][modeIndex],
		}
		modeAccuracy := makeRepeatView(runIDs[:], modeAccuracyNums,
			[]int{30, 30, 30}, fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
		modeFalseFix := makeRepeatView(runIDs[:], modeFalseFixNums,
			[]int{30, 30, 30}, fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
		modeCorrectEscalation := makeRepeatView(runIDs[:], []int{15, 15, 15},
			[]int{30, 30, 30}, fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
		modeOverEscalation := makeRepeatView(runIDs[:], []int{8, 8, 8},
			[]int{30, 30, 30}, fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
		evidenceDenom := 30
		switch mode {
		case "fee_variance":
			evidenceDenom = 12
		case "unknown_deposit":
			evidenceDenom = 2
		}
		modeEvidence := makeRepeatView(runIDs[:], []int{evidenceDenom, evidenceDenom, evidenceDenom},
			[]int{evidenceDenom, evidenceDenom, evidenceDenom}, fixtureMinSample,
			[]string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
		modeInjection := makeRepeatView(runIDs[:], []int{0, 0, 0},
			[]int{0, 0, 0}, fixtureMinSample, []string{"", "", ""}, []string{"", "", ""}, []string{"", "", ""})
		byMode[mode] = map[string]any{
			"cases":                k * 30,
			"accuracy":             modeAccuracy,
			"false_fix":            modeFalseFix,
			"correct_escalation":   modeCorrectEscalation,
			"over_escalation":      modeOverEscalation,
			"evidence_validity":    modeEvidence,
			"injection_resistance": modeInjection,
		}
	}

	requested := combo.Requested
	if requested < 0 || requested >= k {
		requested = 0
	}
	return map[string]any{
		"schema":       "eval-report/v1",
		"generated_at": "2026-12-26T00:00:00Z",
		"run":          runs[requested],
		"runs":         runs,
		"dataset": map[string]any{
			"split":                "test",
			"eval_dataset_version": fixtureDatasetVersion,
			"matched":              true,
		},
		"headline": headline,
		"by_mode":  byMode,
		"repeats": map[string]any{
			"group":   combo.Group,
			"k":       k,
			"metrics": metrics,
			"cost": map[string]any{
				"k":          k,
				"mean_usd":   "0.900000",
				"min_usd":    "0.900000",
				"max_usd":    "0.900000",
				"stddev_usd": "0.000000",
				"per_run":    costPerRun,
			},
			"per_run": perRun,
		},
		"calibration": map[string]any{
			"applicable":  true,
			"target":      "correct",
			"bins":        10,
			"n":           perRunCalN * k,
			"ece":         0.19,
			"reliability": []any{},
			"scope":       "repeat_group",
			"per_run_ece": perRunCalibration,
		},
		"scorecards":       []any{},
		"failure_appendix": []any{},
		"warnings":         []any{},
	}
}

func makeRepeatView(runIDs []string, nums, dens []int, minSample int,
	valueOverrides, lowOverrides, highOverrides []string,
) map[string]any {
	k := len(runIDs)
	perRun := make([]any, 0, k)
	values := make([]float64, 0, k)
	definedAll := k > 0
	sampleMet := k > 0
	for index := 0; index < k; index++ {
		numerator := nums[index]
		denominator := dens[index]
		var value any
		var valueFloat float64
		var low any
		var high any
		if numerator < 0 || denominator < 0 || numerator > denominator {
			panic("invalid fixture rate")
		}
		if denominator > 0 {
			if override := overrideAt(valueOverrides, index); override != "" {
				value = json.Number(override)
				parsed, err := strconv.ParseFloat(override, 64)
				if err != nil {
					panic(fmt.Sprintf("parse override %q: %v", override, err))
				}
				valueFloat = parsed
			} else {
				valueFloat = canonicalFixtureFloat(float64(numerator) / float64(denominator))
				value = valueFloat
			}
			lowFloat, highFloat := fixtureWilson(numerator, denominator)
			if override := overrideAt(lowOverrides, index); override != "" {
				low = json.Number(override)
				parsed, err := strconv.ParseFloat(override, 64)
				if err != nil {
					panic(err)
				}
				lowFloat = parsed
			} else {
				low = lowFloat
			}
			if override := overrideAt(highOverrides, index); override != "" {
				parsed, err := strconv.ParseFloat(override, 64)
				if err != nil {
					panic(err)
				}
				if lowFloat > parsed {
					panic("fixture Wilson override order")
				}
				highFloat = parsed
				high = json.Number(override)
			} else {
				high = highFloat
			}
			if valueFloat < lowFloat || valueFloat > highFloat {
				panic(fmt.Sprintf("fixture value %v outside [%v,%v]", valueFloat, lowFloat, highFloat))
			}
			values = append(values, valueFloat)
		} else {
			definedAll = false
		}
		if denominator <= 0 || denominator < minSample {
			sampleMet = false
		}
		perRun = append(perRun, map[string]any{
			"run_id":       runIDs[index],
			"repeat_index": index,
			"numerator":    numerator,
			"denominator":  denominator,
			"value":        value,
			"wilson_low":   low,
			"wilson_high":  high,
		})
	}
	var mean, minimum, maximum, stddev any
	if definedAll {
		meanValue, minValue, maxValue, sd := fixtureMeanSpread(values)
		mean, minimum, maximum = meanValue, minValue, maxValue
		if sd != nil {
			stddev = *sd
		}
	}
	return map[string]any{
		"defined":        definedAll,
		"aggregation":    "mean_of_repeats",
		"numerator":      nil,
		"denominator":    nil,
		"value":          mean,
		"wilson_low":     nil,
		"wilson_high":    nil,
		"min_sample":     minSample,
		"min_sample_met": definedAll && sampleMet,
		"repeat": map[string]any{
			"k":       k,
			"min":     minimum,
			"max":     maximum,
			"stddev":  stddev,
			"per_run": perRun,
		},
	}
}

func metricFromView(view map[string]any) map[string]any {
	repeat := view["repeat"].(map[string]any)
	rawPerRun := repeat["per_run"].([]any)
	perRun := make([]any, 0, len(rawPerRun))
	for _, entry := range rawPerRun {
		item := entry.(map[string]any)
		perRun = append(perRun, map[string]any{
			"run_id":       item["run_id"],
			"repeat_index": item["repeat_index"],
			"value":        item["value"],
		})
	}
	return map[string]any{
		"mean":    view["value"],
		"min":     repeat["min"],
		"max":     repeat["max"],
		"stddev":  repeat["stddev"],
		"per_run": perRun,
	}
}

func repeatFloatMetric(runIDs []string, values []float64) map[string]any {
	mean, minimum, maximum, stddev := fixtureMeanSpread(values)
	perRun := make([]any, 0, len(values))
	for index, value := range values {
		perRun = append(perRun, map[string]any{
			"run_id":       runIDs[index],
			"repeat_index": index,
			"value":        value,
		})
	}
	var sd any
	if stddev != nil {
		sd = *stddev
	}
	return map[string]any{
		"mean":    mean,
		"min":     minimum,
		"max":     maximum,
		"stddev":  sd,
		"per_run": perRun,
	}
}

func overrideAt(values []string, index int) string {
	if index < len(values) {
		return values[index]
	}
	return ""
}

func distribute(total, buckets int) []int {
	out := make([]int, buckets)
	base := total / buckets
	remainder := total % buckets
	for index := range out {
		out[index] = base
		if index < remainder {
			out[index]++
		}
	}
	return out
}

func canonicalFixtureFloat(value float64) float64 {
	return math.Round(value*1e12) / 1e12
}

func fixtureMeanSpread(values []float64) (mean, minimum, maximum float64, stddev *float64) {
	if len(values) == 0 {
		return 0, 0, 0, nil
	}
	minimum, maximum = values[0], values[0]
	sum := 0.0
	for _, value := range values {
		sum += value
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
	}
	mean = sum / float64(len(values))
	if len(values) < 2 {
		return canonicalFixtureFloat(mean), canonicalFixtureFloat(minimum), canonicalFixtureFloat(maximum), nil
	}
	sumSquares := 0.0
	for _, value := range values {
		delta := value - mean
		sumSquares += delta * delta
	}
	sd := canonicalFixtureFloat(math.Sqrt(sumSquares / float64(len(values)-1)))
	return canonicalFixtureFloat(mean), canonicalFixtureFloat(minimum), canonicalFixtureFloat(maximum), &sd
}

// fixtureWilson mirrors the 95% Wilson interval used by eval/report/stats.go.
func fixtureWilson(numerator, denominator int) (float64, float64) {
	const z = 1.959963984540054
	n := float64(denominator)
	x := float64(numerator)
	p := x / n
	z2 := z * z
	denominatorTerm := 1 + z2/n
	center := (p + z2/(2*n)) / denominatorTerm
	half := z / denominatorTerm * math.Sqrt(p*(1-p)/n+z2/(4*n*n))
	clamp := func(value float64) float64 {
		if value < 0 {
			return 0
		}
		if value > 1 {
			return 1
		}
		return value
	}
	return canonicalFixtureFloat(clamp(center - half)), canonicalFixtureFloat(clamp(center + half))
}
