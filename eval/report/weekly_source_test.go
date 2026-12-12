package report

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/eval/dataset"
)

func TestAssembleWeeklyRunsGroupsCasesAndKeepsEmptyRuns(t *testing.T) {
	runA := RunRow{ID: "a", Suite: "agent", Split: dataset.Dev}
	runB := RunRow{ID: "b", Suite: "e2e", Split: dataset.Test}
	rows := []weeklyJoinedRow{
		{run: runA, caseRow: &CaseRow{RunID: "a", ScenarioID: "s1"}},
		{run: runA, caseRow: &CaseRow{RunID: "a", ScenarioID: "s2"}},
		{run: runB},
		// A non-contiguous repeat still merges into the first occurrence rather
		// than duplicating the run.
		{run: runA, caseRow: &CaseRow{RunID: "a", ScenarioID: "s3"}},
	}
	runs, err := assembleWeeklyRuns(rows)
	if err != nil {
		t.Fatalf("assembleWeeklyRuns: %v", err)
	}
	if len(runs) != 2 {
		t.Fatalf("runs = %+v, want 2", runs)
	}
	if runs[0].Run.ID != "a" || len(runs[0].Cases) != 3 {
		t.Fatalf("run a = %+v", runs[0])
	}
	if runs[1].Run.ID != "b" || len(runs[1].Cases) != 0 {
		t.Fatalf("run b = %+v", runs[1])
	}
}

func TestAssembleWeeklyRunsRejectsCaseRunMismatch(t *testing.T) {
	rows := []weeklyJoinedRow{{
		run:     RunRow{ID: "a", Suite: "agent", Split: dataset.Dev},
		caseRow: &CaseRow{RunID: "b", ScenarioID: "s1"},
	}}
	if _, err := assembleWeeklyRuns(rows); err == nil ||
		!strings.Contains(err.Error(), "run id") {
		t.Fatalf("error = %v, want run id mismatch", err)
	}
}

func TestLoadRunsInRangeRejectsBadRange(t *testing.T) {
	start := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name       string
		source     *PostgresSource
		start, end time.Time
		want       string
	}{
		{"nil source", nil, start, start.Add(time.Hour), "source"},
		{"empty source", &PostgresSource{}, start, start.Add(time.Hour), "pool"},
		{"equal range", &PostgresSource{}, start, start, "before"},
		{"reversed range", &PostgresSource{}, start, start.Add(-time.Hour), "before"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := test.source.LoadRunsInRange(context.Background(), test.start, test.end)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}
