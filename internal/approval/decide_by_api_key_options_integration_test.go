//go:build integration

// covers: 13.3

package approval_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/approval"
)

// normalizedUpdate removes proposal-specific identifiers so decisions on
// different proposals can be compared field by field.
func normalizedUpdate(t *testing.T, row outboxRow) map[string]any {
	t.Helper()
	payload := decodeUpdatePayload(t, row)
	delete(payload, "proposal_id")
	delete(payload, "case_id")
	return payload
}

// TestDecideByAPIKeyWithOptionsParity proves the options wrapper resolves the
// approver exactly like DecideByAPIKey and that zero options are indistinguishable
// from the legacy call and from DecideWithOptions with an explicit approver.
func TestDecideByAPIKeyWithOptionsParity(t *testing.T) {
	f := newFixture(t)
	approverID, apiKeyID := f.seedApprover(approverSpec{
		Role:     "approver",
		APIKeyID: strPtr("m5-10-ui-api-key"),
	})

	legacyProposal, _, _ := f.pendingProposal(t)
	wrapperProposal, _, _ := f.pendingProposal(t)
	directProposal, _, _ := f.pendingProposal(t)

	legacy, err := f.service.DecideByAPIKey(context.Background(), legacyProposal,
		approval.DecisionApproved, apiKeyID, "api")
	if err != nil {
		t.Fatalf("DecideByAPIKey: %v", err)
	}
	wrapper, err := f.service.DecideByAPIKeyWithOptions(context.Background(), wrapperProposal,
		approval.DecisionApproved, apiKeyID, "api", approval.DecisionOptions{})
	if err != nil {
		t.Fatalf("DecideByAPIKeyWithOptions: %v", err)
	}
	direct, err := f.service.DecideWithOptions(context.Background(), directProposal,
		approval.DecisionApproved, approverID, "api", approval.DecisionOptions{})
	if err != nil {
		t.Fatalf("DecideWithOptions: %v", err)
	}

	if wrapper.Status != legacy.Status || wrapper.Decision != legacy.Decision ||
		wrapper.ApproverID != legacy.ApproverID || wrapper.Replayed != legacy.Replayed ||
		!wrapper.DecidedAt.Equal(legacy.DecidedAt) {
		t.Fatalf("wrapper result = %+v, want legacy %+v", wrapper, legacy)
	}
	if wrapper.Status != direct.Status || wrapper.Decision != direct.Decision ||
		wrapper.ApproverID != direct.ApproverID || wrapper.Replayed != direct.Replayed ||
		!wrapper.DecidedAt.Equal(direct.DecidedAt) {
		t.Fatalf("wrapper result = %+v, want direct %+v", wrapper, direct)
	}
	if wrapper.ApproverID != approverID {
		t.Fatalf("wrapper approver = %s, want %s", wrapper.ApproverID, approverID)
	}

	legacyUpdates := f.approvalUpdateRows(legacyProposal)
	wrapperUpdates := f.approvalUpdateRows(wrapperProposal)
	directUpdates := f.approvalUpdateRows(directProposal)
	if len(legacyUpdates) != 1 || len(wrapperUpdates) != 1 || len(directUpdates) != 1 {
		t.Fatalf("approval.update rows = %d/%d/%d, want 1 each",
			len(legacyUpdates), len(wrapperUpdates), len(directUpdates))
	}
	legacyPayload := normalizedUpdate(t, legacyUpdates[0])
	if got := normalizedUpdate(t, wrapperUpdates[0]); !reflect.DeepEqual(got, legacyPayload) {
		t.Fatalf("wrapper payload = %+v, want legacy %+v", got, legacyPayload)
	}
	if got := normalizedUpdate(t, directUpdates[0]); !reflect.DeepEqual(got, legacyPayload) {
		t.Fatalf("wrapper payload = %+v, want direct %+v", got, legacyPayload)
	}
	if _, present := normalizedUpdate(t, wrapperUpdates[0])["reason"]; present {
		t.Fatal("zero-option wrapper persisted a reason")
	}

	for _, proposalID := range []string{legacyProposal, wrapperProposal, directProposal} {
		rows := f.approvalRows(proposalID)
		if len(rows) != 1 || rows[0].ApproverID != approverID ||
			rows[0].Channel != "api" || rows[0].Decision != "approved" {
			t.Fatalf("approval rows for %s = %+v, want one api/approved by %s",
				proposalID, rows, approverID)
		}
	}
}

