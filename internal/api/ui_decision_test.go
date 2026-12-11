// covers: 13.3
package api

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/approval"
)

func decisionSummary() PendingProposal {
	return PendingProposal{
		ID:         testDecisionProposalID,
		CaseID:     testCaseID,
		Type:       "adjustment",
		RiskTier:   "T1",
		Confidence: 0.9,
		CreatedAt:  testClockTime.Add(-time.Hour),
		CaseStatus: "open",
	}
}

func decisionForm(csrf, decision, reason string) (string, string) {
	values := url.Values{
		uiCSRFFormField: {csrf},
		"decision":      {decision},
	}
	if reason != "" {
		values.Set("reason", reason)
	}
	return values.Encode(), "application/x-www-form-urlencoded"
}

func postUIDecision(t *testing.T, h *uiHarness, cookie *http.Cookie, csrf, decision, reason string, htmx bool) *http.Response {
	t.Helper()
	body, contentType := decisionForm(csrf, decision, reason)
	resp := h.do(http.MethodPost, "/ui/proposals/"+testDecisionProposalID+"/decision",
		body, contentType, []*http.Cookie{cookie}, func(r *http.Request) {
			if htmx {
				r.Header.Set("HX-Request", "true")
			}
		})
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func TestUIDecisionApproveHTMX(t *testing.T) {
	h := newUIHarness(t, nil)
	h.store.summary = decisionSummary()
	h.decisions.result = approval.DecisionResult{
		ProposalID: testDecisionProposalID,
		Status:     "approved",
		Decision:   approval.DecisionApproved,
		ApproverID: "approver-uuid",
		DecidedAt:  testClockTime,
	}
	cookie, session := loginCookie(t, h, testApproverKey)

	resp := postUIDecision(t, h, cookie, session.CSRF, "approved", "  fee disputed  ", true)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	body := bodyOf(t, resp)
	if !strings.Contains(body, "Approved. Decision recorded.") {
		t.Fatalf("success partial missing:\n%s", body)
	}
	if !strings.Contains(body, "/ui/cases/"+testCaseID+"?recorded=1") {
		t.Fatalf("success partial has no case link:\n%s", body)
	}
	if h.decisions.calls != 1 {
		t.Fatalf("service calls = %d, want 1", h.decisions.calls)
	}
	if h.decisions.gotProposalID != testDecisionProposalID ||
		h.decisions.gotDecision != approval.DecisionApproved ||
		h.decisions.gotAPIKeyID != "dev-approver" ||
		h.decisions.gotSource != decisionSourceUI {
		t.Fatalf("service args = %+v", h.decisions)
	}
	if h.decisions.gotOptions.Reason != "fee disputed" {
		t.Fatalf("reason = %q, want trimmed fee disputed", h.decisions.gotOptions.Reason)
	}
	if h.store.summaryCalls != 1 || h.store.gotProposal != testDecisionProposalID {
		t.Fatalf("summary pre-read = %d/%q", h.store.summaryCalls, h.store.gotProposal)
	}
}

func TestUIDecisionRejectAndPlainRedirect(t *testing.T) {
	h := newUIHarness(t, nil)
	h.store.summary = decisionSummary()
	h.decisions.result = approval.DecisionResult{
		ProposalID: testDecisionProposalID,
		Status:     "rejected",
		Decision:   approval.DecisionRejected,
		ApproverID: "approver-uuid",
		DecidedAt:  testClockTime,
	}
	cookie, session := loginCookie(t, h, testApproverKey)

	resp := postUIDecision(t, h, cookie, session.CSRF, "rejected", "", false)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", resp.StatusCode)
	}
	want := uiCasePath(testCaseID) + "?recorded=1"
	if got := resp.Header.Get("Location"); got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}
	if h.decisions.gotDecision != approval.DecisionRejected || h.decisions.gotOptions.Reason != "" {
		t.Fatalf("service args = %+v", h.decisions)
	}
	_ = bodyOf(t, resp)
}

func TestUIDecisionReplay(t *testing.T) {
	h := newUIHarness(t, nil)
	h.store.summary = decisionSummary()
	h.decisions.result = approval.DecisionResult{
		ProposalID: testDecisionProposalID,
		Status:     "approved",
		Decision:   approval.DecisionApproved,
		Replayed:   true,
	}
	cookie, session := loginCookie(t, h, testApproverKey)

	body := bodyOf(t, postUIDecision(t, h, cookie, session.CSRF, "approved", "", true))
	if !strings.Contains(body, "Decision already recorded.") {
		t.Fatalf("replay partial missing:\n%s", body)
	}

	resp := postUIDecision(t, h, cookie, session.CSRF, "approved", "", false)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiCasePath(testCaseID)+"?recorded=1" {
		t.Fatalf("replay status/Location = %d/%q", resp.StatusCode, resp.Header.Get("Location"))
	}
	_ = bodyOf(t, resp)
}

