package api

import (
	"crypto/subtle"
	"net/http"
	"time"
)

const (
	// uiLoginCSRFCookieName is the short-lived double-submit cookie used only
	// by GET/POST /ui/login. It is deliberately not HttpOnly so a browser
	// form can echo it; it is not a session and grants nothing.
	uiLoginCSRFCookieName = "recon_ui_login_csrf"
	uiLoginCSRFTTL        = 5 * time.Minute
	uiCSRFFormField       = "_csrf"
)

// issueLoginCSRF generates a fresh login token, stores it in the scoped cookie,
// and returns the same value for the hidden form field.
func (u *uiServer) issueLoginCSRF(w http.ResponseWriter, r *http.Request) (string, error) {
	token, err := randomUIToken(uiSessionCSRFBytes)
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     uiLoginCSRFCookieName,
		Value:    token,
		Path:     "/ui",
		MaxAge:   int(uiLoginCSRFTTL / time.Second),
		HttpOnly: false,
		Secure:   u.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
	return token, nil
}

func (u *uiServer) clearLoginCSRF(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     uiLoginCSRFCookieName,
		Value:    "",
		Path:     "/ui",
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: false,
		Secure:   u.cookieSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// validateLoginCSRF checks the login double-submit cookie and the hidden field.
// Origin and Sec-Fetch-Site are checked first. Every failure writes the same
// generic 403 and the caller must not look up the API key.
func (u *uiServer) validateLoginCSRF(w http.ResponseWriter, r *http.Request) bool {
	if !sameOriginRequest(r) {
		u.writeCSRFFailure(w, r)
		return false
	}
	cookie, err := r.Cookie(uiLoginCSRFCookieName)
	if err != nil || cookie.Value == "" {
		u.writeCSRFFailure(w, r)
		return false
	}
	field := r.PostForm.Get(uiCSRFFormField)
	if !constantTimeEqual(cookie.Value, field) {
		u.writeCSRFFailure(w, r)
		return false
	}
	return true
}

// validateSessionCSRF checks the per-session synchronizer token. The session
// token is fixed for the session's lifetime and compared in constant time.
func (u *uiServer) validateSessionCSRF(w http.ResponseWriter, r *http.Request, session uiSession) bool {
	if !sameOriginRequest(r) {
		u.writeCSRFFailure(w, r)
		return false
	}
	field := r.PostForm.Get(uiCSRFFormField)
	if !constantTimeEqual(session.CSRF, field) {
		u.writeCSRFFailure(w, r)
		return false
	}
	return true
}

// writeCSRFFailure is deliberately identical for a missing token, a mismatched
// token, and a cross-origin request. It never echoes a token.
func (u *uiServer) writeCSRFFailure(w http.ResponseWriter, r *http.Request) {
	u.writeError(w, r, http.StatusForbidden, "Forbidden", "The request could not be verified.")
}

// constantTimeEqual compares two CSRF values without an early exit on content.
func constantTimeEqual(expected, provided string) bool {
	if expected == "" || provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}
