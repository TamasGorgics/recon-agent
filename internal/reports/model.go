package reports

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/integrity"
)

// Version is the report layout version rendered in the header.
const Version = "1"

// MaxListItems is the section cap for detail lists. Totals stay exact; a
// truncated list renders a stable "and N more" line.
const MaxListItems = 10

const dateLayout = "2006-01-02"

// Break sides are frozen by the schema. "By cause" means this set only; the
// report never implies a root cause because no such column exists.
const (
	SideLedgerOnly     = "ledger_only"
	SideExternalOnly   = "external_only"
	SideAmountMismatch = "amount_mismatch"
	SideDuplicate      = "duplicate"
)

// BreakSides is the fixed cause display order.
var BreakSides = []string{SideLedgerOnly, SideExternalOnly, SideAmountMismatch, SideDuplicate}

// Bounded exception labels. No raw memo, free text, PAN, or external
// descriptor is ever part of this set.
const (
	ExceptionEscalatedCase      = "escalated case"
	ExceptionApplyFailed        = "apply_failed"
	ExceptionBreakOlderThan7    = "break older than 7 days"
	ExceptionPendingOver48h     = "pending approval older than 48h"
	ExceptionMissingIntegrity   = "missing integrity run"
	ExceptionIntegrityFailure   = "integrity failure"
	ExceptionTieoutSkipped      = "tie-out skipped"
	ExceptionTieoutZeroCoverage = "checked=0 coverage"
)

// ExceptionLabels is the complete bounded label set in display order.
var ExceptionLabels = []string{
	ExceptionEscalatedCase,
	ExceptionApplyFailed,
	ExceptionBreakOlderThan7,
	ExceptionPendingOver48h,
	ExceptionMissingIntegrity,
	ExceptionIntegrityFailure,
	ExceptionTieoutSkipped,
	ExceptionTieoutZeroCoverage,
}

// Aging bucket labels in display order.
var AgingBucketLabels = []string{"0-1", "2-3", "4-7", ">7", "unknown"}

// Pending approval age bucket labels in display order.
var PendingBucketLabels = []string{"0-24h", "24-48h", ">48h"}

var (
	// ErrInvalidDate is returned for any date that is not a real UTC calendar
	// date in strict YYYY-MM-DD form.
	ErrInvalidDate = errors.New("reports: invalid date")
	// ErrFutureDate is returned when the requested business date is after the
	// clock's current UTC date.
	ErrFutureDate = errors.New("reports: business date is in the future")
	// ErrInvalidReport is returned when Build is called without a source or a
	// business date.
	ErrInvalidReport = errors.New("reports: invalid report request")
)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Date is a UTC business date. It is always normalized to midnight UTC and
// rendered as YYYY-MM-DD, never as an RFC3339 timestamp.
type Date struct {
	time.Time
}

// NewDate normalizes t to the UTC calendar date at midnight.
func NewDate(t time.Time) Date {
	year, month, day := t.UTC().Date()
	return Date{Time: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// ParseDate parses a strict YYYY-MM-DD UTC date. The regexp rejects non
// canonical spellings before time.Parse rejects impossible calendar dates.
func ParseDate(value string) (Date, error) {
	if !datePattern.MatchString(value) {
		return Date{}, fmt.Errorf("%w: %q is not YYYY-MM-DD", ErrInvalidDate, value)
	}
	parsed, err := time.ParseInLocation(dateLayout, value, time.UTC)
	if err != nil {
		return Date{}, fmt.Errorf("%w: %q: %v", ErrInvalidDate, value, err)
	}
	return Date{Time: parsed}, nil
}

// ParseBusinessDate parses value and rejects a date after the clock's current
// UTC date.
func ParseBusinessDate(value string, clk clock.Clock) (Date, error) {
	if clk == nil {
		clk = clock.Real{}
	}
	date, err := ParseDate(value)
	if err != nil {
		return Date{}, err
	}
	today := NewDate(clk.Now())
	if date.After(today.Time) {
		return Date{}, fmt.Errorf("%w: %s is after %s", ErrFutureDate, date, today)
	}
	return date, nil
}

// IsZero reports whether the date is unset.
func (d Date) IsZero() bool { return d.Time.IsZero() }

// String renders the date as YYYY-MM-DD (empty when unset).
func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return d.Time.UTC().Format(dateLayout)
}

// AddDays returns the date shifted by n UTC calendar days.
func (d Date) AddDays(n int) Date { return NewDate(d.AddDate(0, 0, n)) }

// Totals are counts only. stats has no money fields, so no amount total
// appears here.
type Totals struct {
	LedgerCandidates   int64
	ExternalCandidates int64
	Matched            int64
	UnmatchedExternal  int64
	UnmatchedLedger    int64
}

// MatchRate is matched/external_candidates expressed in integer basis points.
// BPS is nil when the denominator is zero.
type MatchRate struct {
	Matched     int64
	Denominator int64
	BPS         *int64
}

// CauseRow is one frozen break side with detected-on-D and current snapshot
// counts.
type CauseRow struct {
	Side     string
	Detected int64
	Open     int64
	InCase   int64
}

// AgingBucket is one aging bucket count and summed delta_minor.
type AgingBucket struct {
	Label       string
	Count       int64
	AmountMinor int64
}

// AgingSection contains the five fixed buckets. Total is exact.
type AgingSection struct {
	Buckets []AgingBucket
	Total   AgingBucket
}

// AgentActions are the four mutually exclusive categories in display order.
type AgentActions struct {
	AutoApplied   int64
	HumanApproved int64
	Rejected      int64
	Proposed      int64
}

// PendingBucket is one pending-approval age bucket count.
type PendingBucket struct {
	Label string
	Count int64
}

// PendingApprovalRow is a bounded pending-approval detail row.
type PendingApprovalRow struct {
	ProposalID string
	CaseID     string
	Status     string
	AgeHours   int64
}

// PendingApprovals is the as-of-render snapshot.
type PendingApprovals struct {
	Count          int64
	Buckets        []PendingBucket
	OldestAgeHours *int64
	Rows           []PendingApprovalRow
	Truncated      int
}

// Exception is one bounded internal label plus an optional internal reference
// (case, break, or proposal id). It never carries raw text.
type Exception struct {
	Label string
	Ref   string
}

// ExceptionsSection caps the detail list while Total stays exact.
type ExceptionsSection struct {
	Items     []Exception
	Total     int
	Truncated int
}

// IntegritySection is the selected integrity run. Status is "missing" when no
// row exists. Checks uses the frozen integrity.CheckResult shape.
type IntegritySection struct {
	Status       string
	RunDate      Date
	CheckCount   int
	FailureCount int
	Checks       []integrity.CheckResult
}

// TieoutSection is the selected run's tieout check.
type TieoutSection struct {
	Status       string
	Checked      int64
	Skipped      int64
	ProblemCount int
	CoverageNote string
}

// Report is the deterministic daily report model. Every repeated section is
// sorted by a stable key.
type Report struct {
	Version       string
	BusinessDate  Date
	IntegrityDate Date
	GeneratedAt   time.Time

	Totals           Totals
	MatchRate        MatchRate
	Causes           []CauseRow
	CauseTotal       CauseRow
	Aging            AgingSection
	AgentActions     AgentActions
	PendingApprovals PendingApprovals
	Exceptions       ExceptionsSection
	Integrity        IntegritySection
	Tieout           TieoutSection
}
