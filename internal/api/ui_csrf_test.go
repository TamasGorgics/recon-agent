// covers: 13.3
package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestLoginCSRFCookie(t *testing.T) {
	h := newUIHarness(t, nil)
	resp := h.do(http.MethodGet, "/ui/login", "", "", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	cookie := responseCookie(resp, uiLoginCSRFCookieName)
	if cookie == nil {
		t.Fatalf("GET login did not set %s", uiLoginCSRFCookieName)
	}
	if cookie.HttpOnly {
		t.Error("login CSRF cookie is HttpOnly; the form must echo it")
	}
	if !cookie.Secure {
		t.Error("login CSRF cookie is not Secure by default")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", cookie.SameSite)
	}
	if cookie.Path != "/ui" {
		t.Errorf("Path = %q, want /ui", cookie.Path)
	}
	if cookie.MaxAge != 300 {
		t.Errorf("MaxAge = %d, want 300", cookie.MaxAge)
	}
	body := bodyOf(t, resp)
	if !strings.Contains(body, `value="`+cookie.Value+`"`) {
		t.Fatal("hidden CSRF field does not match the login CSRF cookie")
	}

	second := h.do(http.MethodGet, "/ui/login", "", "", nil, nil)
	secondCookie := responseCookie(second, uiLoginCSRFCookieName)
	if secondCookie == nil || secondCookie.Value == cookie.Value {
		t.Fatal("a second login form reused the first login CSRF token")
	}
	_ = bodyOf(t, second)
}

func TestLoginCSRFRejections(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*http.Request)
		body   func(csrf string) url.Values
		cookie func(csrfCookie *http.Cookie) []*http.Cookie
	}{
		{
			name: "missing cookie",
			body: func(csrf string) url.Values {
				return url.Values{uiCSRFFormField: {csrf}, "api_key": {testApproverKey}}
			},
			cookie: func(*http.Cookie) []*http.Cookie { return nil },
		},
		{
			name: "missing field",
			body: func(string) url.Values {
				return url.Values{"api_key": {testApproverKey}}
			},
			cookie: func(cookie *http.Cookie) []*http.Cookie { return []*http.Cookie{cookie} },
		},
		{
			name: "mismatched field",
			body: func(string) url.Values {
				return url.Values{uiCSRFFormField: {"not-the-login-token"}, "api_key": {testApproverKey}}
			},
			cookie: func(cookie *http.Cookie) []*http.Cookie { return []*http.Cookie{cookie} },
		},
		{
			name: "mismatched cookie",
			body: func(csrf string) url.Values {
				return url.Values{uiCSRFFormField: {csrf}, "api_key": {testApproverKey}}
			},
			cookie: func(*http.Cookie) []*http.Cookie {
				return []*http.Cookie{{Name: uiLoginCSRFCookieName, Value: "not-the-cookie-token"}}
			},
		},
		{
			name: "cross origin",
			body: func(csrf string) url.Values {
				return url.Values{uiCSRFFormField: {csrf}, "api_key": {testApproverKey}}
			},
			cookie: func(cookie *http.Cookie) []*http.Cookie { return []*http.Cookie{cookie} },
			mutate: func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") },
		},
		{
			name: "cross site fetch metadata",
			body: func(csrf string) url.Values {
				return url.Values{uiCSRFFormField: {csrf}, "api_key": {testApproverKey}}
			},
			cookie: func(cookie *http.Cookie) []*http.Cookie { return []*http.Cookie{cookie} },
			mutate: func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newUIHarness(t, nil)
			csrf, csrfCookie := h.getLoginForm(t)
			body, contentType := formBody(test.body(csrf))
			resp := h.do(http.MethodPost, "/ui/login", body, contentType, test.cookie(csrfCookie), test.mutate)
			if resp.StatusCode != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", resp.StatusCode)
			}
			_ = bodyOf(t, resp)
			if responseCookie(resp, uiSessionCookieName) != nil {
				t.Fatal("CSRF failure issued a session cookie")
			}
			if count := h.api.ui.sessions.count(); count != 0 {
				t.Fatalf("CSRF failure created %d sessions", count)
			}
		})
	}
}

