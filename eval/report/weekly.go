package report

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
	"github.com/TamasGorgics/recon-agent/internal/clock"
)

// WeeklySchema is the weekly report schema version. It is separate from
// eval-report/v1 so the single-run report bytes stay untouched.
const WeeklySchema = "eval-weekly/v1"

const (
	// WeeklyWindowDays is the length of each compared window.
	WeeklyWindowDays = 7
	// WeeklyTrendDays is the number of daily cost rows: both windows.
	WeeklyTrendDays = 2 * WeeklyWindowDays
	// WeeklyTopFailureModes is the number of failure mode rows before the
	// remaining modes are summed into one "other" row.
	WeeklyTopFailureModes = 10
)

// WeeklyOptions controls weekly report construction. End must be a UTC
// midnight; the caller supplies the injected clock separately for
// generated_at.
type WeeklyOptions struct {
	End time.Time
	// EndDefaulted records that the end date was defaulted rather than
	// supplied explicitly. It changes only the printed window label
	// ("week to date" instead of "week ending YYYY-MM-DD").
	EndDefaulted bool
}

// RunWithCases is one candidate eval run plus every case result loaded for it.
// A run with no case rows is valid and is disclosed as cost unknown.
type RunWithCases struct {
	Run   RunRow
	Cases []CaseRow
}

// WeeklySource is the narrow read interface used by weekly aggregation. It is
// deliberately separate from Source so existing single-run fakes and goldens do
// not change.
type WeeklySource interface {
	LoadRunsInRange(ctx context.Context, start, end time.Time) ([]RunWithCases, error)
}

// WeeklyWindow is the exact half-open comparison window. Every bound is UTC
// midnight: current [CurrentStart, CurrentEnd), previous [PreviousStart,
// PreviousEnd).
type WeeklyWindow struct {
	CurrentStart  time.Time
	CurrentEnd    time.Time
	PreviousStart time.Time
	PreviousEnd   time.Time
}

// WeeklyRate is one rate numerator and denominator. Value is null when the
// denominator is zero; callers render n/a rather than 0%.
type WeeklyRate struct {
	Numerator   int
	Denominator int
	Value       *float64
}

// WeeklyLatency reports nearest-rank p50/p95 wall-clock latency in whole
// milliseconds. Zero observations leave both percentiles null.
type WeeklyLatency struct {
	Observations int
	P50MS        *int64
	P95MS        *int64
}

// WeeklySteps reports the mean tool-call steps per case. Mean is null when
// there are no cases and is rounded to two decimal places otherwise.
type WeeklySteps struct {
	Cases int
	Total int
	Mean  *decimal.Decimal
}

// WeeklyMetrics is one window's headline metrics. CostUSD is a decimal sum; it
// is zero for an empty window. CostUnknownRuns counts included runs with no
// case rows, which are never reported as a measured USD 0.00.
type WeeklyMetrics struct {
	Runs            int
	Cases           int
	Accuracy        WeeklyRate
	FalseFix        WeeklyRate
	Escalation      WeeklyRate
	CostUSD         decimal.Decimal
	CostUnknownRuns int
	Latency         WeeklyLatency
	Steps           WeeklySteps
}

// WeeklyClassifiedDelta is one rate comparison. Classification reuses the
// compare/v1 labels; LowSample means one side has fewer than DefaultMinSample
// cases and the row is informational, never a regression.
type WeeklyClassifiedDelta struct {
	DeltaPP        *float64
	Classification string
	LowSample      bool
	CurrentN       int
	PreviousN      int
}

// WeeklyHeadline carries the deltas between the two windows. Rates are the
// only classified rows; counts, cost, latency and steps are numeric deltas.
type WeeklyHeadline struct {
	RunsDelta    int
	CasesDelta   int
	Accuracy     WeeklyClassifiedDelta
	FalseFix     WeeklyClassifiedDelta
	Escalation   WeeklyClassifiedDelta
	CostDeltaUSD decimal.Decimal
	P50DeltaMS   *int64
	P95DeltaMS   *int64
	StepsDelta   *decimal.Decimal
}

