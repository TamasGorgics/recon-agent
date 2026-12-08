//go:build integration

// covers: 13.3

package api

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/config"
)

// uiRoundTripCSRFInput extracts the hidden synchronizer token from a UI form.
// Every form on a page carries the same session token.
var uiRoundTripCSRFInput = regexp.MustCompile(`name="_csrf" value="([^"]+)"`)

// uiRoundTripClient is a cookie-jar-backed HTTP client for the real UI server.
// Redirects are not followed so tests can assert the 303 targets explicitly.
type uiRoundTripClient struct {
	t       *testing.T
	baseURL string
	client  *http.Client
}

func newUIRoundTripClient(t *testing.T, baseURL string) *uiRoundTripClient {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("new cookie jar: %v", err)
	}
	return &uiRoundTripClient{
		t:       t,
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Jar: jar,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// do issues one request and returns the response plus the full body. The
// Origin header matches the test server so the same-origin guard is exercised.
func (c *uiRoundTripClient) do(method, path string, form url.Values) (*http.Response, string) {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		c.t.Fatalf("new %s %s request: %v", method, path, err)
	}
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	request.Header.Set("Origin", c.baseURL)
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	response, err := c.client.Do(request)
	if err != nil {
		c.t.Fatalf("do %s %s: %v", method, path, err)
	}
	data, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		c.t.Fatalf("read %s %s body: %v", method, path, err)
	}
	return response, string(data)
}

func uiRoundTripCSRF(t *testing.T, body string) string {
	t.Helper()
	match := uiRoundTripCSRFInput.FindStringSubmatch(body)
	if len(match) != 2 {
		t.Fatalf("page has no hidden _csrf field:\n%s", body)
	}
	return match[1]
}

// loginUI drives GET form -> POST login through the real router and returns the
// session cookie for flag assertions.
func loginUI(t *testing.T, client *uiRoundTripClient, apiKey string) *http.Cookie {
	t.Helper()
	response, body := client.do(http.MethodGet, uiLoginPath, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET login status = %d, want 200", response.StatusCode)
	}
	loginCSRF := uiRoundTripCSRF(t, body)

	response, body = client.do(http.MethodPost, uiLoginPath, url.Values{
		uiCSRFFormField: {loginCSRF},
		"api_key":       {apiKey},
	})
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("POST login status = %d, want 303; body=%s", response.StatusCode, body)
	}
	if location := response.Header.Get("Location"); location != uiQueuePath {
		t.Fatalf("POST login Location = %q, want %q", location, uiQueuePath)
	}
	var session *http.Cookie
	for _, cookie := range response.Cookies() {
		if cookie.Name == uiSessionCookieName {
			session = cookie
			break
		}
	}
	if session == nil || session.Value == "" {
		t.Fatalf("POST login did not set %s", uiSessionCookieName)
	}
	if !session.HttpOnly || session.SameSite != http.SameSiteLaxMode ||
		session.Path != "/" || session.Secure || session.MaxAge <= 0 {
		t.Fatalf("session cookie flags = %+v", session)
	}
	if strings.Contains(body, apiKey) {
		t.Fatalf("login response leaked the API key")
	}
	return session
}

// newUIEnabledAPI builds a second API over the fixture's real services with the
// UI mounted. The fixture's base API stays disabled, so this helper also proves
// the mount is opt-in without changing the ordinary test harness.
func newUIEnabledAPI(t *testing.T, f *apiFixture) *API {
	t.Helper()
	apiConfig := f.api.cfg
	apiConfig.Addr = "127.0.0.1:8080"
	a, err := New(Options{
		Config:          apiConfig,
		Keys:            f.api.keys,
		Logger:          f.api.logger,
		Clock:           f.api.clock,
		Ingest:          f.api.ingest,
		Matcher:         f.api.matcher,
		Cases:           f.api.cases,
		CaseReader:      f.api.caseList,
		CaseFile:        f.api.caseFile,
		CaseFilePDF:     f.api.caseFilePDF,
		CaseFilePhoenix: f.api.caseFilePhoenix,
		Proposals:       f.api.proposals,
		Switches:        f.api.switches,
		Decisions:       f.api.decisions,
		Reports:         f.api.reports,
		Periods:         f.api.periods,
		Metrics:         f.api.metrics,

		SignatureAuth:     f.api.signatureAuth,
		SlackInteractions: f.api.slackInteractions,

		UI: config.UIType{
			Enabled:        true,
			SessionTTL:     time.Hour,
			InsecureCookie: true,
		},
		UIStore: NewPostgresStore(f.app.Pool),
	})
	if err != nil {
		t.Fatalf("build UI-enabled API: %v", err)
	}
	return a
}

