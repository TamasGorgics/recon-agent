// covers: FIN-60, FIN-61, FIN-62

package casefile

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// TestCaseFileJSONMasksEvidenceIDsAndMemos pins the FIN-60 data-model
// invariant for a built CaseFile: JSON serialization must carry no raw PAN or
// memo text in any string field, including EvidenceItem.ID.
func TestCaseFileJSONMasksEvidenceIDsAndMemos(t *testing.T) {
	file := buildFixture(t)

	raw, err := json.Marshal(file)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	text := string(raw)
	forbidden := []string{
		"4111 1111 1111 1111",
		"4111111111111111",
		"customer memo",
		"do not print",
		"keep private",
		"settlement complete",
	}
	for _, value := range forbidden {
		if strings.Contains(text, value) {
			t.Fatalf("case file JSON contains raw value %q", value)
		}
	}

	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	var walk func(path string, value any)
	walk = func(path string, value any) {
		switch typed := value.(type) {
		case string:
			for _, bad := range forbidden {
				if strings.Contains(typed, bad) {
					t.Fatalf("JSON field %s contains raw value %q: %q", path, bad, typed)
				}
			}
		case map[string]any:
			for key, child := range typed {
				walk(path+"."+key, child)
			}
		case []any:
			for index, child := range typed {
				walk(fmt.Sprintf("%s[%d]", path, index), child)
			}
		}
	}
	walk("$", decoded)

	wantIDs := []string{
		"ext:psp_x:[REDACTED-PAN]",
		"ext:psp_x:ref-1",
		"ledger_txn:88888888-8888-4888-8888-888888888888",
	}
	if len(file.Evidence) != len(wantIDs) {
		t.Fatalf("evidence count = %d, want %d", len(file.Evidence), len(wantIDs))
	}
	for index, want := range wantIDs {
		item := file.Evidence[index]
		if item.ID != want {
			t.Fatalf("evidence[%d].ID = %q, want %q", index, item.ID, want)
		}
		if item.SourceRef != want {
			t.Fatalf("evidence[%d].SourceRef = %q, want %q", index, item.SourceRef, want)
		}
	}
	if !strings.Contains(text, `"id":"ext:psp_x:[REDACTED-PAN]"`) {
		t.Fatalf("marshaled case file does not carry the masked evidence id: %s", text)
	}
	if !strings.Contains(text, "[REDACTED-MEMO]") {
		t.Fatal("marshaled case file is missing the memo marker")
	}
}

// TestBuildEvidenceDedupAndOrderUseRawRef proves dedup and canonical ordering
// still follow the raw evidence reference, while the exported ID is masked.
func TestBuildEvidenceDedupAndOrderUseRawRef(t *testing.T) {
	input := loadFixture(t)
	input.Proposals[0].Proposal.Evidence = append(input.Proposals[0].Proposal.Evidence,
		"ext:psp_x:4111111111111111",
		"ext:psp_x:9abc",
		"ext:psp_x:4111 1111 1111 1111",
	)
	file, err := Build(input, newFixtureClock())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	wantIDs := []string{
		"ext:psp_x:[REDACTED-PAN]",
		"ext:psp_x:[REDACTED-PAN]",
		"ext:psp_x:9abc",
		"ext:psp_x:ref-1",
		"ledger_txn:88888888-8888-4888-8888-888888888888",
	}
	if len(file.Evidence) != len(wantIDs) {
		t.Fatalf("evidence count = %d, want %d", len(file.Evidence), len(wantIDs))
	}
	for index, want := range wantIDs {
		item := file.Evidence[index]
		if item.ID != want || item.SourceRef != want {
			t.Fatalf("evidence[%d] = (ID %q, SourceRef %q), want %q",
				index, item.ID, item.SourceRef, want)
		}
		if strings.Contains(item.ID, "4111") || strings.Contains(item.SourceRef, "4111") {
			t.Fatalf("evidence[%d] leaked the raw PAN: ID %q SourceRef %q",
				index, item.ID, item.SourceRef)
		}
	}
}
