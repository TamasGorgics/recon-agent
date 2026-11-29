package reports

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/integrity"
)

func TestParseDateStrict(t *testing.T) {
	valid := []string{"2026-01-01", "2026-02-28", "2024-02-29", "2026-12-31"}
	for _, value := range valid {
		if _, err := ParseDate(value); err != nil {
			t.Fatalf("ParseDate(%q): %v", value, err)
		}
	}
	invalid := []string{"2026-1-1", "26-01-01", "2026-02-30", "2026-13-01", "2026-01-01T00:00:00Z", " 2026-01-01"}
	for _, value := range invalid {
		if _, err := ParseDate(value); !errors.Is(err, ErrInvalidDate) {
			t.Fatalf("ParseDate(%q) error = %v, want ErrInvalidDate", value, err)
		}
	}
}

func TestParseBusinessDateRejectsFuture(t *testing.T) {
	clk := clock.NewFake(fixtureNow)
	if _, err := ParseBusinessDate("2026-11-28", clk); err != nil {
		t.Fatalf("today must be allowed: %v", err)
	}
	if _, err := ParseBusinessDate("2026-11-29", clk); !errors.Is(err, ErrFutureDate) {
		t.Fatalf("future date error = %v, want ErrFutureDate", err)
	}
}

func TestBuildRejectsFutureDate(t *testing.T) {
	source := &fixtureSource{inputs: fixtureInputs()}
	_, err := Build(context.Background(), source, BuildOptions{
		BusinessDate: NewDate(fixtureBusinessDate.AddDate(0, 0, 2)),
		Clock:        clock.NewFake(fixtureNow),
	})
	if !errors.Is(err, ErrFutureDate) {
		t.Fatalf("Build future error = %v, want ErrFutureDate", err)
	}
	if source.calls != 0 {
		t.Fatal("Build read the source for a rejected future date")
	}
}

func TestBuildLatestSucceededRunPerScopeAndRate(t *testing.T) {
	report := buildFixture(t)
	wantTotals := Totals{
		LedgerCandidates:   150,
		ExternalCandidates: 130,
		Matched:            110,
		UnmatchedExternal:  20,
		UnmatchedLedger:    40,
	}
	if report.Totals != wantTotals {
		t.Fatalf("totals = %+v, want %+v", report.Totals, wantTotals)
	}
	if report.MatchRate.Matched != 110 || report.MatchRate.Denominator != 130 {
		t.Fatalf("match rate operands = %d/%d", report.MatchRate.Matched, report.MatchRate.Denominator)
	}
	if report.MatchRate.BPS == nil || *report.MatchRate.BPS != 8462 {
		t.Fatalf("match rate bps = %v, want 8462", report.MatchRate.BPS)
	}
	if !report.BusinessDate.Equal(fixtureBusinessDate) || !report.IntegrityDate.Equal(fixtureBusinessDate) {
		t.Fatalf("report dates = %v/%v", report.BusinessDate, report.IntegrityDate)
	}
	if !report.GeneratedAt.Equal(fixtureNow) {
		t.Fatalf("generated at = %v, want %v", report.GeneratedAt, fixtureNow)
	}
}

func TestBuildZeroDenominatorRateIsNil(t *testing.T) {
	inputs := fixtureInputs()
	inputs.MatchRuns = []MatchRun{{
		ID: "run-empty", ScopeID: "scope-empty",
		StartedAt: time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC),
		Stats:     MatchStats{LedgerCandidates: 4, ExternalCandidates: 0, Matched: 0},
	}}
	report := buildReport(t, inputs)
	if report.MatchRate.BPS != nil {
		t.Fatalf("zero denominator bps = %v, want nil", *report.MatchRate.BPS)
	}
	if report.MatchRate.Denominator != 0 {
		t.Fatalf("denominator = %d, want 0", report.MatchRate.Denominator)
	}
}

