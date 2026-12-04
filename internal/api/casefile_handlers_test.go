// covers: M5-08

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/casefile"
	"github.com/TamasGorgics/recon-agent/internal/cases"
	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/internal/traceability"
)

const (
	caseFileBreakID  = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	caseFileRunID    = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	caseFileApproval = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	caseFileTraceID  = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	caseFileTxnID    = "11111111-1111-4111-8111-111111111111"
)

// caseFilePath is the report route for one case. The UUID itself is always a
// path segment; the trailing /file is what makes it the rendered case file
// rather than the JSON case document.
func caseFilePath(caseID string) string { return "/v1/cases/" + caseID + "/file" }

// testCaseFileDocument is a complete read assembly: case, break, evidence,
// proposal, agent run, applied trace chain with verifier + policy, approval and
// outcome. Free-text fields carry synthetic PAN/script markers so the handler
// test proves redaction runs before rendering.
func testCaseFileDocument() CaseFile {
	created := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	decided := created.Add(time.Hour)
	tier := "T1"
	claimed := "fee_variance"
	verified := "fee_variance"
	configHash := strings.Repeat("a", 64)
	resolution := "write_off 4111 1111 1111 1111"
	return CaseFile{
		SchemaVersion: 2,
		Case: CaseFileCase{
			ID:             testCaseID,
			Priority:       3,
			ValueMinor:     12345,
			Currency:       "USD",
			Status:         "resolved",
			Version:        2,
			Attempts:       1,
			CreatedAt:      created,
			ResolutionType: &resolution,
			BreakIDs:       []string{caseFileBreakID},
		},
		Breaks: []Break{{
			ID:         caseFileBreakID,
			Signature:  strings.Repeat("0", 64),
			Side:       "amount_mismatch",
			DeltaMinor: -250,
			Currency:   "USD",
			Status:     "resolved",
			DetectedAt: created,
		}},
		Proposals: []ProposalDetail{{
			ID:              testDecisionProposalID,
			Type:            "adjustment",
			Status:          "applied",
			RiskTier:        &tier,
			Confidence:      0.9,
			PatternClaimed:  &claimed,
			PatternVerified: &verified,
			Rationale:       "customer memo: card 4111 1111 1111 1111 and <script>alert(1)</script>",
			EvidenceRefs:    []string{"ledger_txn:" + caseFileTxnID},
			CreatedAt:       created,
		}},
		AgentRuns: []AgentRun{{
			ID:            caseFileRunID,
			Model:         "test-model",
			PromptVersion: "v1",
			StartedAt:     created,
			TraceID:       ptrString(caseFileTraceID),
		}},
		Trace: CaseFileTrace{
			Case: traceability.Case{
				ID:         testCaseID,
				Priority:   3,
				ValueMinor: 12345,
				Currency:   "USD",
				Status:     "resolved",
				CreatedAt:  created,
			},
			Chains: []traceability.Chain{{
				Proposal: &traceability.Proposal{
					ID:        testDecisionProposalID,
					CaseID:    testCaseID,
					Type:      "adjustment",
					Status:    "applied",
					RiskTier:  &tier,
					CreatedAt: created,
				},
				Case:     &traceability.Case{ID: testCaseID},
				AgentRun: &traceability.AgentRun{ID: caseFileRunID, StartedAt: created, TraceID: ptrString(caseFileTraceID)},
				Verification: json.RawMessage(
					`{"schema_version":1,"reason":"rounding_ok"}`),
				Policy: &traceability.Policy{
					RiskTier:   &tier,
					Rule:       "default_single_approval",
					Reasons:    []string{"default_single_approval"},
					ConfigHash: configHash,
				},
				Approvals: []traceability.Approval{{
					ID:        caseFileApproval,
					Channel:   "slack",
					Decision:  "approved",
					DecidedAt: decided,
					Approver: traceability.Approver{
						ID:          "ffffffff-ffff-4fff-8fff-ffffffffffff",
						DisplayName: "Alice Approver",
						Role:        "approver",
					},
				}},
				Missing: []string{},
			}},
			Missing: []string{},
		},
	}
}