// seedUIRoundTripApprover maps the configured dev-approver API key to an active
// approver row, which is what the approval service resolves on the UI path.
func seedUIRoundTripApprover(t *testing.T, f *apiFixture) string {
	t.Helper()
	var approverID string
	if err := f.db.Pool.QueryRow(context.Background(),
		`INSERT INTO approvers (display_name, role, active, api_key_id)
		 VALUES ('UI HTTP integration approver', 'approver', true, 'dev-approver')
		 RETURNING id::text`).Scan(&approverID); err != nil {
		t.Fatalf("seed UI approver: %v", err)
	}
	return approverID
}

// seedUISecondProposal adds a second independent pending proposal. The M2
// one-active-proposal-per-case index means the two queue rows need two cases.
func seedUISecondProposal(t *testing.T, f *apiFixture) (caseID, proposalID string) {
	t.Helper()
	ctx := context.Background()
	created := time.Date(2026, 11, 10, 11, 0, 0, 0, time.UTC)
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO cases (priority, value_minor, currency, status, version, attempts, created_at)
		 VALUES (1, 2500, 'USD', 'open', 0, 0, $1)
		 RETURNING id::text`, created).Scan(&caseID); err != nil {
		t.Fatalf("seed second UI case: %v", err)
	}
	var runID string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO agent_runs (case_id, model, prompt_version, started_at, ended_at, outcome)
		 VALUES ($1::uuid, 'test-model', 'v1', $2, $3, 'proposal')
		 RETURNING id::text`, caseID, created.Add(-time.Minute), created).Scan(&runID); err != nil {
		t.Fatalf("seed second UI run: %v", err)
	}
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO proposals (case_id, agent_run_id, type, payload, rationale, evidence,
		                        confidence, pattern_claimed, pattern_verified, risk_tier,
		                        status, state_hash, idempotency_key, created_at)
		 VALUES ($1::uuid, $2::uuid, 'write_off', '{}'::jsonb,
		         'round-trip proposal two 4111 1111 1111 1111', '[]'::jsonb,
		         0.64, 'other', 'other', 'T2', 'pending_approval',
		         'ui-http-state-two', 'ui-http-idem-two', $3)
		 RETURNING id::text`, caseID, runID, created).Scan(&proposalID); err != nil {
		t.Fatalf("seed second UI proposal: %v", err)
	}
	return caseID, proposalID
}

func uiProposalState(t *testing.T, f *apiFixture, proposalID string) (string, int) {
	t.Helper()
	var status string
	var version int
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status, version FROM proposals WHERE id = $1::uuid`, proposalID).
		Scan(&status, &version); err != nil {
		t.Fatalf("read proposal state: %v", err)
	}
	return status, version
}

func uiApprovalCount(t *testing.T, f *apiFixture, proposalID string) int {
	t.Helper()
	var count int
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT count(*) FROM approvals WHERE proposal_id = $1::uuid`, proposalID).
		Scan(&count); err != nil {
		t.Fatalf("count approvals: %v", err)
	}
	return count
}

func uiDecisionAuditCount(t *testing.T, f *apiFixture, proposalID string) int {
	t.Helper()
	var count int
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT count(*) FROM audit_log
		  WHERE entity_type = 'proposal' AND entity_id = $1 AND action = 'approval.decided'`,
		proposalID).Scan(&count); err != nil {
		t.Fatalf("count decision audits: %v", err)
	}
	return count
}

