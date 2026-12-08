package api

import (
	"context"
	"errors"
	"mime"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/TamasGorgics/recon-agent/internal/config"
)

const (
	// uiLoginPath and uiQueuePath are the only redirect destinations the UI
	// issues directly. Every Location value is still validated.
	uiLoginPath  = "/ui/login"
	uiQueuePath  = "/ui/queue"
	uiCasePrefix = "/ui/cases/"
	uiHTMXPath   = "/ui/static/htmx.min.js"

	// uiMaxFormBytes bounds every UI form body. HTML forms here carry an API
	// key, a CSRF token, and a short reason; 64 KiB is ample.
	uiMaxFormBytes = 64 << 10

	// uiContentSecurityPolicy is the strict policy for every UI-authored page.
	// Scripts are same-origin only and there are no external assets. The
	// case-file response (later wave) is the single documented exception: it
	// needs style-src 'self' 'unsafe-inline' for the M5-08 report.
	uiContentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-src 'self'; frame-ancestors 'self'; base-uri 'none'; form-action 'self'; object-src 'none'"

	// uiCaseFileContentSecurityPolicy is the one documented exception to the
	// strict UI policy: the M5-08 report emits a self-contained inline style
	// block. Scripts stay same-origin only and no other directive is relaxed.
	uiCaseFileContentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-src 'self'; frame-ancestors 'self'; base-uri 'none'; form-action 'self'; object-src 'none'"
)

// UIStore is the read model for the approval UI. It is required when
// Options.UI.Enabled. It reads only summary columns: payload and evidence are
// never fetched for the queue, case shell, or decision pre-read.
type UIStore interface {
	ListPendingProposals(ctx context.Context, limit int) ([]PendingProposal, error)
	ListPendingProposalsByCase(ctx context.Context, caseID string) ([]PendingProposal, error)
	GetProposalSummary(ctx context.Context, proposalID string) (PendingProposal, error)
}

// uiServer owns the /ui subrouter, the in-memory session store, and the
// parsed template set. It is immutable after api.New.
type uiServer struct {
	api      *API
	cfg      config.UIType
	sessions *uiSessionStore
	tmpl     *uiTemplates
	store    UIStore
}

// newUIServer builds the UI router state. It never reads a request and never
// logs key material.
func newUIServer(a *API, cfg config.UIType, store UIStore) (*uiServer, error) {
	tmpl, err := newUITemplates()
	if err != nil {
		return nil, err
	}
	return &uiServer{
		api:      a,
		cfg:      cfg,
		sessions: newUISessionStore(cfg.SessionTTL, a.clock),
		tmpl:     tmpl,
		store:    store,
	}, nil
}

// router returns the chi subrouter mounted at /ui. The caller mounts it only
// when the UI is enabled; disabled /ui paths fall through to the ordinary 404.
func (u *uiServer) router() http.Handler {
	r := chi.NewRouter()
	r.NotFound(u.handleNotFound)
	r.MethodNotAllowed(u.handleMethodNotAllowed)

	r.Get("/login", u.handleLoginGet)
	r.Post("/login", u.handleLoginPost)
	// The pinned JS asset is not sensitive and is also useful on the login page;
	// it is served without a session so a browser can cache it normally.
	r.Get("/static/htmx.min.js", u.handleStaticHTMX)
	r.Group(func(r chi.Router) {
		r.Use(u.requireSession)
		r.Get("/queue", u.handleQueue)
		r.Post("/logout", u.handleLogout)
	})
	// UUID routes parse the id before the session check (spec section 7), so a
	// malformed id is always 400 even without a cookie.
	r.Get("/cases/{id}", u.handleCase)
	r.Get("/cases/{id}/file", u.handleCaseFile)
	r.Post("/proposals/{id}/decision", u.handleDecision)
	return r
}

func (u *uiServer) handleNotFound(w http.ResponseWriter, r *http.Request) {
	u.writeError(w, r, http.StatusNotFound, "Not found", "The requested page does not exist.")
}

func (u *uiServer) handleMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	u.writeError(w, r, http.StatusMethodNotAllowed, "Method not allowed", "The method is not allowed for this page.")
}

// setHTMLHeaders applies the spec section 12 headers to every UI-authored HTML
// response, including login, errors, and result fragments. Redirects carry no
// body and do not go through this helper.
func (u *uiServer) setHTMLHeaders(w http.ResponseWriter) {
	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Frame-Options", "SAMEORIGIN")
	header.Set("Content-Security-Policy", uiContentSecurityPolicy)
}