// WeeklyDaily is one UTC day of the 14-day cost trend. Days without runs are
// emitted as zero rows rather than omitted.
type WeeklyDaily struct {
	Day             time.Time
	Runs            int
	Cases           int
	CostUSD         decimal.Decimal
	CostUnknownRuns int
}

// WeeklySliceMetrics is one suite/split window's counts and rates.
type WeeklySliceMetrics struct {
	Runs     int
	Cases    int
	Accuracy *float64
	FalseFix *float64
}

// WeeklySuiteSplit is one suite/split cohort present in either window.
type WeeklySuiteSplit struct {
	Suite    string
	Split    dataset.Split
	Current  WeeklySliceMetrics
	Previous WeeklySliceMetrics
}

// WeeklyModelMetrics is one model/prompt window's cases, cost and accuracy.
type WeeklyModelMetrics struct {
	Cases           int
	CostUSD         decimal.Decimal
	CostUnknownRuns int
	Accuracy        *float64
}

// WeeklyModelPrompt is one model/prompt cohort present in either window.
type WeeklyModelPrompt struct {
	Model         string
	PromptVersion string
	Current       WeeklyModelMetrics
	Previous      WeeklyModelMetrics
	CostDeltaUSD  decimal.Decimal
}

// WeeklyFailureMode is one failed-case mode row. SharePercent is the share of
// the current window's failed cases with one decimal place.
type WeeklyFailureMode struct {
	Mode         string
	Current      int
	SharePercent decimal.Decimal
	Previous     int
	Delta        int
}

// WeeklyReport is the eval-weekly/v1 model. Markdown, HTML and PDF render from
// this single model so their numbers cannot drift.
type WeeklyReport struct {
	Schema        string
	GeneratedAt   time.Time
	EndDefaulted  bool
	Window        WeeklyWindow
	Current       WeeklyMetrics
	Previous      WeeklyMetrics
	Headline      WeeklyHeadline
	Daily         []WeeklyDaily
	BySuiteSplit  []WeeklySuiteSplit
	ByModelPrompt []WeeklyModelPrompt
	FailureModes  []WeeklyFailureMode
	FailureOther  *WeeklyFailureMode
	Warnings      []string
	// ExcludedIncomplete and ExcludedRepeat count in-window candidates kept
	// out of the metrics but reported in warnings.
	ExcludedIncomplete int
	ExcludedRepeat     int
}

// BuildWeekly partitions candidate runs into the current and previous
// half-open windows, applies the completed non-repeat cohort, and aggregates
// the eval-weekly/v1 model. The clock supplies generated_at; it is never read
// from the wall clock here.
func BuildWeekly(runs []RunWithCases, opts WeeklyOptions, clk clock.Clock) (WeeklyReport, error) {
	end, err := validateWeeklyEnd(opts.End)
	if err != nil {
		return WeeklyReport{}, err
	}
	if clk == nil {
		clk = clock.Real{}
	}
	window := WeeklyWindow{
		CurrentStart:  end.AddDate(0, 0, -WeeklyWindowDays),
		CurrentEnd:    end,
		PreviousStart: end.AddDate(0, 0, -WeeklyTrendDays),
		PreviousEnd:   end.AddDate(0, 0, -WeeklyWindowDays),
	}

	builder := newWeeklyBuilder(window)
	seen := make(map[string]struct{}, len(runs))
	for index, candidate := range runs {
		if err := validateWeeklyRun(candidate, index); err != nil {
			return WeeklyReport{}, err
		}
		if _, duplicate := seen[candidate.Run.ID]; duplicate {
			return WeeklyReport{}, fmt.Errorf("eval/report: weekly run %s is duplicated",
				candidate.Run.ID)
		}
		seen[candidate.Run.ID] = struct{}{}
		if err := builder.addCandidate(candidate); err != nil {
			return WeeklyReport{}, err
		}
	}

	report := WeeklyReport{
		Schema:             WeeklySchema,
		GeneratedAt:        clk.Now().UTC(),
		EndDefaulted:       opts.EndDefaulted,
		Window:             window,
		Current:            builder.current.metrics(),
		Previous:           builder.previous.metrics(),
		Daily:              builder.dailyRows(),
		BySuiteSplit:       builder.suiteRows(),
		ByModelPrompt:      builder.modelRows(),
		ExcludedIncomplete: builder.excludedIncomplete,
		ExcludedRepeat:     builder.excludedRepeat,
	}
	report.Headline = weeklyHeadline(report.Current, report.Previous)
	report.FailureModes, report.FailureOther = weeklyFailureModes(
		builder.currentFailures, builder.previousFailures)
	report.Warnings = weeklyWarnings(report)
	return report, nil
}

