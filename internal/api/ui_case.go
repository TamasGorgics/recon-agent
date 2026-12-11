package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/TamasGorgics/recon-agent/internal/casefile"
	"github.com/TamasGorgics/recon-agent/internal/cases"
)

type uiCasePage struct {
	Title       string
	CaseID      string
	ShortCaseID string
	Status      string
	ValueMinor  int64
	Currency    string
	CreatedAt   string
	FilePath    string
	HTMXPath    string
	Proposals   []uiProposalRow
	Empty       bool
	Recorded    bool
}

// handleCase renders the case shell: metadata, pending proposal summaries with
// forms when the session may decide, and a link to the separate case-file
// document. It never embeds the rendered case file in this page.
func (u *uiServer) handleCase(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "id")
	if !uuidPattern.MatchString(caseID) {
		u.writeError(w, r, http.StatusBadRequest, "Bad request", "The case id must be a UUID.")
		return
	}
	sessionContext, ok := u.requireSessionRequest(w, r)
	if !ok {
		return
	}
	document, err := u.api.caseFile.GetCaseFile(r.Context(), caseID)
	if err != nil {
		if errors.Is(err, cases.ErrCaseNotFound) {
			u.writeError(w, r, http.StatusNotFound, "Not found", "The requested case does not exist.")
			return
		}
		u.api.logError(r, "ui case read failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The case could not be loaded.")
		return
	}
	items, err := u.store.ListPendingProposalsByCase(r.Context(), caseID)
	if err != nil {
		u.api.logError(r, "ui case pending read failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The case could not be loaded.")
		return
	}

	now := u.api.clock.Now()
	page := uiCasePage{
		Title:       "Case " + shortIdentifier(caseID),
		CaseID:      document.Case.ID,
		ShortCaseID: shortIdentifier(document.Case.ID),
		Status:      document.Case.Status,
		ValueMinor:  document.Case.ValueMinor,
		Currency:    document.Case.Currency,
		CreatedAt:   document.Case.CreatedAt.UTC().Format("2006-01-02 15:04:05 UTC"),
		FilePath:    uiCasePrefix + caseID + "/file",
		HTMXPath:    uiHTMXPath,
		Empty:       len(items) == 0,
		Recorded:    r.URL.Query().Get("recorded") == "1",
	}
	page.Proposals = make([]uiProposalRow, 0, len(items))
	for _, item := range items {
		page.Proposals = append(page.Proposals, u.proposalRow(now, sessionContext.Session, item))
	}
	u.writeHTML(w, r, http.StatusOK, "case", page)
}

// handleCaseFile serves the M5-08 report as its own cookie-authenticated
// document. It reuses exactly the JSON case-file path's input/build/render
// pipeline; the only difference is the framing-friendly CSP exception for the
// report's inline style block.
func (u *uiServer) handleCaseFile(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "id")
	if !uuidPattern.MatchString(caseID) {
		u.writeError(w, r, http.StatusBadRequest, "Bad request", "The case id must be a UUID.")
		return
	}
	if _, ok := u.requireSessionRequest(w, r); !ok {
		return
	}
	document, err := u.api.caseFile.GetCaseFile(r.Context(), caseID)
	if err != nil {
		if errors.Is(err, cases.ErrCaseNotFound) {
			u.writeError(w, r, http.StatusNotFound, "Not found", "The requested case does not exist.")
			return
		}
		u.api.logError(r, "ui case file read failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The case file could not be loaded.")
		return
	}
	file, err := casefile.Build(caseFileInput(document, u.api.caseFilePhoenix), u.api.clock)
	if err != nil {
		u.api.logError(r, "ui case file build failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The case file could not be built.")
		return
	}
	rendered, err := casefile.RenderHTML(file)
	if err != nil {
		u.api.logError(r, "ui case file render failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The case file could not be rendered.")
		return
	}
	setUICaseFileHeaders(w)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(rendered)
}

// setUICaseFileHeaders applies the base UI security headers with the single
// documented case-file style exception. The document is a full HTML page, so
// the CSP (not template composition) keeps scripts same-origin.
func setUICaseFileHeaders(w http.ResponseWriter) {
	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Frame-Options", "SAMEORIGIN")
	header.Set("Content-Security-Policy", uiCaseFileContentSecurityPolicy)
}
