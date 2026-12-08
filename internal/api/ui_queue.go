package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/TamasGorgics/recon-agent/internal/casefile"
	"github.com/TamasGorgics/recon-agent/internal/config"
)

const (
	// uiQueueLimit is the fixed spec section 8 queue bound. There is no
	// pagination in this stretch slice; queue depth stays a metrics concern.
	uiQueueLimit = 100

	// uiQueueRationaleRunes is the presentation cap after redaction. It is
	// display-only; the case file remains the M5-08 access boundary.
	uiQueueRationaleRunes = 160
)

// uiProposalRow is the template view of one pending proposal. It contains only
// summary fields: no payload, evidence, key material, or session token.
type uiProposalRow struct {
	ID             string
	ShortID        string
	CaseID         string
	ShortCaseID    string
	CasePath       string
	DecisionPath   string
	Type           string
	RiskTier       string
	Confidence     string
	Age            string
	Expiry         string
	Expired        bool
	Rationale      string
	CanDecide      bool
	CSRF           string
	CaseStatus     string
	RecordedStatus string
}

type uiQueuePage struct {
	Title     string
	Role      string
	HTMXPath  string
	Proposals []uiProposalRow
	Empty     bool
}

// handleQueue renders the pending-only queue oldest first. The store performs
// the pending filter and ordering; this handler only formats and gates forms.
func (u *uiServer) handleQueue(w http.ResponseWriter, r *http.Request) {
	sessionContext, ok := uiSessionFromContext(r.Context())
	if !ok {
		u.redirect(w, uiLoginPath)
		return
	}
	items, err := u.store.ListPendingProposals(r.Context(), uiQueueLimit)
	if err != nil {
		u.api.logError(r, "ui queue read failed", err)
		u.writeError(w, r, http.StatusInternalServerError, "Internal error", "The approval queue could not be loaded.")
		return
	}
	now := u.api.clock.Now()
	page := uiQueuePage{
		Title:    "Pending approvals",
		Role:     string(sessionContext.Session.Role),
		HTMXPath: uiHTMXPath,
		Empty:    len(items) == 0,
	}
	page.Proposals = make([]uiProposalRow, 0, len(items))
	for _, item := range items {
		page.Proposals = append(page.Proposals, u.proposalRow(now, sessionContext.Session, item))
	}
	u.writeHTML(w, r, http.StatusOK, "queue", page)
}

// proposalRow formats one summary row. Rationale redaction/truncation happens
// here so a store implementation cannot bypass the presentation rules.
func (u *uiServer) proposalRow(now time.Time, session uiSession, item PendingProposal) uiProposalRow {
	expired := item.ExpiresAt != nil && !now.Before(*item.ExpiresAt)
	expiry := "no expiry"
	if item.ExpiresAt != nil {
		if expired {
			expiry = "expired"
		} else {
			expiry = "expires in " + uiDuration(item.ExpiresAt.Sub(now))
		}
	}
	age := uiDuration(now.Sub(item.CreatedAt))
	if age != "just now" {
		age += " ago"
	}
	return uiProposalRow{
		ID:           item.ID,
		ShortID:      shortIdentifier(item.ID),
		CaseID:       item.CaseID,
		ShortCaseID:  shortIdentifier(item.CaseID),
		CasePath:     uiCasePrefix + item.CaseID,
		DecisionPath: "/ui/proposals/" + item.ID + "/decision",
		Type:         item.Type,
		RiskTier:     item.RiskTier,
		Confidence:   uiPercent(item.Confidence),
		Age:          age,
		Expiry:       expiry,
		Expired:      expired,
		Rationale:    uiTruncateRunes(casefile.RedactText(item.Rationale), uiQueueRationaleRunes),
		CanDecide:    !expired && session.Role.Allows(config.RoleApprover),
		CSRF:         session.CSRF,
		CaseStatus:   item.CaseStatus,
	}
}

// shortIdentifier is the eight-character display form used for proposal and
// case links. Full UUIDs stay in hrefs and form actions.
func shortIdentifier(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// uiPercent renders confidence as a percentage without inventing precision:
// 0.9 becomes 90%, 0.875 becomes 87.5%.
func uiPercent(value float64) string {
	return strconv.FormatFloat(value*100, 'f', -1, 64) + "%"
}

// uiDuration is a compact deterministic age/expiry formatter. It never reads
// the wall clock directly; callers pass the difference from the injected clock.
func uiDuration(value time.Duration) string {
	if value < time.Minute {
		return "just now"
	}
	days := int(value / (24 * time.Hour))
	hours := int(value/time.Hour) % 24
	minutes := int(value/time.Minute) % 60
	switch {
	case days > 0 && hours > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case days > 0:
		return fmt.Sprintf("%dd", days)
	case hours > 0 && minutes > 0:
		return fmt.Sprintf("%dh %dm", hours, minutes)
	case hours > 0:
		return fmt.Sprintf("%dh", hours)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}

// uiTruncateRunes returns at most max runes without splitting a UTF-8 rune.
func uiTruncateRunes(value string, max int) string {
	if max <= 0 || utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	return string(runes[:max])
}
