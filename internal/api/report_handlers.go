package api

import (
	"fmt"
	"net/http"

	"github.com/TamasGorgics/recon-agent/internal/reports"
)

// handleDailyReport implements GET /v1/reports/daily. The date is validated
// before any rendering work; missing, malformed, or future dates are 400 and
// the browser never sees an internal cause. HTML is the default and PDF is
// served as an attachment named after the business date.
func (a *API) handleDailyReport(w http.ResponseWriter, r *http.Request) {
	values, clientErr := parseQuery(r)
	if clientErr != nil {
		a.writeClientError(w, r, clientErr)
		return
	}
	for key := range values {
		switch key {
		case "date", "format":
		default:
			a.writeClientError(w, r, invalidQueryError())
			return
		}
	}

	rawDate, present := values["date"]
	if !present {
		a.writeClientError(w, r, newClientError(http.StatusBadRequest, codeInvalidRequest,
			"date is required"))
		return
	}
	dateText, ok := singleQueryValue(rawDate)
	if !ok {
		a.writeClientError(w, r, newClientError(http.StatusBadRequest, codeInvalidRequest,
			"date must be exactly one YYYY-MM-DD value"))
		return
	}
	businessDate, err := reports.ParseBusinessDate(dateText, a.clock)
	if err != nil {
		a.writeClientError(w, r, newClientError(http.StatusBadRequest, codeInvalidRequest,
			"date must be a real UTC calendar date on or before today"))
		return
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

	if format == "pdf" {
		document, err := a.reports.RenderPDF(r.Context(), businessDate)
		if err != nil {
			a.writeServiceError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition",
			fmt.Sprintf(`attachment; filename="daily-%s.pdf"`, businessDate))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(document)
		return
	}

	document, err := a.reports.RenderHTML(r.Context(), businessDate)
	if err != nil {
		a.writeServiceError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(document)
}
