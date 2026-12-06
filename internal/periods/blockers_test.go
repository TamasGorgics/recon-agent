package periods

import (
	"encoding/json"
	"testing"
)

// covers: FIN-56, FIN-57
func TestCloseErrorSortsBlockersAndJSONShape(t *testing.T) {
	err := newCloseError([]Blocker{
		{
			Code:    BlockerProposalActive,
			Message: "proposal active",
			Details: map[string]any{"proposal_id": "p1"},
		},
		{
			Code:    BlockerIntegrityStale,
			Message: "integrity stale",
		},
		{
			Code:     BlockerSuspenseNotCovering,
			ScopeID:  "scope-a",
			Currency: "USD",
			Message:  "suspense short",
			Details:  map[string]any{"unexplained_minor": int64(5000)},
		},
		{
			Code:     BlockerCaseNotCovering,
			ScopeID:  "scope-b",
			Currency: "USD",
			Message:  "case short",
		},
		{
			Code:     BlockerTieOutUnexplained,
			ScopeID:  "scope-b",
			Currency: "USD",
			Message:  "unexplained b",
		},
		{
			Code:     BlockerTieOutMissing,
			ScopeID:  "scope-a",
			Currency: "USD",
			Message:  "missing a",
			Details:  map[string]any{"end_date": "2026-05-31"},
		},
	})

	got, errMarshal := json.Marshal(err)
	if errMarshal != nil {
		t.Fatalf("Marshal: %v", errMarshal)
	}
	want := `{"blockers":[` +
		`{"code":"tie_out_missing","scope_id":"scope-a","currency":"USD","message":"missing a","details":{"end_date":"2026-05-31"}},` +
		`{"code":"tie_out_unexplained","scope_id":"scope-b","currency":"USD","message":"unexplained b"},` +
		`{"code":"case_not_covering","scope_id":"scope-b","currency":"USD","message":"case short"},` +
		`{"code":"suspense_not_covering","scope_id":"scope-a","currency":"USD","message":"suspense short","details":{"unexplained_minor":5000}},` +
		`{"code":"integrity_stale","message":"integrity stale"},` +
		`{"code":"proposal_active","message":"proposal active","details":{"proposal_id":"p1"}}` +
		`]}`
	if string(got) != want {
		t.Fatalf("blocker JSON =\n%s\nwant\n%s", got, want)
	}

	// Re-marshalling the same state is byte-stable even though the input slice
	// was unsorted.
	again, errMarshal := json.Marshal(err)
	if errMarshal != nil {
		t.Fatalf("second Marshal: %v", errMarshal)
	}
	if string(again) != string(got) {
		t.Fatalf("second marshal = %s, want %s", again, got)
	}

	if got, want := err.Error(),
		"periods: close blocked: tie_out_missing, tie_out_unexplained, case_not_covering, "+
			"suspense_not_covering, integrity_stale, proposal_active"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

// covers: FIN-56, FIN-57
func TestCloseErrorEmptyJSON(t *testing.T) {
	got, err := json.Marshal(newCloseError(nil))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(got) != `{"blockers":[]}` {
		t.Fatalf("empty blocker JSON = %s, want {\"blockers\":[]}", got)
	}
}
