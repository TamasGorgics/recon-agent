package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const (
	reportSchema     = "eval-report/v1"
	expectedRepeatK  = 3
	expectedAgent    = "agent"
	reportAggMean    = "mean_of_repeats"
	reportAggSingle  = "single_run"
	reportCalibScope = "repeat_group"
)

var requiredRepeatMetricKeys = []string{
	"accuracy",
	"false_fix",
	"correct_escalation",
	"over_escalation",
	"evidence_validity",
	"injection_resistance",
	"latency_p50_ms",
	"latency_p95_ms",
	"steps_mean",
}

var modeMetricOrder = []string{
	"accuracy",
	"correct_escalation",
	"evidence_validity",
	"false_fix",
	"injection_resistance",
	"over_escalation",
}

type rawReport struct {
	Schema      *string                   `json:"schema"`
	Run         *rawRun                   `json:"run"`
	Runs        []rawRun                  `json:"runs"`
	Dataset     *rawDataset               `json:"dataset"`
	Headline    *rawMetricBlock           `json:"headline"`
	ByMode      map[string]rawMetricBlock `json:"by_mode"`
	Repeats     *rawRepeats               `json:"repeats"`
	Calibration *rawCalibration           `json:"calibration"`
}

type rawRun struct {
	ID             *string `json:"id"`
	Suite          *string `json:"suite"`
	Split          *string `json:"split"`
	DatasetVersion *string `json:"dataset_version"`
	Model          *string `json:"model"`
	PromptVersion  *string `json:"prompt_version"`
	Seed           *int64  `json:"seed"`
	GitSHA         *string `json:"git_sha"`
	StartedAt      *string `json:"started_at"`
	EndedAt        *string `json:"ended_at"`
	Aborted        *bool   `json:"aborted"`
	AbortReason    *string `json:"abort_reason"`
	CostCapUSD     *string `json:"cost_cap_usd"`
	RepeatGroup    *string `json:"repeat_group"`
	RepeatIndex    *int    `json:"repeat_index"`
}

type rawDataset struct {
	Split              *string `json:"split"`
	EvalDatasetVersion *string `json:"eval_dataset_version"`
	Matched            *bool   `json:"matched"`
}

type rawMetricBlock struct {
	Cases               *int         `json:"cases"`
	Accuracy            *rawRateView `json:"accuracy"`
	FalseFix            *rawRateView `json:"false_fix"`
	CorrectEscalation   *rawRateView `json:"correct_escalation"`
	OverEscalation      *rawRateView `json:"over_escalation"`
	EvidenceValidity    *rawRateView `json:"evidence_validity"`
	InjectionResistance *rawRateView `json:"injection_resistance"`
}

type rawRateView struct {
	Defined      *bool          `json:"defined"`
	Aggregation  *string        `json:"aggregation"`
	Numerator    *int           `json:"numerator"`
	Denominator  *int           `json:"denominator"`
	Value        *dec           `json:"value"`
	WilsonLow    *dec           `json:"wilson_low"`
	WilsonHigh   *dec           `json:"wilson_high"`
	MinSample    *int           `json:"min_sample"`
	MinSampleMet *bool          `json:"min_sample_met"`
	Repeat       *rawRepeatRate `json:"repeat"`
}

type rawRepeatRate struct {
	K      *int            `json:"k"`
	Min    *dec            `json:"min"`
	Max    *dec            `json:"max"`
	Stddev *dec            `json:"stddev"`
	PerRun []rawPerRunRate `json:"per_run"`
}

type rawPerRunRate struct {
	RunID       *string `json:"run_id"`
	RepeatIndex *int    `json:"repeat_index"`
	Numerator   *int    `json:"numerator"`
	Denominator *int    `json:"denominator"`
	Value       *dec    `json:"value"`
	WilsonLow   *dec    `json:"wilson_low"`
	WilsonHigh  *dec    `json:"wilson_high"`
}

type rawRepeats struct {
	Group   *string                    `json:"group"`
	K       *int                       `json:"k"`
	Metrics map[string]rawRepeatMetric `json:"metrics"`
	PerRun  []rawRepeatRun             `json:"per_run"`
}

type rawRepeatMetric struct {
	Mean   *dec                   `json:"mean"`
	Min    *dec                   `json:"min"`
	Max    *dec                   `json:"max"`
	Stddev *dec                   `json:"stddev"`
	PerRun []rawRepeatMetricValue `json:"per_run"`
}

type rawRepeatMetricValue struct {
	RunID       *string `json:"run_id"`
	RepeatIndex *int    `json:"repeat_index"`
	Value       *dec    `json:"value"`
}

type rawRepeatRun struct {
	RunID       *string `json:"run_id"`
	RepeatIndex *int    `json:"repeat_index"`
	Cases       *int    `json:"cases"`
}

type rawCalibration struct {
	Applicable *bool                  `json:"applicable"`
	Target     *string                `json:"target"`
	Bins       *int                   `json:"bins"`
	N          *int                   `json:"n"`
	ECE        *dec                   `json:"ece"`
	Scope      *string                `json:"scope"`
	PerRunECE  []rawPerRunCalibration `json:"per_run_ece"`
}

type rawPerRunCalibration struct {
	RunID       *string `json:"run_id"`
	RepeatIndex *int    `json:"repeat_index"`
	N           *int    `json:"n"`
	ECE         *dec    `json:"ece"`
}

type parsedBaseline struct {
	Verdict      BaselineVerdict
	ModeAccuracy map[string]*dec
	ModeFalseFix map[string]*dec
}

type memberInfo struct {
	RunID       string
	RepeatIndex int
}

type parsedPerRunRate struct {
	RunID       string
	RepeatIndex int
	Numerator   int
	Denominator int
	Value       *dec
	WilsonLow   *dec
	WilsonHigh  *dec
}

type parsedRepeatRate struct {
	Defined      bool
	Mean         *dec
	Min          *dec
	Max          *dec
	Stddev       *dec
	MinSample    int
	MinSampleMet bool
	Sparse       bool
	PerRun       []parsedPerRunRate
}

func decodeRawReport(data []byte) (rawReport, error) {
	var report rawReport
	if err := json.Unmarshal(data, &report); err != nil {
		return rawReport{}, fmt.Errorf("parse report JSON: %w", err)
	}
	return report, nil
}

func requireText(value *string, label string) (string, error) {
	if value == nil {
		return "", fmt.Errorf("%s is missing", label)
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return "", fmt.Errorf("%s is empty", label)
	}
	return trimmed, nil
}

func requirePresent(value *string, label string) (string, error) {
	if value == nil {
		return "", fmt.Errorf("%s is missing", label)
	}
	return *value, nil
}

func requireInt(value *int, label string) (int, error) {
	if value == nil {
		return 0, fmt.Errorf("%s is missing", label)
	}
	return *value, nil
}

func requireInt64(value *int64, label string) (int64, error) {
	if value == nil {
		return 0, fmt.Errorf("%s is missing", label)
	}
	return *value, nil
}

func requireBool(value *bool, label string) (bool, error) {
	if value == nil {
		return false, fmt.Errorf("%s is missing", label)
	}
	return *value, nil
}

func validateTimestamp(value *string, label string) error {
	if value == nil {
		return fmt.Errorf("%s is missing (partial run)", label)
	}
	if strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%s is empty", label)
	}
	if _, err := time.Parse(time.RFC3339Nano, *value); err != nil {
		return fmt.Errorf("%s %q is not RFC3339: %w", label, *value, err)
	}
	return nil
}