func TestBuildCausesByFrozenSide(t *testing.T) {
	report := buildFixture(t)
	want := []CauseRow{
		{Side: SideLedgerOnly, Detected: 2, Open: 3, InCase: 0},
		{Side: SideExternalOnly, Detected: 2, Open: 1, InCase: 1},
		{Side: SideAmountMismatch, Detected: 2, Open: 1, InCase: 1},
		{Side: SideDuplicate, Detected: 1, Open: 1, InCase: 0},
	}
	if !reflect.DeepEqual(report.Causes, want) {
		t.Fatalf("causes = %+v, want %+v", report.Causes, want)
	}
}

func TestBuildAgingBuckets(t *testing.T) {
	report := buildFixture(t)
	want := []AgingBucket{
		{Label: "0-1", Count: 2, AmountMinor: 300},
		{Label: "2-3", Count: 1, AmountMinor: 300},
		{Label: "4-7", Count: 2, AmountMinor: 1100},
		{Label: ">7", Count: 1, AmountMinor: 700},
		{Label: "unknown", Count: 2, AmountMinor: 1700},
	}
	if !reflect.DeepEqual(report.Aging.Buckets, want) {
		t.Fatalf("aging buckets = %+v, want %+v", report.Aging.Buckets, want)
	}
	if report.Aging.Total.Count != 8 || report.Aging.Total.AmountMinor != 4100 {
		t.Fatalf("aging total = %+v", report.Aging.Total)
	}
}