func TestLoginCSRFCheckedBeforeLookup(t *testing.T) {
	h := newUIHarness(t, nil)
	body, contentType := formBody(url.Values{"api_key": {strings.Repeat("x", 64)}})
	resp := h.do(http.MethodPost, "/ui/login", body, contentType, nil, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 before key lookup", resp.StatusCode)
	}
	_ = bodyOf(t, resp)
	if count := h.api.ui.sessions.count(); count != 0 {
		t.Fatalf("sessions = %d, want 0", count)
	}
}

func TestLoginCSRFMatchingOriginAllowed(t *testing.T) {
	h := newUIHarness(t, nil)
	csrf, csrfCookie := h.getLoginForm(t)
	body, contentType := formBody(url.Values{uiCSRFFormField: {csrf}, "api_key": {testApproverKey}})
	resp := h.do(http.MethodPost, "/ui/login", body, contentType, []*http.Cookie{csrfCookie}, func(r *http.Request) {
		r.Header.Set("Origin", "http://example.com")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
	})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiQueuePath {
		t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiQueuePath)
	}
}

func TestSessionCSRF(t *testing.T) {
	failures := []struct {
		name   string
		mutate func(*http.Request, string)
		body   func(string) url.Values
	}{
		{
			name: "missing token",
			body: func(string) url.Values { return url.Values{"x": {"1"}} },
		},
		{
			name: "wrong token",
			body: func(string) url.Values {
				return url.Values{uiCSRFFormField: {strings.Repeat("x", 43)}}
			},
		},
		{
			name: "cross origin",
			body: func(csrf string) url.Values {
				return url.Values{uiCSRFFormField: {csrf}}
			},
			mutate: func(r *http.Request, _ string) { r.Header.Set("Origin", "https://evil.example") },
		},
	}
	var identicalBody string
	for _, test := range failures {
		t.Run(test.name, func(t *testing.T) {
			h := newUIHarness(t, nil)
			_, cookie := h.login(t, testApproverKey, nil)
			session, ok := h.api.ui.sessions.lookup(cookie.Value)
			if !ok {
				t.Fatal("login session not found")
			}
			body, contentType := formBody(test.body(session.CSRF))
			var mutate func(*http.Request)
			if test.mutate != nil {
				mutate = func(r *http.Request) { test.mutate(r, session.CSRF) }
			}
			resp := h.do(http.MethodPost, "/ui/logout", body, contentType, []*http.Cookie{cookie}, mutate)
			if resp.StatusCode != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", resp.StatusCode)
			}
			rendered := bodyOf(t, resp)
			if responseCookie(resp, uiSessionCookieName) != nil {
				t.Fatal("CSRF failure cleared or replaced the session cookie")
			}
			if count := h.api.ui.sessions.count(); count != 1 {
				t.Fatalf("CSRF failure deleted the session: count = %d", count)
			}
			if identicalBody == "" {
				identicalBody = rendered
			} else if rendered != identicalBody {
				t.Fatalf("CSRF/origin failure pages differ:\n%s\n---\n%s", identicalBody, rendered)
			}
		})
	}

	t.Run("correct token logs out", func(t *testing.T) {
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
		if count := h.api.ui.sessions.count(); count != 0 {
			t.Fatalf("logout left %d sessions", count)
		}
	})
}

func TestSameOriginRequest(t *testing.T) {
	tests := []struct {
		name   string
		target string
		mutate func(*http.Request)
		want   bool
	}{
		{"no headers", "/ui/login", nil, true},
		{"matching origin", "/ui/login", func(r *http.Request) {
			r.Header.Set("Origin", "http://example.com")
		}, true},
		{"matching https origin", "https://example.com/ui/login", nil, true},
		{"scheme mismatch", "/ui/login", func(r *http.Request) {
			r.Header.Set("Origin", "https://example.com")
		}, false},
		{"host mismatch", "/ui/login", func(r *http.Request) {
			r.Header.Set("Origin", "http://evil.example")
		}, false},
		{"multiple origins", "/ui/login", func(r *http.Request) {
			r.Header.Add("Origin", "http://example.com")
			r.Header.Add("Origin", "http://evil.example")
		}, false},
		{"same-origin fetch metadata", "/ui/login", func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "same-origin")
		}, true},
		{"same-site fetch metadata", "/ui/login", func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "same-site")
		}, false},
		{"cross-site fetch metadata", "/ui/login", func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, test.target, nil)
			if test.mutate != nil {
				test.mutate(req)
			}
			if got := sameOriginRequest(req); got != test.want {
				t.Fatalf("sameOriginRequest = %v, want %v", got, test.want)
			}
		})
	}
}
