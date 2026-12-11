// covers: 13.3
package api

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

const (
	uiTestCaseID2     = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	uiTestProposalID2 = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

func loginCookie(t *testing.T, h *uiHarness, apiKey string) (*http.Cookie, uiSession) {
	t.Helper()
	resp, cookie := h.login(t, apiKey, nil)
	if resp.StatusCode != http.StatusSeeOther || cookie == nil {
		t.Fatalf("login status/cookie = %d/%v, want 303 with session", resp.StatusCode, cookie)
	}
	session, ok := h.api.ui.sessions.lookup(cookie.Value)
	if !ok {
		t.Fatal("login session not found")
	}
	return cookie, session
}

func queueItem(id, caseID string, created time.Time) PendingProposal {
	tier := "T1"
	return PendingProposal{
		ID:         id,
		CaseID:     caseID,
		Type:       "adjustment",
		RiskTier:   tier,
		Confidence: 0.875,
		Rationale:  "fee variance on card 4111 1111 1111 1111",
		CreatedAt:  created,
		ExpiresAt:  ptrTime(created.Add(5 * time.Hour)),
		CaseStatus: "open",
	}
}

func ptrTime(value time.Time) *time.Time { return &value }

func TestUIQueueOrderingFieldsAndLimit(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)
	older := queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-2*time.Hour))
	newer := queueItem(uiTestProposalID2, uiTestCaseID2, testClockTime.Add(-30*time.Minute))
	h.store.pending = []PendingProposal{older, newer}

	resp := h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	if h.store.listCalls != 1 || h.store.gotLimit != uiQueueLimit {
		t.Fatalf("store list = calls %d limit %d, want 1/%d", h.store.listCalls, h.store.gotLimit, uiQueueLimit)
	}
	body := bodyOf(t, resp)
	first := strings.Index(body, "bbbbbbbb")
	second := strings.Index(body, "dddddddd")
	if first < 0 || second < 0 || first > second {
		t.Fatalf("queue is not oldest-first: first=%d second=%d\n%s", first, second, body)
	}
	for _, want := range []string{
		"/ui/cases/" + testCaseID,
		"adjustment",
		"T1",
		"87.5%",
		"2h ago",
		"expires in 4h 30m",
		"[REDACTED-PAN]",
		`name="decision"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("queue missing %q\n%s", want, body)
		}
	}
	if strings.Contains(body, "4111 1111 1111 1111") {
		t.Fatal("queue rendered an unredacted PAN")
	}
}

func TestUIQueueEmptyState(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testViewerKey)
	resp := h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := bodyOf(t, resp)
	if !strings.Contains(body, "No proposals are pending approval.") {
		t.Fatalf("empty state missing:\n%s", body)
	}
	if strings.Contains(body, "<table>") {
		t.Fatal("empty queue rendered a table")
	}
}

func TestUIQueueRationaleTruncation(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)
	item := queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-time.Minute))
	item.Rationale = strings.Repeat("é", uiQueueRationaleRunes+40)
	h.store.pending = []PendingProposal{item}

	body := bodyOf(t, h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil))
	if strings.Contains(body, strings.Repeat("é", uiQueueRationaleRunes+1)) {
		t.Fatal("queue rendered more than the 160-rune rationale cap")
	}
	if !strings.Contains(body, strings.Repeat("é", uiQueueRationaleRunes)) {
		t.Fatal("queue lost the truncated rationale prefix")
	}
}

func TestUIQueueExpiredRowBadgeAndNoForms(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)
	expired := queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-3*time.Hour))
	expired.ExpiresAt = ptrTime(testClockTime.Add(-time.Minute))
	h.store.pending = []PendingProposal{expired}

	body := bodyOf(t, h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil))
	if !strings.Contains(body, `class="badge-expired">expired`) {
		t.Fatalf("expired badge missing:\n%s", body)
	}
	if strings.Contains(body, `name="decision"`) {
		t.Fatal("expired pending row rendered decision buttons")
	}
	if !strings.Contains(body, "read only") {
		t.Fatal("expired row is not marked read only")
	}
}

func TestUIQueueRoleGating(t *testing.T) {
	for _, test := range []struct {
		name      string
		key       string
		wantForms bool
		wantRole  string
	}{
		{"viewer", testViewerKey, false, "viewer"},
		{"approver", testApproverKey, true, "approver"},
		{"admin", testAdminKey, true, "admin"},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newUIHarness(t, nil)
			cookie, _ := loginCookie(t, h, test.key)
			h.store.pending = []PendingProposal{
				queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-time.Hour)),
			}
			body := bodyOf(t, h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil))
			if got := strings.Contains(body, `name="decision"`); got != test.wantForms {
				t.Fatalf("decision form present = %v, want %v", got, test.wantForms)
			}
			if !strings.Contains(body, test.wantRole) {
				t.Fatalf("role %q missing from page", test.wantRole)
			}
		})
	}
}

func TestUIQueueEscapesMaliciousText(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)
	item := queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-time.Hour))
	item.Type = `<script>alert("type")</script>`
	item.Rationale = `<img src=x onerror=alert(1)> 4111 1111 1111 1111`
	h.store.pending = []PendingProposal{item}

	body := bodyOf(t, h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil))
	if strings.Contains(body, `<script>alert("type")</script>`) {
		t.Fatal("queue rendered raw script markup")
	}
	if strings.Contains(body, `<img src=x`) {
		t.Fatal("queue rendered raw image markup")
	}
	for _, want := range []string{`&lt;script&gt;`, `&lt;img src=x`, `[REDACTED-PAN]`} {
		if !strings.Contains(body, want) {
			t.Errorf("escaped/redacted output missing %q\n%s", want, body)
		}
	}
}

func TestUIQueueRequiresSession(t *testing.T) {
	h := newUIHarness(t, nil)
	resp := h.do(http.MethodGet, "/ui/queue", "", "", nil, nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiLoginPath {
		t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiLoginPath)
	}
	_ = bodyOf(t, resp)
	if h.store.listCalls != 0 {
		t.Fatal("queue store was read without a session")
	}
}

func TestUIQueueStoreError(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)
	h.store.listErr = errors.New("database unavailable")
	resp := h.do(http.MethodGet, "/ui/queue", "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	body := bodyOf(t, resp)
	if strings.Contains(body, "database unavailable") {
		t.Fatal("queue leaked the store error")
	}
}
