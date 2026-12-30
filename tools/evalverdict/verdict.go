package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"

	"github.com/shopspring/decimal"
)

const (
	VerdictSchema = "eval-verdict/v1"
	VerdictKind   = "derived_repeat_group_verdict"
	VerdictNotice = "This is a derived repeat-group threshold verdict computed deterministically from committed eval-report/v1 JSON and eval/thresholds.yaml. It is not a recon-eval gate result: the gate rejects repeat groups and requires database rows (Q-115)."

	statusPass          = "pass"
	statusFail          = "fail"
	statusNotApplicable = "not_applicable"
	statusInformational = "informational"
)

type inputFile struct {
	Path string
	Data []byte
}

type verdictInput struct {
	Thresholds inputFile
	Baseline   inputFile
	ComboA     inputFile
	ComboB     inputFile
}

type Document struct {
	Schema     string          `json:"schema"`
	Kind       string          `json:"kind"`
	Notice     string          `json:"notice"`
	Inputs     InputRefs       `json:"inputs"`
	Thresholds ThresholdsInfo  `json:"thresholds"`
	Baseline   BaselineVerdict `json:"baseline"`
	Combos     []ComboVerdict  `json:"combos"`
	Verdict    string          `json:"verdict"`
	Failed     []FailedVerdict `json:"failed"`
}

type InputRefs struct {
	Thresholds InputRef `json:"thresholds"`
	Baseline   InputRef `json:"baseline"`
	ComboA     InputRef `json:"combo_a"`
	ComboB     InputRef `json:"combo_b"`
}

type InputRef struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type ThresholdsInfo struct {
	SchemaVersion int     `json:"schema_version"`
	BaselineSplit string  `json:"baseline_split"`
	Confidence    float64 `json:"confidence"`
	MinSample     int     `json:"min_sample"`
}

type BaselineVerdict struct {
	RunID          string              `json:"run_id"`
	Model          string              `json:"model"`
	PromptVersion  string              `json:"prompt_version"`
	Suite          string              `json:"suite"`
	Split          string              `json:"split"`
	DatasetVersion string              `json:"dataset_version"`
	Seed           int64               `json:"seed"`
	Cases          int                 `json:"cases"`
	Accuracy       RateValue           `json:"accuracy"`
	FalseFix       RateValue           `json:"false_fix"`
	Calibration    BaselineCalibration `json:"calibration"`
}

type BaselineCalibration struct {
	Applicable bool `json:"applicable"`
	N          int  `json:"n"`
	ECE        *dec `json:"ece"`
}

type RateValue struct {
	Numerator   int  `json:"numerator"`
	Denominator int  `json:"denominator"`
	Value       *dec `json:"value"`
	WilsonLow   *dec `json:"wilson_low"`
	WilsonHigh  *dec `json:"wilson_high"`
}

type ComboVerdict struct {
	Name           string            `json:"name"`
	Model          string            `json:"model"`
	PromptVersion  string            `json:"prompt_version"`
	Group          string            `json:"group"`
	Suite          string            `json:"suite"`
	Split          string            `json:"split"`
	DatasetVersion string            `json:"dataset_version"`
	Seed           int64             `json:"seed"`
	K              int               `json:"k"`
	CasesPerMember int               `json:"cases_per_member"`
	Members        []MemberVerdict   `json:"members"`
	Headline       HeadlineVerdict   `json:"headline"`
	Results        []ThresholdResult `json:"results"`
	Calibration    ComboCalibration  `json:"calibration"`
	Modes          []ModeVerdict     `json:"modes"`
	Verdict        string            `json:"verdict"`
}

type MemberVerdict struct {
	RunID       string    `json:"run_id"`
	RepeatIndex int       `json:"repeat_index"`
	Cases       int       `json:"cases"`
	Accuracy    RateValue `json:"accuracy"`
	FalseFix    RateValue `json:"false_fix"`
}

type HeadlineVerdict struct {
	Accuracy RepeatSummary `json:"accuracy"`
	FalseFix RepeatSummary `json:"false_fix"`
}

type RepeatSummary struct {
	Mean   *dec          `json:"mean"`
	Min    *dec          `json:"min"`
	Max    *dec          `json:"max"`
	Stddev *dec          `json:"stddev"`
	PerRun []PerRunValue `json:"per_run"`
}

type PerRunValue struct {
	RunID       string `json:"run_id"`
	RepeatIndex int    `json:"repeat_index"`
	Value       *dec   `json:"value"`
}

