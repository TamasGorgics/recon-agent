package periods

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TamasGorgics/recon-agent/internal/db"
)

// Report is the §6.1 period-close model returned by Close/Reopen and rendered
// by the CSV/PDF report. Money fields are integer minor units; date-only fields
// are ISO-8601 YYYY-MM-DD strings; every repeated collection is sorted by a
// stable key and is always a non-nil slice.
type Report struct {
	Period      ReportPeriod     `json:"period"`
	GeneratedAt time.Time        `json:"generated_at"`
	Scopes      []ReportScope    `json:"scopes"`
	OpenItems   []ReportOpenItem `json:"open_items"`
	History     []ReportHistory  `json:"history"`
	Integrity   ReportIntegrity  `json:"integrity"`
}

// ReportPeriod is the period header. ClosedAt and ClosedBy are null while the
// period is open.
type ReportPeriod struct {
	ID        string     `json:"id"`
	StartDate string     `json:"start_date"`
	EndDate   string     `json:"end_date"`
	Status    string     `json:"status"`
	ClosedAt  *time.Time `json:"closed_at"`
	ClosedBy  *string    `json:"closed_by"`
}

// ReportScope is one reconciliation scope's tie-out and coverage facts.
type ReportScope struct {
	ScopeID               string `json:"scope_id"`
	Currency              string `json:"currency"`
	AsOfDate              string `json:"as_of_date"`
	LedgerBalanceMinor    int64  `json:"ledger_balance_minor"`
	LedgerOnlyMinor       int64  `json:"ledger_only_minor"`
	StatementClosingMinor int64  `json:"statement_closing_minor"`
	ExternalOnlyMinor     int64  `json:"external_only_minor"`
	UnexplainedMinor      int64  `json:"unexplained_minor"`
	CaseCoverageMinor     int64  `json:"case_coverage_minor"`
	SuspenseCoverageMinor int64  `json:"suspense_coverage_minor"`
	CoverageStatus        string `json:"coverage_status"`
}

// ReportOpenItem is one unresolved break and its owning case, when any.
type ReportOpenItem struct {
	BreakID    string `json:"break_id"`
	ScopeID    string `json:"scope_id"`
	Side       string `json:"side"`
	DeltaMinor int64  `json:"delta_minor"`
	Currency   string `json:"currency"`
	CaseID     string `json:"case_id"`
	CaseStatus string `json:"case_status"`
}

// ReportHistory is one audit_log period event, ordered by chain seq.
type ReportHistory struct {
	Seq       int64     `json:"seq"`
	Action    string    `json:"action"`
	ActorType string    `json:"actor_type"`
	ActorID   string    `json:"actor_id"`
	At        time.Time `json:"at"`
	Reason    string    `json:"reason"`
}

// ReportIntegrity is the selected integrity run. Fields are empty when no run
// exists (the close check then carries integrity_missing).
type ReportIntegrity struct {
	RunID   string `json:"run_id"`
	Status  string `json:"status"`
	RunDate string `json:"run_date"`
}

// Report builds the live §6.1 report for one period from the current database
// state. It takes no advisory lock and applies no close gating: an open or a
// not-yet-ended period is readable, and blockers are not returned because the
// report is evidence, not a close decision. The tie-out, coverage, and
// integrity helpers are the same ones Close uses, so a later recompute drifts
// only when the underlying rows change (a live report; there is no snapshot).
// GeneratedAt is stamped from the injected clock. The call is read-only.
func (s *Service) Report(ctx context.Context, periodID string) (Report, error) {
	if s == nil || s.DB == nil {
		return Report{}, errors.New("periods: report requires a database")
	}
	if s.Clock == nil {
		return Report{}, errors.New("periods: report requires a clock")
	}

	var report Report
	err := db.WithTx(ctx, s.DB,
		pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly},
		func(ctx context.Context, tx pgx.Tx) error {
			period, err := loadPeriod(ctx, tx, periodID)
			if err != nil {
				return err
			}
			facts, integrity, err := s.reportFacts(ctx, tx, period)
			if err != nil {
				return err
			}
			openItems, err := loadOpenItems(ctx, tx)
			if err != nil {
				return err
			}
			history, err := loadPeriodHistory(ctx, tx, period.ID)
			if err != nil {
				return err
			}
			report = buildReport(period, facts, facts, integrity, openItems, history)
			report.GeneratedAt = s.Clock.Now().UTC()
			return nil
		})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

// reportFacts evaluates the three checks whose evidence feeds the report. The
// checks can be blocking (missing statement, uncovered scope, missing
// integrity run); a live report keeps their facts and ignores the blockers.
// Check errors still abort: a report built on a failed computation would be
// misleading.
func (s *Service) reportFacts(ctx context.Context, q checkQueryer, period Period) ([]scopeFacts, integrityFacts, error) {
	facts, _, err := checkTieout(ctx, q, period)
	if err != nil {
		return nil, integrityFacts{}, err
	}
	if _, err := s.checkCoverage(ctx, q, period, facts); err != nil {
		return nil, integrityFacts{}, fmt.Errorf("periods: report coverage: %w", err)
	}
	integrity, _, err := checkIntegrity(ctx, q, period)
	if err != nil {
		return nil, integrityFacts{}, err
	}
	return facts, integrity, nil
}