func TestAgingBucketBoundaries(t *testing.T) {
	date := fixtureDate
	day := func(offset int) *time.Time {
		value := date.AddDays(offset).Time
		return &value
	}
	cases := []struct {
		name string
		min  *time.Time
		want string
	}{
		{"future", day(1), "unknown"},
		{"nil", nil, "unknown"},
		{"age 0", day(0), "0-1"},
		{"age 1", day(-1), "0-1"},
		{"age 2", day(-2), "2-3"},
		{"age 3", day(-3), "2-3"},
		{"age 4", day(-4), "4-7"},
		{"age 7", day(-7), "4-7"},
		{"age 8", day(-8), ">7"},
	}
	for _, test := range cases {
		if got := agingBucket(date, test.min); got != test.want {
			t.Fatalf("%s: bucket = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestBuildAgentActionsMutuallyExclusive(t *testing.T) {
	report := buildFixture(t)
	want := AgentActions{AutoApplied: 1, HumanApproved: 3, Rejected: 2, Proposed: 2}
	if report.AgentActions != want {
		t.Fatalf("agent actions = %+v, want %+v", report.AgentActions, want)
	}
}

func TestBuildPendingApprovalBucketsAndDetail(t *testing.T) {
	report := buildFixture(t)
	if report.PendingApprovals.Count != 4 {
		t.Fatalf("pending count = %d, want 4", report.PendingApprovals.Count)
	}
	wantBuckets := []PendingBucket{
		{Label: "0-24h", Count: 1},
		{Label: "24-48h", Count: 2},
		{Label: ">48h", Count: 1},
	}
	if !reflect.DeepEqual(report.PendingApprovals.Buckets, wantBuckets) {
		t.Fatalf("pending buckets = %+v, want %+v", report.PendingApprovals.Buckets, wantBuckets)
	}
	if report.PendingApprovals.OldestAgeHours == nil || *report.PendingApprovals.OldestAgeHours != 48 {
		t.Fatalf("oldest age = %v, want 48", report.PendingApprovals.OldestAgeHours)
	}
	if len(report.PendingApprovals.Rows) != 4 {
		t.Fatalf("pending detail rows = %d, want 4", len(report.PendingApprovals.Rows))
	}
	if got := report.PendingApprovals.Rows[0].ProposalID; got != "pending-c" {
		t.Fatalf("oldest detail row = %q, want pending-c", got)
	}
}

func TestBuildPendingApprovalIncludesAutoApprovedWithoutAppliedRow(t *testing.T) {
	inputs := fixtureInputs()
	createdAt := fixtureNow.Add(-72 * time.Hour)
	inputs.Pending = []PendingApproval{{
		ProposalID: "pending-auto-approved",
		CaseID:     "case-auto-approved",
		Status:     "auto_approved",
		Since:      createdAt,
	}}
	// An auto_approved proposal that already has an applied_proposals row is
	// excluded by the source query (covered by the SQL integration test); keep
	// it in the proposal inputs and assert it never leaks into pending output.
	inputs.Proposals = append(inputs.Proposals, Proposal{
		ID: "proposal-auto-applied", Status: "auto_approved",
		CreatedAt: createdAt, AppliedAt: &fixtureNow,
	})
	report := buildReport(t, inputs)

	if report.PendingApprovals.Count != 1 {
		t.Fatalf("pending count = %d, want 1", report.PendingApprovals.Count)
	}
	wantBuckets := []PendingBucket{
		{Label: "0-24h", Count: 0},
		{Label: "24-48h", Count: 0},
		{Label: ">48h", Count: 1},
	}
	if !reflect.DeepEqual(report.PendingApprovals.Buckets, wantBuckets) {
		t.Fatalf("pending buckets = %+v, want %+v", report.PendingApprovals.Buckets, wantBuckets)
	}
	if report.PendingApprovals.OldestAgeHours == nil || *report.PendingApprovals.OldestAgeHours != 72 {
		t.Fatalf("oldest age = %v, want 72", report.PendingApprovals.OldestAgeHours)
	}
	if len(report.PendingApprovals.Rows) != 1 {
		t.Fatalf("pending detail rows = %d, want 1", len(report.PendingApprovals.Rows))
	}
	row := report.PendingApprovals.Rows[0]
	if row.ProposalID != "pending-auto-approved" || row.CaseID != "case-auto-approved" ||
		row.Status != "auto_approved" || row.AgeHours != 72 {
		t.Fatalf("pending detail row = %+v", row)
	}
	if row.ProposalID == "proposal-auto-applied" {
		t.Fatal("applied auto_approved proposal leaked into the pending detail")
	}

	found := false
	for _, item := range report.Exceptions.Items {
		if item.Label == ExceptionPendingOver48h && item.Ref == "pending-auto-approved" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing %q exception for the auto_approved pending row: %+v",
			ExceptionPendingOver48h, report.Exceptions.Items)
	}
}

func TestBuildExceptionsBoundedAndCapped(t *testing.T) {
	inputs := fixtureInputs()
	inputs.EscalatedCases = []string{
		"case-01", "case-02", "case-03", "case-04", "case-05", "case-06",
		"case-07", "case-08", "case-09", "case-10", "case-11", "case-12",
	}
	// Remove every other exception source so the total is exactly twelve.
	inputs.ApplyFailedProposals = nil
	for i := range inputs.Breaks {
		if inputs.Breaks[i].ID == "break-07" {
			inputs.Breaks[i].MinValueDate = nil
		}
	}
	inputs.Pending = nil
	report := buildReport(t, inputs)
	if report.Exceptions.Total != 12 {
		t.Fatalf("exception total = %d, want 12", report.Exceptions.Total)
	}
	if len(report.Exceptions.Items) != MaxListItems {
		t.Fatalf("exception items = %d, want %d", len(report.Exceptions.Items), MaxListItems)
	}
	if report.Exceptions.Truncated != 2 {
		t.Fatalf("exception truncated = %d, want 2", report.Exceptions.Truncated)
	}
	for _, item := range report.Exceptions.Items {
		if item.Label != ExceptionEscalatedCase {
			t.Fatalf("unexpected exception label %q", item.Label)
		}
	}
}

func TestBuildExceptionsOnlyBoundedLabels(t *testing.T) {
	report := buildFixture(t)
	allowed := make(map[string]bool, len(ExceptionLabels))
	for _, label := range ExceptionLabels {
		allowed[label] = true
	}
	for _, item := range report.Exceptions.Items {
		if !allowed[item.Label] {
			t.Fatalf("exception label %q is outside the bounded set", item.Label)
		}
		if item.Ref == "customer memo" {
			t.Fatal("exception leaked free text")
		}
	}
	if report.Exceptions.Total != 4 {
		t.Fatalf("exception total = %d, want 4: %+v", report.Exceptions.Total, report.Exceptions.Items)
	}
}

func TestBuildMissingIntegrityRun(t *testing.T) {
	inputs := fixtureInputs()
	inputs.Integrity = nil
	report := buildReport(t, inputs)
	if report.Integrity.Status != "missing" {
		t.Fatalf("integrity status = %q, want missing", report.Integrity.Status)
	}
	if report.Tieout.Status != "missing" {
		t.Fatalf("tieout status = %q, want missing", report.Tieout.Status)
	}
	found := false
	for _, item := range report.Exceptions.Items {
		if item.Label == ExceptionMissingIntegrity {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing integrity label absent: %+v", report.Exceptions.Items)
	}
}

func TestBuildTieoutCoverageNote(t *testing.T) {
	inputs := fixtureInputs()
	for i := range inputs.Integrity.Checks {
		if inputs.Integrity.Checks[i].Name == integrity.CheckTieout {
			inputs.Integrity.Checks[i].Checked = 0
			inputs.Integrity.Checks[i].Skipped = 2
		}
	}
	report := buildReport(t, inputs)
	if report.Tieout.CoverageNote != "checked=0 coverage" {
		t.Fatalf("coverage note = %q, want checked=0 coverage", report.Tieout.CoverageNote)
	}
	labels := make(map[string]bool)
	for _, item := range report.Exceptions.Items {
		labels[item.Label] = true
	}
	if !labels[ExceptionTieoutSkipped] || !labels[ExceptionTieoutZeroCoverage] {
		t.Fatalf("tieout coverage labels absent: %+v", report.Exceptions.Items)
	}
}

func TestBuildReversedInputOrderIsIdentical(t *testing.T) {
	inputs := fixtureInputs()
	report := buildReport(t, inputs)

	reversed := fixtureInputs()
	reverse(reversed.MatchRuns)
	reverse(reversed.Breaks)
	reverse(reversed.Proposals)
	reverse(reversed.Pending)
	reverse(reversed.EscalatedCases)
	reverse(reversed.ApplyFailedProposals)
	reverse(reversed.Integrity.Checks)
	other := buildReport(t, reversed)

	if !reflect.DeepEqual(report, other) {
		t.Fatalf("reversed input produced a different report")
	}
}

func reverse[T any](values []T) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func TestBuildSnapshotErrorReturnsNoReport(t *testing.T) {
	boom := errors.New("snapshot failed")
	source := &fixtureSource{err: boom}
	report, err := Build(context.Background(), source, BuildOptions{
		BusinessDate: fixtureDate,
		Clock:        clock.NewFake(fixtureNow),
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Build error = %v, want snapshot error", err)
	}
	if !reflect.DeepEqual(report, Report{}) {
		t.Fatalf("Build returned a partial report: %+v", report)
	}
}

func TestBuildScheduledDateDifferenceAndIntegrityRequest(t *testing.T) {
	source := &fixtureSource{inputs: fixtureInputs()}
	integrityDate := fixtureDate
	businessDate := fixtureDate.AddDays(-1)
	report, err := Build(context.Background(), source, BuildOptions{
		BusinessDate:  businessDate,
		IntegrityDate: integrityDate,
		Clock:         clock.NewFake(fixtureNow),
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !report.BusinessDate.Equal(businessDate.Time) {
		t.Fatalf("business date = %v, want %v", report.BusinessDate, businessDate)
	}
	if !report.IntegrityDate.Equal(integrityDate.Time) {
		t.Fatalf("integrity date = %v, want %v", report.IntegrityDate, integrityDate)
	}
	wantRequest := SnapshotRequest{BusinessDate: businessDate, IntegrityDate: integrityDate}
	if !reflect.DeepEqual(source.got, wantRequest) {
		t.Fatalf("source request = %+v, want %+v", source.got, wantRequest)
	}
}

func TestRateBPSClampsAndRounds(t *testing.T) {
	cases := []struct {
		numerator   int64
		denominator int64
		want        int64
	}{
		{1, 3, 3333},
		{2, 3, 6667},
		{3, 3, 10000},
		{4, 3, 10000},
		{0, 5, 0},
	}
	for _, test := range cases {
		if got := rateBPS(test.numerator, test.denominator); got != test.want {
			t.Fatalf("rateBPS(%d,%d) = %d, want %d",
				test.numerator, test.denominator, got, test.want)
		}
	}
}
