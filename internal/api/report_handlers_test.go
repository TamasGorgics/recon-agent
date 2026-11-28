package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestDailyReportHTMLDefault(t *testing.T) {
	h := newHarness(t, nil)
	response := h.expectStatus(http.MethodGet, RouteDailyReport+"?date=2026-11-10", "", "", testViewerKey, http.StatusOK)
	if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want text/html; charset=utf-8", got)
	}
	body := bodyOf(t, response)
	if body != string(h.reports.htmlBody) {
		t.Fatalf("body = %q, want the rendered HTML", body)
	}
	if h.reports.htmlCalls != 1 || h.reports.pdfCalls != 0 {
		t.Fatalf("renderer calls = html:%d pdf:%d, want 1/0", h.reports.htmlCalls, h.reports.pdfCalls)
	}
	if got := h.reports.htmlDate.String(); got != "2026-11-10" {
		t.Fatalf("HTML date = %q, want 2026-11-10", got)
	}
}

func TestDailyReportPDFHeaders(t *testing.T) {
	h := newHarness(t, nil)
	response := h.expectStatus(http.MethodGet, RouteDailyReport+"?date=2026-11-10&format=pdf", "", "", testViewerKey, http.StatusOK)
	if got := response.Header.Get("Content-Type"); got != "application/pdf" {
		t.Fatalf("content type = %q, want application/pdf", got)
	}
	if got := response.Header.Get("Content-Disposition"); got != `attachment; filename="daily-2026-11-10.pdf"` {
		t.Fatalf("content disposition = %q", got)
	}
	body := bodyOf(t, response)
	if body != string(h.reports.pdfBody) {
		t.Fatalf("body = %q, want the rendered PDF", body)
	}
	if h.reports.pdfCalls != 1 || h.reports.htmlCalls != 0 {
		t.Fatalf("renderer calls = html:%d pdf:%d, want 0/1", h.reports.htmlCalls, h.reports.pdfCalls)
	}
}

func TestDailyReportValidation(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{"missing date", "?format=html"},
		{"empty date", "?date="},
		{"malformed date", "?date=2026-1-01"},
		{"impossible date", "?date=2026-02-30"},
		{"future date", "?date=2026-11-12"},
		{"unknown format", "?date=2026-11-10&format=xml"},
		{"empty format", "?date=2026-11-10&format="},
		{"duplicate date", "?date=2026-11-10&date=2026-11-10"},
		{"duplicate format", "?date=2026-11-10&format=html&format=pdf"},
		{"unknown parameter", "?date=2026-11-10&scope=all"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, nil)
			response := h.expectStatus(http.MethodGet, RouteDailyReport+test.query, "", "", testViewerKey, http.StatusBadRequest)
			defer func() { _ = response.Body.Close() }()
			var envelope errorEnvelope
			if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if envelope.Error.Code != codeInvalidRequest && envelope.Error.Code != codeInvalidQuery {
				t.Fatalf("error code = %q, want an invalid request/query code", envelope.Error.Code)
			}
			if h.reports.htmlCalls != 0 || h.reports.pdfCalls != 0 {
				t.Fatalf("renderer was called for an invalid request: html:%d pdf:%d",
					h.reports.htmlCalls, h.reports.pdfCalls)
			}
		})
	}
}

func TestDailyReportRequiresAuthentication(t *testing.T) {
	h := newHarness(t, nil)
	for name, mutate := range map[string]func(*http.Request){
		"missing": nil,
		"unknown key": func(r *http.Request) {
			r.Header.Set("Authorization", "Bearer unknown-key-0123456789abcdef")
		},
	} {
		t.Run(name, func(t *testing.T) {
			response := h.request(http.MethodGet, RouteDailyReport+"?date=2026-11-10", "", "", "", mutate)
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", response.StatusCode)
			}
			assertErrorCode(t, response, codeUnauthenticated)
		})
	}
	if h.reports.htmlCalls != 0 {
		t.Fatalf("renderer calls = %d, want 0 for unauthenticated requests", h.reports.htmlCalls)
	}
}

func TestDailyReportRenderFailureReturns500Envelope(t *testing.T) {
	h := newHarness(t, nil)
	h.reports.htmlErr = errors.New("snapshot backend unavailable with secret detail")

	response := h.expectStatus(http.MethodGet, RouteDailyReport+"?date=2026-11-10", "", "", testViewerKey, http.StatusInternalServerError)
	defer func() { _ = response.Body.Close() }()
	assertErrorCode(t, response, codeInternal)
	if logs := h.logs.String(); !strings.Contains(logs, "snapshot backend unavailable with secret detail") {
		t.Fatalf("server log does not record the render failure:\n%s", logs)
	}
}

func TestDailyReportPDFFailureReturns500Envelope(t *testing.T) {
	h := newHarness(t, nil)
	h.reports.pdfErr = errors.New("chrome exited")

	response := h.expectStatus(http.MethodGet, RouteDailyReport+"?date=2026-11-10&format=pdf", "", "", testViewerKey, http.StatusInternalServerError)
	defer func() { _ = response.Body.Close() }()
	assertErrorCode(t, response, codeInternal)
	if body := bodyOf(t, response); strings.Contains(body, "chrome exited") {
		t.Fatalf("error body leaked the render cause: %q", body)
	}
}
