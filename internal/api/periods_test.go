// covers: FIN-56, FIN-57

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/TamasGorgics/recon-agent/internal/periods"
)

const testPeriodID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"

func periodClosePath() string {
	return strings.Replace(RoutePeriodClose, "{id}", testPeriodID, 1)
}

func periodReopenPath() string {
	return strings.Replace(RoutePeriodReopen, "{id}", testPeriodID, 1)
}

func samplePeriodReport() periods.Report {
	closedAt := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	closedBy := "dev-admin"
	return periods.Report{
		Period: periods.ReportPeriod{
			ID:        testPeriodID,
			StartDate: "2026-11-01",
			EndDate:   "2026-11-30",
			Status:    "closed",
			ClosedAt:  &closedAt,
			ClosedBy:  &closedBy,
		},
		GeneratedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		Scopes: []periods.ReportScope{{
			ScopeID:               "scope-1",
			Currency:              "USD",
			AsOfDate:              "2026-11-30",
			LedgerBalanceMinor:    1000,
			LedgerOnlyMinor:       0,
			StatementClosingMinor: 1000,
			ExternalOnlyMinor:     0,
			UnexplainedMinor:      0,
			CaseCoverageMinor:     0,
			SuspenseCoverageMinor: 0,
			CoverageStatus:        "tied_out",
		}},
		OpenItems: []periods.ReportOpenItem{},
		History: []periods.ReportHistory{{
			Seq:       1,
			Action:    "period.close",
			ActorType: "human",
			ActorID:   "dev-admin",
			At:        closedAt,
			Reason:    "",
		}},
		Integrity: periods.ReportIntegrity{
			RunID:   "run-1",
			Status:  "passed",
			RunDate: "2026-11-30",
		},
	}
}

func decodeResponseJSON[T any](t *testing.T, response *http.Response) T {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	var value T
	if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
		t.Fatalf("decode response JSON: %v", err)
	}
	return value
}

func TestListPeriodsViewer(t *testing.T) {
	h := newHarness(t, nil)
	h.periods.summaries = []periods.PeriodSummary{{
		ID:        testPeriodID,
		StartDate: "2026-11-01",
		EndDate:   "2026-11-30",
		Status:    "open",
		TieOutSummary: []periods.TieOutScopeSummary{{
			ScopeID:          "scope-1",
			Currency:         "USD",
			AsOfDate:         "2026-11-30",
			UnexplainedMinor: 0,
		}},
	}}

	response := h.expectStatus(http.MethodGet, RoutePeriods, "", "", testViewerKey, http.StatusOK)
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("content type = %q, want JSON", got)
	}
	body := decodeResponseJSON[struct {
		Periods []periods.PeriodSummary `json:"periods"`
	}](t, response)
	if len(body.Periods) != 1 {
		t.Fatalf("periods = %+v, want one row", body.Periods)
	}
	if body.Periods[0].ID != testPeriodID || body.Periods[0].Status != "open" {
		t.Fatalf("period = %+v", body.Periods[0])
	}
	if len(body.Periods[0].TieOutSummary) != 1 ||
		body.Periods[0].TieOutSummary[0].ScopeID != "scope-1" {
		t.Fatalf("tie_out_summary = %+v", body.Periods[0].TieOutSummary)
	}
	if h.periods.listCalls != 1 || h.periods.listLimit != defaultListLimit {
		t.Fatalf("List calls/limit = %d/%d, want 1/%d", h.periods.listCalls, h.periods.listLimit, defaultListLimit)
	}
}

func TestListPeriodsEmptyIsArray(t *testing.T) {
	h := newHarness(t, nil)
	response := h.expectStatus(http.MethodGet, RoutePeriods, "", "", testViewerKey, http.StatusOK)
	body := bodyOf(t, response)
	if body != "{\"periods\":[]}\n" {
		t.Fatalf("body = %q, want an empty periods array", body)
	}
}

func TestListPeriodsLimitValidation(t *testing.T) {
	h := newHarness(t, nil)
	response := h.expectStatus(http.MethodGet, RoutePeriods+"?limit=200", "", "", testViewerKey, http.StatusOK)
	_ = response.Body.Close()
	if h.periods.listLimit != maxListLimit {
		t.Fatalf("limit = %d, want %d", h.periods.listLimit, maxListLimit)
	}

	for _, query := range []string{
		"?limit=0",
		"?limit=201",
		"?limit=abc",
		"?limit=1&limit=2",
		"?cursor=abc",
		"?start_date=2026-11-01",
	} {
		t.Run(query, func(t *testing.T) {
			h := newHarness(t, nil)
			response := h.expectStatus(http.MethodGet, RoutePeriods+query, "", "", testViewerKey, http.StatusBadRequest)
			assertErrorCode(t, response, codeInvalidQuery)
			if h.periods.listCalls != 0 {
				t.Fatal("List was called for an invalid query")
			}
		})
	}
}