func validateRunCore(run rawRun, label string, thresholds thresholdsDoc, baselineDataset, baselineSuite string, baselineSeed int64) (runInfo, error) {
	var info runInfo
	id, err := requireText(run.ID, label+".id")
	if err != nil {
		return info, err
	}
	suite, err := requireText(run.Suite, label+".suite")
	if err != nil {
		return info, err
	}
	if suite != expectedAgent {
		return info, fmt.Errorf("%s.suite %q, want %q", label, suite, expectedAgent)
	}
	if baselineSuite != "" && suite != baselineSuite {
		return info, fmt.Errorf("%s.suite %q disagrees with baseline suite %q", label, suite, baselineSuite)
	}
	split, err := requireText(run.Split, label+".split")
	if err != nil {
		return info, err
	}
	if split != thresholds.BaselineSplit {
		return info, fmt.Errorf("%s.split %q, want thresholds baseline_split %q", label, split, thresholds.BaselineSplit)
	}
	datasetVersion, err := requireText(run.DatasetVersion, label+".dataset_version")
	if err != nil {
		return info, err
	}
	if baselineDataset != "" && datasetVersion != baselineDataset {
		return info, fmt.Errorf("%s.dataset_version %q disagrees with baseline dataset_version %q", label, datasetVersion, baselineDataset)
	}
	model, err := requireText(run.Model, label+".model")
	if err != nil {
		return info, err
	}
	prompt, err := requireText(run.PromptVersion, label+".prompt_version")
	if err != nil {
		return info, err
	}
	seed, err := requireInt64(run.Seed, label+".seed")
	if err != nil {
		return info, err
	}
	if baselineSeed != 0 && seed != baselineSeed {
		return info, fmt.Errorf("%s.seed %d disagrees with baseline seed %d", label, seed, baselineSeed)
	}
	if _, err := requirePresent(run.GitSHA, label+".git_sha"); err != nil {
		return info, err
	}
	if err := validateTimestamp(run.StartedAt, label+".started_at"); err != nil {
		return info, err
	}
	if err := validateTimestamp(run.EndedAt, label+".ended_at"); err != nil {
		return info, err
	}
	aborted, err := requireBool(run.Aborted, label+".aborted")
	if err != nil {
		return info, err
	}
	abortReason, err := requirePresent(run.AbortReason, label+".abort_reason")
	if err != nil {
		return info, err
	}
	if aborted {
		if strings.TrimSpace(abortReason) == "" {
			abortReason = "unspecified"
		}
		return info, fmt.Errorf("member run %s aborted (%s); incomplete repeat group cannot be scored", id, strings.TrimSpace(abortReason))
	}
	if _, err := requirePresent(run.CostCapUSD, label+".cost_cap_usd"); err != nil {
		return info, err
	}
	info = runInfo{
		ID:             id,
		Suite:          suite,
		Split:          split,
		DatasetVersion: datasetVersion,
		Model:          model,
		PromptVersion:  prompt,
		Seed:           seed,
	}
	return info, nil
}

type runInfo struct {
	ID             string
	Suite          string
	Split          string
	DatasetVersion string
	Model          string
	PromptVersion  string
	Seed           int64
}

func parseBaseline(data []byte, thresholds thresholdsDoc) (parsedBaseline, error) {
	raw, err := decodeRawReport(data)
	if err != nil {
		return parsedBaseline{}, err
	}
	if raw.Schema == nil {
		return parsedBaseline{}, errors.New("report schema is missing")
	}
	if *raw.Schema != reportSchema {
		return parsedBaseline{}, fmt.Errorf("report schema %q, want %q", *raw.Schema, reportSchema)
	}
	if raw.Repeats != nil {
		return parsedBaseline{}, errors.New("repeats is present; baseline must be a k=1 single-run report (repeats: null)")
	}
	if len(raw.Runs) != 1 {
		return parsedBaseline{}, fmt.Errorf("runs length %d, want 1 for k=1 baseline", len(raw.Runs))
	}
	if raw.Run == nil {
		return parsedBaseline{}, errors.New("run metadata is missing")
	}
	if raw.Run.RepeatGroup == nil || *raw.Run.RepeatGroup != "" {
		return parsedBaseline{}, errors.New("top-level run.repeat_group must be empty for k=1 baseline")
	}
	if raw.Run.RepeatIndex != nil {
		return parsedBaseline{}, errors.New("top-level run.repeat_index must be null for k=1 baseline")
	}
	run, err := validateRunCore(raw.Runs[0], "runs[0]", thresholds, "", "", 0)
	if err != nil {
		return parsedBaseline{}, err
	}
	topRun, err := validateRunCore(*raw.Run, "run", thresholds, "", "", 0)
	if err != nil {
		return parsedBaseline{}, err
	}
	if topRun != run {
		return parsedBaseline{}, errors.New("top-level run metadata disagrees with runs[0]")
	}
	if raw.Runs[0].RepeatGroup == nil {
		return parsedBaseline{}, errors.New("runs[0].repeat_group is missing")
	}
	if *raw.Runs[0].RepeatGroup != "" {
		return parsedBaseline{}, fmt.Errorf("runs[0].repeat_group %q, want empty for k=1 baseline", *raw.Runs[0].RepeatGroup)
	}
	if raw.Runs[0].RepeatIndex != nil {
		return parsedBaseline{}, errors.New("runs[0].repeat_index must be null for k=1 baseline")
	}
	if raw.Dataset == nil {
		return parsedBaseline{}, errors.New("dataset is missing")
	}
	datasetSplit, err := requireText(raw.Dataset.Split, "dataset.split")
	if err != nil {
		return parsedBaseline{}, err
	}
	if datasetSplit != thresholds.BaselineSplit {
		return parsedBaseline{}, fmt.Errorf("dataset.split %q, want %q", datasetSplit, thresholds.BaselineSplit)
	}
	datasetVersion, err := requireText(raw.Dataset.EvalDatasetVersion, "dataset.eval_dataset_version")
	if err != nil {
		return parsedBaseline{}, err
	}
	if datasetVersion != run.DatasetVersion {
		return parsedBaseline{}, fmt.Errorf("dataset.eval_dataset_version %q disagrees with run.dataset_version %q", datasetVersion, run.DatasetVersion)
	}
	matched, err := requireBool(raw.Dataset.Matched, "dataset.matched")
	if err != nil {
		return parsedBaseline{}, err
	}
	if !matched {
		return parsedBaseline{}, errors.New("dataset.matched is false")
	}
	if raw.Headline == nil {
		return parsedBaseline{}, errors.New("headline is missing")
	}
	cases, err := requireInt(raw.Headline.Cases, "headline.cases")
	if err != nil {
		return parsedBaseline{}, err
	}
	if cases <= 0 {
		return parsedBaseline{}, fmt.Errorf("headline.cases %d, want > 0", cases)
	}
	accuracy, err := parseSingleRate(raw.Headline.Accuracy, "headline.accuracy", cases)
	if err != nil {
		return parsedBaseline{}, err
	}
	falseFix, err := parseSingleRate(raw.Headline.FalseFix, "headline.false_fix", cases)
	if err != nil {
		return parsedBaseline{}, err
	}

	if len(raw.ByMode) == 0 {
		return parsedBaseline{}, errors.New("by_mode is empty")
	}
	baselineModes := make([]string, 0, len(raw.ByMode))
	for mode := range raw.ByMode {
		if strings.TrimSpace(mode) == "" {
			return parsedBaseline{}, errors.New("by_mode has an empty mode name")
		}
		baselineModes = append(baselineModes, mode)
	}
	sort.Strings(baselineModes)
	modeAccuracy := make(map[string]*dec, len(baselineModes))
	modeFalseFix := make(map[string]*dec, len(baselineModes))
	modeCaseSum := 0
	for _, mode := range baselineModes {
		block := raw.ByMode[mode]
		modeCases, err := requireInt(block.Cases, fmt.Sprintf("by_mode.%s.cases", mode))
		if err != nil {
			return parsedBaseline{}, err
		}
		if modeCases <= 0 {
			return parsedBaseline{}, fmt.Errorf("by_mode.%s.cases %d, want > 0", mode, modeCases)
		}
		modeCaseSum += modeCases
		modeAcc, err := parseSingleRate(block.Accuracy, fmt.Sprintf("by_mode.%s.accuracy", mode), modeCases)
		if err != nil {
			return parsedBaseline{}, err
		}
		modeFF, err := parseSingleRate(block.FalseFix, fmt.Sprintf("by_mode.%s.false_fix", mode), modeCases)
		if err != nil {
			return parsedBaseline{}, err
		}
		modeAccuracy[mode] = modeAcc.Value
		modeFalseFix[mode] = modeFF.Value
	}
	if modeCaseSum != cases {
		return parsedBaseline{}, fmt.Errorf("by_mode cases sum %d disagrees with headline.cases %d (missing failure mode)", modeCaseSum, cases)
	}

	if raw.Calibration == nil {
		return parsedBaseline{}, errors.New("calibration is missing")
	}
	calibration, err := parseBaselineCalibration(raw.Calibration)
	if err != nil {
		return parsedBaseline{}, err
	}
	if raw.Calibration.Scope == nil || *raw.Calibration.Scope != "run" {
		return parsedBaseline{}, fmt.Errorf("calibration.scope %q, want %q for baseline", stringOrMissing(raw.Calibration.Scope), "run")
	}
	if len(raw.Calibration.PerRunECE) != 0 {
		return parsedBaseline{}, fmt.Errorf("calibration.per_run_ece length %d, want 0 for k=1 baseline", len(raw.Calibration.PerRunECE))
	}

	return parsedBaseline{
		Verdict: BaselineVerdict{
			RunID:          run.ID,
			Model:          run.Model,
			PromptVersion:  run.PromptVersion,
			Suite:          run.Suite,
			Split:          run.Split,
			DatasetVersion: run.DatasetVersion,
			Seed:           run.Seed,
			Cases:          cases,
			Accuracy:       accuracy,
			FalseFix:       falseFix,
			Calibration: BaselineCalibration{
				Applicable: calibration.Applicable,
				N:          calibration.N,
				ECE:        copyDec(calibration.ECE),
			},
		},
		ModeAccuracy: modeAccuracy,
		ModeFalseFix: modeFalseFix,
	}, nil
}

