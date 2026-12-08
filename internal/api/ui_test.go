// covers: 13.3
package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

type fakeUIStore struct {
	pending    []PendingProposal
	byCase     map[string][]PendingProposal
	summary    PendingProposal
	listErr    error
	caseErr    error
	summaryErr error

	listCalls    int
	byCaseCalls  int
	summaryCalls int
	gotLimit     int
	gotCaseID    string
	gotProposal  string
}

func (f *fakeUIStore) ListPendingProposals(_ context.Context, limit int) ([]PendingProposal, error) {
	f.listCalls++
	f.gotLimit = limit
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.pending, nil
}

func (f *fakeUIStore) ListPendingProposalsByCase(_ context.Context, caseID string) ([]PendingProposal, error) {
	f.byCaseCalls++
	f.gotCaseID = caseID
	if f.caseErr != nil {
		return nil, f.caseErr
	}
	return f.byCase[caseID], nil
}

func (f *fakeUIStore) GetProposalSummary(_ context.Context, proposalID string) (PendingProposal, error) {
	f.summaryCalls++
	f.gotProposal = proposalID
	if f.summaryErr != nil {
		return PendingProposal{}, f.summaryErr
	}
	return f.summary, nil
}

type uiHarness struct {
	*harness
	clk   *clock.Fake
	store *fakeUIStore
}

// newUIHarness builds the ordinary API harness with the UI enabled and a fake
// store wired. The clock is shared so session-expiry tests can advance it.
func newUIHarness(t *testing.T, mutate func(*Options)) *uiHarness {
	t.Helper()
	clk := clock.NewFake(testClockTime)
	store := &fakeUIStore{}
	h := newHarness(t, func(opts *Options) {
		opts.Clock = clk
		opts.Config.Addr = "127.0.0.1:8080"
		opts.UI = config.UIType{Enabled: true}
		opts.UIStore = store
		if mutate != nil {
			mutate(opts)
		}
	})
	if actual, ok := h.api.ui.store.(*fakeUIStore); ok {
		store = actual
	}
	return &uiHarness{harness: h, clk: clk, store: store}
}

// do issues a request through the fully wrapped API router. target may be a
// path (Host example.com) or an absolute URL for Host/loopback tests.
func (h *uiHarness) do(method, target, body, contentType string, cookies []*http.Cookie, mutate func(*http.Request)) *http.Response {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	if mutate != nil {
		mutate(req)
	}
	return serve(h.api, req)
}

func formBody(values url.Values) (string, string) {
	return values.Encode(), "application/x-www-form-urlencoded"
}

var loginCSRFInputPattern = regexp.MustCompile(`name="_csrf" value="([^"]+)"`)

// getLoginForm fetches GET /ui/login and returns the hidden token plus the
// double-submit cookie.
func (h *uiHarness) getLoginForm(t *testing.T) (string, *http.Cookie) {
	t.Helper()
	return h.getLoginFormAt(t, "/ui/login")
}

func (h *uiHarness) getLoginFormAt(t *testing.T, target string) (string, *http.Cookie) {
	t.Helper()
	resp := h.do(http.MethodGet, target, "", "", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET login status = %d, want 200", resp.StatusCode)
	}
	var csrfCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == uiLoginCSRFCookieName {
			csrfCookie = cookie
			break
		}
	}
	if csrfCookie == nil {
		t.Fatalf("GET login did not set %s", uiLoginCSRFCookieName)
	}
	match := loginCSRFInputPattern.FindStringSubmatch(bodyOf(t, resp))
	if len(match) != 2 {
		t.Fatalf("login form has no hidden %s", uiCSRFFormField)
	}
	return match[1], csrfCookie
}

// login performs the full GET-form/POST-login flow and returns the response and
// the new session cookie (nil on failure).
func (h *uiHarness) login(t *testing.T, apiKey string, mutate func(*http.Request)) (*http.Response, *http.Cookie) {
	t.Helper()
	return h.loginAt(t, "/ui/login", apiKey, mutate)
}

func (h *uiHarness) loginAt(t *testing.T, target, apiKey string, mutate func(*http.Request)) (*http.Response, *http.Cookie) {
	t.Helper()
	csrf, csrfCookie := h.getLoginFormAt(t, target)
	body, contentType := formBody(url.Values{uiCSRFFormField: {csrf}, "api_key": {apiKey}})
	resp := h.do(http.MethodPost, target, body, contentType, []*http.Cookie{csrfCookie}, mutate)
	return resp, responseCookie(resp, uiSessionCookieName)
}

