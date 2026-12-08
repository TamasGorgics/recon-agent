package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/config"
)

// covers: 13.3

func TestLookupPrincipalMatchesEveryConfiguredKey(t *testing.T) {
	a := &API{keys: testKeys()}
	tests := []struct {
		name   string
		secret string
		want   Principal
	}{
		{"admin", testAdminKey, Principal{KeyID: "dev-admin", Role: config.RoleAdmin}},
		{"approver", testApproverKey, Principal{KeyID: "dev-approver", Role: config.RoleApprover}},
		{"viewer", testViewerKey, Principal{KeyID: "dev-viewer", Role: config.RoleViewer}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := a.lookupPrincipal(test.secret)
			if !ok {
				t.Fatalf("lookupPrincipal(%s key) = not found", test.name)
			}
			if got != test.want {
				t.Fatalf("lookupPrincipal(%s key) = %+v, want %+v", test.name, got, test.want)
			}
		})
	}
}

func TestLookupPrincipalRejectsUnknownTokens(t *testing.T) {
	a := &API{keys: testKeys()}
	tests := []struct {
		name  string
		token string
	}{
		{"empty", ""},
		{"wrong", "not-a-configured-key-0123456789abcdef"},
		{"prefix", testAdminKey[:len(testAdminKey)-1]},
		{"suffix", "x" + testAdminKey},
		{"sha256 hex of key", "5f4dcc3b5aa765d61d8327deb882cf99"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got, ok := a.lookupPrincipal(test.token); ok {
				t.Fatalf("lookupPrincipal(%q) = %+v, want not found", test.name, got)
			}
		})
	}
	if _, ok := (&API{}).lookupPrincipal(testAdminKey); ok {
		t.Fatal("lookupPrincipal found a key with no configured keys")
	}
}

func TestAuthenticateDelegatesToLookupPrincipal(t *testing.T) {
	a := &API{keys: testKeys()}
	tests := []struct {
		name   string
		secret string
	}{
		{"admin", testAdminKey},
		{"approver", testApproverKey},
		{"viewer", testViewerKey},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			want, ok := a.lookupPrincipal(test.secret)
			if !ok {
				t.Fatalf("lookupPrincipal(%s) = not found", test.name)
			}
			var got Principal
			var found bool
			handler := a.authenticate(config.RoleViewer, http.HandlerFunc(
				func(_ http.ResponseWriter, r *http.Request) {
					got, found = PrincipalFromContext(r.Context())
				}))
			request := httptest.NewRequest(http.MethodGet, "/v1/cases", nil)
			request.Header.Set("Authorization", "Bearer "+test.secret)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK {
				t.Fatalf("authenticate status = %d, want 200", recorder.Code)
			}
			if !found || got != want {
				t.Fatalf("authenticated principal = %+v/%v, want %+v/true", got, found, want)
			}
		})
	}
}

func TestAuthenticateRejectsUnknownToken(t *testing.T) {
	a := &API{keys: testKeys()}
	called := false
	handler := a.authenticate(config.RoleViewer, http.HandlerFunc(
		func(http.ResponseWriter, *http.Request) { called = true }))
	request := httptest.NewRequest(http.MethodGet, "/v1/cases", nil)
	request.Header.Set("Authorization", "Bearer not-a-configured-key-0123456789abcdef")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("authenticate status = %d, want 401", recorder.Code)
	}
	if called {
		t.Fatal("authenticate called the next handler for an unknown token")
	}
}