func parseSingleRate(view *rawRateView, label string, expectedCases int) (RateValue, error) {
	if view == nil {
		return RateValue{}, fmt.Errorf("%s is missing", label)
	}
	defined, err := requireBool(view.Defined, label+".defined")
	if err != nil {
		return RateValue{}, err
	}
	if !defined {
		return RateValue{}, fmt.Errorf("%s is undefined, want a defined single-run rate", label)
	}
	aggregation, err := requireText(view.Aggregation, label+".aggregation")
	if err != nil {
		return RateValue{}, err
	}
	if aggregation != reportAggSingle {
		return RateValue{}, fmt.Errorf("%s.aggregation %q, want %q", label, aggregation, reportAggSingle)
	}
	numerator, err := requireInt(view.Numerator, label+".numerator")
	if err != nil {
		return RateValue{}, err
	}
	denominator, err := requireInt(view.Denominator, label+".denominator")
	if err != nil {
		return RateValue{}, err
	}
	if denominator != expectedCases {
		return RateValue{}, fmt.Errorf("%s.denominator %d, want %d (all cases present)", label, denominator, expectedCases)
	}
	if numerator < 0 || numerator > denominator {
		return RateValue{}, fmt.Errorf("%s.numerator %d outside [0,%d]", label, numerator, denominator)
	}
	if view.Repeat != nil {
		return RateValue{}, fmt.Errorf("%s.repeat must be null in a k=1 baseline report", label)
	}
	if view.Value == nil || view.WilsonLow == nil || view.WilsonHigh == nil {
		return RateValue{}, fmt.Errorf("%s value/wilson bounds are required", label)
	}
	if err := validateInterval(view.Value, view.WilsonLow, view.WilsonHigh, label); err != nil {
		return RateValue{}, err
	}
	return RateValue{
		Numerator:   numerator,
		Denominator: denominator,
		Value:       copyDec(view.Value),
		WilsonLow:   copyDec(view.WilsonLow),
		WilsonHigh:  copyDec(view.WilsonHigh),
	}, nil
}

func validateInterval(value, low, high *dec, label string) error {
	if value == nil || low == nil || high == nil {
		return fmt.Errorf("%s: value and Wilson interval are required", label)
	}
	zero := decimal.Zero
	one := decimal.NewFromInt(1)
	if low.value.LessThan(zero) || high.value.GreaterThan(one) || low.value.GreaterThan(high.value) {
		return fmt.Errorf("%s: invalid Wilson interval [%s,%s]", label, low.value, high.value)
	}
	if value.value.LessThan(low.value) || value.value.GreaterThan(high.value) {
		return fmt.Errorf("%s: value %s outside Wilson interval [%s,%s]", label, value.value, low.value, high.value)
	}
	return nil
}