func assertUIApprovalRow(t *testing.T, f *apiFixture, proposalID, wantDecision, wantApprover string) {
	t.Helper()
	var channel, decision, approverID string
	var signatureValid bool
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT channel, decision, approver_id::text, signature_valid
		   FROM approvals WHERE proposal_id = $1::uuid`, proposalID).
		Scan(&channel, &decision, &approverID, &signatureValid); err != nil {
		t.Fatalf("read approval row: %v", err)
	}
	if channel != "ui" || decision != wantDecision || approverID != wantApprover || !signatureValid {
		t.Fatalf("approval row = channel:%q decision:%q approver:%q signature:%v",
			channel, decision, approverID, signatureValid)
	}
}

func assertUIDecisionAudit(t *testing.T, f *apiFixture, proposalID, wantDecision, wantApprover, wantReason string) {
	t.Helper()
	var actorType, actorID, decision, source, reason string
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT actor_type, actor_id, after->>'decision', after->>'source',
		        COALESCE(after->>'reason', '')
		   FROM audit_log
		  WHERE entity_type = 'proposal' AND entity_id = $1 AND action = 'approval.decided'
		  ORDER BY seq DESC LIMIT 1`, proposalID).
		Scan(&actorType, &actorID, &decision, &source, &reason); err != nil {
		t.Fatalf("read decision audit: %v", err)
	}
	if actorType != "human" || actorID != wantApprover {
		t.Fatalf("decision audit actor = %s:%s, want human:%s", actorType, actorID, wantApprover)
	}
	if decision != wantDecision || source != decisionSourceUI || reason != wantReason {
		t.Fatalf("decision audit = decision:%q source:%q reason:%q", decision, source, reason)
	}
}

func uiDecisionPath(proposalID string) string {
	return "/ui/proposals/" + proposalID + "/decision"
}

