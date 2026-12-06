package periods

import (
	"encoding/json"
	"errors"
	"strings"
)

// Close and reopen sentinels. Callers branch with errors.Is; errors may wrap
// them with the period id or a human-readable cause.
var (
	// ErrPeriodNotFound means the requested period id does not exist.
	ErrPeriodNotFound = errors.New("periods: period not found")
	// ErrPeriodClosed means Close was asked to close an already closed period.
	ErrPeriodClosed = errors.New("periods: period is already closed")
	// ErrPeriodNotClosed means Reopen was asked to reopen an open period.
	ErrPeriodNotClosed = errors.New("periods: period is already open")
	// ErrPeriodNotEnded means the period's inclusive end_date is after the
	// injected clock's UTC today, so the period cannot be closed yet.
	ErrPeriodNotEnded = errors.New("periods: period has not ended")
	// ErrInvalidReason means a reopen reason is empty or whitespace only.
	ErrInvalidReason = errors.New("periods: reopen reason is required")
	// ErrAdminRequired means the caller is not an administrator. Close and
	// reopen are admin-only; the API maps this sentinel to 403.
	ErrAdminRequired = errors.New("periods: admin role required")
)

// Blocker is one reason a close or reopen was refused. ScopeID and Currency
// are present for scope-level checks; Details carries the bounded evidence the
// report and API expose.
type Blocker struct {
	Code     string         `json:"code"`
	ScopeID  string         `json:"scope_id,omitempty"`
	Currency string         `json:"currency,omitempty"`
	Message  string         `json:"message"`
	Details  map[string]any `json:"details,omitempty"`
}

// CloseError is returned when a close is refused. Its blockers are sorted into
// the frozen check order before they are exposed, so error JSON is deterministic
// for the same database state.
type CloseError struct {
	Blockers []Blocker
}

// Error renders the sorted blocker codes without any details, keeping the
// message bounded and safe to log.
func (e *CloseError) Error() string {
	if e == nil || len(e.Blockers) == 0 {
		return "periods: close blocked"
	}
	codes := make([]string, 0, len(e.Blockers))
	for _, blocker := range sortedBlockers(e.Blockers) {
		codes = append(codes, blocker.Code)
	}
	return "periods: close blocked: " + strings.Join(codes, ", ")
}

// MarshalJSON exposes the API shape {"blockers":[...]} after sorting a copy, so
// callers cannot accidentally emit a map-order or insertion-order-dependent
// blocker list.
func (e *CloseError) MarshalJSON() ([]byte, error) {
	blockers := []Blocker{}
	if e != nil {
		blockers = sortedBlockers(e.Blockers)
	}
	return json.Marshal(struct {
		Blockers []Blocker `json:"blockers"`
	}{Blockers: blockers})
}

// newCloseError returns a CloseError whose blockers are sorted by the frozen
// check order and scope keys. It copies the input slice.
func newCloseError(blockers []Blocker) *CloseError {
	sorted := append([]Blocker(nil), blockers...)
	sortBlockers(sorted)
	return &CloseError{Blockers: sorted}
}