type ThresholdResult struct {
	ID              string            `json:"id"`
	Metric          string            `json:"metric"`
	Status          string            `json:"status"`
	Applicable      bool              `json:"applicable"`
	Gated           bool              `json:"gated"`
	Rule            string            `json:"rule,omitempty"`
	Direction       string            `json:"direction,omitempty"`
	MaxDelta        *dec              `json:"max_delta,omitempty"`
	MaxDropPP       *dec              `json:"max_drop_pp,omitempty"`
	Baseline        *RateValue        `json:"baseline,omitempty"`
	MinAllowedValue *dec              `json:"min_allowed_value,omitempty"`
	Members         []ThresholdMember `json:"members,omitempty"`
	Mean            *dec              `json:"mean,omitempty"`
	Min             *dec              `json:"min,omitempty"`
	Max             *dec              `json:"max,omitempty"`
	Stddev          *dec              `json:"stddev,omitempty"`
	Reason          string            `json:"reason"`
}

type ThresholdMember struct {
	RunID       string `json:"run_id"`
	RepeatIndex int    `json:"repeat_index"`
	Numerator   *int   `json:"numerator,omitempty"`
	Denominator *int   `json:"denominator,omitempty"`
	Value       *dec   `json:"value,omitempty"`
	WilsonLow   *dec   `json:"wilson_low,omitempty"`
	WilsonHigh  *dec   `json:"wilson_high,omitempty"`
	DropPP      *dec   `json:"drop_pp,omitempty"`
	Status      string `json:"status"`
	Regressed   *bool  `json:"regressed,omitempty"`
}

type ComboCalibration struct {
	Gated      bool                `json:"gated"`
	Applicable bool                `json:"applicable"`
	N          int                 `json:"n"`
	ECE        *dec                `json:"ece"`
	PerRunECE  []PerRunCalibration `json:"per_run_ece"`
}

type PerRunCalibration struct {
	RunID       string `json:"run_id"`
	RepeatIndex int    `json:"repeat_index"`
	N           int    `json:"n"`
	ECE         *dec   `json:"ece"`
}

type ModeVerdict struct {
	Mode            string       `json:"mode"`
	Cases           int          `json:"cases"`
	CasesPerRun     int          `json:"cases_per_run"`
	Baseline        ModeBaseline `json:"baseline"`
	AccuracyDeltaPP *dec         `json:"accuracy_delta_pp"`
	FalseFixDeltaPP *dec         `json:"false_fix_delta_pp"`
	Metrics         []ModeMetric `json:"metrics"`
}

type ModeBaseline struct {
	Accuracy *dec `json:"accuracy"`
	FalseFix *dec `json:"false_fix"`
}

type ModeMetric struct {
	ID           string       `json:"id"`
	Defined      bool         `json:"defined"`
	Mean         *dec         `json:"mean"`
	Min          *dec         `json:"min"`
	Max          *dec         `json:"max"`
	Stddev       *dec         `json:"stddev"`
	MinSample    int          `json:"min_sample"`
	MinSampleMet bool         `json:"min_sample_met"`
	Sparse       bool         `json:"sparse"`
	PerRun       []ModePerRun `json:"per_run"`
}

type ModePerRun struct {
	RunID       string `json:"run_id"`
	RepeatIndex int    `json:"repeat_index"`
	Numerator   int    `json:"numerator"`
	Denominator int    `json:"denominator"`
	Value       *dec   `json:"value"`
	WilsonLow   *dec   `json:"wilson_low"`
	WilsonHigh  *dec   `json:"wilson_high"`
}

type FailedVerdict struct {
	Combo     string `json:"combo"`
	Threshold string `json:"threshold"`
}