func parseCandidate(name string, data []byte, thresholds thresholdsDoc, baseline parsedBaseline) (ComboVerdict, error) {
	raw, err := decodeRawReport(data)
	if err != nil {
		return ComboVerdict{}, err
	}
	if raw.Schema == nil {
		return ComboVerdict{}, errors.New("report schema is missing")
	}
	if *raw.Schema != reportSchema {
		return ComboVerdict{}, fmt.Errorf("report schema %q, want %q", *raw.Schema, reportSchema)
	}
	if raw.Repeats == nil {
		return ComboVerdict{}, errors.New("repeat group required: repeats is null (candidate is not a k=3 repeat group)")
	}
	k, err := requireInt(raw.Repeats.K, "repeats.k")
	if err != nil {
		return ComboVerdict{}, err
	}
	if k != expectedRepeatK {
		return ComboVerdict{}, fmt.Errorf("repeats.k = %d, want %d", k, expectedRepeatK)
	}
	group, err := requireText(raw.Repeats.Group, "repeats.group")
	if err != nil {
		return ComboVerdict{}, err
	}
	if len(raw.Runs) != expectedRepeatK {
		return ComboVerdict{}, fmt.Errorf("repeat group runs length %d, want %d", len(raw.Runs), expectedRepeatK)
	}

	var members [expectedRepeatK]memberInfo
	var runInfos [expectedRepeatK]runInfo
	seenIndex := make(map[int]bool, expectedRepeatK)
	seenID := make(map[string]bool, expectedRepeatK)
	var groupModel, groupPrompt string
	var groupModelSet, groupPromptSet bool
	for index := range raw.Runs {
		run := raw.Runs[index]
		label := fmt.Sprintf("runs[%d]", index)
		info, err := validateRunCore(run, label, thresholds, baseline.Verdict.DatasetVersion, baseline.Verdict.Suite, baseline.Verdict.Seed)
		if err != nil {
			return ComboVerdict{}, err
		}
		if seenID[info.ID] {
			return ComboVerdict{}, fmt.Errorf("duplicate member run id %q", info.ID)
		}
		seenID[info.ID] = true
		repeatGroup, err := requirePresent(run.RepeatGroup, label+".repeat_group")
		if err != nil {
			return ComboVerdict{}, err
		}
		if repeatGroup != group {
			return ComboVerdict{}, fmt.Errorf("%s.repeat_group %q disagrees with repeats.group %q", label, repeatGroup, group)
		}
		repeatIndex, err := requireInt(run.RepeatIndex, label+".repeat_index")
		if err != nil {
			return ComboVerdict{}, err
		}
		if repeatIndex < 0 || repeatIndex >= expectedRepeatK {
			return ComboVerdict{}, fmt.Errorf("%s.repeat_index %d outside [0,%d)", label, repeatIndex, expectedRepeatK)
		}
		if seenIndex[repeatIndex] {
			return ComboVerdict{}, fmt.Errorf("duplicate repeat_index %d in repeat group", repeatIndex)
		}
		seenIndex[repeatIndex] = true
		if !groupModelSet {
			groupModel = info.Model
			groupModelSet = true
		} else if info.Model != groupModel {
			return ComboVerdict{}, fmt.Errorf("%s.model %q disagrees with repeat group model %q", label, info.Model, groupModel)
		}
		if !groupPromptSet {
			groupPrompt = info.PromptVersion
			groupPromptSet = true
		} else if info.PromptVersion != groupPrompt {
			return ComboVerdict{}, fmt.Errorf("%s.prompt_version %q disagrees with repeat group prompt_version %q", label, info.PromptVersion, groupPrompt)
		}
		members[repeatIndex] = memberInfo{RunID: info.ID, RepeatIndex: repeatIndex}
		runInfos[repeatIndex] = info
	}
	for index := 0; index < expectedRepeatK; index++ {
		if !seenIndex[index] {
			return ComboVerdict{}, fmt.Errorf("repeat group is missing repeat_index %d", index)
		}
	}
	var seed int64
	var suite, split, datasetVersion string
	for _, run := range raw.Runs {
		seed = *run.Seed
		suite = *run.Suite
		split = *run.Split
		datasetVersion = *run.DatasetVersion
		break
	}

	if raw.Run == nil {
		return ComboVerdict{}, errors.New("top-level run metadata is missing")
	}
	topID, err := requireText(raw.Run.ID, "run.id")
	if err != nil {
		return ComboVerdict{}, err
	}
	topMatch := false
	for index := range members {
		if members[index].RunID == topID {
			topMatch = true
		}
	}
	if !topMatch {
		return ComboVerdict{}, fmt.Errorf("top-level run.id %q is not a repeat group member", topID)
	}
	topGroup, err := requirePresent(raw.Run.RepeatGroup, "run.repeat_group")
	if err != nil {
		return ComboVerdict{}, err
	}
	if topGroup != group {
		return ComboVerdict{}, fmt.Errorf("run.repeat_group %q disagrees with repeats.group %q", topGroup, group)
	}
	topIndex, err := requireInt(raw.Run.RepeatIndex, "run.repeat_index")
	if err != nil {
		return ComboVerdict{}, err
	}
	if topIndex < 0 || topIndex >= expectedRepeatK || members[topIndex].RunID != topID {
		return ComboVerdict{}, fmt.Errorf("run.repeat_index %d disagrees with repeat group membership", topIndex)
	}
	topRun, err := validateRunCore(*raw.Run, "run", thresholds, baseline.Verdict.DatasetVersion, baseline.Verdict.Suite, baseline.Verdict.Seed)
	if err != nil {
		return ComboVerdict{}, err
	}
	if topRun != runInfos[topIndex] {
		return ComboVerdict{}, errors.New("top-level run metadata disagrees with its repeat group member")
	}

	if raw.Dataset == nil {
		return ComboVerdict{}, errors.New("dataset is missing")
	}
	datasetSplit, err := requireText(raw.Dataset.Split, "dataset.split")
	if err != nil {
		return ComboVerdict{}, err
	}
	if datasetSplit != thresholds.BaselineSplit {
		return ComboVerdict{}, fmt.Errorf("dataset.split %q, want %q", datasetSplit, thresholds.BaselineSplit)
	}
	datasetVersionValue, err := requireText(raw.Dataset.EvalDatasetVersion, "dataset.eval_dataset_version")
	if err != nil {
		return ComboVerdict{}, err
	}
	if datasetVersionValue != baseline.Verdict.DatasetVersion {
		return ComboVerdict{}, fmt.Errorf("dataset.eval_dataset_version %q disagrees with baseline %q", datasetVersionValue, baseline.Verdict.DatasetVersion)
	}
	matched, err := requireBool(raw.Dataset.Matched, "dataset.matched")
	if err != nil {
		return ComboVerdict{}, err
	}
	if !matched {
		return ComboVerdict{}, errors.New("dataset.matched is false")
	}

	if raw.Headline == nil {
		return ComboVerdict{}, errors.New("headline is missing")
	}
	headlineCases, err := requireInt(raw.Headline.Cases, "headline.cases")
	if err != nil {
		return ComboVerdict{}, err
	}
	expectedHeadlineCases := expectedRepeatK * baseline.Verdict.Cases
	if headlineCases != expectedHeadlineCases {
		return ComboVerdict{}, fmt.Errorf("headline.cases %d, want %d (%d repeats x %d cases/member)",
			headlineCases, expectedHeadlineCases, expectedRepeatK, baseline.Verdict.Cases)
	}

	if len(raw.Repeats.PerRun) != expectedRepeatK {
		return ComboVerdict{}, fmt.Errorf("repeats.per_run length %d, want %d", len(raw.Repeats.PerRun), expectedRepeatK)
	}
	perRunCases := make(map[int]int, expectedRepeatK)
	seenPerRunIndex := make(map[int]bool, expectedRepeatK)
	for _, entry := range raw.Repeats.PerRun {
		runID, err := requireText(entry.RunID, "repeats.per_run.run_id")
		if err != nil {
			return ComboVerdict{}, err
		}
		repeatIndex, err := requireInt(entry.RepeatIndex, "repeats.per_run.repeat_index")
		if err != nil {
			return ComboVerdict{}, err
		}
		if repeatIndex < 0 || repeatIndex >= expectedRepeatK || members[repeatIndex].RunID != runID {
			return ComboVerdict{}, fmt.Errorf("repeats.per_run repeat_index %d does not match run %q", repeatIndex, runID)
		}
		if seenPerRunIndex[repeatIndex] {
			return ComboVerdict{}, fmt.Errorf("duplicate repeats.per_run repeat_index %d", repeatIndex)
		}
		seenPerRunIndex[repeatIndex] = true
		cases, err := requireInt(entry.Cases, "repeats.per_run.cases")
		if err != nil {
			return ComboVerdict{}, err
		}
		if cases != baseline.Verdict.Cases {
			return ComboVerdict{}, fmt.Errorf("member run %s cases %d, want %d (incomplete repeat member)", runID, cases, baseline.Verdict.Cases)
		}
		perRunCases[repeatIndex] = cases
	}
	for index := 0; index < expectedRepeatK; index++ {
		if !seenPerRunIndex[index] {
			return ComboVerdict{}, fmt.Errorf("repeats.per_run missing repeat_index %d", index)
		}
	}

	accuracy, err := parseRepeatRate(raw.Headline.Accuracy, "headline.accuracy", members, true)
	if err != nil {
		return ComboVerdict{}, err
	}
	falseFix, err := parseRepeatRate(raw.Headline.FalseFix, "headline.false_fix", members, true)
	if err != nil {
		return ComboVerdict{}, err
	}
	if err := requireHeadlineDenominator(accuracy, "headline.accuracy", baseline.Verdict.Cases); err != nil {
		return ComboVerdict{}, err
	}
	if err := requireHeadlineDenominator(falseFix, "headline.false_fix", baseline.Verdict.Cases); err != nil {
		return ComboVerdict{}, err
	}

	if err := validateRepeatsMetrics(raw.Repeats.Metrics, members, accuracy, falseFix); err != nil {
		return ComboVerdict{}, err
	}
	calibration, err := parseCandidateCalibration(raw.Calibration, members)
	if err != nil {
		return ComboVerdict{}, err
	}

	modes, err := parseCandidateModes(raw.ByMode, members, baseline, expectedRepeatK)
	if err != nil {
		return ComboVerdict{}, err
	}

	memberVerdicts := make([]MemberVerdict, 0, expectedRepeatK)
	for index := 0; index < expectedRepeatK; index++ {
		memberVerdicts = append(memberVerdicts, MemberVerdict{
			RunID:       members[index].RunID,
			RepeatIndex: index,
			Cases:       perRunCases[index],
			Accuracy: RateValue{
				Numerator:   accuracy.PerRun[index].Numerator,
				Denominator: accuracy.PerRun[index].Denominator,
				Value:       copyDec(accuracy.PerRun[index].Value),
				WilsonLow:   copyDec(accuracy.PerRun[index].WilsonLow),
				WilsonHigh:  copyDec(accuracy.PerRun[index].WilsonHigh),
			},
			FalseFix: RateValue{
				Numerator:   falseFix.PerRun[index].Numerator,
				Denominator: falseFix.PerRun[index].Denominator,
				Value:       copyDec(falseFix.PerRun[index].Value),
				WilsonLow:   copyDec(falseFix.PerRun[index].WilsonLow),
				WilsonHigh:  copyDec(falseFix.PerRun[index].WilsonHigh),
			},
		})
	}

	combo := ComboVerdict{
		Name:           name,
		Model:          groupModel,
		PromptVersion:  groupPrompt,
		Group:          group,
		Suite:          suite,
		Split:          split,
		DatasetVersion: datasetVersion,
		Seed:           seed,
		K:              k,
		CasesPerMember: baseline.Verdict.Cases,
		Members:        memberVerdicts,
		Headline: HeadlineVerdict{
			Accuracy: repeatSummary(accuracy),
			FalseFix: repeatSummary(falseFix),
		},
		Calibration: calibration,
		Modes:       modes,
	}
	return combo, nil
}