func validateWeeklyEnd(end time.Time) (time.Time, error) {
	if end.IsZero() {
		return time.Time{}, errors.New("eval/report: weekly end is required")
	}
	if end.Location() != time.UTC {
		return time.Time{}, fmt.Errorf("eval/report: weekly end %s must be UTC", end)
	}
	if end.Hour() != 0 || end.Minute() != 0 || end.Second() != 0 || end.Nanosecond() != 0 {
		return time.Time{}, fmt.Errorf(
			"eval/report: weekly end %s must be a UTC midnight", end.Format(time.RFC3339))
	}
	return end, nil
}

func validateWeeklyRun(candidate RunWithCases, index int) error {
	if strings.TrimSpace(candidate.Run.ID) == "" {
		return fmt.Errorf("eval/report: weekly run %d has an empty id", index)
	}
	if !candidate.Run.Split.Valid() {
		return fmt.Errorf("eval/report: weekly run %s has unknown split %q",
			candidate.Run.ID, candidate.Run.Split)
	}
	return nil
}

type weeklyAggregate struct {
	runs            int
	cases           int
	correct         int
	falseFix        int
	escalated       int
	cost            decimal.Decimal
	costUnknownRuns int
	latencies       []int
	steps           int
}

func newWeeklyAggregate() weeklyAggregate {
	return weeklyAggregate{cost: decimal.Zero, latencies: make([]int, 0, 64)}
}

func (aggregate weeklyAggregate) metrics() WeeklyMetrics {
	return WeeklyMetrics{
		Runs:            aggregate.runs,
		Cases:           aggregate.cases,
		Accuracy:        weeklyRate(aggregate.correct, aggregate.cases),
		FalseFix:        weeklyRate(aggregate.falseFix, aggregate.cases),
		Escalation:      weeklyRate(aggregate.escalated, aggregate.cases),
		CostUSD:         aggregate.cost,
		CostUnknownRuns: aggregate.costUnknownRuns,
		Latency:         weeklyLatency(aggregate.latencies),
		Steps:           weeklySteps(aggregate.steps, aggregate.cases),
	}
}

func weeklyRate(numerator, denominator int) WeeklyRate {
	rate := WeeklyRate{Numerator: numerator, Denominator: denominator}
	if denominator <= 0 {
		return rate
	}
	value := canonicalFloat(float64(numerator) / float64(denominator))
	rate.Value = &value
	return rate
}

func weeklyLatency(latencies []int) WeeklyLatency {
	view := WeeklyLatency{Observations: len(latencies)}
	if len(latencies) == 0 {
		return view
	}
	sorted := append([]int(nil), latencies...)
	sort.Ints(sorted)
	p50 := weeklyNearestRank(sorted, 50)
	p95 := weeklyNearestRank(sorted, 95)
	view.P50MS = &p50
	view.P95MS = &p95
	return view
}

// weeklyNearestRank uses ceil(p*n) without interpolation, matching the eval
// score's nearest-rank convention.
func weeklyNearestRank(sorted []int, percentile int) int64 {
	rank := (percentile*len(sorted) + 99) / 100
	if rank < 1 {
		rank = 1
	}
	return int64(sorted[rank-1])
}

