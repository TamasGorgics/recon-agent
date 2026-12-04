package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/TamasGorgics/recon-agent/internal/casefile"
)

// caseFileDateLayout is the Content-Disposition date form. It is a constant
// layout, never a locale: the document date comes from the injected clock in
// casefile.Build.
const caseFileDateLayout = "2006-01-02"

// handleCaseFileReport implements GET /v1/cases/{id}/file. It reuses the
// existing case-read snapshot and the same viewer role as GET /v1/cases/{id};
// the only new work is mapping that snapshot into the renderer input and
// choosing HTML (default, inline) or PDF (attachment). Both formats render from
// the same HTML source. A malformed id or format is rejected before any store
// or render call, and every failure is the shared generic envelope.
func (a *API) handleCaseFileReport(w http.ResponseWriter, r *http.Request) {
	caseID := chi.URLParam(r, "id")
	if !uuidPattern.MatchString(caseID) {
		a.writeClientError(w, r, newClientError(http.StatusBadRequest, codeInvalidRequest,
			"case id must be a UUID"))
		return
	}
	values, clientErr := parseQuery(r)
	if clientErr != nil {
		a.writeClientError(w, r, clientErr)
		return
	}
	for key := range values {
		if key != "format" {
			a.writeClientError(w, r, invalidQueryError())
			return
		}
	}
	format := "html"
	if rawFormat, present := values["format"]; present {
		value, ok := singleQueryValue(rawFormat)
		if !ok || (value != "html" && value != "pdf") {
			a.writeClientError(w, r, newClientError(http.StatusBadRequest, codeInvalidRequest,
				"format must be html or pdf"))
			return
		}
		format = value
	}

	document, err := a.caseFile.GetCaseFile(r.Context(), caseID)
	if err != nil {
		a.writeServiceError(w, r, err)
		return
	}
	file, err := casefile.Build(caseFileInput(document, a.caseFilePhoenix), a.clock)
	if err != nil {
		a.writeServiceError(w, r, err)
		return
	}

	if format == "pdf" {
		rendered, err := casefile.RenderPDF(r.Context(), file, a.caseFilePDF)
		if err != nil {
			a.writeServiceError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", fmt.Sprintf(
			`attachment; filename="case-file-%s-%s.pdf"`, shortCaseID(caseID),
			file.GeneratedAt.UTC().Format(caseFileDateLayout)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(rendered)
		return
	}

	rendered, err := casefile.RenderHTML(file)
	if err != nil {
		a.writeServiceError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(rendered)
}

// shortCaseID is the first UUID group, used only in the download filename.
func shortCaseID(caseID string) string {
	if len(caseID) > 8 {
		return caseID[:8]
	}
	return caseID
}
