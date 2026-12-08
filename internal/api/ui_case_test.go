// covers: 13.3
package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/cases"
)

func uiCasePath(caseID string) string { return uiCasePrefix + caseID }
func uiCaseFilePath(caseID string) string {
	return uiCasePrefix + caseID + "/file"
}

func TestUICaseShellMetadataFormsAndFileLink(t *testing.T) {
	h := newUIHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()
	cookie, _ := loginCookie(t, h, testApproverKey)
	h.store.byCase = map[string][]PendingProposal{
		testCaseID: {queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-time.Hour))},
	}

	resp := h.do(http.MethodGet, uiCasePath(testCaseID), "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	body := bodyOf(t, resp)
	for _, want := range []string{
		testCaseID,
		"resolved",
		"Open case file",
		uiCaseFilePath(testCaseID),
		"/ui/proposals/" + testDecisionProposalID + "/decision",
		`name="decision"`,
		`name="_csrf"`,
		"Pending proposals",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("case shell missing %q\n%s", want, body)
		}
	}
	if strings.Contains(body, "<iframe") {
		t.Fatal("case shell embedded an iframe")
	}
	if strings.Contains(body, `src="http`) {
		t.Fatal("case shell referenced an external script")
	}
	if h.caseFile.got != testCaseID || h.store.gotCaseID != testCaseID {
		t.Fatalf("case reads = %q/%q, want %q", h.caseFile.got, h.store.gotCaseID, testCaseID)
	}
}

func TestUICaseShellViewerHasNoForms(t *testing.T) {
	h := newUIHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()
	cookie, _ := loginCookie(t, h, testViewerKey)
	h.store.byCase = map[string][]PendingProposal{
		testCaseID: {queueItem(testDecisionProposalID, testCaseID, testClockTime.Add(-time.Hour))},
	}
	body := bodyOf(t, h.do(http.MethodGet, uiCasePath(testCaseID), "", "", []*http.Cookie{cookie}, nil))
	if strings.Contains(body, `name="decision"`) {
		t.Fatal("viewer case shell rendered decision forms")
	}
	if !strings.Contains(body, "read only") {
		t.Fatal("viewer case shell did not mark the row read only")
	}
}

func TestUICaseShellEmptyPending(t *testing.T) {
	h := newUIHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()
	cookie, _ := loginCookie(t, h, testApproverKey)
	body := bodyOf(t, h.do(http.MethodGet, uiCasePath(testCaseID), "", "", []*http.Cookie{cookie}, nil))
	if !strings.Contains(body, "No proposals are pending approval for this case.") {
		t.Fatalf("case empty state missing:\n%s", body)
	}
}

func TestUICaseInvalidAndUnknown(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)

	resp := h.do(http.MethodGet, uiCasePath("not-a-uuid"), "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed case id status = %d, want 400", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)
	if h.caseFile.calls != 0 || h.store.byCaseCalls != 0 {
		t.Fatal("malformed case id reached the store")
	}

	h.caseFile.err = cases.ErrCaseNotFound
	resp = h.do(http.MethodGet, uiCasePath(testCaseID), "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown case status = %d, want 404", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	if h.store.byCaseCalls != 0 {
		t.Fatal("unknown case read pending proposals")
	}
	_ = bodyOf(t, resp)
}

func TestUICaseFileRendersRedactedDocument(t *testing.T) {
	h := newUIHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()
	cookie, _ := loginCookie(t, h, testApproverKey)

	resp := h.do(http.MethodGet, uiCaseFilePath(testCaseID), "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if got := resp.Header.Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q", got)
	}
	if got := resp.Header.Get("Content-Security-Policy"); got != uiCaseFileContentSecurityPolicy {
		t.Fatalf("case-file CSP = %q", got)
	}
	if !strings.Contains(uiCaseFileContentSecurityPolicy, "style-src 'self' 'unsafe-inline'") {
		t.Fatal("case-file CSP is missing the documented inline-style exception")
	}
	if strings.Contains(uiCaseFileContentSecurityPolicy, "script-src 'unsafe-inline'") {
		t.Fatal("case-file CSP allows inline scripts")
	}
	body := bodyOf(t, resp)
	for _, want := range []string{"[REDACTED-PAN]", testCaseID} {
		if !strings.Contains(body, want) {
			t.Errorf("case file missing %q", want)
		}
	}
	for _, forbidden := range []string{"4111 1111 1111 1111", "<script>alert(1)</script>"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("case file contains unredacted %q", forbidden)
		}
	}
	if h.caseFile.got != testCaseID {
		t.Fatalf("case read = %q, want %q", h.caseFile.got, testCaseID)
	}
}

func TestUICaseFileInvalidAndUnknown(t *testing.T) {
	h := newUIHarness(t, nil)
	cookie, _ := loginCookie(t, h, testApproverKey)

	resp := h.do(http.MethodGet, uiCaseFilePath("bad-id"), "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed case-file id status = %d, want 400", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)

	h.caseFile.err = cases.ErrCaseNotFound
	resp = h.do(http.MethodGet, uiCaseFilePath(testCaseID), "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown case-file status = %d, want 404", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)
}

func TestUICaseFileRequiresSession(t *testing.T) {
	h := newUIHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()
	resp := h.do(http.MethodGet, uiCaseFilePath(testCaseID), "", "", nil, nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiLoginPath {
		t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiLoginPath)
	}
	_ = bodyOf(t, resp)
	if h.caseFile.calls != 0 {
		t.Fatal("case file was read without a session")
	}
}

func TestUICaseFileUsesInjectedClock(t *testing.T) {
	h := newUIHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()
	cookie, _ := loginCookie(t, h, testApproverKey)
	body := bodyOf(t, h.do(http.MethodGet, uiCaseFilePath(testCaseID), "", "", []*http.Cookie{cookie}, nil))
	if !strings.Contains(body, testClockTime.Format(time.RFC3339)) {
		t.Fatalf("case file generated_at does not use the fake clock:\n%s", body)
	}
}