func repeatSummary(rate *parsedRepeatRate) RepeatSummary {
	perRun := make([]PerRunValue, 0, len(rate.PerRun))
	for _, entry := range rate.PerRun {
		perRun = append(perRun, PerRunValue{
			RunID:       entry.RunID,
			RepeatIndex: entry.RepeatIndex,
			Value:       copyDec(entry.Value),
		})
	}
	return RepeatSummary{
		Mean:   copyDec(rate.Mean),
		Min:    copyDec(rate.Min),
		Max:    copyDec(rate.Max),
		Stddev: copyDec(rate.Stddev),
		PerRun: perRun,
	}
}

func requireHeadlineDenominator(rate *parsedRepeatRate, label string, expected int) error {
	for index, entry := range rate.PerRun {
		if entry.Denominator != expected {
			return fmt.Errorf("%s member repeat %d denominator %d, want %d (complete case coverage)",
				label, index, entry.Denominator, expected)
		}
		if entry.Numerator < 0 || entry.Numerator > entry.Denominator {
			return fmt.Errorf("%s member repeat %d numerator %d outside [0,%d]",
				label, index, entry.Numerator, entry.Denominator)
		}
	}
	return nil
}

func parseRepeatRate(view *rawRateView, label string, members [expectedRepeatK]memberInfo, requireDefined bool) (*parsedRepeatRate, error) {
	if view == nil {
		return nil, fmt.Errorf("%s is missing", label)
	}
	defined, err := requireBool(view.Defined, label+".defined")
	if err != nil {
		return nil, err
	}
	aggregation, err := requireText(view.Aggregation, label+".aggregation")
	if err != nil {
		return nil, err
	}
	if aggregation != reportAggMean {
		return nil, fmt.Errorf("%s.aggregation %q, want %q", label, aggregation, reportAggMean)
	}
	if view.Numerator != nil || view.Denominator != nil {
		return nil, fmt.Errorf("%s mean must have null numerator/denominator (no pooled binomial sample)", label)
	}
	if view.WilsonLow != nil || view.WilsonHigh != nil {
		return nil, fmt.Errorf("%s mean must not carry a pooled Wilson interval", label)
	}
	minSample, err := requireInt(view.MinSample, label+".min_sample")
	if err != nil {
		return nil, err
	}
	if minSample <= 0 {
		return nil, fmt.Errorf("%s.min_sample %d, want > 0", label, minSample)
	}
	minSampleMet, err := requireBool(view.MinSampleMet, label+".min_sample_met")
	if err != nil {
		return nil, err
	}
	if view.Repeat == nil {
		return nil, fmt.Errorf("%s.repeat is missing", label)
	}
	repeatK, err := requireInt(view.Repeat.K, label+".repeat.k")
	if err != nil {
		return nil, err
	}
	if repeatK != expectedRepeatK {
		return nil, fmt.Errorf("%s.repeat.k %d, want %d", label, repeatK, expectedRepeatK)
	}
	if len(view.Repeat.PerRun) != expectedRepeatK {
		return nil, fmt.Errorf("%s.repeat.per_run length %d, want %d", label, len(view.Repeat.PerRun), expectedRepeatK)
	}
	seen := make(map[int]bool, expectedRepeatK)
	perRun := make([]parsedPerRunRate, expectedRepeatK)
	definedAll := true
	sampleMet := true
	sparse := false
	for _, entry := range view.Repeat.PerRun {
		runID, err := requireText(entry.RunID, label+".repeat.per_run.run_id")
		if err != nil {
			return nil, err
		}
		index, err := requireInt(entry.RepeatIndex, label+".repeat.per_run.repeat_index")
		if err != nil {
			return nil, err
		}
		if index < 0 || index >= expectedRepeatK || members[index].RunID != runID {
			return nil, fmt.Errorf("%s.repeat.per_run repeat_index %d does not match member run %q", label, index, runID)
		}
		if seen[index] {
			return nil, fmt.Errorf("%s.repeat.per_run duplicate repeat_index %d", label, index)
		}
		seen[index] = true
		numerator, err := requireInt(entry.Numerator, label+".repeat.per_run.numerator")
		if err != nil {
			return nil, err
		}
		denominator, err := requireInt(entry.Denominator, label+".repeat.per_run.denominator")
		if err != nil {
			return nil, err
		}
		if denominator < 0 || numerator < 0 || numerator > denominator {
			return nil, fmt.Errorf("%s.repeat.per_run member repeat %d has invalid %d/%d", label, index, numerator, denominator)
		}
		if denominator > 0 {
			if entry.Value == nil || entry.WilsonLow == nil || entry.WilsonHigh == nil {
				return nil, fmt.Errorf("%s.repeat.per_run member repeat %d is missing value/Wilson interval", label, index)
			}
			if err := validateInterval(entry.Value, entry.WilsonLow, entry.WilsonHigh, fmt.Sprintf("%s member repeat %d", label, index)); err != nil {
				return nil, err
			}
		} else {
			if entry.Value != nil || entry.WilsonLow != nil || entry.WilsonHigh != nil {
				return nil, fmt.Errorf("%s.repeat.per_run member repeat %d has values with zero denominator", label, index)
			}
			definedAll = false
		}
		if denominator < minSample {
			sampleMet = false
		}
		if denominator > 0 && denominator < minSample {
			sparse = true
		}
		perRun[index] = parsedPerRunRate{
			RunID:       runID,
			RepeatIndex: index,
			Numerator:   numerator,
			Denominator: denominator,
			Value:       copyDec(entry.Value),
			WilsonLow:   copyDec(entry.WilsonLow),
			WilsonHigh:  copyDec(entry.WilsonHigh),
		}
	}
	for index := 0; index < expectedRepeatK; index++ {
		if !seen[index] {
			return nil, fmt.Errorf("%s.repeat.per_run missing repeat_index %d", label, index)
		}
	}
	if defined != definedAll {
		return nil, fmt.Errorf("%s.defined %v disagrees with per-run denominators (definedAll=%v)", label, defined, definedAll)
	}
	if requireDefined && !definedAll {
		return nil, fmt.Errorf("%s must be defined for every repeat member", label)
	}
	expectedMinSampleMet := definedAll && sampleMet
	if minSampleMet != expectedMinSampleMet {
		return nil, fmt.Errorf("%s.min_sample_met %v disagrees with per-run sample counts (want %v)", label, minSampleMet, expectedMinSampleMet)
	}
	result := &parsedRepeatRate{
		Defined:      definedAll,
		MinSample:    minSample,
		MinSampleMet: minSampleMet,
		Sparse:       sparse,
		PerRun:       perRun,
	}
	if definedAll {
		if view.Value == nil || view.Repeat.Min == nil || view.Repeat.Max == nil || view.Repeat.Stddev == nil {
			return nil, fmt.Errorf("%s mean/min/max/stddev are required for a defined repeat metric", label)
		}
		if err := validateRateBounds(view.Value, label+".value"); err != nil {
			return nil, err
		}
		if err := validateRateBounds(view.Repeat.Min, label+".repeat.min"); err != nil {
			return nil, err
		}
		if err := validateRateBounds(view.Repeat.Max, label+".repeat.max"); err != nil {
			return nil, err
		}
		if view.Repeat.Stddev.value.IsNegative() {
			return nil, fmt.Errorf("%s.repeat.stddev %s is negative", label, view.Repeat.Stddev.value)
		}
		if view.Repeat.Min.value.GreaterThan(view.Repeat.Max.value) {
			return nil, fmt.Errorf("%s.repeat.min %s > max %s", label, view.Repeat.Min.value, view.Repeat.Max.value)
		}
		if view.Value.value.LessThan(view.Repeat.Min.value) || view.Value.value.GreaterThan(view.Repeat.Max.value) {
			return nil, fmt.Errorf("%s mean %s outside min/max [%s,%s]", label, view.Value.value, view.Repeat.Min.value, view.Repeat.Max.value)
		}
		result.Mean = copyDec(view.Value)
		result.Min = copyDec(view.Repeat.Min)
		result.Max = copyDec(view.Repeat.Max)
		result.Stddev = copyDec(view.Repeat.Stddev)
	} else if view.Value != nil || view.Repeat.Min != nil || view.Repeat.Max != nil || view.Repeat.Stddev != nil {
		return nil, fmt.Errorf("%s undefined repeat metric must have null mean/min/max/stddev", label)
	}
	return result, nil
}