func weeklySteps(total, cases int) WeeklySteps {
	view := WeeklySteps{Cases: cases, Total: total}
	if cases <= 0 {
		return view
	}
	mean := decimal.NewFromInt(int64(total)).Div(decimal.NewFromInt(int64(cases))).Round(2)
	view.Mean = &mean
	return view
}

type weeklySuiteKey struct {
	suite string
	split dataset.Split
}

type weeklyModelKey struct {
	model  string
	prompt string
}

type weeklyDailyAccumulator struct {
	runs            int
	cases           int
	cost            decimal.Decimal
	costUnknownRuns int
}

type weeklyBuilder struct {
	window             WeeklyWindow
	current            weeklyAggregate
	previous           weeklyAggregate
	daily              map[time.Time]*weeklyDailyAccumulator
	suites             map[weeklySuiteKey]*weeklySuiteSplitAccumulator
	models             map[weeklyModelKey]*weeklyModelAccumulator
	currentFailures    map[string]int
	previousFailures   map[string]int
	excludedIncomplete int
	excludedRepeat     int
}

type weeklySuiteSplitAccumulator struct {
	current  weeklySliceAccumulator
	previous weeklySliceAccumulator
}

type weeklySliceAccumulator struct {
	runs     int
	cases    int
	correct  int
	falseFix int
}

type weeklyModelAccumulator struct {
	current  weeklyModelSliceAccumulator
	previous weeklyModelSliceAccumulator
}

type weeklyModelSliceAccumulator struct {
	cases           int
	correct         int
	cost            decimal.Decimal
	costUnknownRuns int
}

func newWeeklyBuilder(window WeeklyWindow) *weeklyBuilder {
	builder := &weeklyBuilder{
		window:           window,
		current:          newWeeklyAggregate(),
		previous:         newWeeklyAggregate(),
		daily:            make(map[time.Time]*weeklyDailyAccumulator, WeeklyTrendDays),
		suites:           make(map[weeklySuiteKey]*weeklySuiteSplitAccumulator),
		models:           make(map[weeklyModelKey]*weeklyModelAccumulator),
		currentFailures:  make(map[string]int),
		previousFailures: make(map[string]int),
	}
	for day := 0; day < WeeklyTrendDays; day++ {
		builder.daily[window.PreviousStart.AddDate(0, 0, day)] = &weeklyDailyAccumulator{
			cost: decimal.Zero,
		}
	}
	return builder
}

func (builder *weeklyBuilder) addCandidate(candidate RunWithCases) error {
	started := candidate.Run.StartedAt
	if started.Before(builder.window.PreviousStart) || !started.Before(builder.window.CurrentEnd) {
		return nil
	}
	if candidate.Run.EndedAt == nil {
		builder.excludedIncomplete++
	}
	if candidate.Run.RepeatGroup != "" {
		builder.excludedRepeat++
	}
	if candidate.Run.EndedAt == nil || candidate.Run.RepeatGroup != "" {
		return nil
	}

	isCurrent := !started.Before(builder.window.CurrentStart)
	daily := builder.daily[weeklyUTCDay(started)]
	if daily == nil {
		return fmt.Errorf(
			"eval/report: weekly run %s started outside the trend days", candidate.Run.ID)
	}
	aggregate := &builder.previous
	failureCounts := builder.previousFailures
	suiteAccumulator := builder.suiteAccumulator(candidate.Run)
	modelAccumulator := builder.modelAccumulator(candidate.Run)
	sliceMetrics := &suiteAccumulator.previous
	modelMetrics := &modelAccumulator.previous
	if isCurrent {
		aggregate = &builder.current
		failureCounts = builder.currentFailures
		sliceMetrics = &suiteAccumulator.current
		modelMetrics = &modelAccumulator.current
	}

	aggregate.runs++
	daily.runs++
	sliceMetrics.runs++

	for _, row := range candidate.Cases {
		if row.RunID != candidate.Run.ID {
			return fmt.Errorf("eval/report: weekly run %s case %s has run id %q",
				candidate.Run.ID, row.ScenarioID, row.RunID)
		}
		cost, err := weeklyCost(row)
		if err != nil {
			return err
		}
		aggregate.cases++
		aggregate.cost = aggregate.cost.Add(cost)
		aggregate.steps += row.Steps
		if row.Correct {
			aggregate.correct++
		}
		if row.FalseFix {
			aggregate.falseFix++
		}
		if row.Escalated {
			aggregate.escalated++
		}
		if !row.Correct {
			failureCounts[row.FailureMode]++
		}
		aggregate.latencies = append(aggregate.latencies, row.LatencyMS)

		daily.cases++
		daily.cost = daily.cost.Add(cost)
		sliceMetrics.cases++
		if row.Correct {
			sliceMetrics.correct++
		}
		if row.FalseFix {
			sliceMetrics.falseFix++
		}
		modelMetrics.cases++
		modelMetrics.cost = modelMetrics.cost.Add(cost)
		if row.Correct {
			modelMetrics.correct++
		}
	}

	if len(candidate.Cases) == 0 {
		aggregate.costUnknownRuns++
		daily.costUnknownRuns++
		modelMetrics.costUnknownRuns++
	}
	return nil
}