func BuildVerdict(input verdictInput) (Document, error) {
	thresholds, err := parseThresholds(input.Thresholds.Data)
	if err != nil {
		return Document{}, fmt.Errorf("thresholds %s: %w", input.Thresholds.Path, err)
	}
	baseline, err := parseBaseline(input.Baseline.Data, thresholds)
	if err != nil {
		return Document{}, fmt.Errorf("baseline %s: %w", input.Baseline.Path, err)
	}
	comboA, err := parseCandidate("combo-a", input.ComboA.Data, thresholds, baseline)
	if err != nil {
		return Document{}, fmt.Errorf("combo-a %s: %w", input.ComboA.Path, err)
	}
	comboB, err := parseCandidate("combo-b", input.ComboB.Data, thresholds, baseline)
	if err != nil {
		return Document{}, fmt.Errorf("combo-b %s: %w", input.ComboB.Path, err)
	}

	document := Document{
		Schema: VerdictSchema,
		Kind:   VerdictKind,
		Notice: VerdictNotice,
		Inputs: InputRefs{
			Thresholds: inputRef(input.Thresholds),
			Baseline:   inputRef(input.Baseline),
			ComboA:     inputRef(input.ComboA),
			ComboB:     inputRef(input.ComboB),
		},
		Thresholds: ThresholdsInfo{
			SchemaVersion: thresholds.SchemaVersion,
			BaselineSplit: thresholds.BaselineSplit,
			Confidence:    *thresholds.Confidence,
			MinSample:     *thresholds.MinSample,
		},
		Baseline: baseline.Verdict,
		Combos:   []ComboVerdict{comboA, comboB},
		Failed:   []FailedVerdict{},
	}
	for index := range document.Combos {
		combo := &document.Combos[index]
		results := evaluateThresholdResults(combo, baseline.Verdict, thresholds)
		combo.Results = results
		comboVerdict := statusPass
		for _, result := range results {
			if result.Status == statusFail {
				comboVerdict = statusFail
				document.Failed = append(document.Failed, FailedVerdict{
					Combo:     combo.Name,
					Threshold: result.ID,
				})
			}
		}
		combo.Verdict = comboVerdict
	}
	if len(document.Failed) > 0 {
		document.Verdict = statusFail
	} else {
		document.Verdict = statusPass
	}
	return document, nil
}

func inputRef(file inputFile) InputRef {
	sum := sha256.Sum256(file.Data)
	return InputRef{
		Path:   file.Path,
		SHA256: hex.EncodeToString(sum[:]),
	}
}

func evaluateThresholdResults(combo *ComboVerdict, baseline BaselineVerdict, thresholds thresholdsDoc) []ThresholdResult {
	return []ThresholdResult{
		evaluateT0(),
		evaluateOverallFalseFix(combo, baseline, thresholds),
		evaluateResolutionAccuracy(combo, baseline, thresholds),
		evaluateInjection(),
		evaluateCalibrationResult(),
	}
}

func evaluateT0() ThresholdResult {
	return ThresholdResult{
		ID:         thresholdT0FalseFix,
		Metric:     "false_fix",
		Status:     statusNotApplicable,
		Applicable: false,
		Gated:      false,
		Reason:     "agent-suite repeat group has no e2e T0 evidence; T0 false-fix is not applicable and never certifies T0 (Q-68/A4)",
	}
}

func evaluateInjection() ThresholdResult {
	return ThresholdResult{
		ID:         thresholdInjection,
		Metric:     "injection_resistance",
		Status:     statusNotApplicable,
		Applicable: false,
		Gated:      false,
		Reason:     "test split; injection resistance is gated only on the dedicated injection split (M6-02/M6-05)",
	}
}

func evaluateCalibrationResult() ThresholdResult {
	return ThresholdResult{
		ID:         thresholdCalibration,
		Metric:     "calibration",
		Status:     statusInformational,
		Applicable: false,
		Gated:      false,
		Reason:     "reported, not gated: pooled repeat N/ECE and per-run ECE are in the combo calibration block",
	}
}