func TestCaseFileHTMLDefault(t *testing.T) {
	h := newHarness(t, func(opts *Options) {
		opts.CaseFilePhoenix = casefile.PhoenixConfig{BaseURL: "https://phoenix.example", Project: "recon"}
	})
	h.caseFile.document = testCaseFileDocument()

	response := h.expectStatus(http.MethodGet, caseFilePath(testCaseID), "", "", testViewerKey, http.StatusOK)
	body := bodyOf(t, response)

	if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want text/html; charset=utf-8", got)
	}
	if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := response.Header.Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("Cache-Control = %q, want private, no-store", got)
	}
	if got := response.Header.Get("Content-Disposition"); got != "" {
		t.Fatalf("HTML response has Content-Disposition %q", got)
	}
	if h.caseFile.got != testCaseID {
		t.Fatalf("case id = %q, want %q", h.caseFile.got, testCaseID)
	}
	if h.caseFilePDF.calls != 0 {
		t.Fatalf("PDF renderer called %d times for HTML", h.caseFilePDF.calls)
	}

	for _, want := range []string{
		"<h1>Case file</h1>",
		testCaseID,
		"Identity and status",
		"Amount mismatch",
		"Trace summary",
		"Proposal",
		"Verifier",
		"Policy decision",
		"Approvers and decisions",
		"Outcome and resolution",
		"default_single_approval",
		"passed",
		"Alice Approver",
		"https://phoenix.example/projects/recon/traces/" + caseFileTraceID,
		"[REDACTED-PAN]",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("HTML is missing %q:\n%s", want, body)
		}
	}
	for _, forbidden := range []string{
		"4111 1111 1111 1111",
		"4111111111111111",
		"<script>alert(1)</script>",
		"customer memo",
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("HTML leaked untrusted text %q", forbidden)
		}
	}
}

func TestCaseFilePDFHeaders(t *testing.T) {
	h := newHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()

	response := h.expectStatus(http.MethodGet, caseFilePath(testCaseID)+"?format=pdf", "", "", testViewerKey, http.StatusOK)
	body := bodyOf(t, response)

	if got := response.Header.Get("Content-Type"); got != "application/pdf" {
		t.Fatalf("content type = %q, want application/pdf", got)
	}
	wantDisposition := `attachment; filename="case-file-aaaaaaaa-2026-11-11.pdf"`
	if got := response.Header.Get("Content-Disposition"); got != wantDisposition {
		t.Fatalf("Content-Disposition = %q, want %q", got, wantDisposition)
	}
	if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
	if got := response.Header.Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if body != string(h.caseFilePDF.body) {
		t.Fatalf("body = %q, want the rendered PDF", body)
	}
	if h.caseFilePDF.calls != 1 {
		t.Fatalf("PDF renderer calls = %d, want 1", h.caseFilePDF.calls)
	}
	if !bytes.Contains(h.caseFilePDF.gotHTML, []byte("<h1>Case file</h1>")) {
		t.Fatal("PDF renderer did not receive the rendered case-file HTML")
	}
	if h.caseFile.got != testCaseID {
		t.Fatalf("case id = %q", h.caseFile.got)
	}
}

func TestCaseFileInvalidFormat(t *testing.T) {
	tests := []struct {
		query string
		code  string
	}{
		{"?format=xml", codeInvalidRequest},
		{"?format=", codeInvalidRequest},
		{"?format=html&format=pdf", codeInvalidRequest},
		{"?format=HTML", codeInvalidRequest},
		{"?scope=all", codeInvalidQuery},
	}
	for _, test := range tests {
		t.Run(test.query, func(t *testing.T) {
			h := newHarness(t, nil)
			response := h.expectStatus(http.MethodGet, caseFilePath(testCaseID)+test.query, "", "", testViewerKey, http.StatusBadRequest)
			defer func() { _ = response.Body.Close() }()
			assertErrorCode(t, response, test.code)
			if h.caseFile.calls != 0 {
				t.Fatal("store was queried for an invalid format")
			}
			if h.caseFilePDF.calls != 0 {
				t.Fatal("PDF renderer was called for an invalid format")
			}
		})
	}
}

func TestCaseFileMalformedCaseID(t *testing.T) {
	for _, caseID := range []string{"not-a-uuid", "aaaaaaaa-aaaa-4aaa-8aaa", "..", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		t.Run(caseID, func(t *testing.T) {
			h := newHarness(t, nil)
			response := h.expectStatus(http.MethodGet, caseFilePath(caseID), "", "", testViewerKey, http.StatusBadRequest)
			defer func() { _ = response.Body.Close() }()
			assertErrorCode(t, response, codeInvalidRequest)
			if h.caseFile.calls != 0 {
				t.Fatal("store was queried for a malformed case id")
			}
		})
	}
}

