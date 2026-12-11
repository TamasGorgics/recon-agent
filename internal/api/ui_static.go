package api

import (
	"embed"
	"net/http"
)

// uiStaticFS holds the pinned, vendored browser asset and its provenance. The
// license and VENDORED.md are embedded so tests can verify the shipped bytes
// without reading the source tree at runtime.
//
//go:embed static/htmx.min.js static/htmx.LICENSE.txt static/VENDORED.md
var uiStaticFS embed.FS

const (
	uiHTMXAssetPath = "static/htmx.min.js"
	uiHTMXLicense   = "static/htmx.LICENSE.txt"
	uiHTMXVendored  = "static/VENDORED.md"
)

// handleStaticHTMX serves the pinned htmx 2.0.4 bytes. The URL is unhashed, so
// the cache is a short public max-age rather than an immutable claim.
func (u *uiServer) handleStaticHTMX(w http.ResponseWriter, r *http.Request) {
	body, err := uiStaticFS.ReadFile(uiHTMXAssetPath)
	if err != nil {
		u.api.logError(r, "ui static asset missing", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The static asset could not be loaded.")
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