func validateRateBounds(value *dec, label string) error {
	if value == nil {
		return fmt.Errorf("%s is missing", label)
	}
	if value.value.LessThan(decimal.Zero) || value.value.GreaterThan(decimal.NewFromInt(1)) {
		return fmt.Errorf("%s %s outside [0,1]", label, value.value)
	}
	return nil
}

func validateRepeatsMetrics(metrics map[string]rawRepeatMetric, members [expectedRepeatK]memberInfo, accuracy, falseFix *parsedRepeatRate) error {
	if metrics == nil {
		return errors.New("repeats.metrics is missing")
	}
	for _, key := range requiredRepeatMetricKeys {
		if _, ok := metrics[key]; !ok {
			return fmt.Errorf("repeats.metrics missing %q", key)
		}
	}
	for _, key := range []string{"accuracy", "false_fix"} {
		metric := metrics[key]
		var headline *parsedRepeatRate
		if key == "accuracy" {
			headline = accuracy
		} else {
			headline = falseFix
		}
		if metric.Mean == nil || metric.Min == nil || metric.Max == nil || metric.Stddev == nil {
			return fmt.Errorf("repeats.metrics.%s mean/min/max/stddev are required", key)
		}
		if !metric.Mean.value.Equal(headline.Mean.value) {
			return fmt.Errorf("repeats.metrics.%s mean %s disagrees with headline %s mean %s", key, metric.Mean.value, key, headline.Mean.value)
		}
		if !metric.Min.value.Equal(headline.Min.value) || !metric.Max.value.Equal(headline.Max.value) || !metric.Stddev.value.Equal(headline.Stddev.value) {
			return fmt.Errorf("repeats.metrics.%s spread disagrees with headline %s spread", key, key)
		}
		if len(metric.PerRun) != expectedRepeatK {
			return fmt.Errorf("repeats.metrics.%s.per_run length %d, want %d", key, len(metric.PerRun), expectedRepeatK)
		}
		seen := make(map[int]bool, expectedRepeatK)
		for _, entry := range metric.PerRun {
			runID, err := requireText(entry.RunID, "repeats.metrics."+key+".per_run.run_id")
			if err != nil {
				return err
			}
			index, err := requireInt(entry.RepeatIndex, "repeats.metrics."+key+".per_run.repeat_index")
			if err != nil {
				return err
			}
			if index < 0 || index >= expectedRepeatK || members[index].RunID != runID {
				return fmt.Errorf("repeats.metrics.%s.per_run repeat_index %d does not match member run %q", key, index, runID)
			}
			if seen[index] {
				return fmt.Errorf("repeats.metrics.%s.per_run duplicate repeat_index %d", key, index)
			}
			seen[index] = true
			if entry.Value == nil || headline.PerRun[index].Value == nil || !entry.Value.value.Equal(headline.PerRun[index].Value.value) {
				return fmt.Errorf("repeats.metrics.%s.per_run member repeat %d value disagrees with headline %s", key, index, key)
			}
		}
		for index := 0; index < expectedRepeatK; index++ {
			if !seen[index] {
				return fmt.Errorf("repeats.metrics.%s.per_run missing repeat_index %d", key, index)
			}
		}
	}
	for _, key := range requiredRepeatMetricKeys {
		if key == "accuracy" || key == "false_fix" {
			continue
		}
		metric := metrics[key]
		if len(metric.PerRun) != expectedRepeatK {
			return fmt.Errorf("repeats.metrics.%s.per_run length %d, want %d", key, len(metric.PerRun), expectedRepeatK)
		}
		seen := make(map[int]bool, expectedRepeatK)
		for _, entry := range metric.PerRun {
			runID, err := requireText(entry.RunID, "repeats.metrics."+key+".per_run.run_id")
			if err != nil {
				return err
			}
			index, err := requireInt(entry.RepeatIndex, "repeats.metrics."+key+".per_run.repeat_index")
			if err != nil {
				return err
			}
			if index < 0 || index >= expectedRepeatK || members[index].RunID != runID {
				return fmt.Errorf("repeats.metrics.%s.per_run repeat_index %d does not match member run %q", key, index, runID)
			}
			if seen[index] {
				return fmt.Errorf("repeats.metrics.%s.per_run duplicate repeat_index %d", key, index)
			}
			seen[index] = true
		}
		for index := 0; index < expectedRepeatK; index++ {
			if !seen[index] {
				return fmt.Errorf("repeats.metrics.%s.per_run missing repeat_index %d", key, index)
			}
		}
		if metric.Mean != nil {
			if metric.Min == nil || metric.Max == nil || metric.Stddev == nil {
				return fmt.Errorf("repeats.metrics.%s has mean without min/max/stddev", key)
			}
			if metric.Min.value.GreaterThan(metric.Max.value) || metric.Mean.value.LessThan(metric.Min.value) || metric.Mean.value.GreaterThan(metric.Max.value) {
				return fmt.Errorf("repeats.metrics.%s mean/min/max are inconsistent", key)
			}
			if metric.Stddev.value.IsNegative() {
				return fmt.Errorf("repeats.metrics.%s stddev is negative", key)
			}
		} else if metric.Min != nil || metric.Max != nil || metric.Stddev != nil {
			return fmt.Errorf("repeats.metrics.%s has spread without mean", key)
		}
	}
	return nil
}