func responseCookie(resp *http.Response, name string) *http.Cookie {
	for _, cookie := range resp.Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

func assertUIResponseHeaders(t *testing.T, resp *http.Response) {
	t.Helper()
	want := map[string]string{
		"Content-Type":            "text/html; charset=utf-8",
		"Cache-Control":           "no-store",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
		"X-Frame-Options":         "SAMEORIGIN",
		"Content-Security-Policy": uiContentSecurityPolicy,
	}
	for header, value := range want {
		if got := resp.Header.Get(header); got != value {
			t.Errorf("%s = %q, want %q", header, got, value)
		}
	}
}

func TestUIDisabledIsNotMounted(t *testing.T) {
	h := newHarness(t, nil)
	for _, test := range []struct {
		method string
		target string
	}{
		{http.MethodGet, "/ui/login"},
		{http.MethodPost, "/ui/login"},
		{http.MethodGet, "/ui/queue"},
		{http.MethodGet, "/ui/cases/" + testCaseID},
	} {
		t.Run(test.method+" "+test.target, func(t *testing.T) {
			resp := h.request(test.method, test.target, "", "", "", nil)
			if resp.StatusCode != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 when UI is disabled", resp.StatusCode)
			}
			if got := resp.Header.Get("Content-Security-Policy"); got != "" {
				t.Fatalf("disabled UI leaked UI CSP: %q", got)
			}
		})
	}
}

func TestUIEnabledLoginPage(t *testing.T) {
	h := newUIHarness(t, nil)
	resp := h.do(http.MethodGet, "/ui/login", "", "", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	body := bodyOf(t, resp)
	if !strings.Contains(body, `action="/ui/login"`) {
		t.Fatalf("login form action missing:\n%s", body)
	}
	if !strings.Contains(body, `name="_csrf"`) {
		t.Fatalf("login CSRF field missing:\n%s", body)
	}
	if !strings.Contains(body, `name="api_key"`) {
		t.Fatalf("api_key field missing:\n%s", body)
	}
	if strings.Contains(strings.ToLower(body), "<script") {
		t.Fatalf("login page contains a script element")
	}
}

func TestUISecurityHeaders(t *testing.T) {
	h := newUIHarness(t, nil)
	tests := []struct {
		name   string
		method string
		target string
		status int
	}{
		{"login page", http.MethodGet, "/ui/login", http.StatusOK},
		{"not found", http.MethodGet, "/ui/does-not-exist", http.StatusNotFound},
		{"method not allowed", http.MethodPut, "/ui/login", http.StatusMethodNotAllowed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resp := h.do(test.method, test.target, "", "", nil, nil)
			if resp.StatusCode != test.status {
				t.Fatalf("status = %d, want %d", resp.StatusCode, test.status)
			}
			assertUIResponseHeaders(t, resp)
			_ = bodyOf(t, resp)
		})
	}
}

func TestUIRedirectSanitizer(t *testing.T) {
	const fallback = uiLoginPath
	tests := []struct {
		target string
		want   string
	}{
		{"/ui/queue", "/ui/queue"},
		{"/ui/cases/" + testCaseID + "?recorded=1", "/ui/cases/" + testCaseID + "?recorded=1"},
		{"/ui/", "/ui/"},
		{"", fallback},
		{"/", fallback},
		{"/v1/cases", fallback},
		{"//evil.example/ui/queue", fallback},
		{"http://evil.example/ui/queue", fallback},
		{"https://evil.example/ui/queue", fallback},
		{`\evil.example/ui/queue`, fallback},
		{"/ui/../v1/cases", fallback},
		{"/ui/%2e%2e/v1/cases", fallback},
		{"/ui/%2E%2E/v1/cases", fallback},
		{"/ui/%2f%2fevil.example", fallback},
		{"/ui/%5cevil.example", fallback},
		{"/ui/queue\r\nLocation: https://evil.example", fallback},
		{"/UI/queue", fallback},
	}
	for _, test := range tests {
		t.Run(test.target, func(t *testing.T) {
			if got := sanitizeUIRedirect(test.target, fallback); got != test.want {
				t.Fatalf("sanitizeUIRedirect(%q) = %q, want %q", test.target, got, test.want)
			}
		})
	}
}