// TestUIPostgresHTTPRoundTripIntegration exercises the full UI path over a real
// httptest server and Postgres: cookie login, queue read, approve, reject,
// approval channel/audit actor, and a replay that does not duplicate writes.
func TestUIPostgresHTTPRoundTripIntegration(t *testing.T) {
	f := newAPIFixture(t)
	full, _ := seedCases(t, f)
	secondCaseID, secondProposalID := seedUISecondProposal(t, f)
	approverID := seedUIRoundTripApprover(t, f)

	server := httptest.NewServer(newUIEnabledAPI(t, f).Handler())
	defer server.Close()

	// Viewer reads the queue but has no decision forms and is rejected before
	// the approval service when posting directly.
	viewer := newUIRoundTripClient(t, server.URL)
	loginUI(t, viewer, testViewerKey)
	response, queueBody := viewer.do(http.MethodGet, uiQueuePath, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("viewer queue status = %d, want 200", response.StatusCode)
	}
	if !strings.Contains(queueBody, shortIdentifier(full.proposalID)) ||
		!strings.Contains(queueBody, shortIdentifier(secondProposalID)) {
		t.Fatalf("viewer queue is missing the seeded proposals:\n%s", queueBody)
	}
	if strings.Contains(queueBody, `action="`+uiDecisionPath(full.proposalID)+`"`) {
		t.Fatalf("viewer queue rendered a decision form:\n%s", queueBody)
	}
	if !strings.Contains(queueBody, "read only") {
		t.Fatalf("viewer queue has no read-only marker:\n%s", queueBody)
	}
	response, _ = viewer.do(http.MethodPost, uiDecisionPath(full.proposalID), url.Values{
		"decision": {"approved"},
	})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("viewer decision status = %d, want 403", response.StatusCode)
	}
	if status, _ := uiProposalState(t, f, full.proposalID); status != "pending_approval" {
		t.Fatalf("viewer decision changed proposal status to %q", status)
	}

	// Approver logs in through the same form and decides both proposals.
	approver := newUIRoundTripClient(t, server.URL)
	loginUI(t, approver, testApproverKey)
	response, queueBody = approver.do(http.MethodGet, uiQueuePath, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("approver queue status = %d, want 200", response.StatusCode)
	}
	if !strings.Contains(queueBody, `action="`+uiDecisionPath(full.proposalID)+`"`) ||
		!strings.Contains(queueBody, `action="`+uiDecisionPath(secondProposalID)+`"`) {
		t.Fatalf("approver queue is missing decision forms:\n%s", queueBody)
	}
	csrf := uiRoundTripCSRF(t, queueBody)

	response, _ = approver.do(http.MethodPost, uiDecisionPath(full.proposalID), url.Values{
		uiCSRFFormField: {csrf},
		"decision":      {"approved"},
		"reason":        {"checked evidence"},
	})
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("approve status = %d, want 303", response.StatusCode)
	}
	firstCaseLocation := uiCasePrefix + full.caseID + "?recorded=1"
	if location := response.Header.Get("Location"); location != firstCaseLocation {
		t.Fatalf("approve Location = %q, want %q", location, firstCaseLocation)
	}

	response, _ = approver.do(http.MethodPost, uiDecisionPath(secondProposalID), url.Values{
		uiCSRFFormField: {csrf},
		"decision":      {"rejected"},
		"reason":        {"insufficient evidence"},
	})
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("reject status = %d, want 303", response.StatusCode)
	}
	wantLocation := uiCasePrefix + secondCaseID + "?recorded=1"
	if location := response.Header.Get("Location"); location != wantLocation {
		t.Fatalf("reject Location = %q, want %q", location, wantLocation)
	}

	if status, version := uiProposalState(t, f, full.proposalID); status != "approved" || version != 1 {
		t.Fatalf("approved proposal = %s/%d, want approved/1", status, version)
	}
	if status, version := uiProposalState(t, f, secondProposalID); status != "rejected" || version != 1 {
		t.Fatalf("rejected proposal = %s/%d, want rejected/1", status, version)
	}
	assertUIApprovalRow(t, f, full.proposalID, "approved", approverID)
	assertUIApprovalRow(t, f, secondProposalID, "rejected", approverID)
	assertUIDecisionAudit(t, f, full.proposalID, "approved", approverID, "checked evidence")
	assertUIDecisionAudit(t, f, secondProposalID, "rejected", approverID, "insufficient evidence")

	// The queue now only contains pending rows; the two decided proposals are
	// gone from the approver page.
	response, queueBody = approver.do(http.MethodGet, uiQueuePath, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("post-decision queue status = %d, want 200", response.StatusCode)
	}
	if strings.Contains(queueBody, shortIdentifier(full.proposalID)) ||
		strings.Contains(queueBody, shortIdentifier(secondProposalID)) {
		t.Fatalf("decided proposals still appear in the pending queue:\n%s", queueBody)
	}

	// Replaying the same UI decision is success, not a second approval, audit
	// row, or proposal transition.
	approvalCount := uiApprovalCount(t, f, full.proposalID)
	auditCount := uiDecisionAuditCount(t, f, full.proposalID)
	response, _ = approver.do(http.MethodPost, uiDecisionPath(full.proposalID), url.Values{
		uiCSRFFormField: {csrf},
		"decision":      {"approved"},
		"reason":        {"checked evidence"},
	})
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("replay status = %d, want 303", response.StatusCode)
	}
	if location := response.Header.Get("Location"); location != firstCaseLocation {
		t.Fatalf("replay Location = %q, want %q", location, firstCaseLocation)
	}
	if got := uiApprovalCount(t, f, full.proposalID); got != approvalCount {
		t.Fatalf("replay approvals = %d, want %d", got, approvalCount)
	}
	if got := uiDecisionAuditCount(t, f, full.proposalID); got != auditCount {
		t.Fatalf("replay decision audits = %d, want %d", got, auditCount)
	}
	if status, version := uiProposalState(t, f, full.proposalID); status != "approved" || version != 1 {
		t.Fatalf("replay proposal = %s/%d, want approved/1", status, version)
	}
}
