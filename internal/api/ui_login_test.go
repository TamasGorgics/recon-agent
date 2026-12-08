// covers: 13.3
package api

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/config"
)

func TestLoginValidKey(t *testing.T) {
	h := newUIHarness(t, nil)
	resp, cookie := h.login(t, testApproverKey, nil)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", resp.StatusCode)
	}
	if location := resp.Header.Get("Location"); location != uiQueuePath {
		t.Fatalf("Location = %q, want %q", location, uiQueuePath)
	}
	if cookie == nil {
		t.Fatal("login did not set a session cookie")
	}
	cleared := responseCookie(resp, uiLoginCSRFCookieName)
	if cleared == nil || cleared.MaxAge > 0 {
		t.Fatalf("login CSRF cookie was not cleared: %+v", cleared)
	}

	session, ok := h.api.ui.sessions.lookup(cookie.Value)
	if !ok {
		t.Fatal("session was not stored")
	}
	if session.KeyID != "dev-approver" || session.Role != config.RoleApprover {
		t.Fatalf("session principal = %s/%s, want dev-approver/approver", session.KeyID, session.Role)
	}
	if session.CSRF == "" {
		t.Fatal("session CSRF is empty")
	}
	_ = bodyOf(t, resp)
}

func TestLoginInvalidKeyGeneric(t *testing.T) {
	unknown := strings.Repeat("z", 64)
	for _, test := range []struct {
		name string
		key  string
	}{
		{"unknown key", unknown},
		{"empty key", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newUIHarness(t, nil)
			csrf, csrfCookie := h.getLoginForm(t)
			body, contentType := formBody(url.Values{uiCSRFFormField: {csrf}, "api_key": {test.key}})
			resp := h.do(http.MethodPost, "/ui/login", body, contentType, []*http.Cookie{csrfCookie}, nil)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", resp.StatusCode)
			}
			rendered := bodyOf(t, resp)
			if !strings.Contains(rendered, genericLoginFailure) {
				t.Fatalf("generic failure message missing:\n%s", rendered)
			}
			if test.key != "" && strings.Contains(rendered, test.key) {
				t.Fatal("response echoed the submitted API key")
			}
			if responseCookie(resp, uiSessionCookieName) != nil {
				t.Fatal("failed login issued a session cookie")
			}
			if count := h.api.ui.sessions.count(); count != 0 {
				t.Fatalf("failed login created %d sessions", count)
			}
		})
	}
}

func TestLoginNoFixation(t *testing.T) {
	h := newUIHarness(t, nil)
	csrf, csrfCookie := h.getLoginForm(t)
	const attacker = "attacker-chosen-session-id"
	body, contentType := formBody(url.Values{uiCSRFFormField: {csrf}, "api_key": {testViewerKey}})
	resp := h.do(http.MethodPost, "/ui/login", body, contentType,
		[]*http.Cookie{csrfCookie, {Name: uiSessionCookieName, Value: attacker}}, nil)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", resp.StatusCode)
	}
	cookie := responseCookie(resp, uiSessionCookieName)
	if cookie == nil || cookie.Value == attacker {
		t.Fatalf("login did not issue a fresh session token: %+v", cookie)
	}
	if _, ok := h.api.ui.sessions.lookup(attacker); ok {
		t.Fatal("attacker-supplied session token was accepted")
	}
}

func TestLoginLoggedInRedirect(t *testing.T) {
	h := newUIHarness(t, nil)
	_, cookie := h.login(t, testApproverKey, nil)
	resp := h.do(http.MethodGet, "/ui/login", "", "", []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiQueuePath {
		t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiQueuePath)
	}
	_ = bodyOf(t, resp)
}

func TestLogoutDeletesSession(t *testing.T) {
	h := newUIHarness(t, nil)
	_, cookie := h.login(t, testApproverKey, nil)
	session, ok := h.api.ui.sessions.lookup(cookie.Value)
	if !ok {
		t.Fatal("login session not found")
	}
	body, contentType := formBody(url.Values{uiCSRFFormField: {session.CSRF}})
	resp := h.do(http.MethodPost, "/ui/logout", body, contentType, []*http.Cookie{cookie}, nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiLoginPath {
		t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiLoginPath)
	}
	cleared := responseCookie(resp, uiSessionCookieName)
	if cleared == nil || cleared.MaxAge > 0 {
		t.Fatalf("session cookie was not cleared: %+v", cleared)
	}
	if count := h.api.ui.sessions.count(); count != 0 {
		t.Fatalf("logout left %d sessions", count)
	}
	replay := h.do(http.MethodPost, "/ui/logout", body, contentType, []*http.Cookie{cookie}, nil)
	if replay.StatusCode != http.StatusSeeOther || replay.Header.Get("Location") != uiLoginPath {
		t.Fatalf("old cookie status/Location = %d/%q, want 303 %q", replay.StatusCode, replay.Header.Get("Location"), uiLoginPath)
	}
	_ = bodyOf(t, resp)
	_ = bodyOf(t, replay)
}

func TestLoginOpenRedirectIgnored(t *testing.T) {
	for _, next := range []string{"//evil.example/ui/queue", "https://evil.example/ui/queue", "/v1/cases", "/ui/../v1/cases"} {
		t.Run(next, func(t *testing.T) {
			h := newUIHarness(t, nil)
			csrf, csrfCookie := h.getLoginForm(t)
			body, contentType := formBody(url.Values{
				uiCSRFFormField: {csrf},
				"api_key":       {testViewerKey},
				"next":          {next},
			})
			target := "/ui/login?next=" + url.QueryEscape(next)
			resp := h.do(http.MethodPost, target, body, contentType, []*http.Cookie{csrfCookie}, nil)
			if resp.StatusCode != http.StatusSeeOther {
				t.Fatalf("status = %d, want 303", resp.StatusCode)
			}
			if location := resp.Header.Get("Location"); location != uiQueuePath {
				t.Fatalf("open-redirect attempt %q produced Location %q, want %q", next, location, uiQueuePath)
			}
		})
	}
}