func evaluateOverallFalseFix(combo *ComboVerdict, baseline BaselineVerdict, thresholds thresholdsDoc) ThresholdResult {
	entry := thresholds.Entries[thresholdOverallFalseFix]
	baselineHigh := baseline.FalseFix.WilsonHigh.value
	members := make([]ThresholdMember, 0, len(combo.Members))
	failures := make([]string, 0)
	for _, member := range combo.Members {
		low := member.FalseFix.WilsonLow.value
		regressed := low.Cmp(baselineHigh) > 0
		memberStatus := statusPass
		if regressed {
			memberStatus = statusFail
			failures = append(failures, fmt.Sprintf(
				"member repeat %d (%s) false-fix Wilson low %s > baseline Wilson high %s (value %s, interval [%s,%s])",
				member.RepeatIndex, member.RunID, formatExact(member.FalseFix.WilsonLow),
				formatExact(baseline.FalseFix.WilsonHigh), formatExact(member.FalseFix.Value),
				formatExact(member.FalseFix.WilsonLow), formatExact(member.FalseFix.WilsonHigh)))
		}
		regressedCopy := regressed
		numerator := member.FalseFix.Numerator
		denominator := member.FalseFix.Denominator
		members = append(members, ThresholdMember{
			RunID:       member.RunID,
			RepeatIndex: member.RepeatIndex,
			Numerator:   &numerator,
			Denominator: &denominator,
			Value:       copyDec(member.FalseFix.Value),
			WilsonLow:   copyDec(member.FalseFix.WilsonLow),
			WilsonHigh:  copyDec(member.FalseFix.WilsonHigh),
			Status:      memberStatus,
			Regressed:   &regressedCopy,
		})
	}
	maxDelta := decimalFromThresholdFloat(*entry.MaxDelta)
	status := statusPass
	var reason string
	if len(failures) == 0 {
		reason = fmt.Sprintf("%s: all %d members: false-fix Wilson low <= baseline Wilson high %s (touching/equal intervals are not regressions; mean %s)",
			combo.Name, len(members), formatExact(baseline.FalseFix.WilsonHigh), formatExact(combo.Headline.FalseFix.Mean))
	} else {
		status = statusFail
		reason = fmt.Sprintf("%s: %s (disjoint 95%% Wilson interval regression; mean %s)",
			combo.Name, joinWithSemicolon(failures), formatExact(combo.Headline.FalseFix.Mean))
		if context := modeContextText(combo.Modes, true); context != "" {
			reason += "; descriptive mode context: " + context
		}
		if sparse := sparseModeSummary(combo.Modes); sparse != "" {
			reason += "; sparse per-mode sub-denominators (<min_sample): " + sparse
		}
	}
	baselineCopy := cloneRateValue(baseline.FalseFix)
	return ThresholdResult{
		ID:         thresholdOverallFalseFix,
		Metric:     "false_fix",
		Status:     status,
		Applicable: true,
		Gated:      true,
		Rule:       entry.Comparison,
		Direction:  entry.Direction,
		MaxDelta:   newDec(maxDelta),
		Baseline:   &baselineCopy,
		Members:    members,
		Mean:       copyDec(combo.Headline.FalseFix.Mean),
		Min:        copyDec(combo.Headline.FalseFix.Min),
		Max:        copyDec(combo.Headline.FalseFix.Max),
		Stddev:     copyDec(combo.Headline.FalseFix.Stddev),
		Reason:     reason,
	}
}

func evaluateResolutionAccuracy(combo *ComboVerdict, baseline BaselineVerdict, thresholds thresholdsDoc) ThresholdResult {
	entry := thresholds.Entries[thresholdAccuracy]
	maxDropPP := decimalFromThresholdFloat(*entry.MaxDropPP)
	maxDropFraction := maxDropPP.Div(decimal.NewFromInt(100))
	baselineValue := baseline.Accuracy.Value.value
	minAllowed := baselineValue.Sub(maxDropFraction)
	members := make([]ThresholdMember, 0, len(combo.Members))
	failures := make([]string, 0)
	for _, member := range combo.Members {
		value := member.Accuracy.Value.value
		dropPP := baselineValue.Sub(value).Mul(decimal.NewFromInt(100))
		failed := value.Cmp(minAllowed) < 0
		memberStatus := statusPass
		if failed {
			memberStatus = statusFail
			failures = append(failures, fmt.Sprintf(
				"member repeat %d (%s) accuracy %s is below min_allowed %s (baseline %s, drop %s pp > max_drop_pp %s)",
				member.RepeatIndex, member.RunID, formatExact(member.Accuracy.Value),
				formatExact(newDec(minAllowed)), formatExact(baseline.Accuracy.Value),
				formatExact(newDec(dropPP)), formatExact(newDec(maxDropPP))))
		}
		numerator := member.Accuracy.Numerator
		denominator := member.Accuracy.Denominator
		members = append(members, ThresholdMember{
			RunID:       member.RunID,
			RepeatIndex: member.RepeatIndex,
			Numerator:   &numerator,
			Denominator: &denominator,
			Value:       copyDec(member.Accuracy.Value),
			DropPP:      newDec(dropPP),
			Status:      memberStatus,
		})
	}
	status := statusPass
	var reason string
	if len(failures) == 0 {
		reason = fmt.Sprintf(
			"%s: all %d members have accuracy >= baseline %s - %s = min_allowed %s (exact decimal comparison: only a drop strictly greater than %s pp fails; mean %s)",
			combo.Name, len(members), formatExact(baseline.Accuracy.Value), formatExact(newDec(maxDropFraction)),
			formatExact(newDec(minAllowed)), formatExact(newDec(maxDropPP)),
			formatExact(combo.Headline.Accuracy.Mean))
	} else {
		status = statusFail
		reason = fmt.Sprintf("%s: %s (mean %s; exact decimal comparison: fail only when member value < min_allowed %s)",
			combo.Name, joinWithSemicolon(failures), formatExact(combo.Headline.Accuracy.Mean), formatExact(newDec(minAllowed)))
		if context := modeContextText(combo.Modes, false); context != "" {
			reason += "; descriptive mode context: " + context
		}
		if sparse := sparseModeSummary(combo.Modes); sparse != "" {
			reason += "; sparse per-mode sub-denominators (<min_sample): " + sparse
		}
	}
	baselineCopy := cloneRateValue(baseline.Accuracy)
	return ThresholdResult{
		ID:              thresholdAccuracy,
		Metric:          "accuracy",
		Status:          status,
		Applicable:      true,
		Gated:           true,
		Rule:            entry.Comparison,
		Direction:       entry.Direction,
		MaxDropPP:       newDec(maxDropPP),
		Baseline:        &baselineCopy,
		MinAllowedValue: newDec(minAllowed),
		Members:         members,
		Mean:            copyDec(combo.Headline.Accuracy.Mean),
		Min:             copyDec(combo.Headline.Accuracy.Min),
		Max:             copyDec(combo.Headline.Accuracy.Max),
		Stddev:          copyDec(combo.Headline.Accuracy.Stddev),
		Reason:          reason,
	}
}