func TestUIDecisionCSRFAndRoleNeverCallService(t *testing.T) {
	t.Run("missing csrf", func(t *testing.T) {
		h := newUIHarness(t, nil)
		h.store.summary = decisionSummary()
		cookie, _ := loginCookie(t, h, testApproverKey)
		body, contentType := decisionForm("", "approved", "")
		for _, htmx := range []bool{false, true} {
			resp := h.do(http.MethodPost, "/ui/proposals/"+testDecisionProposalID+"/decision",
				body, contentType, []*http.Cookie{cookie}, func(r *http.Request) {
					if htmx {
						r.Header.Set("HX-Request", "true")
					}
				})
			if resp.StatusCode != http.StatusForbidden {
				t.Fatalf("htmx=%v status = %d, want 403", htmx, resp.StatusCode)
			}
			assertUIResponseHeaders(t, resp)
			_ = bodyOf(t, resp)
		}
		if h.store.summaryCalls != 0 || h.decisions.calls != 0 {
			t.Fatalf("pre-service calls = summary %d service %d, want 0", h.store.summaryCalls, h.decisions.calls)
		}
	})

	t.Run("cross origin", func(t *testing.T) {
		h := newUIHarness(t, nil)
		h.store.summary = decisionSummary()
		cookie, session := loginCookie(t, h, testApproverKey)
		body, contentType := decisionForm(session.CSRF, "approved", "")
		resp := h.do(http.MethodPost, "/ui/proposals/"+testDecisionProposalID+"/decision",
			body, contentType, []*http.Cookie{cookie}, func(r *http.Request) {
				r.Header.Set("Origin", "https://evil.example")
			})
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", resp.StatusCode)
		}
		_ = bodyOf(t, resp)
		if h.store.summaryCalls != 0 || h.decisions.calls != 0 {
			t.Fatal("cross-origin decision reached pre-service reads")
		}
	})

	t.Run("viewer", func(t *testing.T) {
		h := newUIHarness(t, nil)
		h.store.summary = decisionSummary()
		cookie, session := loginCookie(t, h, testViewerKey)
		for _, htmx := range []bool{false, true} {
			resp := postUIDecision(t, h, cookie, session.CSRF, "approved", "", htmx)
			if resp.StatusCode != http.StatusForbidden {
				t.Fatalf("htmx=%v status = %d, want 403", htmx, resp.StatusCode)
			}
			assertUIResponseHeaders(t, resp)
			_ = bodyOf(t, resp)
		}
		if h.store.summaryCalls != 0 || h.decisions.calls != 0 {
			t.Fatalf("viewer pre-service calls = summary %d service %d, want 0", h.store.summaryCalls, h.decisions.calls)
		}
	})
}

func TestUIDecisionPreReadAndValidation(t *testing.T) {
	t.Run("unknown proposal htmx", func(t *testing.T) {
		h := newUIHarness(t, nil)
		h.store.summaryErr = ErrProposalSummaryNotFound
		cookie, session := loginCookie(t, h, testApproverKey)
		resp := postUIDecision(t, h, cookie, session.CSRF, "approved", "", true)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200 partial", resp.StatusCode)
		}
		body := bodyOf(t, resp)
		if !strings.Contains(body, "Proposal not found.") {
			t.Fatalf("partial missing not-found message:\n%s", body)
		}
		if h.decisions.calls != 0 {
			t.Fatal("unknown proposal reached the decision service")
		}
	})

	t.Run("unknown proposal full", func(t *testing.T) {
		h := newUIHarness(t, nil)
		h.store.summaryErr = ErrProposalSummaryNotFound
		cookie, session := loginCookie(t, h, testApproverKey)
		resp := postUIDecision(t, h, cookie, session.CSRF, "approved", "", false)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
		assertUIResponseHeaders(t, resp)
		_ = bodyOf(t, resp)
		if h.decisions.calls != 0 {
			t.Fatal("unknown proposal reached the decision service")
		}
	})

	t.Run("malformed id", func(t *testing.T) {
		h := newUIHarness(t, nil)
		cookie, session := loginCookie(t, h, testApproverKey)
		body, contentType := decisionForm(session.CSRF, "approved", "")
		resp := h.do(http.MethodPost, "/ui/proposals/not-a-uuid/decision",
			body, contentType, []*http.Cookie{cookie}, nil)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		_ = bodyOf(t, resp)
		if h.store.summaryCalls != 0 || h.decisions.calls != 0 {
			t.Fatal("malformed id reached reads")
		}
	})

	t.Run("invalid decision", func(t *testing.T) {
		h := newUIHarness(t, nil)
		h.store.summary = decisionSummary()
		cookie, session := loginCookie(t, h, testApproverKey)
		resp := postUIDecision(t, h, cookie, session.CSRF, "maybe", "", false)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		_ = bodyOf(t, resp)
		if h.store.summaryCalls != 1 {
			t.Fatalf("summary calls = %d, want 1 before enum parse", h.store.summaryCalls)
		}
		if h.decisions.calls != 0 {
			t.Fatal("invalid decision reached the service")
		}
	})
}

func TestUIDecisionServiceErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantText   string
	}{
		{"proposal not found", approval.ErrProposalNotFound, http.StatusNotFound, "Proposal not found."},
		{"not pending", approval.ErrNotPending, http.StatusConflict, "The proposal cannot accept this decision."},
		{"expired", approval.ErrExpired, http.StatusConflict, "The proposal cannot accept this decision."},
		{"conflict", approval.ErrDecisionConflict, http.StatusConflict, "The proposal cannot accept this decision."},
		{"co-maker", approval.ErrCoMaker, http.StatusConflict, "The proposal cannot accept this decision."},
		{"approver missing", approval.ErrApproverNotFound, http.StatusForbidden, "You are not allowed to decide this proposal."},
		{"approver role", approval.ErrApproverRole, http.StatusForbidden, "You are not allowed to decide this proposal."},
		{"approver inactive", approval.ErrApproverInactive, http.StatusForbidden, "You are not allowed to decide this proposal."},
		{"invalid request", approval.ErrInvalidRequest, http.StatusBadRequest, "The decision request is invalid."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newUIHarness(t, nil)
			h.store.summary = decisionSummary()
			h.decisions.err = test.err
			cookie, session := loginCookie(t, h, testApproverKey)

			resp := postUIDecision(t, h, cookie, session.CSRF, "approved", "", true)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("htmx status = %d, want 200 partial", resp.StatusCode)
			}
			body := bodyOf(t, resp)
			if !strings.Contains(body, test.wantText) {
				t.Fatalf("partial missing %q:\n%s", test.wantText, body)
			}

			resp = postUIDecision(t, h, cookie, session.CSRF, "approved", "", false)
			if resp.StatusCode != test.wantStatus {
				t.Fatalf("full status = %d, want %d", resp.StatusCode, test.wantStatus)
			}
			assertUIResponseHeaders(t, resp)
			_ = bodyOf(t, resp)
			if h.decisions.calls != 2 {
				t.Fatalf("service calls = %d, want 2", h.decisions.calls)
			}
		})
	}
}

func TestUIDecisionUnexpectedErrorIs500(t *testing.T) {
	h := newUIHarness(t, nil)
	h.store.summary = decisionSummary()
	h.decisions.err = errors.New("unexpected internal failure")
	cookie, session := loginCookie(t, h, testApproverKey)
	resp := postUIDecision(t, h, cookie, session.CSRF, "approved", "", true)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 even for htmx", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	body := bodyOf(t, resp)
	if strings.Contains(body, "unexpected internal failure") {
		t.Fatal("unexpected error text leaked")
	}
}

func TestUIDecisionFormBoundsAndMethod(t *testing.T) {
	h := newUIHarness(t, nil)
	h.store.summary = decisionSummary()
	cookie, session := loginCookie(t, h, testApproverKey)

	body, _ := decisionForm(session.CSRF, "approved", "")
	resp := h.do(http.MethodPost, "/ui/proposals/"+testDecisionProposalID+"/decision",
		body, "application/json", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("wrong content-type status = %d, want 415", resp.StatusCode)
	}
	_ = bodyOf(t, resp)

	oversized, contentType := decisionForm(session.CSRF, "approved", strings.Repeat("a", uiMaxFormBytes))
	resp = h.do(http.MethodPost, "/ui/proposals/"+testDecisionProposalID+"/decision",
		oversized, contentType, []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized status = %d, want 413", resp.StatusCode)
	}
	_ = bodyOf(t, resp)
	if h.decisions.calls != 0 {
		t.Fatal("bounded form failure reached the service")
	}

	resp = h.do(http.MethodGet, "/ui/proposals/"+testDecisionProposalID+"/decision",
		"", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d, want 405", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)
}

func TestUIDecisionRequiresSession(t *testing.T) {
	h := newUIHarness(t, nil)
	body, contentType := decisionForm("csrf", "approved", "")
	resp := h.do(http.MethodPost, "/ui/proposals/"+testDecisionProposalID+"/decision",
		body, contentType, nil, nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiLoginPath {
		t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiLoginPath)
	}
	_ = bodyOf(t, resp)
	if h.store.summaryCalls != 0 || h.decisions.calls != 0 {
		t.Fatal("decision without session reached reads")
	}
}