func TestCaseFileUnknownCaseIs404(t *testing.T) {
	h := newHarness(t, nil)
	h.caseFile.err = cases.ErrCaseNotFound

	response := h.expectStatus(http.MethodGet, caseFilePath(testCaseID), "", "", testViewerKey, http.StatusNotFound)
	defer func() { _ = response.Body.Close() }()
	assertErrorCode(t, response, codeNotFound)
	if h.caseFilePDF.calls != 0 {
		t.Fatal("PDF renderer was called for an unknown case")
	}
}

func TestCaseFileRequiresAuthentication(t *testing.T) {
	h := newHarness(t, nil)
	for name, mutate := range map[string]func(*http.Request){
		"missing": nil,
		"unknown key": func(r *http.Request) {
			r.Header.Set("Authorization", "Bearer unknown-key-0123456789abcdef")
		},
	} {
		t.Run(name, func(t *testing.T) {
			response := h.request(http.MethodGet, caseFilePath(testCaseID), "", "", "", mutate)
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", response.StatusCode)
			}
			assertErrorCode(t, response, codeUnauthenticated)
		})
	}
	if h.caseFile.calls != 0 {
		t.Fatal("store was queried for an unauthenticated request")
	}
}

// TestCaseFileSharesCaseReadRole pins that the report route uses exactly the
// same auth kind and required role as GET /v1/cases/{id}. Viewer is the minimum
// role, so a 403 is only reachable when a future lower-privilege role exists;
// the shared middleware test below still proves the role check rejects the
// viewer key when a higher role is required.
func TestCaseFileSharesCaseReadRole(t *testing.T) {
	h := newHarness(t, nil)
	var caseRead, report *Route
	for i := range h.api.routeTable() {
		route := h.api.routeTable()[i]
		switch route.Pattern {
		case RouteCase:
			caseRead = &route
		case RouteCaseFile:
			report = &route
		}
	}
	if caseRead == nil || report == nil {
		t.Fatal("case read or case file route is missing from the registry")
	}
	if report.Auth != caseRead.Auth || report.Role != caseRead.Role {
		t.Fatalf("case file auth = %s/%s, want the case-read %s/%s",
			report.Auth, report.Role, caseRead.Auth, caseRead.Role)
	}

	// The middleware, not the handler, owns the 403. A viewer key cannot
	// satisfy an admin requirement even on this path.
	handler := h.api.authenticate(config.RoleAdmin, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	request, err := http.NewRequest(http.MethodGet, caseFilePath(testCaseID),
		bytes.NewBuffer(nil))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer "+testViewerKey)
	recorder := newTestRecorder()
	handler.ServeHTTP(recorder, request)
	response := recorder.Result()
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("viewer on an admin-only handler status = %d, want 403", response.StatusCode)
	}
	var envelope errorEnvelope
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if envelope.Error.Code != codeForbidden {
		t.Fatalf("error code = %q, want %q", envelope.Error.Code, codeForbidden)
	}
}

func TestCaseFileReadFailureIsGeneric500(t *testing.T) {
	h := newHarness(t, nil)
	h.caseFile.err = errors.New("postgres://recon:secret@db/cases unavailable")

	response := h.expectStatus(http.MethodGet, caseFilePath(testCaseID), "", "", testViewerKey, http.StatusInternalServerError)
	defer func() { _ = response.Body.Close() }()
	assertErrorCode(t, response, codeInternal)
	body := bodyOf(t, response)
	if strings.Contains(body, "postgres://") || strings.Contains(body, "secret") {
		t.Fatalf("error body leaked the read failure: %q", body)
	}
	if !strings.Contains(h.logs.String(), "postgres://recon:secret@db/cases unavailable") {
		t.Fatalf("server log does not record the read failure:\n%s", h.logs.String())
	}
}