// writeHTML renders one named template before committing the response. A
// rendering failure becomes a minimal generic 500, never a partial page.
func (u *uiServer) writeHTML(w http.ResponseWriter, r *http.Request, status int, name string, data any) {
	body, err := u.tmpl.execute(name, data)
	if err != nil {
		u.api.logger.Error("ui template render failed",
			"request_id", RequestIDFromContext(r.Context()),
			"template", name,
			"error", err.Error(),
		)
		u.setHTMLHeaders(w)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("<!DOCTYPE html><html lang=\"en\"><head><title>Internal error</title></head><body><h1>Internal error</h1></body></html>"))
		return
	}
	u.setHTMLHeaders(w)
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// writeError renders the shared HTML error page with the spec headers.
func (u *uiServer) writeError(w http.ResponseWriter, r *http.Request, status int, title, message string) {
	u.writeHTML(w, r, status, "error", uiErrorPage{Title: title, Message: message})
}

// writeResult renders the htmx result fragment.
func (u *uiServer) writeResult(w http.ResponseWriter, r *http.Request, ok bool, message string) {
	u.writeHTML(w, r, http.StatusOK, "result", uiResultPage{OK: ok, Message: message})
}

// writeResultWithCase adds a relative case-page link to the fragment. The path
// is rendered through html/template, never trusted as HTML.
func (u *uiServer) writeResultWithCase(w http.ResponseWriter, r *http.Request, ok bool, message, casePath string) {
	u.writeHTML(w, r, http.StatusOK, "result", uiResultPage{OK: ok, Message: message, CasePath: casePath})
}

// redirect issues a 303 to a validated relative /ui path. The fallback is used
// when a caller-supplied target is not a safe same-origin UI path.
func (u *uiServer) redirect(w http.ResponseWriter, target string) {
	w.Header().Set("Location", sanitizeUIRedirect(target, uiLoginPath))
	w.WriteHeader(http.StatusSeeOther)
}

// sanitizeUIRedirect accepts only a single-slash /ui/... target. It rejects
// scheme-relative targets, absolute URLs, backslashes, control characters,
// dot-segment traversal, and encoded traversal. Anything else returns fallback.
func sanitizeUIRedirect(target, fallback string) string {
	if !strings.HasPrefix(target, "/ui/") || strings.HasPrefix(target, "//") {
		return fallback
	}
	if strings.ContainsAny(target, "\\\r\n\t") {
		return fallback
	}
	for i := 0; i < len(target); i++ {
		if target[i] < 0x20 || target[i] == 0x7f {
			return fallback
		}
	}
	lower := strings.ToLower(target)
	if strings.Contains(lower, "%2e") || strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c") {
		return fallback
	}
	path := target
	if index := strings.IndexByte(path, '?'); index >= 0 {
		path = path[:index]
	}
	if index := strings.IndexByte(path, '#'); index >= 0 {
		path = path[:index]
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == ".." || segment == "." {
			return fallback
		}
	}
	return target
}

var (
	errUIFormContentType = errors.New("ui: form content type required")
	errUIFormTooLarge    = errors.New("ui: form body too large")
	errUIFormInvalid     = errors.New("ui: form could not be parsed")
)

// parseUIForm enforces the urlencoded content type and the 64 KiB body bound
// before any handler reads a field. It never consumes more than the bound.
func parseUIForm(w http.ResponseWriter, r *http.Request) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/x-www-form-urlencoded" {
		return errUIFormContentType
	}
	r.Body = http.MaxBytesReader(w, r.Body, uiMaxFormBytes)
	if err := r.ParseForm(); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return errUIFormTooLarge
		}
		return errUIFormInvalid
	}
	return nil
}

// writeFormError maps a form parsing failure onto an HTML response.
func (u *uiServer) writeFormError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errUIFormTooLarge):
		u.writeError(w, r, http.StatusRequestEntityTooLarge, "Payload too large", "The form body is too large.")
	case errors.Is(err, errUIFormContentType):
		u.writeError(w, r, http.StatusUnsupportedMediaType, "Unsupported media type", "The form must be application/x-www-form-urlencoded.")
	default:
		u.writeError(w, r, http.StatusBadRequest, "Bad request", "The form could not be processed.")
	}
}

// sameOriginRequest enforces the Origin and Sec-Fetch-Site checks from spec
// section 6. Absent headers are allowed for command-line clients; a present
// header must prove a same-origin browser request. The comparison is strict and
// fails closed behind a proxy that rewrites Host or omits the scheme.
func sameOriginRequest(r *http.Request) bool {
	if origins := r.Header.Values("Origin"); len(origins) > 0 {
		if len(origins) != 1 {
			return false
		}
		origin := origins[0]
		if origin != "" {
			scheme := "http"
			if r.TLS != nil {
				scheme = "https"
			}
			if !strings.EqualFold(origin, scheme+"://"+r.Host) {
				return false
			}
		}
	}
	if sites := r.Header.Values("Sec-Fetch-Site"); len(sites) > 0 {
		if len(sites) != 1 || sites[0] != "same-origin" {
			return false
		}
	}
	return true
}