func weeklyCost(row CaseRow) (decimal.Decimal, error) {
	cost, err := decimal.NewFromString(strings.TrimSpace(row.CostUSD))
	if err != nil {
		return decimal.Zero, fmt.Errorf("eval/report: weekly run %s case %s cost %q: %w",
			row.RunID, row.ScenarioID, row.CostUSD, err)
	}
	if cost.IsNegative() {
		return decimal.Zero, fmt.Errorf(
			"eval/report: weekly run %s case %s cost %q is negative",
			row.RunID, row.ScenarioID, row.CostUSD)
	}
	return cost, nil
}

func weeklyUTCDay(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func (builder *weeklyBuilder) suiteAccumulator(run RunRow) *weeklySuiteSplitAccumulator {
	key := weeklySuiteKey{suite: run.Suite, split: run.Split}
	accumulator, ok := builder.suites[key]
	if !ok {
		accumulator = &weeklySuiteSplitAccumulator{}
		builder.suites[key] = accumulator
	}
	return accumulator
}

func (builder *weeklyBuilder) modelAccumulator(run RunRow) *weeklyModelAccumulator {
	key := weeklyModelKey{model: run.Model, prompt: run.PromptVersion}
	accumulator, ok := builder.models[key]
	if !ok {
		accumulator = &weeklyModelAccumulator{
			current:  weeklyModelSliceAccumulator{cost: decimal.Zero},
			previous: weeklyModelSliceAccumulator{cost: decimal.Zero},
		}
		builder.models[key] = accumulator
	}
	return accumulator
}

func (builder *weeklyBuilder) dailyRows() []WeeklyDaily {
	rows := make([]WeeklyDaily, 0, WeeklyTrendDays)
	for offset := 0; offset < WeeklyTrendDays; offset++ {
		day := builder.window.PreviousStart.AddDate(0, 0, offset)
		accumulator := builder.daily[day]
		row := WeeklyDaily{Day: day, CostUSD: decimal.Zero}
		if accumulator != nil {
			row.Runs = accumulator.runs
			row.Cases = accumulator.cases
			row.CostUSD = accumulator.cost
			row.CostUnknownRuns = accumulator.costUnknownRuns
		}
		rows = append(rows, row)
	}
	return rows
}

func (builder *weeklyBuilder) suiteRows() []WeeklySuiteSplit {
	keys := make([]weeklySuiteKey, 0, len(builder.suites))
	for key := range builder.suites {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].suite != keys[j].suite {
			return keys[i].suite < keys[j].suite
		}
		return keys[i].split < keys[j].split
	})
	rows := make([]WeeklySuiteSplit, 0, len(keys))
	for _, key := range keys {
		accumulator := builder.suites[key]
		rows = append(rows, WeeklySuiteSplit{
			Suite:    key.suite,
			Split:    key.split,
			Current:  accumulator.current.metrics(),
			Previous: accumulator.previous.metrics(),
		})
	}
	return rows
}