func TestListPeriodsAuthentication(t *testing.T) {
	h := newHarness(t, nil)
	response := h.expectStatus(http.MethodGet, RoutePeriods, "", "", "", http.StatusUnauthorized)
	assertErrorCode(t, response, codeUnauthenticated)
	if h.periods.listCalls != 0 {
		t.Fatal("List was called for an unauthenticated request")
	}
	// A viewer-only route cannot produce 403 with the three valid roles:
	// approver and admin inherit viewer. Higher-role routes prove 403 below.
}

func TestClosePeriodSuccess(t *testing.T) {
	h := newHarness(t, nil)
	h.periods.report = samplePeriodReport()

	response := h.expectStatus(http.MethodPost, periodClosePath(), "", "", testAdminKey, http.StatusOK)
	got := decodeResponseJSON[periods.Report](t, response)
	if !reflect.DeepEqual(got, samplePeriodReport()) {
		t.Fatalf("report = %+v, want the service report", got)
	}
	if h.periods.closeCalls != 1 || h.periods.closeID != testPeriodID {
		t.Fatalf("Close calls/id = %d/%q", h.periods.closeCalls, h.periods.closeID)
	}
	wantActor := periods.Actor{Type: "human", ID: "dev-admin", Role: "admin"}
	if h.periods.closeActor != wantActor {
		t.Fatalf("actor = %+v, want %+v", h.periods.closeActor, wantActor)
	}
}

func TestClosePeriodErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"not found", periods.ErrPeriodNotFound, http.StatusNotFound, codePeriodNotFound},
		{"already closed", fmt.Errorf("%w: %s", periods.ErrPeriodClosed, testPeriodID), http.StatusConflict, codePeriodNotOpen},
		{"not ended", fmt.Errorf("%w: %s", periods.ErrPeriodNotEnded, testPeriodID), http.StatusConflict, codePeriodNotEnded},
		{"admin required", periods.ErrAdminRequired, http.StatusForbidden, codeForbidden},
		{"internal", errors.New("period backend unavailable with secret detail"), http.StatusInternalServerError, codeInternal},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, nil)
			h.periods.closeErr = test.err
			response := h.expectStatus(http.MethodPost, periodClosePath(), "", "", testAdminKey, test.status)
			if test.status == http.StatusInternalServerError {
				body := bodyOf(t, response)
				assertErrorCodeFromText(t, body, test.code)
				if strings.Contains(body, "secret detail") {
					t.Fatalf("error body leaked the service cause: %q", body)
				}
				return
			}
			assertErrorCode(t, response, test.code)
		})
	}
}

