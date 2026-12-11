//go:build integration

// covers: 13.3

package api

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestUIPostgresStoreQueueIntegration exercises the exact spec section 8 SQL
// through the real recon_app pool: pending-only filtering, deterministic order,
// the limit, the COALESCE risk tier, and summary-only fields.
func TestUIPostgresStoreQueueIntegration(t *testing.T) {
	f := newAPIFixture(t)
	full, emptyCaseID := seedCases(t, f)
	ctx := context.Background()
	store := NewPostgresStore(f.app.Pool)

	olderCreated := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	var olderRunID string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at)
		 VALUES ($1::uuid, 'test-model', 'v1', $2) RETURNING id::text`,
		emptyCaseID, olderCreated).Scan(&olderRunID); err != nil {
		t.Fatalf("seed older agent run: %v", err)
	}
	var olderProposalID string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO proposals (case_id, agent_run_id, type, payload, rationale, evidence,
		                        confidence, risk_tier, status, state_hash, idempotency_key, created_at)
		 VALUES ($1::uuid, $2::uuid, 'write_off', '{}'::jsonb,
		         'older rationale 4111 1111 1111 1111', '[]'::jsonb, 0.5, NULL,
		         'pending_approval', 'state-older', 'idem-ui-older', $3)
		 RETURNING id::text`, emptyCaseID, olderRunID, olderCreated).Scan(&olderProposalID); err != nil {
		t.Fatalf("seed older pending proposal: %v", err)
	}
	// A rejected row proves the pending filter is not applied in Go.
	var rejectedRunID string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at)
		 VALUES ($1::uuid, 'test-model', 'v1', $2) RETURNING id::text`,
		full.caseID, olderCreated.Add(30*time.Minute)).Scan(&rejectedRunID); err != nil {
		t.Fatalf("seed rejected agent run: %v", err)
	}
	if _, err := f.db.Pool.Exec(ctx,
		`INSERT INTO proposals (case_id, agent_run_id, type, payload, rationale, evidence,
		                        confidence, risk_tier, status, state_hash, idempotency_key, created_at)
		 VALUES ($1::uuid, $2::uuid, 'adjustment', '{}'::jsonb, 'decided already',
		         '[]'::jsonb, 0.9, 'T1', 'rejected', 'state-rejected', 'idem-ui-rejected', $3)`,
		full.caseID, rejectedRunID, olderCreated.Add(30*time.Minute)); err != nil {
		t.Fatalf("seed rejected proposal: %v", err)
	}

	items, err := store.ListPendingProposals(ctx, 100)
	if err != nil {
		t.Fatalf("ListPendingProposals: %v", err)
	}
	if len(items) != 2 || items[0].ID != olderProposalID || items[1].ID != full.proposalID {
		t.Fatalf("pending order = %+v, want older then seeded pending", items)
	}
	if items[0].RiskTier != "unset" || items[0].Confidence != 0.5 ||
		items[0].CaseStatus != "open" || items[0].ExpiresAt != nil {
		t.Fatalf("older row = %+v", items[0])
	}
	if items[0].Rationale != "older rationale 4111 1111 1111 1111" {
		t.Fatalf("store must return raw rationale for presentation redaction: %q", items[0].Rationale)
	}

	limited, err := store.ListPendingProposals(ctx, 1)
	if err != nil {
		t.Fatalf("ListPendingProposals limit: %v", err)
	}
	if len(limited) != 1 || limited[0].ID != olderProposalID {
		t.Fatalf("limit 1 = %+v, want the oldest row", limited)
	}

	byCase, err := store.ListPendingProposalsByCase(ctx, full.caseID)
	if err != nil {
		t.Fatalf("ListPendingProposalsByCase: %v", err)
	}
	if len(byCase) != 1 || byCase[0].ID != full.proposalID {
		t.Fatalf("by case = %+v, want only the pending full proposal", byCase)
	}
	if byCase[0].RiskTier != "T1" || byCase[0].Confidence != 0.87 {
		t.Fatalf("full row = %+v", byCase[0])
	}

	summary, err := store.GetProposalSummary(ctx, full.proposalID)
	if err != nil {
		t.Fatalf("GetProposalSummary: %v", err)
	}
	if summary.ID != full.proposalID || summary.CaseID != full.caseID ||
		summary.CaseStatus != "open" || summary.Type != "adjustment" {
		t.Fatalf("summary = %+v", summary)
	}

	// A decided proposal is still summarizable for replay routing.
	if _, err := store.GetProposalSummary(ctx, olderProposalID); err != nil {
		t.Fatalf("GetProposalSummary(pending): %v", err)
	}
	if _, err := store.GetProposalSummary(ctx, "00000000-0000-4000-8000-000000000099"); !errors.Is(err, ErrProposalSummaryNotFound) {
		t.Fatalf("unknown summary error = %v, want ErrProposalSummaryNotFound", err)
	}
}
