package api

import (
	"net/http"
)

// genericLoginFailure is used for an empty, unknown, or otherwise invalid API
// key. It never names which condition failed and never echoes key material.
const genericLoginFailure = "The API key could not be verified."

// handleLoginGet renders the login form and issues a fresh short-lived login
// CSRF cookie. A valid existing session is redirected to the queue.
func (u *uiServer) handleLoginGet(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := u.currentSession(r); ok {
		u.redirect(w, uiQueuePath)
		return
	}
	csrf, err := u.issueLoginCSRF(w, r)
	if err != nil {
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The sign-in form could not be prepared.")
		return
	}
	u.writeHTML(w, r, http.StatusOK, "login", uiLoginPage{Title: "Sign in", CSRF: csrf})
}

// handleLoginPost validates the login CSRF, the request origin, and the API key,
// then creates a brand-new session. A failed attempt creates no session and
// never echoes the key.
func (u *uiServer) handleLoginPost(w http.ResponseWriter, r *http.Request) {
	if err := parseUIForm(w, r); err != nil {
		u.writeFormError(w, r, err)
		return
	}
	if !u.validateLoginCSRF(w, r) {
		return
	}
	// An insecure cookie is a loopback-only development mode. Reject a
	// non-loopback login before authentication so the flag can never silently
	// downgrade a real deployment.
	if u.cfg.InsecureCookie && !isLoopbackHost(r.Host) {
		u.writeError(w, r, http.StatusForbidden, "Forbidden", "The request could not be completed.")
		return
	}
	apiKey := r.PostForm.Get("api_key")
	if apiKey == "" {
		u.writeError(w, r, http.StatusUnauthorized, "Unauthorized", genericLoginFailure)
		return
	}
	principal, ok := u.api.lookupPrincipal(apiKey)
	if !ok {
		u.writeError(w, r, http.StatusUnauthorized, "Unauthorized", genericLoginFailure)
		return
	}
	token, _, err := u.sessions.create(principal)
	if err != nil {
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "A session could not be created.")
		return
	}
	if state := requestStateFrom(r.Context()); state != nil {
		state.principal = principal
	}
	u.clearLoginCSRF(w, r)
	u.setSessionCookie(w, r, token)
	u.redirect(w, uiQueuePath)
}

// handleLogout deletes the presented session, expires the cookie, and returns
// to the login page. The middleware guarantees a valid session context, and the
// synchronizer CSRF check happens before the session is removed.
func (u *uiServer) handleLogout(w http.ResponseWriter, r *http.Request) {
	sessionContext, ok := uiSessionFromContext(r.Context())
	if !ok {
		u.redirect(w, uiLoginPath)
		return
	}
	if err := parseUIForm(w, r); err != nil {
		u.writeFormError(w, r, err)
		return
	}
	if !u.validateSessionCSRF(w, r, sessionContext.Session) {
		return
	}
	u.sessions.delete(sessionContext.Token)
	u.clearSessionCookie(w, r)
	u.redirect(w, uiLoginPath)
}