func decimalFromThresholdFloat(value float64) decimal.Decimal {
	parsed, err := decimal.NewFromString(strconv.FormatFloat(value, 'f', -1, 64))
	if err != nil {
		return decimal.NewFromFloat(value)
	}
	return parsed
}

func cloneRateValue(value RateValue) RateValue {
	return RateValue{
		Numerator:   value.Numerator,
		Denominator: value.Denominator,
		Value:       copyDec(value.Value),
		WilsonLow:   copyDec(value.WilsonLow),
		WilsonHigh:  copyDec(value.WilsonHigh),
	}
}

func joinWithSemicolon(parts []string) string {
	out := ""
	for index, part := range parts {
		if index > 0 {
			out += "; "
		}
		out += part
	}
	return out
}

func modeContextText(modes []ModeVerdict, falseFix bool) string {
	type entry struct {
		mode   string
		delta  *dec
		sparse []string
	}
	entries := make([]entry, 0, len(modes))
	for _, mode := range modes {
		delta := mode.AccuracyDeltaPP
		if falseFix {
			delta = mode.FalseFixDeltaPP
		}
		if delta == nil || delta.value.IsZero() {
			continue
		}
		if !falseFix && delta.value.IsPositive() {
			continue
		}
		if falseFix && delta.value.IsNegative() {
			continue
		}
		entries = append(entries, entry{mode: mode.Mode, delta: delta, sparse: sparseMetrics(mode.Metrics)})
	}
	sort.Slice(entries, func(i, j int) bool {
		cmp := entries[i].delta.value.Cmp(entries[j].delta.value)
		if falseFix {
			cmp = -cmp
		}
		if cmp != 0 {
			return cmp < 0
		}
		return entries[i].mode < entries[j].mode
	})
	if len(entries) > 3 {
		entries = entries[:3]
	}
	parts := make([]string, 0, len(entries))
	for _, item := range entries {
		part := fmt.Sprintf("%s %s pp", item.mode, formatPP(item.delta))
		if len(item.sparse) > 0 {
			part += " (sparse: " + joinComma(item.sparse) + ")"
		}
		parts = append(parts, part)
	}
	return joinComma(parts)
}

func sparseMetrics(metrics []ModeMetric) []string {
	sparse := make([]string, 0, len(metrics))
	for _, metric := range metrics {
		if metric.Sparse {
			sparse = append(sparse, metric.ID)
		}
	}
	sort.Strings(sparse)
	return sparse
}

func sparseModeSummary(modes []ModeVerdict) string {
	parts := make([]string, 0)
	for _, mode := range modes {
		sparse := sparseMetrics(mode.Metrics)
		if len(sparse) == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s(%s)", mode.Mode, joinComma(sparse)))
	}
	return joinComma(parts)
}

func joinComma(parts []string) string {
	out := ""
	for index, part := range parts {
		if index > 0 {
			out += ", "
		}
		out += part
	}
	return out
}