func (accumulator weeklySliceAccumulator) metrics() WeeklySliceMetrics {
	row := WeeklySliceMetrics{Runs: accumulator.runs, Cases: accumulator.cases}
	if accumulator.cases > 0 {
		accuracy := canonicalFloat(float64(accumulator.correct) / float64(accumulator.cases))
		falseFix := canonicalFloat(float64(accumulator.falseFix) / float64(accumulator.cases))
		row.Accuracy = &accuracy
		row.FalseFix = &falseFix
	}
	return row
}

func (builder *weeklyBuilder) modelRows() []WeeklyModelPrompt {
	keys := make([]weeklyModelKey, 0, len(builder.models))
	for key := range builder.models {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].model != keys[j].model {
			return keys[i].model < keys[j].model
		}
		return keys[i].prompt < keys[j].prompt
	})
	rows := make([]WeeklyModelPrompt, 0, len(keys))
	for _, key := range keys {
		accumulator := builder.models[key]
		current := accumulator.current.metrics()
		previous := accumulator.previous.metrics()
		rows = append(rows, WeeklyModelPrompt{
			Model:         key.model,
			PromptVersion: key.prompt,
			Current:       current,
			Previous:      previous,
			CostDeltaUSD:  current.CostUSD.Sub(previous.CostUSD),
		})
	}
	return rows
}

func (accumulator weeklyModelSliceAccumulator) metrics() WeeklyModelMetrics {
	row := WeeklyModelMetrics{
		Cases:           accumulator.cases,
		CostUSD:         accumulator.cost,
		CostUnknownRuns: accumulator.costUnknownRuns,
	}
	if accumulator.cases > 0 {
		accuracy := canonicalFloat(float64(accumulator.correct) / float64(accumulator.cases))
		row.Accuracy = &accuracy
	}
	return row
}

func weeklyHeadline(current, previous WeeklyMetrics) WeeklyHeadline {
	return WeeklyHeadline{
		RunsDelta:    current.Runs - previous.Runs,
		CasesDelta:   current.Cases - previous.Cases,
		Accuracy:     weeklyClassifiedDelta(metricAccuracy, previous.Accuracy, current.Accuracy),
		FalseFix:     weeklyClassifiedDelta(metricFalseFix, previous.FalseFix, current.FalseFix),
		Escalation:   weeklyClassifiedDelta("escalation", previous.Escalation, current.Escalation),
		CostDeltaUSD: current.CostUSD.Sub(previous.CostUSD),
		P50DeltaMS:   weeklyInt64Delta(previous.Latency.P50MS, current.Latency.P50MS),
		P95DeltaMS:   weeklyInt64Delta(previous.Latency.P95MS, current.Latency.P95MS),
		StepsDelta:   weeklyDecimalDelta(previous.Steps.Mean, current.Steps.Mean),
	}
}

func weeklyClassifiedDelta(metric string, previous, current WeeklyRate) WeeklyClassifiedDelta {
	out := WeeklyClassifiedDelta{
		Classification: ClassificationNotApplicable,
		CurrentN:       current.Denominator,
		PreviousN:      previous.Denominator,
	}
	if previous.Value == nil || current.Value == nil {
		return out
	}
	compared := compareRate(metric, weeklyRateView(previous), weeklyRateView(current))
	out.DeltaPP = cloneFloat(compared.DeltaPP)
	if previous.Denominator < DefaultMinSample || current.Denominator < DefaultMinSample {
		out.LowSample = true
		return out
	}
	out.Classification = compared.Classification
	return out
}

