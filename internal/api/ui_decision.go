package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/TamasGorgics/recon-agent/internal/approval"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

const (
	// decisionSourceUI is the approvals.channel and audit source for a UI
	// decision. The /v1 path keeps decisionSourceAPI.
	decisionSourceUI = "ui"
)

// handleDecision implements POST /ui/proposals/{id}/decision in the exact spec
// section 10 order: UUID, session, role, CSRF/origin, proposal pre-read,
// decision enum, service. Every pre-service failure is handled before the
// approval service is reached.
func (u *uiServer) handleDecision(w http.ResponseWriter, r *http.Request) {
	proposalID := chi.URLParam(r, "id")
	if !uuidPattern.MatchString(proposalID) {
		u.writeError(w, r, http.StatusBadRequest, "Bad request", "The proposal id must be a UUID.")
		return
	}
	sessionContext, ok := u.requireSessionRequest(w, r)
	if !ok {
		return
	}
	session := sessionContext.Session
	if !session.Role.Allows(config.RoleApprover) {
		u.writeError(w, r, http.StatusForbidden, "Forbidden", "You are not allowed to decide this proposal.")
		return
	}
	if err := parseUIForm(w, r); err != nil {
		u.writeFormError(w, r, err)
		return
	}
	if !u.validateSessionCSRF(w, r, session) {
		return
	}

	summary, err := u.store.GetProposalSummary(r.Context(), proposalID)
	if err != nil {
		if errors.Is(err, ErrProposalSummaryNotFound) {
			u.writeDomainError(w, r, uiDecisionNotFound, "Proposal not found.")
			return
		}
		u.api.logError(r, "ui proposal pre-read failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The proposal could not be loaded.")
		return
	}

	decision := approval.Decision(r.PostForm.Get("decision"))
	if !decision.Valid() {
		u.writeDomainError(w, r, uiDecisionInvalid, "The decision must be approved or rejected.")
		return
	}
	reason := strings.TrimSpace(r.PostForm.Get("reason"))
	result, err := u.api.decisions.DecideByAPIKeyWithOptions(r.Context(), proposalID,
		decision, session.KeyID, decisionSourceUI, approval.DecisionOptions{Reason: reason})
	if err != nil {
		u.writeDecisionServiceError(w, r, err)
		return
	}

	recordedPath := uiCasePrefix + summary.CaseID + "?recorded=1"
	if isHTMXRequest(r) {
		message := "Rejected. Decision recorded."
		if result.Replayed {
			message = "Decision already recorded."
		} else if decision == approval.DecisionApproved {
			message = "Approved. Decision recorded."
		}
		u.writeResultWithCase(w, r, true, message, recordedPath)
		return
	}
	// A replay is not an error: both success and replay land on the case page
	// with the recorded notice. The notice also covers an earlier decision.
	u.redirect(w, recordedPath)
}

// uiDecisionStatus is the full-page status for a handler-side decision failure.
type uiDecisionStatus int

const (
	uiDecisionNotFound   uiDecisionStatus = http.StatusNotFound
	uiDecisionConflict   uiDecisionStatus = http.StatusConflict
	uiDecisionForbidden  uiDecisionStatus = http.StatusForbidden
	uiDecisionInvalid    uiDecisionStatus = http.StatusBadRequest
	uiDecisionUnexpected uiDecisionStatus = http.StatusInternalServerError
)

func (s uiDecisionStatus) title() string {
	switch s {
	case uiDecisionNotFound:
		return "Not found"
	case uiDecisionConflict:
		return "Conflict"
	case uiDecisionForbidden:
		return "Forbidden"
	case uiDecisionInvalid:
		return "Bad request"
	default:
		return "Internal error"
	}
}

func (s uiDecisionStatus) message() string {
	switch s {
	case uiDecisionNotFound:
		return "The requested proposal does not exist."
	case uiDecisionConflict:
		return "The proposal cannot accept this decision."
	case uiDecisionForbidden:
		return "You are not allowed to decide this proposal."
	case uiDecisionInvalid:
		return "The decision request is invalid."
	default:
		return "The decision could not be recorded."
	}
}

// writeDomainError renders an expected decision failure. htmx gets a status 200
// fragment because htmx does not swap 4xx responses by default; plain forms get
// the real status and a full error page.
func (u *uiServer) writeDomainError(w http.ResponseWriter, r *http.Request, status uiDecisionStatus, message string) {
	if isHTMXRequest(r) {
		u.writeResult(w, r, false, message)
		return
	}
	u.writeError(w, r, int(status), status.title(), status.message())
}

// writeDecisionServiceError maps approval sentinels to the spec table. An
// unexpected cause is a 500 even for htmx.
func (u *uiServer) writeDecisionServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, approval.ErrProposalNotFound):
		u.writeDomainError(w, r, uiDecisionNotFound, "Proposal not found.")
	case errors.Is(err, approval.ErrNotPending), errors.Is(err, approval.ErrExpired),
		errors.Is(err, approval.ErrDecisionConflict), errors.Is(err, approval.ErrCoMaker):
		u.writeDomainError(w, r, uiDecisionConflict, "The proposal cannot accept this decision.")
	case errors.Is(err, approval.ErrApproverNotFound), errors.Is(err, approval.ErrApproverRole),
		errors.Is(err, approval.ErrApproverInactive):
		u.writeDomainError(w, r, uiDecisionForbidden, "You are not allowed to decide this proposal.")
	case errors.Is(err, approval.ErrInvalidRequest), errors.Is(err, approval.ErrInvalidDecision):
		u.writeDomainError(w, r, uiDecisionInvalid, "The decision request is invalid.")
	default:
		u.api.logError(r, "ui proposal decision failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The decision could not be recorded.")
	}
}

// isHTMXRequest reports whether the request came from htmx. Plain forms omit
// the header and keep working with normal 303/full-page behavior.
func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}