func TestCaseFilePDFFailureIsGeneric500(t *testing.T) {
	h := newHarness(t, nil)
	h.caseFile.document = testCaseFileDocument()
	h.caseFilePDF.err = errors.New("chrome exited with token secret-token")

	response := h.expectStatus(http.MethodGet, caseFilePath(testCaseID)+"?format=pdf", "", "", testViewerKey, http.StatusInternalServerError)
	defer func() { _ = response.Body.Close() }()
	assertErrorCode(t, response, codeInternal)
	body := bodyOf(t, response)
	if strings.Contains(body, "chrome exited") || strings.Contains(body, "secret-token") {
		t.Fatalf("error body leaked the render failure: %q", body)
	}
	if !strings.Contains(h.logs.String(), "chrome exited with token secret-token") {
		t.Fatalf("server log does not record the render failure:\n%s", h.logs.String())
	}
}

func TestCaseFileInputMapsTracePolicyAndVerifier(t *testing.T) {
	document := testCaseFileDocument()
	input := caseFileInput(document, casefile.PhoenixConfig{
		BaseURL: "https://phoenix.example",
		Project: "recon",
	})

	if input.Case.ID != testCaseID || input.Case.Status != cases.StatusResolved {
		t.Fatalf("case = %+v", input.Case)
	}
	if len(input.Breaks) != 1 || input.Breaks[0].ID != caseFileBreakID {
		t.Fatalf("breaks = %+v", input.Breaks)
	}
	if len(input.Proposals) != 1 {
		t.Fatalf("proposals = %+v", input.Proposals)
	}
	proposal := input.Proposals[0]
	if proposal.Proposal.ID != testDecisionProposalID || proposal.Proposal.CaseID != testCaseID {
		t.Fatalf("proposal identity = %+v", proposal.Proposal)
	}
	if len(proposal.Proposal.Evidence) != 1 || proposal.Proposal.Evidence[0] != "ledger_txn:"+caseFileTxnID {
		t.Fatalf("evidence = %v", proposal.Proposal.Evidence)
	}
	if proposal.Policy == nil || proposal.Policy.Tier != "T1" ||
		proposal.Policy.Rule != "default_single_approval" {
		t.Fatalf("policy = %+v", proposal.Policy)
	}
	if proposal.Verification == nil || !proposal.Verification.Passed ||
		proposal.Verification.Pattern != "fee_variance" {
		t.Fatalf("verification = %+v", proposal.Verification)
	}
	if len(input.AgentRuns) != 1 || input.AgentRuns[0].ID != caseFileRunID {
		t.Fatalf("agent runs = %+v", input.AgentRuns)
	}
	if len(input.Trace.Chains) != 1 || len(input.Approvals) != 0 {
		t.Fatalf("trace/approvals = %d/%d, want 1/0 (chain approvals merge in Build)",
			len(input.Trace.Chains), len(input.Approvals))
	}
	if input.Phoenix.BaseURL != "https://phoenix.example" || input.Phoenix.Project != "recon" {
		t.Fatalf("phoenix = %+v", input.Phoenix)
	}

	// A proposal without an applied chain keeps optional verifier/policy nil so
	// the renderer prints "not recorded" instead of inventing data.
	bare := caseFileInput(CaseFile{Case: CaseFileCase{ID: testCaseID}}, casefile.PhoenixConfig{})
	if bare.Proposals != nil || bare.Breaks != nil || bare.AgentRuns != nil {
		t.Fatalf("empty document mapped non-empty sections: %+v", bare)
	}
}

func TestCaseFileHandlerPathHasNoWallClock(t *testing.T) {
	for _, name := range []string{"casefile_handlers.go", "casefile_adapt.go"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for _, forbidden := range []string{"time.Now", "time.Since"} {
			if bytes.Contains(data, []byte(forbidden)) {
				t.Fatalf("%s reads the wall clock through %s", name, forbidden)
			}
		}
	}
}

func TestNewRequiresCaseFilePDFRenderer(t *testing.T) {
	logs := &bytes.Buffer{}
	opts := defaultTestOptions(logs)
	opts.CaseFilePDF = nil
	if _, err := New(opts); err == nil {
		t.Fatal("New accepted a nil case-file PDF renderer")
	}
}

// fakeCaseFilePDF is the injected reports.PDFRenderer for the handler tests. It
// records the HTML it was asked to convert so the PDF test can prove the same
// render byte source feeds both formats.
type fakeCaseFilePDF struct {
	body    []byte
	err     error
	gotHTML []byte
	calls   int
}

func (f *fakeCaseFilePDF) RenderPDF(_ context.Context, html []byte) ([]byte, error) {
	f.calls++
	f.gotHTML = append([]byte(nil), html...)
	if f.err != nil {
		return nil, f.err
	}
	return f.body, nil
}
