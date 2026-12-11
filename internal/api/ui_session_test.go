// covers: 13.3
package api

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

func testUISessionStore(t *testing.T) (*uiSessionStore, *clock.Fake) {
	t.Helper()
	clk := clock.NewFake(testClockTime)
	return newUISessionStore(config.DefaultUISessionTTL, clk), clk
}

func TestUISessionCreateLookupDelete(t *testing.T) {
	store, _ := testUISessionStore(t)
	principal := Principal{KeyID: "dev-approver", Role: config.RoleApprover}

	token, created, err := store.create(principal)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.KeyID != principal.KeyID || created.Role != principal.Role {
		t.Fatalf("session identity = %+v, want %+v", created, principal)
	}
	if created.CSRF == "" {
		t.Fatal("session CSRF is empty")
	}
	if _, err := base64.RawURLEncoding.DecodeString(created.CSRF); err != nil {
		t.Fatalf("session CSRF is not base64url: %v", err)
	}
	if !created.ExpiresAt.Equal(testClockTime.Add(config.DefaultUISessionTTL)) {
		t.Fatalf("ExpiresAt = %s, want %s", created.ExpiresAt, testClockTime.Add(config.DefaultUISessionTTL))
	}
	if count := store.count(); count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}

	lookedUp, ok := store.lookup(token)
	if !ok {
		t.Fatal("lookup of a fresh token failed")
	}
	if lookedUp.KeyID != principal.KeyID || lookedUp.Role != principal.Role || lookedUp.CSRF != created.CSRF {
		t.Fatalf("lookup = %+v, want %+v", lookedUp, created)
	}

	secondToken, second, err := store.create(principal)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if secondToken == token || second.CSRF == created.CSRF {
		t.Fatal("two sessions reused a token or CSRF value")
	}

	store.delete(token)
	if _, ok := store.lookup(token); ok {
		t.Fatal("deleted session still resolves")
	}
	if _, ok := store.lookup(secondToken); !ok {
		t.Fatal("deleting one session removed another")
	}
}

func TestUISessionExpiry(t *testing.T) {
	store, clk := testUISessionStore(t)
	token, _, err := store.create(Principal{KeyID: "dev-viewer", Role: config.RoleViewer})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	clk.Advance(config.DefaultUISessionTTL - time.Second)
	if _, ok := store.lookup(token); !ok {
		t.Fatal("session expired one second early")
	}
	clk.Advance(time.Second)
	if _, ok := store.lookup(token); ok {
		t.Fatal("session survived its absolute TTL")
	}
	if count := store.count(); count != 0 {
		t.Fatalf("expired entry was not deleted on access: count = %d", count)
	}
}

func TestUISessionTamperAndUnknown(t *testing.T) {
	store, _ := testUISessionStore(t)
	token, _, err := store.create(Principal{KeyID: "dev-admin", Role: config.RoleAdmin})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	replacement := byte('A')
	if token[len(token)-1] == 'A' {
		replacement = 'B'
	}
	tampered := token[:len(token)-1] + string(replacement)
	if _, ok := store.lookup(tampered); ok {
		t.Fatal("tampered token resolved")
	}
	if _, ok := store.lookup(""); ok {
		t.Fatal("empty token resolved")
	}
	if _, ok := store.lookup("not-a-session"); ok {
		t.Fatal("unknown token resolved")
	}
	if count := store.count(); count != 1 {
		t.Fatalf("count = %d, want the original session retained", count)
	}
}

func TestUISessionCapEviction(t *testing.T) {
	store, clk := testUISessionStore(t)
	first := ""
	last := ""
	for i := 0; i <= uiSessionCap; i++ {
		clk.Advance(time.Millisecond)
		token, _, err := store.create(Principal{KeyID: fmt.Sprintf("key-%d", i), Role: config.RoleViewer})
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		if i == 0 {
			first = token
		}
		last = token
	}
	if count := store.count(); count != uiSessionCap {
		t.Fatalf("count = %d, want cap %d", count, uiSessionCap)
	}
	if _, ok := store.lookup(first); ok {
		t.Fatal("earliest-expiring session was not evicted at cap")
	}
	if _, ok := store.lookup(last); !ok {
		t.Fatal("newest session was evicted")
	}
}