func TestUIFormBodyLimit(t *testing.T) {
	h := newUIHarness(t, nil)
	csrf, csrfCookie := h.getLoginForm(t)

	oversized, contentType := formBody(url.Values{
		uiCSRFFormField: {csrf},
		"api_key":       {testApproverKey},
		"pad":           {strings.Repeat("a", uiMaxFormBytes)},
	})
	resp := h.do(http.MethodPost, "/ui/login", oversized, contentType, []*http.Cookie{csrfCookie}, nil)
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized form status = %d, want 413", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)
	if count := h.api.ui.sessions.count(); count != 0 {
		t.Fatalf("sessions = %d after oversized form, want 0", count)
	}
}

func TestUIFormContentType(t *testing.T) {
	h := newUIHarness(t, nil)
	resp := h.do(http.MethodPost, "/ui/login", `{"api_key":"x"}`, "application/json", nil, nil)
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)
}

func TestUIWrongMethod(t *testing.T) {
	h := newUIHarness(t, nil)
	resp := h.do(http.MethodPut, "/ui/login", "", "", nil, nil)
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", resp.StatusCode)
	}
	assertUIResponseHeaders(t, resp)
	_ = bodyOf(t, resp)
}

func TestUITemplateEscapesUserData(t *testing.T) {
	h := newUIHarness(t, nil)
	req := httptest.NewRequest(http.MethodGet, "/ui/login", nil)
	recorder := newTestRecorder()
	h.api.ui.writeResult(recorder, req, false, `<script>alert("x")</script>`)
	resp := recorder.Result()
	assertUIResponseHeaders(t, resp)
	body := bodyOf(t, resp)
	if strings.Contains(body, "<script>") {
		t.Fatalf("template emitted raw user HTML: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Fatalf("template did not escape user HTML: %s", body)
	}
}

func TestUIEnabledRequiresStore(t *testing.T) {
	opts := defaultTestOptions(&bytes.Buffer{})
	opts.UI = config.UIType{Enabled: true}
	if _, err := New(opts); err == nil || !strings.Contains(err.Error(), "UI store is required") {
		t.Fatalf("New with enabled UI and nil store error = %v, want UI store is required", err)
	}
}

func TestUIEnabledRejectsInsecureCookieOnWildcard(t *testing.T) {
	opts := defaultTestOptions(&bytes.Buffer{})
	opts.Config.Addr = ":8080"
	opts.UI = config.UIType{Enabled: true, InsecureCookie: true}
	opts.UIStore = &fakeUIStore{}
	if _, err := New(opts); err == nil || !strings.Contains(err.Error(), "UI_INSECURE_COOKIE") {
		t.Fatalf("New with wildcard insecure UI error = %v, want loopback validation", err)
	}
}

func TestUISessionStoreHashesTokens(t *testing.T) {
	h := newUIHarness(t, nil)
	resp, cookie := h.login(t, testViewerKey, nil)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login status = %d, want 303", resp.StatusCode)
	}
	if cookie == nil {
		t.Fatal("login did not set a session cookie")
	}
	token := cookie.Value
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != uiSessionTokenBytes {
		t.Fatalf("session token is not %d base64url bytes: %v (len %d)", uiSessionTokenBytes, err, len(raw))
	}
	if _, ok := h.api.ui.sessions.entries[sha256.Sum256([]byte(token))]; !ok {
		t.Fatal("session map has no SHA-256(token) key")
	}
	for key := range h.api.ui.sessions.entries {
		if string(key[:]) == token {
			t.Fatal("raw token stored as a map key")
		}
	}
}

func TestUISessionTTLUsesFakeClock(t *testing.T) {
	h := newUIHarness(t, nil)
	_, cookie := h.login(t, testViewerKey, nil)
	session, ok := h.api.ui.sessions.lookup(cookie.Value)
	if !ok {
		t.Fatal("session not found")
	}
	want := testClockTime.Add(config.DefaultUISessionTTL)
	if !session.ExpiresAt.Equal(want) {
		t.Fatalf("ExpiresAt = %s, want %s", session.ExpiresAt, want)
	}
}