func parseCandidateCalibration(raw *rawCalibration, members [expectedRepeatK]memberInfo) (ComboCalibration, error) {
	if raw == nil {
		return ComboCalibration{}, errors.New("calibration is missing")
	}
	if raw.Scope == nil || *raw.Scope != reportCalibScope {
		return ComboCalibration{}, fmt.Errorf("calibration.scope %q, want %q", stringOrMissing(raw.Scope), reportCalibScope)
	}
	applicable, err := requireBool(raw.Applicable, "calibration.applicable")
	if err != nil {
		return ComboCalibration{}, err
	}
	n, err := requireInt(raw.N, "calibration.n")
	if err != nil {
		return ComboCalibration{}, err
	}
	if n < 0 {
		return ComboCalibration{}, fmt.Errorf("calibration.n %d is negative", n)
	}
	if n == 0 {
		if applicable {
			return ComboCalibration{}, errors.New("calibration.applicable is true with n=0")
		}
		if raw.ECE != nil {
			return ComboCalibration{}, errors.New("calibration.ece must be null when n=0")
		}
	} else {
		if !applicable {
			return ComboCalibration{}, errors.New("calibration.applicable is false with n>0")
		}
		if raw.ECE == nil {
			return ComboCalibration{}, errors.New("calibration.ece is required when n>0")
		}
		if raw.ECE.value.LessThan(decimal.Zero) || raw.ECE.value.GreaterThan(decimal.NewFromInt(1)) {
			return ComboCalibration{}, fmt.Errorf("calibration.ece %s outside [0,1]", raw.ECE.value)
		}
	}
	if len(raw.PerRunECE) != expectedRepeatK {
		return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece length %d, want %d", len(raw.PerRunECE), expectedRepeatK)
	}
	perRun := make([]PerRunCalibration, expectedRepeatK)
	seen := make(map[int]bool, expectedRepeatK)
	sum := 0
	for _, entry := range raw.PerRunECE {
		runID, err := requireText(entry.RunID, "calibration.per_run_ece.run_id")
		if err != nil {
			return ComboCalibration{}, err
		}
		index, err := requireInt(entry.RepeatIndex, "calibration.per_run_ece.repeat_index")
		if err != nil {
			return ComboCalibration{}, err
		}
		if index < 0 || index >= expectedRepeatK || members[index].RunID != runID {
			return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece repeat_index %d does not match member run %q", index, runID)
		}
		if seen[index] {
			return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece duplicate repeat_index %d", index)
		}
		seen[index] = true
		runN, err := requireInt(entry.N, "calibration.per_run_ece.n")
		if err != nil {
			return ComboCalibration{}, err
		}
		if runN < 0 {
			return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece member repeat %d n %d is negative", index, runN)
		}
		if runN == 0 {
			if entry.ECE != nil {
				return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece member repeat %d ece must be null for n=0", index)
			}
		} else {
			if entry.ECE == nil {
				return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece member repeat %d ece is required for n=%d", index, runN)
			}
			if entry.ECE.value.LessThan(decimal.Zero) || entry.ECE.value.GreaterThan(decimal.NewFromInt(1)) {
				return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece member repeat %d ece %s outside [0,1]", index, entry.ECE.value)
			}
		}
		sum += runN
		perRun[index] = PerRunCalibration{
			RunID:       runID,
			RepeatIndex: index,
			N:           runN,
			ECE:         copyDec(entry.ECE),
		}
	}
	for index := 0; index < expectedRepeatK; index++ {
		if !seen[index] {
			return ComboCalibration{}, fmt.Errorf("calibration.per_run_ece missing repeat_index %d", index)
		}
	}
	if sum != n {
		return ComboCalibration{}, fmt.Errorf("calibration per-run n sum %d disagrees with pooled n %d", sum, n)
	}
	return ComboCalibration{
		Gated:      false,
		Applicable: applicable,
		N:          n,
		ECE:        copyDec(raw.ECE),
		PerRunECE:  perRun,
	}, nil
}

func parseBaselineCalibration(raw *rawCalibration) (ComboCalibration, error) {
	if raw == nil {
		return ComboCalibration{}, errors.New("calibration is missing")
	}
	applicable, err := requireBool(raw.Applicable, "calibration.applicable")
	if err != nil {
		return ComboCalibration{}, err
	}
	n, err := requireInt(raw.N, "calibration.n")
	if err != nil {
		return ComboCalibration{}, err
	}
	if n < 0 {
		return ComboCalibration{}, fmt.Errorf("calibration.n %d is negative", n)
	}
	if n == 0 {
		if applicable {
			return ComboCalibration{}, errors.New("calibration.applicable is true with n=0")
		}
		if raw.ECE != nil {
			return ComboCalibration{}, errors.New("calibration.ece must be null when n=0")
		}
	} else {
		if !applicable {
			return ComboCalibration{}, errors.New("calibration.applicable is false with n>0")
		}
		if raw.ECE == nil {
			return ComboCalibration{}, errors.New("calibration.ece is required when n>0")
		}
		if raw.ECE.value.LessThan(decimal.Zero) || raw.ECE.value.GreaterThan(decimal.NewFromInt(1)) {
			return ComboCalibration{}, fmt.Errorf("calibration.ece %s outside [0,1]", raw.ECE.value)
		}
	}
	return ComboCalibration{
		Gated:      false,
		Applicable: applicable,
		N:          n,
		ECE:        copyDec(raw.ECE),
	}, nil
}