// sortedReport returns a copy of report with every repeated collection sorted
// by the same keys buildReport uses. Renderers call it so a hand-constructed
// Report is still byte-stable; the input slices are never mutated.
func sortedReport(report Report) Report {
	sorted := report

	sorted.Scopes = append([]ReportScope(nil), report.Scopes...)
	sort.SliceStable(sorted.Scopes, func(i, j int) bool {
		return sorted.Scopes[i].ScopeID < sorted.Scopes[j].ScopeID
	})

	sorted.OpenItems = append([]ReportOpenItem(nil), report.OpenItems...)
	sort.SliceStable(sorted.OpenItems, func(i, j int) bool {
		if sorted.OpenItems[i].ScopeID != sorted.OpenItems[j].ScopeID {
			return sorted.OpenItems[i].ScopeID < sorted.OpenItems[j].ScopeID
		}
		return sorted.OpenItems[i].BreakID < sorted.OpenItems[j].BreakID
	})

	sorted.History = append([]ReportHistory(nil), report.History...)
	sort.SliceStable(sorted.History, func(i, j int) bool {
		return sorted.History[i].Seq < sorted.History[j].Seq
	})
	for i := range sorted.History {
		sorted.History[i].At = sorted.History[i].At.UTC()
	}
	return sorted
}

// buildReport assembles the §6.1 model from the close-check facts. It is pure
// and deterministic: input order does not matter, all slices are copied and
// sorted, and GeneratedAt is left for the caller to stamp from the injected
// clock (Close and Reopen). Tie-out facts define the scope set;
// coverage facts are joined by scope id and may be the same slice.
func buildReport(period Period, tieoutFacts, coverageFacts []scopeFacts,
	integrity integrityFacts, openItems []ReportOpenItem, history []ReportHistory) Report {
	coverageByScope := make(map[string]scopeFacts, len(coverageFacts))
	for _, fact := range coverageFacts {
		coverageByScope[fact.ScopeID] = fact
	}

	scopes := make([]scopeFacts, len(tieoutFacts))
	copy(scopes, tieoutFacts)
	sort.SliceStable(scopes, func(i, j int) bool { return scopes[i].ScopeID < scopes[j].ScopeID })
	reportScopes := make([]ReportScope, 0, len(scopes))
	for _, fact := range scopes {
		coverage, ok := coverageByScope[fact.ScopeID]
		if !ok {
			coverage = fact
		}
		asOf := ""
		if fact.AsOfDate != nil {
			asOf = fact.AsOfDate.UTC().Format(dateLayout)
		}
		status := coverage.CoverageStatus
		if status == "" {
			status = fact.CoverageStatus
		}
		reportScopes = append(reportScopes, ReportScope{
			ScopeID:               fact.ScopeID,
			Currency:              fact.Currency,
			AsOfDate:              asOf,
			LedgerBalanceMinor:    fact.LedgerBalance,
			LedgerOnlyMinor:       fact.LedgerOnly,
			StatementClosingMinor: fact.StatementClosing,
			ExternalOnlyMinor:     fact.ExternalOnly,
			UnexplainedMinor:      fact.Unexplained,
			CaseCoverageMinor:     coverage.CaseCoverage,
			SuspenseCoverageMinor: coverage.SuspenseCoverage,
			CoverageStatus:        status,
		})
	}

	items := make([]ReportOpenItem, len(openItems))
	copy(items, openItems)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].ScopeID != items[j].ScopeID {
			return items[i].ScopeID < items[j].ScopeID
		}
		return items[i].BreakID < items[j].BreakID
	})

	events := make([]ReportHistory, len(history))
	copy(events, history)
	sort.SliceStable(events, func(i, j int) bool { return events[i].Seq < events[j].Seq })
	for i := range events {
		events[i].At = events[i].At.UTC()
	}

	integrityReport := ReportIntegrity{RunID: integrity.RunID, Status: integrity.Status}
	if integrity.RunDate != nil {
		integrityReport.RunDate = integrity.RunDate.UTC().Format(dateLayout)
	}

	var closedAt *time.Time
	if period.ClosedAt != nil {
		utc := period.ClosedAt.UTC()
		closedAt = &utc
	}
	var closedBy *string
	if period.ClosedBy != nil {
		value := *period.ClosedBy
		closedBy = &value
	}

	return Report{
		Period: ReportPeriod{
			ID:        period.ID,
			StartDate: period.StartDate.UTC().Format(dateLayout),
			EndDate:   period.EndDate.UTC().Format(dateLayout),
			Status:    period.Status,
			ClosedAt:  closedAt,
			ClosedBy:  closedBy,
		},
		Scopes:    reportScopes,
		OpenItems: items,
		History:   events,
		Integrity: integrityReport,
	}
}