// TestDecideByAPIKeyWithOptionsPersistsReason proves the handler path can pass
// a rejection reason and source through the wrapper to the real decision path:
// the trimmed reason lands in the transition/audit/outbox rows and the channel
// records the source.
func TestDecideByAPIKeyWithOptionsPersistsReason(t *testing.T) {
	f := newFixture(t)
	proposalID, _, _ := f.pendingProposal(t)
	approverID, apiKeyID := f.seedApprover(approverSpec{
		Role:     "approver",
		APIKeyID: strPtr("m5-10-ui-reason-key"),
	})
	auditsBefore := len(f.audits(proposalID))

	result, err := f.service.DecideByAPIKeyWithOptions(context.Background(), proposalID,
		approval.DecisionRejected, apiKeyID, "ui",
		approval.DecisionOptions{Reason: "  fee disputed  "})
	if err != nil {
		t.Fatalf("DecideByAPIKeyWithOptions: %v", err)
	}
	if result.Status != "rejected" || result.Decision != approval.DecisionRejected ||
		result.ApproverID != approverID || result.Replayed {
		t.Fatalf("result = %+v, want a fresh rejected decision by %s", result, approverID)
	}

	rows := f.approvalRows(proposalID)
	if len(rows) != 1 || rows[0].Channel != "ui" || rows[0].ApproverID != approverID ||
		rows[0].Decision != "rejected" {
		t.Fatalf("approval rows = %+v, want one ui/rejected by %s", rows, approverID)
	}

	audits := f.audits(proposalID)
	if len(audits) != auditsBefore+2 {
		t.Fatalf("audit rows = %d, want %d decision writes", len(audits), auditsBefore+2)
	}
	transitionAfter := decodeObject(t, audits[auditsBefore].After)
	if transitionAfter["status"] != "rejected" || transitionAfter["reason"] != "fee disputed" {
		t.Fatalf("transition after = %+v, want rejected/fee disputed", transitionAfter)
	}
	decided := audits[auditsBefore+1]
	if decided.Action != approval.ActionApprovalDecided {
		t.Fatalf("decision audit action = %q, want %s", decided.Action, approval.ActionApprovalDecided)
	}
	decidedAfter := decodeObject(t, decided.After)
	if decidedAfter["source"] != "ui" || decidedAfter["reason"] != "fee disputed" ||
		decidedAfter["approver_id"] != approverID {
		t.Fatalf("decision audit after = %+v, want ui/fee disputed/%s", decidedAfter, approverID)
	}

	updates := f.approvalUpdateRows(proposalID)
	if len(updates) != 1 {
		t.Fatalf("approval.update rows = %d, want 1", len(updates))
	}
	payload := decodeUpdatePayload(t, updates[0])
	if payload["reason"] != "fee disputed" || payload["source"] != "ui" ||
		payload["approver_id"] != approverID {
		t.Fatalf("approval.update payload = %+v, want ui/fee disputed/%s", payload, approverID)
	}

	// A repeated click is a replay: no second approval row and no extra audit.
	replayed, err := f.service.DecideByAPIKeyWithOptions(context.Background(), proposalID,
		approval.DecisionRejected, apiKeyID, "ui",
		approval.DecisionOptions{Reason: "  fee disputed  "})
	if err != nil {
		t.Fatalf("replayed DecideByAPIKeyWithOptions: %v", err)
	}
	if !replayed.Replayed || replayed.ApproverID != approverID || replayed.Status != "rejected" {
		t.Fatalf("replayed result = %+v, want replayed rejected by %s", replayed, approverID)
	}
	if rows := f.approvalRows(proposalID); len(rows) != 1 {
		t.Fatalf("approval rows after replay = %d, want 1", len(rows))
	}
	if got := len(f.audits(proposalID)); got != len(audits) {
		t.Fatalf("audit rows after replay = %d, want %d", got, len(audits))
	}
}

// TestDecideByAPIKeyWithOptionsTypedErrors keeps the wrapper's pre-delegation
// errors identical to the legacy API-key path and leaves the proposal alone.
func TestDecideByAPIKeyWithOptionsTypedErrors(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		role    string
		active  *bool
		seed    bool
		wantErr error
	}{
		{name: "unknown key", apiKey: "m5-10-missing-key", wantErr: approval.ErrApproverNotFound},
		{name: "inactive approver", apiKey: "m5-10-inactive-key", active: boolPtr(false), seed: true, wantErr: approval.ErrApproverInactive},
		{name: "viewer approver", apiKey: "m5-10-viewer-key", role: "viewer", seed: true, wantErr: approval.ErrApproverRole},
		{name: "empty key", apiKey: "   ", wantErr: approval.ErrInvalidRequest},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			proposalID, _, _ := f.pendingProposal(t)
			if tc.seed {
				role := tc.role
				if role == "" {
					role = "approver"
				}
				f.seedApprover(approverSpec{
					Role:     role,
					Active:   tc.active,
					APIKeyID: strPtr(tc.apiKey),
				})
			}
			_, err := f.service.DecideByAPIKeyWithOptions(context.Background(), proposalID,
				approval.DecisionApproved, tc.apiKey, "ui", approval.DecisionOptions{})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DecideByAPIKeyWithOptions error = %v, want %v", err, tc.wantErr)
			}
			assertNoDecisionWrites(t, f, proposalID, "pending_approval", 1)
		})
	}
}