func TestClosePeriodBlockedEnvelope(t *testing.T) {
	h := newHarness(t, nil)
	h.periods.closeErr = &periods.CloseError{Blockers: []periods.Blocker{
		{
			Code:     periods.BlockerTieOutMissing,
			ScopeID:  "scope-1",
			Currency: "USD",
			Message:  "no statement at or before the period end",
			Details:  map[string]any{"end_date": "2026-11-30"},
		},
		{Code: periods.BlockerPeriodNotEnded, Message: "the period has not ended"},
	}}

	response := h.expectStatus(http.MethodPost, periodClosePath(), "", "", testAdminKey, http.StatusConflict)
	body := bodyOf(t, response)
	var envelope struct {
		Error struct {
			Code     string            `json:"code"`
			Message  string            `json:"message"`
			Blockers []periods.Blocker `json:"blockers"`
		} `json:"error"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatalf("decode blocked envelope: %v", err)
	}
	if envelope.Error.Code != codePeriodCloseBlocked {
		t.Fatalf("error code = %q, want %q", envelope.Error.Code, codePeriodCloseBlocked)
	}
	if envelope.Error.Message == "" || envelope.RequestID == "" {
		t.Fatalf("blocked envelope = %+v, want message and request_id", envelope)
	}
	if len(envelope.Error.Blockers) != 2 {
		t.Fatalf("blockers = %+v, want two", envelope.Error.Blockers)
	}
	// The service's finite order puts not-ended before the close checks.
	if envelope.Error.Blockers[0].Code != periods.BlockerPeriodNotEnded {
		t.Fatalf("blocker[0] = %q, want %q", envelope.Error.Blockers[0].Code, periods.BlockerPeriodNotEnded)
	}
	if envelope.Error.Blockers[1].Code != periods.BlockerTieOutMissing ||
		envelope.Error.Blockers[1].ScopeID != "scope-1" ||
		envelope.Error.Blockers[1].Details["end_date"] != "2026-11-30" {
		t.Fatalf("blocker[1] = %+v", envelope.Error.Blockers[1])
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		t.Fatalf("decode raw envelope: %v", err)
	}
	if _, topLevel := raw["blockers"]; topLevel {
		t.Fatalf("blockers must be inside error: %s", body)
	}
}

func TestClosePeriodRequiresAdmin(t *testing.T) {
	h := newHarness(t, nil)
	response := h.expectStatus(http.MethodPost, periodClosePath(), "", "", testViewerKey, http.StatusForbidden)
	assertErrorCode(t, response, codeForbidden)
	if h.periods.closeCalls != 0 {
		t.Fatal("Close was called for a viewer")
	}

	response = h.expectStatus(http.MethodPost, periodClosePath(), "", "", "", http.StatusUnauthorized)
	assertErrorCode(t, response, codeUnauthenticated)
	if h.periods.closeCalls != 0 {
		t.Fatal("Close was called for an unauthenticated request")
	}
}

func TestReopenPeriodSuccess(t *testing.T) {
	h := newHarness(t, nil)
	h.periods.report = samplePeriodReport()
	wantReason := "  correcting an operator typo  "

	response := h.expectStatus(http.MethodPost, periodReopenPath(),
		`{"reason":"`+wantReason+`"}`, "application/json", testAdminKey, http.StatusOK)
	got := decodeResponseJSON[periods.Report](t, response)
	if !reflect.DeepEqual(got, samplePeriodReport()) {
		t.Fatalf("report = %+v, want the service report", got)
	}
	if h.periods.reopenCalls != 1 || h.periods.reopenID != testPeriodID {
		t.Fatalf("Reopen calls/id = %d/%q", h.periods.reopenCalls, h.periods.reopenID)
	}
	if h.periods.reopenReason != wantReason {
		t.Fatalf("reason = %q, want %q", h.periods.reopenReason, wantReason)
	}
	wantActor := periods.Actor{Type: "human", ID: "dev-admin", Role: "admin"}
	if h.periods.reopenActor != wantActor {
		t.Fatalf("actor = %+v, want %+v", h.periods.reopenActor, wantActor)
	}
}

func TestReopenPeriodErrors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"invalid reason", periods.ErrInvalidReason, http.StatusBadRequest, codeInvalidReason},
		{"not found", periods.ErrPeriodNotFound, http.StatusNotFound, codePeriodNotFound},
		{"not closed", fmt.Errorf("%w: %s", periods.ErrPeriodNotClosed, testPeriodID), http.StatusConflict, codePeriodNotClosed},
		{"admin required", periods.ErrAdminRequired, http.StatusForbidden, codeForbidden},
		{"internal", errors.New("reopen backend unavailable"), http.StatusInternalServerError, codeInternal},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, nil)
			h.periods.reopenErr = test.err
			response := h.expectStatus(http.MethodPost, periodReopenPath(),
				`{"reason":"audit correction"}`, "application/json", testAdminKey, test.status)
			assertErrorCode(t, response, test.code)
		})
	}
}

func TestReopenPeriodInvalidReasonAndBody(t *testing.T) {
	for _, body := range []string{`{}`, `{"reason":""}`, `{"reason":"   "}`} {
		t.Run(body, func(t *testing.T) {
			h := newHarness(t, nil)
			response := h.expectStatus(http.MethodPost, periodReopenPath(),
				body, "application/json", testAdminKey, http.StatusBadRequest)
			assertErrorCode(t, response, codeInvalidReason)
			if h.periods.reopenCalls != 1 {
				t.Fatalf("Reopen calls = %d, want 1", h.periods.reopenCalls)
			}
		})
	}

	tests := []struct {
		name        string
		body        string
		contentType string
		status      int
		code        string
	}{
		{"malformed JSON", `{"reason":`, "application/json", http.StatusBadRequest, codeInvalidJSON},
		{"number reason", `{"reason":5}`, "application/json", http.StatusBadRequest, codeInvalidJSON},
		{"unknown field", `{"reason":"x","actor":"me"}`, "application/json", http.StatusBadRequest, codeInvalidJSON},
		{"missing content type", `{"reason":"x"}`, "", http.StatusUnsupportedMediaType, codeUnsupportedMedia},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, nil)
			response := h.expectStatus(http.MethodPost, periodReopenPath(),
				test.body, test.contentType, testAdminKey, test.status)
			assertErrorCode(t, response, test.code)
			if h.periods.reopenCalls != 0 {
				t.Fatal("Reopen was called for an invalid body")
			}
		})
	}
}

func TestReopenPeriodBlockedByLaterClosedPeriod(t *testing.T) {
	h := newHarness(t, nil)
	h.periods.reopenErr = &periods.CloseError{Blockers: []periods.Blocker{{
		Code:    periods.BlockerLaterPeriodClosed,
		Message: "a later period is closed",
		Details: map[string]any{"period_id": "dddddddd-dddd-4ddd-8ddd-dddddddddddd"},
	}}}

	response := h.expectStatus(http.MethodPost, periodReopenPath(),
		`{"reason":"reopen for correction"}`, "application/json", testAdminKey, http.StatusConflict)
	body := bodyOf(t, response)
	var envelope struct {
		Error struct {
			Code     string            `json:"code"`
			Blockers []periods.Blocker `json:"blockers"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatalf("decode blocked envelope: %v", err)
	}
	if envelope.Error.Code != codePeriodCloseBlocked {
		t.Fatalf("error code = %q, want %q", envelope.Error.Code, codePeriodCloseBlocked)
	}
	if len(envelope.Error.Blockers) != 1 || envelope.Error.Blockers[0].Code != periods.BlockerLaterPeriodClosed {
		t.Fatalf("blockers = %+v, want one later_period_closed", envelope.Error.Blockers)
	}
}

func TestReopenPeriodRequiresAdmin(t *testing.T) {
	h := newHarness(t, nil)
	response := h.expectStatus(http.MethodPost, periodReopenPath(),
		`{"reason":"audit correction"}`, "application/json", testViewerKey, http.StatusForbidden)
	assertErrorCode(t, response, codeForbidden)
	if h.periods.reopenCalls != 0 {
		t.Fatal("Reopen was called for a viewer")
	}

	response = h.expectStatus(http.MethodPost, periodReopenPath(),
		`{"reason":"audit correction"}`, "application/json", "", http.StatusUnauthorized)
	assertErrorCode(t, response, codeUnauthenticated)
	if h.periods.reopenCalls != 0 {
		t.Fatal("Reopen was called for an unauthenticated request")
	}
}

func TestOpenAPIPeriodContract(t *testing.T) {
	document := loadOpenAPI(t)
	for _, path := range []string{RoutePeriods, RoutePeriodClose, RoutePeriodReopen} {
		if _, ok := document.Paths[path]; !ok {
			t.Fatalf("OpenAPI is missing %q", path)
		}
	}

	list := document.Paths[RoutePeriods]["get"]
	if list.XRequiredRole != "viewer" || len(list.Parameters) != 1 {
		t.Fatalf("GET periods operation = %+v, want viewer with one parameter", list)
	}
	for _, path := range []string{RoutePeriodClose, RoutePeriodReopen} {
		operation := document.Paths[path]["post"]
		if operation.XRequiredRole != "admin" {
			t.Fatalf("%s x-required-role = %q, want admin", path, operation.XRequiredRole)
		}
		if operation.Security == nil || len(*operation.Security) != 1 {
			t.Fatalf("%s security = %+v, want bearerAuth", path, operation.Security)
		}
		if _, ok := operation.Responses["409"]; !ok {
			t.Fatalf("%s is missing the 409 response", path)
		}
	}

	report := decodeSchema(t, document, "Report")
	for _, field := range []string{"period", "generated_at", "scopes", "open_items", "history", "integrity"} {
		if !containsString(report.Required, field) {
			t.Fatalf("Report required = %v, missing %q", report.Required, field)
		}
	}
	blocker := decodeSchema(t, document, "PeriodBlocker")
	for _, field := range []string{"code", "message"} {
		if !containsString(blocker.Required, field) {
			t.Fatalf("PeriodBlocker required = %v, missing %q", blocker.Required, field)
		}
	}

	// Invalid identifiers and malformed JSON still map through the shared
	// envelope, so the period error codes belong to the Error schema enum.
	var errorSchema struct {
		Properties map[string]yaml.Node `yaml:"properties"`
	}
	decodeNode(t, document.Components.Schemas["Error"], &errorSchema)
	var detail struct {
		Properties map[string]struct {
			Enum []string `yaml:"enum"`
		} `yaml:"properties"`
	}
	decodeNode(t, errorSchema.Properties["error"], &detail)
	wantCodes := []string{
		codePeriodNotFound,
		codePeriodNotOpen,
		codePeriodNotEnded,
		codePeriodCloseBlocked,
		codePeriodNotClosed,
		codeInvalidReason,
	}
	for _, code := range wantCodes {
		if !containsString(detail.Properties["code"].Enum, code) {
			t.Fatalf("Error code enum = %v, missing %q", detail.Properties["code"].Enum, code)
		}
	}
}
