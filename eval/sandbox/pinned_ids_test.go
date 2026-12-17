package sandbox

import (
	"regexp"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/ingest"
)

var pinnedUUIDPattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// covers: 11.4, 11.5
func TestDeterministicScopeIDStable(t *testing.T) {
	// These values must never change: eval/dataset truth signatures are
	// computed over scope ids built from this derivation.
	cases := []struct {
		seed     int64
		source   string
		currency string
		want     string
	}{
		{2, "psp_a", "USD", "c7b077c6-5d4c-54e7-84aa-3f3d26916fdb"},
		{3, "psp_a", "USD", "4600c057-79b9-5dd5-b17a-c9dfa66404cb"},
	}
	for _, tc := range cases {
		got := deterministicScopeID(tc.seed, tc.source, tc.currency)
		if got != tc.want {
			t.Fatalf("deterministicScopeID(%d, %s, %s) = %s, want %s",
				tc.seed, tc.source, tc.currency, got, tc.want)
		}
		if !pinnedUUIDPattern.MatchString(got) {
			t.Fatalf("deterministicScopeID(%d, %s, %s) = %s, want UUIDv5 shape",
				tc.seed, tc.source, tc.currency, got)
		}
	}
}

// covers: 11.4, 11.5
func TestDeterministicEvalIDStableAndDomainSeparated(t *testing.T) {
	const seed = 3
	base := deterministicEvalID(seed, "case", "scenario-1")
	if !pinnedUUIDPattern.MatchString(base) {
		t.Fatalf("deterministicEvalID = %s, want UUIDv5 shape", base)
	}
	if again := deterministicEvalID(seed, "case", "scenario-1"); again != base {
		t.Fatalf("deterministicEvalID not stable: %s vs %s", base, again)
	}
	distinct := map[string]string{
		"seed":       deterministicEvalID(seed+1, "case", "scenario-1"),
		"domain":     deterministicEvalID(seed, "break", "scenario-1"),
		"naturalKey": deterministicEvalID(seed, "case", "scenario-2"),
		"splitParts": deterministicEvalID(seed, "case", "scenario", "1"),
		"scope":      deterministicScopeID(seed, "psp_a", "USD"),
	}
	for name, value := range distinct {
		if value == base {
			t.Fatalf("%s derivation collided with case id %s", name, base)
		}
	}
}

// covers: 11.4, 11.5
func TestPinnedWorldIDsStableAndUnique(t *testing.T) {
	var _ ingest.IDGenerator = (*pinnedWorld)(nil)

	first := newPinnedWorld(3)
	second := newPinnedWorld(3)
	otherSeed := newPinnedWorld(4)
	asOf := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

	type pair struct {
		name string
		a, b string
	}
	pairs := []pair{
		{"matchRun", first.matchRunID("scope-1"), second.matchRunID("scope-1")},
		{"break", first.breakID("sig-1"), second.breakID("sig-1")},
		{"case", first.caseID("scenario-1"), second.caseID("scenario-1")},
		{"entry", first.entryID("txn-1", 0), second.entryID("txn-1", 0)},
		{"batch", first.BatchID("psp_a", "hash-1"), second.BatchID("psp_a", "hash-1")},
		{"record", first.ExternalRecordID("psp_a", "rec-1"), second.ExternalRecordID("psp_a", "rec-1")},
		{"statement", first.StatementBalanceID("batch-1", asOf), second.StatementBalanceID("batch-1", asOf)},
		{"proposal", PinnedProposalID(3, "scenario-1"), PinnedProposalID(3, "scenario-1")},
	}
	seen := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		if pair.a != pair.b {
			t.Fatalf("%s id not stable across providers: %s vs %s", pair.name, pair.a, pair.b)
		}
		if !pinnedUUIDPattern.MatchString(pair.a) {
			t.Fatalf("%s id = %s, want UUIDv5 shape", pair.name, pair.a)
		}
		if previous, duplicate := seen[pair.a]; duplicate {
			t.Fatalf("%s id collides with %s: %s", pair.name, previous, pair.a)
		}
		seen[pair.a] = pair.name
	}
	if otherSeed.caseID("scenario-1") == first.caseID("scenario-1") {
		t.Fatal("case id does not depend on the dataset seed")
	}
	if first.entryID("txn-1", 1) == first.entryID("txn-1", 0) {
		t.Fatal("ledger entry id does not depend on the line index")
	}
	if first.StatementBalanceID("batch-1", asOf.AddDate(0, 0, 1)) ==
		first.StatementBalanceID("batch-1", asOf) {
		t.Fatal("statement balance id does not depend on the business date")
	}
}
