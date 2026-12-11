package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

const (
	// uiSessionCookieName is the opaque session cookie. Its value is a random
	// token, never an API key or any secret-derived material.
	uiSessionCookieName = "recon_ui_session"

	// uiSessionTokenBytes and uiSessionCSRFBytes are the raw entropy sizes
	// from spec section 5. Both are encoded base64url without padding.
	uiSessionTokenBytes = 32
	uiSessionCSRFBytes  = 32

	// uiSessionCap bounds the process-local store.
	uiSessionCap = 1024
)

// uiSession is the server-side record behind one opaque cookie. The raw token
// is never stored; the map key is its SHA-256 digest.
type uiSession struct {
	KeyID     string
	Role      config.Role
	CSRF      string
	ExpiresAt time.Time
}

// randomUIToken returns n cryptographically random bytes as unpadded base64url.
func randomUIToken(n int) (string, error) {
	buffer := make([]byte, n)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

// uiSessionStore is a mutex-protected, process-local session map. It has a hard
// cap and an absolute TTL; there is no sliding renewal.
type uiSessionStore struct {
	mu      sync.Mutex
	entries map[[sha256.Size]byte]uiSession
	ttl     time.Duration
	clock   clock.Clock
}

func newUISessionStore(ttl time.Duration, clk clock.Clock) *uiSessionStore {
	return &uiSessionStore{
		entries: make(map[[sha256.Size]byte]uiSession),
		ttl:     ttl,
		clock:   clk,
	}
}

// create issues a fresh token and CSRF value. It prunes expired entries, then
// evicts the earliest-expiring entry when the store is still at cap.
func (s *uiSessionStore) create(principal Principal) (string, uiSession, error) {
	token, err := randomUIToken(uiSessionTokenBytes)
	if err != nil {
		return "", uiSession{}, err
	}
	csrf, err := randomUIToken(uiSessionCSRFBytes)
	if err != nil {
		return "", uiSession{}, err
	}
	now := s.clock.Now()
	session := uiSession{
		KeyID:     principal.KeyID,
		Role:      principal.Role,
		CSRF:      csrf,
		ExpiresAt: now.Add(s.ttl),
	}
	digest := sha256.Sum256([]byte(token))

	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(now)
	if len(s.entries) >= uiSessionCap {
		s.evictEarliestLocked()
	}
	s.entries[digest] = session
	return token, session, nil
}

// lookup resolves a raw token and deletes an expired entry on access.
func (s *uiSessionStore) lookup(token string) (uiSession, bool) {
	if token == "" {
		return uiSession{}, false
	}
	digest := sha256.Sum256([]byte(token))
	now := s.clock.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.entries[digest]
	if !ok {
		return uiSession{}, false
	}
	if !now.Before(session.ExpiresAt) {
		delete(s.entries, digest)
		return uiSession{}, false
	}
	return session, true
}

// delete removes one session at logout.
func (s *uiSessionStore) delete(token string) {
	if token == "" {
		return
	}
	digest := sha256.Sum256([]byte(token))
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, digest)
}

// count reports the number of stored sessions.
func (s *uiSessionStore) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.entries)
}

func (s *uiSessionStore) pruneLocked(now time.Time) {
	for key, session := range s.entries {
		if !now.Before(session.ExpiresAt) {
			delete(s.entries, key)
		}
	}
}

func (s *uiSessionStore) evictEarliestLocked() {
	var earliestKey [sha256.Size]byte
	var earliest time.Time
	first := true
	for key, session := range s.entries {
		if first || session.ExpiresAt.Before(earliest) {
			earliestKey = key
			earliest = session.ExpiresAt
			first = false
		}
	}
	if !first {
		delete(s.entries, earliestKey)
	}
}

// setSessionCookie writes the opaque session cookie with the spec flags.
func (u *uiServer) setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     uiSessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(u.cfg.SessionTTL / time.Second),
		HttpOnly: true,
		Secure:   u.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// clearSessionCookie expires the session cookie in the browser.
func (u *uiServer) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     uiSessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		Secure:   u.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// cookieSecure returns false only for an explicit loopback request while the
// insecure-cookie development flag is enabled. Every other request gets a
// Secure cookie.
func (u *uiServer) cookieSecure(r *http.Request) bool {
	if !u.cfg.InsecureCookie {
		return true
	}
	return !isLoopbackHost(r.Host)
}

// isLoopbackHost accepts exactly localhost, 127.0.0.1, and ::1, with or
// without a port. The config loader enforces the same allow-list on API_ADDR.
func isLoopbackHost(hostport string) bool {
	host := hostport
	if parsed, _, err := net.SplitHostPort(hostport); err == nil {
		host = parsed
	}
	host = strings.Trim(host, "[]")
	return strings.EqualFold(host, "localhost") || host == "127.0.0.1" || host == "::1"
}

type uiSessionContextKey struct{}

// uiSessionContext carries both the server-side record and the opaque token so
// logout can delete exactly the presented session.
type uiSessionContext struct {
	Session uiSession
	Token   string
}

func uiSessionFromContext(ctx context.Context) (uiSessionContext, bool) {
	if ctx == nil {
		return uiSessionContext{}, false
	}
	value, ok := ctx.Value(uiSessionContextKey{}).(uiSessionContext)
	return value, ok
}

// currentSession resolves the session cookie without issuing a redirect.
func (u *uiServer) currentSession(r *http.Request) (uiSession, string, bool) {
	cookie, err := r.Cookie(uiSessionCookieName)
	if err != nil || cookie.Value == "" {
		return uiSession{}, "", false
	}
	session, ok := u.sessions.lookup(cookie.Value)
	if !ok {
		return uiSession{}, "", false
	}
	return session, cookie.Value, true
}

// requireSession protects session-bound routes. A missing, expired, or tampered
// cookie redirects to the login page and clears the unusable cookie.
func (u *uiServer) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessionContext, ok := u.requireSessionRequest(w, r)
		if !ok {
			return
		}
		ctx := context.WithValue(r.Context(), uiSessionContextKey{}, sessionContext)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requireSessionRequest resolves the session for handlers that must parse a
// path UUID before the session check (spec section 7 ordering). It performs the
// same redirect/cookie-clear behavior as the middleware and publishes the
// principal to the access-log state.
func (u *uiServer) requireSessionRequest(w http.ResponseWriter, r *http.Request) (uiSessionContext, bool) {
	session, token, ok := u.currentSession(r)
	if !ok {
		if _, err := r.Cookie(uiSessionCookieName); err == nil {
			u.clearSessionCookie(w, r)
		}
		u.redirect(w, uiLoginPath)
		return uiSessionContext{}, false
	}
	if state := requestStateFrom(r.Context()); state != nil {
		state.principal = Principal{KeyID: session.KeyID, Role: session.Role}
	}
	return uiSessionContext{Session: session, Token: token}, true
}