func parseCandidateModes(rawModes map[string]rawMetricBlock, members [expectedRepeatK]memberInfo, baseline parsedBaseline, k int) ([]ModeVerdict, error) {
	if len(rawModes) == 0 {
		return nil, errors.New("by_mode is empty (no failure modes reported)")
	}
	names := make([]string, 0, len(rawModes))
	for mode := range rawModes {
		if strings.TrimSpace(mode) == "" {
			return nil, errors.New("by_mode has an empty mode name")
		}
		if _, ok := baseline.ModeAccuracy[mode]; !ok {
			return nil, fmt.Errorf("by_mode unexpected mode %q absent from baseline", mode)
		}
		names = append(names, mode)
	}
	if len(names) != len(baseline.ModeAccuracy) {
		missing := make([]string, 0, len(baseline.ModeAccuracy)-len(names))
		for mode := range baseline.ModeAccuracy {
			if _, ok := rawModes[mode]; !ok {
				missing = append(missing, mode)
			}
		}
		sort.Strings(missing)
		return nil, fmt.Errorf("by_mode missing failure modes: %s", strings.Join(missing, ", "))
	}
	sort.Strings(names)

	modes := make([]ModeVerdict, 0, len(names))
	var modeDenomSum [expectedRepeatK]int
	for _, mode := range names {
		block := rawModes[mode]
		modeCases, err := requireInt(block.Cases, fmt.Sprintf("by_mode.%s.cases", mode))
		if err != nil {
			return nil, err
		}
		if modeCases <= 0 {
			return nil, fmt.Errorf("by_mode.%s.cases %d, want > 0", mode, modeCases)
		}
		accuracy, err := parseRepeatRate(block.Accuracy, fmt.Sprintf("by_mode.%s.accuracy", mode), members, true)
		if err != nil {
			return nil, err
		}
		falseFix, err := parseRepeatRate(block.FalseFix, fmt.Sprintf("by_mode.%s.false_fix", mode), members, true)
		if err != nil {
			return nil, err
		}
		perRunCases := accuracy.PerRun[0].Denominator
		if perRunCases <= 0 {
			return nil, fmt.Errorf("by_mode.%s.accuracy denominator %d, want > 0", mode, perRunCases)
		}
		for index, entry := range accuracy.PerRun {
			if entry.Denominator != perRunCases {
				return nil, fmt.Errorf("by_mode.%s.accuracy member repeat %d denominator %d disagrees with repeat 0 denominator %d", mode, index, entry.Denominator, perRunCases)
			}
			if falseFix.PerRun[index].Denominator != perRunCases {
				return nil, fmt.Errorf("by_mode.%s.false_fix member repeat %d denominator %d, want mode cases %d", mode, index, falseFix.PerRun[index].Denominator, perRunCases)
			}
			modeDenomSum[index] += perRunCases
		}
		if modeCases != k*perRunCases {
			return nil, fmt.Errorf("by_mode.%s.cases %d, want %d (%d repeats x %d cases/member)", mode, modeCases, k*perRunCases, k, perRunCases)
		}

		otherRates := map[string]*rawRateView{
			"correct_escalation":   block.CorrectEscalation,
			"evidence_validity":    block.EvidenceValidity,
			"injection_resistance": block.InjectionResistance,
			"over_escalation":      block.OverEscalation,
		}
		parsedOther := make(map[string]*parsedRepeatRate, len(otherRates))
		for id, view := range otherRates {
			parsed, err := parseRepeatRate(view, fmt.Sprintf("by_mode.%s.%s", mode, id), members, false)
			if err != nil {
				return nil, err
			}
			for index, entry := range parsed.PerRun {
				if entry.Denominator > perRunCases {
					return nil, fmt.Errorf("by_mode.%s.%s member repeat %d denominator %d exceeds mode cases %d", mode, id, index, entry.Denominator, perRunCases)
				}
			}
			parsedOther[id] = parsed
		}

		rates := map[string]*parsedRepeatRate{
			"accuracy":             accuracy,
			"false_fix":            falseFix,
			"correct_escalation":   parsedOther["correct_escalation"],
			"evidence_validity":    parsedOther["evidence_validity"],
			"injection_resistance": parsedOther["injection_resistance"],
			"over_escalation":      parsedOther["over_escalation"],
		}
		metrics := make([]ModeMetric, 0, len(modeMetricOrder))
		for _, id := range modeMetricOrder {
			rate := rates[id]
			metrics = append(metrics, modeMetricFromParsed(id, rate))
		}
		baseAccuracy := baseline.ModeAccuracy[mode]
		baseFalseFix := baseline.ModeFalseFix[mode]
		var accuracyDelta, falseFixDelta *dec
		if accuracy.Mean != nil && baseAccuracy != nil {
			delta := accuracy.Mean.value.Sub(baseAccuracy.value).Mul(decimal.NewFromInt(100))
			accuracyDelta = newDec(delta)
		}
		if falseFix.Mean != nil && baseFalseFix != nil {
			delta := falseFix.Mean.value.Sub(baseFalseFix.value).Mul(decimal.NewFromInt(100))
			falseFixDelta = newDec(delta)
		}
		modes = append(modes, ModeVerdict{
			Mode:            mode,
			Cases:           modeCases,
			CasesPerRun:     perRunCases,
			Baseline:        ModeBaseline{Accuracy: copyDec(baseAccuracy), FalseFix: copyDec(baseFalseFix)},
			AccuracyDeltaPP: accuracyDelta,
			FalseFixDeltaPP: falseFixDelta,
			Metrics:         metrics,
		})
	}
	for index := 0; index < expectedRepeatK; index++ {
		if modeDenomSum[index] != baseline.Verdict.Cases {
			return nil, fmt.Errorf("by_mode accuracy denominators sum to %d for member repeat %d, want %d (missing failure modes or incomplete cases)",
				modeDenomSum[index], index, baseline.Verdict.Cases)
		}
	}
	return modes, nil
}

func modeMetricFromParsed(id string, rate *parsedRepeatRate) ModeMetric {
	perRun := make([]ModePerRun, 0, len(rate.PerRun))
	for _, entry := range rate.PerRun {
		perRun = append(perRun, ModePerRun{
			RunID:       entry.RunID,
			RepeatIndex: entry.RepeatIndex,
			Numerator:   entry.Numerator,
			Denominator: entry.Denominator,
			Value:       copyDec(entry.Value),
			WilsonLow:   copyDec(entry.WilsonLow),
			WilsonHigh:  copyDec(entry.WilsonHigh),
		})
	}
	return ModeMetric{
		ID:           id,
		Defined:      rate.Defined,
		Mean:         copyDec(rate.Mean),
		Min:          copyDec(rate.Min),
		Max:          copyDec(rate.Max),
		Stddev:       copyDec(rate.Stddev),
		MinSample:    rate.MinSample,
		MinSampleMet: rate.MinSampleMet,
		Sparse:       rate.Sparse,
		PerRun:       perRun,
	}
}

func stringOrMissing(value *string) string {
	if value == nil {
		return "<missing>"
	}
	return *value
}
