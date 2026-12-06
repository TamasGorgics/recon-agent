package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/TamasGorgics/recon-agent/internal/periods"
)

// PeriodService is the period-close surface used by the HTTP handlers. It is
// satisfied by *periods.Service; the interface keeps handler tests free of a
// database.
type PeriodService interface {
	List(ctx context.Context, limit int) ([]periods.PeriodSummary, error)
	Close(ctx context.Context, periodID string, actor periods.Actor) (periods.Report, error)
	Reopen(ctx context.Context, periodID string, actor periods.Actor, reason string) (periods.Report, error)
}

// PeriodList is the GET /v1/periods response. Periods is always a non-nil
// slice so an empty table serializes as [] rather than null.
type PeriodList struct {
	Periods []periods.PeriodSummary `json:"periods"`
}

// Period error codes from spec §7. They are part of the public envelope and
// must not drift from the OpenAPI Error enum.
const (
	codePeriodNotFound      = "period_not_found"
	codePeriodNotOpen       = "period_not_open"
	codePeriodNotEnded      = "period_not_ended"
	codePeriodCloseBlocked  = "period_close_blocked"
	codePeriodNotClosed     = "period_not_closed"
	codeInvalidReason       = "invalid_reason"
	messagePeriodNotFound   = "the requested period was not found"
	messagePeriodNotOpen    = "the period is already closed"
	messagePeriodNotEnded   = "the period has not ended"
	messagePeriodCloseBlock = "the period close is blocked"
	messagePeriodNotClosed  = "the period is already open"
	messageInvalidReason    = "reopen reason is required"
)

// reopenPeriodRequest is the POST /v1/periods/{id}/reopen body. Reason is a
// pointer so a missing or null value reaches the service as an empty reason
// and maps to the documented invalid_reason error.
type reopenPeriodRequest struct {
	Reason *string `json:"reason"`
}

// handleListPeriods implements GET /v1/periods. The bounded limit is validated
// by the shared query parser; the service clamps direct callers as a second
// line of defence.
func (a *API) handleListPeriods(w http.ResponseWriter, r *http.Request) {
	values, clientErr := parseQuery(r)
	if clientErr != nil {
		a.writeClientError(w, r, clientErr)
		return
	}
	for key := range values {
		if key != "limit" {
			a.writeClientError(w, r, invalidQueryError())
			return
		}
	}
	limit, err := parseListLimit(values["limit"])
	if err != nil {
		a.writeClientError(w, r, invalidQueryError())
		return
	}

	summaries, err := a.periods.List(r.Context(), limit)
	if err != nil {
		a.writeServiceError(w, r, err)
		return
	}
	if summaries == nil {
		summaries = []periods.PeriodSummary{}
	}
	writeJSON(w, http.StatusOK, PeriodList{Periods: summaries})
}

// handleClosePeriod implements POST /v1/periods/{id}/close. The body is
// intentionally empty; the authenticated API key is the human actor and the
// route middleware has already enforced the admin role.
func (a *API) handleClosePeriod(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		a.unauthorized(w, r)
		return
	}
	report, err := a.periods.Close(r.Context(), chi.URLParam(r, "id"), periodActor(principal))
	if err != nil {
		a.writePeriodError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// handleReopenPeriod implements POST /v1/periods/{id}/reopen. The reason is
// forwarded untrimmed; the service trims, validates, and stores it.
func (a *API) handleReopenPeriod(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		a.unauthorized(w, r)
		return
	}
	var request reopenPeriodRequest
	if err := decodeJSONBody(w, r, &request, a.cfg.MaxJSONBytes); err != nil {
		a.writeClientError(w, r, err)
		return
	}
	reason := ""
	if request.Reason != nil {
		reason = *request.Reason
	}
	report, err := a.periods.Reopen(r.Context(), chi.URLParam(r, "id"), periodActor(principal), reason)
	if err != nil {
		a.writePeriodError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// periodActor maps the authenticated API key principal onto the service actor.
// The key id is the audit identity; roles never come from the request body.
func periodActor(principal Principal) periods.Actor {
	return periods.Actor{
		Type: "human",
		ID:   principal.KeyID,
		Role: string(principal.Role),
	}
}

// writePeriodError maps the period sentinels and the blocker aggregate onto
// spec §7. Unexpected causes go through the shared service-error mapper.
func (a *API) writePeriodError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, periods.ErrAdminRequired):
		a.writeError(w, r, http.StatusForbidden, codeForbidden, messageForbidden)
	case errors.Is(err, periods.ErrPeriodNotFound):
		a.writeError(w, r, http.StatusNotFound, codePeriodNotFound, messagePeriodNotFound)
	case errors.Is(err, periods.ErrPeriodClosed):
		a.writeError(w, r, http.StatusConflict, codePeriodNotOpen, messagePeriodNotOpen)
	case errors.Is(err, periods.ErrPeriodNotClosed):
		a.writeError(w, r, http.StatusConflict, codePeriodNotClosed, messagePeriodNotClosed)
	case errors.Is(err, periods.ErrPeriodNotEnded):
		a.writeError(w, r, http.StatusConflict, codePeriodNotEnded, messagePeriodNotEnded)
	case errors.Is(err, periods.ErrInvalidReason):
		a.writeError(w, r, http.StatusBadRequest, codeInvalidReason, messageInvalidReason)
	default:
		var closeErr *periods.CloseError
		if errors.As(err, &closeErr) {
			a.writePeriodBlocked(w, r, closeErr)
			return
		}
		a.writeServiceError(w, r, err)
	}
}

// blockedErrorEnvelope is the shared envelope with the optional blocker array
// nested inside error. It is used only for period_close_blocked.
type blockedErrorEnvelope struct {
	Error struct {
		Code     string            `json:"code"`
		Message  string            `json:"message"`
		Blockers []periods.Blocker `json:"blockers"`
	} `json:"error"`
	RequestID string `json:"request_id"`
}

// writePeriodBlocked writes 409 period_close_blocked with the deterministic
// blocker array. MarshalJSON on *periods.CloseError is the single sorting
// source, so the handler cannot reorder evidence differently from the service.
func (a *API) writePeriodBlocked(w http.ResponseWriter, r *http.Request, closeErr *periods.CloseError) {
	blockers, err := sortedCloseBlockers(closeErr)
	if err != nil {
		a.writeServiceError(w, r, fmt.Errorf("api: encode period blockers: %w", err))
		return
	}
	envelope := blockedErrorEnvelope{RequestID: requestIDFor(w, r)}
	envelope.Error.Code = codePeriodCloseBlocked
	envelope.Error.Message = messagePeriodCloseBlock
	envelope.Error.Blockers = blockers
	writeJSON(w, http.StatusConflict, envelope)
}

func sortedCloseBlockers(closeErr *periods.CloseError) ([]periods.Blocker, error) {
	payload, err := json.Marshal(closeErr)
	if err != nil {
		return nil, err
	}
	var body struct {
		Blockers []periods.Blocker `json:"blockers"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return nil, err
	}
	if body.Blockers == nil {
		body.Blockers = []periods.Blocker{}
	}
	return body.Blockers, nil
}