func weeklyRateView(rate WeeklyRate) RateView {
	if rate.Value == nil {
		return RateView{}
	}
	numerator := rate.Numerator
	denominator := rate.Denominator
	value := *rate.Value
	view := RateView{
		Defined:     true,
		Numerator:   &numerator,
		Denominator: &denominator,
		Value:       &value,
	}
	if interval, ok := Wilson(numerator, denominator); ok {
		view.WilsonLow = &interval.Low
		view.WilsonHigh = &interval.High
	}
	return view
}

func weeklyInt64Delta(previous, current *int64) *int64 {
	if previous == nil || current == nil {
		return nil
	}
	delta := *current - *previous
	return &delta
}

func weeklyDecimalDelta(previous, current *decimal.Decimal) *decimal.Decimal {
	if previous == nil || current == nil {
		return nil
	}
	delta := current.Sub(*previous)
	return &delta
}

func weeklyFailureModes(current, previous map[string]int) ([]WeeklyFailureMode, *WeeklyFailureMode) {
	total := 0
	for _, count := range current {
		total += count
	}
	if total == 0 {
		return []WeeklyFailureMode{}, nil
	}
	modes := make([]string, 0, len(current))
	for mode := range current {
		modes = append(modes, mode)
	}
	sort.Slice(modes, func(i, j int) bool {
		if current[modes[i]] != current[modes[j]] {
			return current[modes[i]] > current[modes[j]]
		}
		return modes[i] < modes[j]
	})
	top := modes
	var otherModes []string
	if len(top) > WeeklyTopFailureModes {
		top = top[:WeeklyTopFailureModes]
		otherModes = modes[WeeklyTopFailureModes:]
	}
	rows := make([]WeeklyFailureMode, 0, len(top))
	for _, mode := range top {
		rows = append(rows, weeklyFailureRow(mode, current[mode], previous[mode], total))
	}
	var other *WeeklyFailureMode
	if len(otherModes) > 0 {
		currentCount, previousCount := 0, 0
		for _, mode := range otherModes {
			currentCount += current[mode]
			previousCount += previous[mode]
		}
		row := weeklyFailureRow("other", currentCount, previousCount, total)
		other = &row
	}
	return rows, other
}

func weeklyFailureRow(mode string, current, previous, total int) WeeklyFailureMode {
	row := WeeklyFailureMode{
		Mode:     mode,
		Current:  current,
		Previous: previous,
		Delta:    current - previous,
	}
	if total > 0 {
		row.SharePercent = decimal.NewFromInt(int64(current)).
			Mul(decimal.NewFromInt(100)).
			DivRound(decimal.NewFromInt(int64(total)), 1)
	} else {
		row.SharePercent = decimal.Zero
	}
	return row
}

func weeklyWarnings(report WeeklyReport) []string {
	warnings := make([]string, 0, 8)
	if report.Current.Runs == 0 {
		warnings = append(warnings, "no runs in current window")
	}
	if report.Previous.Runs == 0 {
		warnings = append(warnings, "no runs in previous window")
	}
	if report.ExcludedIncomplete > 0 || report.ExcludedRepeat > 0 {
		warnings = append(warnings, fmt.Sprintf("excluded %d incomplete, %d repeat runs",
			report.ExcludedIncomplete, report.ExcludedRepeat))
	}
	switch unknown := report.Current.CostUnknownRuns + report.Previous.CostUnknownRuns; unknown {
	case 0:
	case 1:
		warnings = append(warnings, "1 run has no case results (cost unknown)")
	default:
		warnings = append(warnings, fmt.Sprintf(
			"%d runs have no case results (cost unknown)", unknown))
	}
	for _, metric := range []struct {
		name  string
		delta WeeklyClassifiedDelta
	}{
		{"accuracy", report.Headline.Accuracy},
		{"false-fix", report.Headline.FalseFix},
		{"escalation", report.Headline.Escalation},
	} {
		if !metric.delta.LowSample {
			continue
		}
		warnings = append(warnings, fmt.Sprintf(
			"low sample, informational: %s (current n=%d, previous n=%d)",
			metric.name, metric.delta.CurrentN, metric.delta.PreviousN))
	}
	return warnings
}