func TestUISessionCookieFlags(t *testing.T) {
	h := newUIHarness(t, nil)
	resp, cookie := h.login(t, testApproverKey, nil)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login status = %d, want 303", resp.StatusCode)
	}
	if cookie == nil {
		t.Fatal("login did not set a session cookie")
	}
	if !cookie.HttpOnly {
		t.Error("session cookie is not HttpOnly")
	}
	if !cookie.Secure {
		t.Error("session cookie is not Secure by default")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", cookie.SameSite)
	}
	if cookie.Path != "/" {
		t.Errorf("Path = %q, want /", cookie.Path)
	}
	if cookie.MaxAge != int(config.DefaultUISessionTTL/time.Second) {
		t.Errorf("MaxAge = %d, want %d", cookie.MaxAge, int(config.DefaultUISessionTTL/time.Second))
	}
}

func TestUISessionCookieLoopbackInsecure(t *testing.T) {
	h := newUIHarness(t, func(opts *Options) {
		opts.UI.InsecureCookie = true
	})
	resp, cookie := h.loginAt(t, "http://127.0.0.1:8080/ui/login", testViewerKey, nil)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("loopback login status = %d, want 303", resp.StatusCode)
	}
	if cookie == nil {
		t.Fatal("loopback login did not set a session cookie")
	}
	if cookie.Secure {
		t.Fatal("loopback insecure cookie is Secure; loopback HTTP cannot send it")
	}

	nonLoopback := h.do(http.MethodGet, "http://example.com/ui/login", "", "", nil, nil)
	if nonLoopback.StatusCode != http.StatusOK {
		t.Fatalf("non-loopback login form status = %d, want 200", nonLoopback.StatusCode)
	}
	_ = bodyOf(t, nonLoopback)
	csrf, csrfCookie := h.getLoginFormAt(t, "http://example.com/ui/login")
	body, contentType := formBody(map[string][]string{
		uiCSRFFormField: {csrf},
		"api_key":       {testViewerKey},
	})
	resp = h.do(http.MethodPost, "http://example.com/ui/login", body, contentType, []*http.Cookie{csrfCookie}, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("non-loopback insecure login status = %d, want 403", resp.StatusCode)
	}
	_ = bodyOf(t, resp)
	if responseCookie(resp, uiSessionCookieName) != nil {
		t.Fatal("non-loopback insecure login issued a session cookie")
	}
	if count := h.api.ui.sessions.count(); count != 1 {
		t.Fatalf("sessions = %d, want only the loopback session", count)
	}
}

func TestRequireSessionRedirects(t *testing.T) {
	t.Run("missing cookie", func(t *testing.T) {
		h := newUIHarness(t, nil)
		resp := h.do(http.MethodPost, "/ui/logout", "", "", nil, nil)
		if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiLoginPath {
			t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiLoginPath)
		}
	})

	t.Run("tampered cookie", func(t *testing.T) {
		h := newUIHarness(t, nil)
		resp := h.do(http.MethodPost, "/ui/logout", "", "", []*http.Cookie{{Name: uiSessionCookieName, Value: "tampered"}}, nil)
		if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiLoginPath {
			t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiLoginPath)
		}
		cleared := responseCookie(resp, uiSessionCookieName)
		if cleared == nil || cleared.MaxAge > 0 {
			t.Fatalf("tampered cookie was not cleared: %+v", cleared)
		}
	})

	t.Run("expired session", func(t *testing.T) {
		h := newUIHarness(t, nil)
		_, cookie := h.login(t, testViewerKey, nil)
		h.clk.Advance(config.DefaultUISessionTTL)
		resp := h.do(http.MethodPost, "/ui/logout", "", "", []*http.Cookie{cookie}, nil)
		if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != uiLoginPath {
			t.Fatalf("status/Location = %d/%q, want 303 %q", resp.StatusCode, resp.Header.Get("Location"), uiLoginPath)
		}
		if count := h.api.ui.sessions.count(); count != 0 {
			t.Fatalf("expired session still stored: count = %d", count)
		}
	})
}
