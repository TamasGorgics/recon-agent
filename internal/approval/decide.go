package approval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/TamasGorgics/recon-agent/internal/approval/state"
	"github.com/TamasGorgics/recon-agent/internal/audit"
	"github.com/TamasGorgics/recon-agent/internal/db"
	"github.com/TamasGorgics/recon-agent/internal/outbox"
)

// Decision vocabulary owned by the approval service.
const (
	// ActionApprovalDecided is the audit action for one human decision.
	ActionApprovalDecided = "approval.decided"
	// ActionApprovalDenied is the audit action for a channel callback whose
	// Slack identity has no active approver/admin mapping. The handler writes
	// it without touching the proposal, case, or approvals row.
	ActionApprovalDenied = "approval.denied"
	// ReasonExpired is the pending_approval -> expired transition reason used
	// when a late decision finds the proposal past its TTL.
	ReasonExpired = "expired"
	// ReasonDecisionRejected is the deterministic fallback rejection reason.
	// Decide requires a non-empty source, so this is only a defensive default
	// for the state machine's reason-required rejected edge.
	ReasonDecisionRejected = "decision_rejected"
	// ReasonInfoRequested is the proposal transition reason for a request for
	// information. The human-supplied reason, when present, is audit-only.
	ReasonInfoRequested = "info_requested"
)

// approverIdentity is the approvers row Decide needs. APIKeyID is the optional
// config API key that identifies the same human on a channel callback.
type approverIdentity struct {
	ID       string
	Role     string
	Active   bool
	APIKeyID *string
}

// Decide records one human approved/rejected decision with the frozen M4-11
// semantics. It is exactly DecideWithOptions with zero options, so existing
// callers and tests are unchanged.
func (s *Service) Decide(ctx context.Context, proposalID string, d Decision, approverID, source string) (DecisionResult, error) {
	return s.DecideWithOptions(ctx, proposalID, d, approverID, source, DecisionOptions{})
}

// DecideWithOptions records one human approved/rejected decision plus the
// additive DecisionOptions. Validation and approver resolution happen before
// any write, and the decision itself runs in one transaction: the proposal is
// locked, a late decision expires the proposal instead, four-eyes is checked
// against audit_log, the approvals row and human-actor state transition are
// written, the optional lifecycle hook runs, approval.decided is appended, and
// one approval.update outbox row is enqueued.
//
// Idempotency: a repeated click by the same approver with the same decision is
// a replay that writes nothing, calls no hook, enqueues no update, and returns
// the stored decided_at. Any other decision on an already decided proposal is
// ErrDecisionConflict.
func (s *Service) DecideWithOptions(ctx context.Context, proposalID string, d Decision, approverID, source string, opts DecisionOptions) (result DecisionResult, err error) {
	var observation *decisionObservation
	defer func() { s.observeDecision(observation, err) }()
	if s == nil {
		return DecisionResult{}, fmt.Errorf("%w: nil service", ErrInvalidRequest)
	}
	if !canonicalUUIDPattern.MatchString(proposalID) {
		return DecisionResult{}, fmt.Errorf("%w: proposal id %q is not a canonical lowercase UUID",
			ErrInvalidRequest, proposalID)
	}
	if err := validateApproverID(approverID); err != nil {
		return DecisionResult{}, err
	}
	source, err = validateDecisionInput(d, source)
	if err != nil {
		return DecisionResult{}, err
	}
	if opts.InfoRequested && d != DecisionRejected {
		return DecisionResult{}, fmt.Errorf(
			"%w: info_requested requires a rejected decision, got %q", ErrInvalidRequest, d)
	}
	reason, err := validateDecisionReason(opts.Reason)
	if err != nil {
		return DecisionResult{}, err
	}
	opts.Reason = reason
	if opts.InfoRequested && s.onInfo == nil {
		return DecisionResult{}, fmt.Errorf("%w: proposal %s", ErrInfoRequestedUnsupported, proposalID)
	}

	approver, err := s.loadApproverByID(ctx, approverID)
	if err != nil {
		return DecisionResult{}, err
	}
	human, err := audit.HumanActor(approver.ID)
	if err != nil {
		return DecisionResult{}, fmt.Errorf("%w: approver actor: %v", ErrInvalidRequest, err)
	}

	var (
		expiredAt *time.Time
	)
	err = db.WithTx(ctx, s.pool, pgx.TxOptions{}, func(ctx context.Context, tx pgx.Tx) error {
		// WithTx may retry; never carry an expiry result, observation, or
		// result snapshot from a failed attempt into a committed one.
		expiredAt = nil
		observation = nil
		result = DecisionResult{}
		proposal, err := lockDecidableProposal(ctx, tx, proposalID)
		if err != nil {
			return err
		}
		now := s.clock.Now().UTC().Truncate(time.Microsecond)

		switch proposal.Status {
		case state.StatusPendingApproval:
			if proposal.ExpiresAt != nil && !proposal.ExpiresAt.After(now) {
				// The expiry transition must commit, so the ErrExpired result is
				// returned after the transaction commits, never from inside the
				// callback (which would roll the transition back).
				if _, err := s.state.Transition(ctx, tx, state.TransitionRequest{
					ProposalID:      proposalID,
					To:              state.StatusExpired,
					ExpectedVersion: proposal.Version,
					Actor:           s.expiryActor,
					Reason:          ReasonExpired,
				}); err != nil {
					return fmt.Errorf("approval: expire proposal %s: %w", proposalID, err)
				}
				// M4-10 owns the case lifecycle. The expiry already committed to
				// this transaction; a hook error rolls it (and the decision) back.
				if err := s.notifyProposalClosed(ctx, tx, proposalID,
					string(state.StatusExpired), ReasonExpired); err != nil {
					return err
				}
				at := proposal.ExpiresAt.UTC()
				expiredAt = &at
				return nil
			}

			coMaker, err := s.hasCoMakerAudit(ctx, tx, approver, proposalID, proposal.CaseID, proposal.AgentRunID)
			if err != nil {
				return err
			}
			if coMaker {
				return fmt.Errorf("%w: approver %s made proposal %s", ErrCoMaker, approver.ID, proposalID)
			}

			target := state.StatusApproved
			transitionReason := ""
			switch {
			case opts.InfoRequested:
				target = state.StatusRejected
				transitionReason = ReasonInfoRequested
			case d == DecisionRejected:
				target = state.StatusRejected
				transitionReason = opts.Reason
				if strings.TrimSpace(transitionReason) == "" {
					transitionReason = source
				}
				if strings.TrimSpace(transitionReason) == "" {
					transitionReason = ReasonDecisionRejected
				}
			}

			decidedAt, inserted, err := insertApproval(ctx, tx, proposalID, source, approver.ID, d, now)
			if err != nil {
				return err
			}
			if !inserted {
				// A duplicate (proposal, approver) row while the proposal is
				// still pending can only be drift. Treat the same decision as a
				// replay, anything else as a conflict (Q-91 lesson: never let a
				// zero-row write pass silently as success).
				existing, err := loadApprovalDecision(ctx, tx, proposalID, approver.ID)
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("%w: proposal %s has an approvals conflict",
						ErrDecisionConflict, proposalID)
				}
				if err != nil {
					return fmt.Errorf("approval: read existing approval: %w", err)
				}
				if existing.Decision != d {
					return fmt.Errorf("%w: approver %s already decided %s on proposal %s",
						ErrDecisionConflict, approver.ID, existing.Decision, proposalID)
				}
				result = DecisionResult{
					ProposalID: proposalID,
					Status:     string(decisionStatus(d)),
					Decision:   d,
					ApproverID: approver.ID,
					DecidedAt:  existing.DecidedAt,
					Replayed:   true,
				}
				return nil
			}

			updated, err := s.state.Transition(ctx, tx, state.TransitionRequest{
				ProposalID:      proposalID,
				To:              target,
				ExpectedVersion: proposal.Version,
				Actor:           human,
				Reason:          transitionReason,
			})
			if err != nil {
				return fmt.Errorf("approval: transition proposal %s: %w", proposalID, err)
			}

			// M4-10 owns the case lifecycle. A rejected decision advances the
			// case (retry or escalation) in this same transaction; a request
			// for information takes the dedicated hook instead, so it can move
			// the case to waiting_info without consuming an attempt. A hook
			// error rolls back the approval row, proposal transition, and
			// audits.
			if target == state.StatusRejected {
				if opts.InfoRequested {
					if err := s.notifyInfoRequested(ctx, tx, proposalID); err != nil {
						return err
					}
				} else if err := s.notifyProposalClosed(ctx, tx, proposalID,
					string(state.StatusRejected), transitionReason); err != nil {
					return err
				}
			}

			auditAfter := map[string]any{
				"status":      string(target),
				"version":     updated.Version,
				"decision":    string(d),
				"source":      source,
				"approver_id": approver.ID,
			}
			if opts.Reason != "" {
				auditAfter["reason"] = opts.Reason
			}
			if opts.InfoRequested {
				auditAfter["info_requested"] = true
			}
			if _, err := audit.Append(ctx, tx, audit.Entry{
				Actor:      human,
				Action:     ActionApprovalDecided,
				EntityType: state.EntityProposal,
				EntityID:   proposalID,
				Before: map[string]any{
					"status":  string(state.StatusPendingApproval),
					"version": proposal.Version,
				},
				After:     auditAfter,
				Timestamp: now,
			}); err != nil {
				return fmt.Errorf("approval: append decision audit: %w", err)
			}

			if err := enqueueApprovalUpdate(ctx, tx, approvalUpdatePayload{
				ProposalID:    proposalID,
				CaseID:        proposal.CaseID,
				Decision:      string(d),
				Status:        string(target),
				Source:        source,
				ApproverID:    approver.ID,
				DecidedAt:     decidedAt.UTC().Format(time.RFC3339Nano),
				InfoRequested: opts.InfoRequested,
				Reason:        opts.Reason,
			}); err != nil {
				return err
			}

			// This attempt committed a fresh decision; the deferred observer
			// records latency only when the transaction also commits.
			observation = &decisionObservation{
				tier:      proposal.Tier,
				createdAt: proposal.CreatedAt,
				decidedAt: decidedAt,
			}
			result = DecisionResult{
				ProposalID: proposalID,
				Status:     string(target),
				Decision:   d,
				ApproverID: approver.ID,
				DecidedAt:  decidedAt,
				Replayed:   false,
			}
			return nil

		case state.StatusApproved, state.StatusRejected, state.StatusApplied:
			existing, err := loadApprovalDecision(ctx, tx, proposalID, approver.ID)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("%w: proposal %s is %s; approver %s has no decision",
					ErrDecisionConflict, proposalID, proposal.Status, approver.ID)
			}
			if err != nil {
				return fmt.Errorf("approval: read existing approval: %w", err)
			}
			if existing.Decision != d {
				return fmt.Errorf("%w: approver %s decided %s on proposal %s",
					ErrDecisionConflict, approver.ID, existing.Decision, proposalID)
			}
			result = DecisionResult{
				ProposalID: proposalID,
				Status:     string(proposal.Status),
				Decision:   d,
				ApproverID: approver.ID,
				DecidedAt:  existing.DecidedAt,
				Replayed:   true,
			}
			return nil

		default:
			return fmt.Errorf("%w: proposal %s is %s", ErrNotPending, proposalID, proposal.Status)
		}
	})
	if err != nil {
		return DecisionResult{}, err
	}
	if expiredAt != nil {
		return DecisionResult{}, fmt.Errorf("%w: proposal %s expired at %s",
			ErrExpired, proposalID, expiredAt.Format(time.RFC3339))
	}
	return result, nil
}

// notifyProposalClosed invokes the optional M4-10 lifecycle hook inside the
// caller's decision transaction. A nil hook is a no-op, so M4-11 remains
// usable without the lifecycle service.
func (s *Service) notifyProposalClosed(ctx context.Context, tx pgx.Tx,
	proposalID, status, reason string) error {
	if s.onClosed == nil {
		return nil
	}
	if err := s.onClosed(ctx, tx, proposalID, status, reason); err != nil {
		return fmt.Errorf("approval: proposal-closed hook for %s: %w", proposalID, err)
	}
	return nil
}

// notifyInfoRequested invokes the dedicated request-info hook instead of
// OnProposalClosed. Construction of a decision with InfoRequested already
// required a non-nil hook; the nil check is retained as a fail-closed guard.
func (s *Service) notifyInfoRequested(ctx context.Context, tx pgx.Tx, proposalID string) error {
	if s.onInfo == nil {
		return fmt.Errorf("%w: proposal %s", ErrInfoRequestedUnsupported, proposalID)
	}
	if err := s.onInfo(ctx, tx, proposalID); err != nil {
		return fmt.Errorf("approval: info-requested hook for %s: %w", proposalID, err)
	}
	return nil
}

// approvalUpdatePayload is the approval.update outbox contract from spec 6.1.
// Reason is optional and omitted when empty; DecidedAt is RFC3339Nano UTC.
type approvalUpdatePayload struct {
	ProposalID    string `json:"proposal_id"`
	CaseID        string `json:"case_id"`
	Decision      string `json:"decision"`
	Status        string `json:"status"`
	Source        string `json:"source"`
	ApproverID    string `json:"approver_id"`
	DecidedAt     string `json:"decided_at"`
	InfoRequested bool   `json:"info_requested"`
	Reason        string `json:"reason,omitempty"`
}

func approvalUpdateKey(proposalID string) string {
	return TopicApprovalUpdate + ":" + proposalID
}

// enqueueApprovalUpdate writes the decided-message update in the decision
// transaction. A duplicate key while the proposal was just transitioned is
// drift, never success: returning an error rolls the decision back. The Slack
// handler no-ops when no approval_messages row exists (for example T2).
func enqueueApprovalUpdate(ctx context.Context, tx pgx.Tx, payload approvalUpdatePayload) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("approval: encode approval update: %w", err)
	}
	key := approvalUpdateKey(payload.ProposalID)
	inserted, err := outbox.EnqueueAggregate(ctx, tx, "proposal", payload.ProposalID,
		TopicApprovalUpdate, encoded, key)
	if err != nil {
		return fmt.Errorf("approval: enqueue approval update: %w", err)
	}
	if !inserted {
		return fmt.Errorf("%w: %s already exists", ErrDecisionConflict, key)
	}
	return nil
}

// validateDecisionReason trims and validates the optional decision reason. The
// state authority independently bounds the transition reason; this check runs
// before any write and also covers audit-only reasons. Control and format
// characters are rejected because a Slack-rendered reason must stay printable
// and unambiguous.
func validateDecisionReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if len([]rune(trimmed)) > maxDecisionReasonRunes {
		return "", fmt.Errorf("%w: reason exceeds %d runes",
			ErrInvalidRequest, maxDecisionReasonRunes)
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "", fmt.Errorf("%w: reason contains control or format character U+%04X",
				ErrInvalidRequest, r)
		}
	}
	return trimmed, nil
}

// DecideByAPIKey maps a configured API key id to the approvers row and then
// runs the same decision path as Decide. A missing, inactive, or non-approver
// row returns the corresponding typed error before any proposal write.
func (s *Service) DecideByAPIKey(ctx context.Context, proposalID string, d Decision, apiKeyID, source string) (DecisionResult, error) {
	return s.DecideByAPIKeyWithOptions(ctx, proposalID, d, apiKeyID, source, DecisionOptions{})
}

// DecideByAPIKeyWithOptions is DecideByAPIKey plus the additive decision
// options. It resolves the approver by api_key_id exactly as the legacy method
// does, then delegates to DecideWithOptions; no decision logic lives here. The
// UI uses source="ui" and an optional reason.
func (s *Service) DecideByAPIKeyWithOptions(ctx context.Context, proposalID string, d Decision, apiKeyID, source string, opts DecisionOptions) (DecisionResult, error) {
	if s == nil {
		return s.rejectDecision(fmt.Errorf("%w: nil service", ErrInvalidRequest))
	}
	if !canonicalUUIDPattern.MatchString(proposalID) {
		return s.rejectDecision(fmt.Errorf("%w: proposal id %q is not a canonical lowercase UUID",
			ErrInvalidRequest, proposalID))
	}
	apiKeyID = strings.TrimSpace(apiKeyID)
	if apiKeyID == "" {
		return s.rejectDecision(fmt.Errorf("%w: api key id is required", ErrInvalidRequest))
	}
	if _, err := validateDecisionInput(d, source); err != nil {
		return s.rejectDecision(err)
	}

	approver, err := s.loadApproverByAPIKey(ctx, apiKeyID)
	if err != nil {
		return s.rejectDecision(err)
	}
	return s.DecideWithOptions(ctx, proposalID, d, approver.ID, source, opts)
}

// rejectDecision records one bounded failure and returns the empty result. It
// is the single observation point for failures that happen before
// DecideByAPIKey delegates to the shared decision path; the delegated path
// observes its own errors exactly once.
func (s *Service) rejectDecision(err error) (DecisionResult, error) {
	s.observeDecision(nil, err)
	return DecisionResult{}, err
}

// validateApproverID rejects agent/system actor strings before any database
// call (FIN-33) and otherwise requires the canonical lowercase UUID form.
func validateApproverID(approverID string) error {
	switch {
	case strings.HasPrefix(approverID, "agent:") || approverID == "agent":
		return fmt.Errorf("%w: approver id %q is an agent actor", ErrAgentActor, approverID)
	case strings.HasPrefix(approverID, "system:") || approverID == "system":
		return fmt.Errorf("%w: approver id %q is a system actor", ErrAgentActor, approverID)
	}
	if !canonicalUUIDPattern.MatchString(approverID) {
		return fmt.Errorf("%w: approver id %q is not a canonical lowercase UUID",
			ErrInvalidRequest, approverID)
	}
	return nil
}

// validateDecisionInput checks the closed decision set and the mandatory
// source, returning the trimmed source that is stored as the channel.
func validateDecisionInput(d Decision, source string) (string, error) {
	if !d.Valid() {
		return "", fmt.Errorf("%w: %q", ErrInvalidDecision, d)
	}
	source = strings.TrimSpace(source)
	if source == "" {
		return "", fmt.Errorf("%w: decision source is required", ErrInvalidRequest)
	}
	return source, nil
}

func decisionStatus(d Decision) state.Status {
	if d == DecisionRejected {
		return state.StatusRejected
	}
	return state.StatusApproved
}

// lockedDecidableProposal is the row snapshot Decide takes under FOR UPDATE.
type lockedDecidableProposal struct {
	Status     state.Status
	Version    int
	CaseID     string
	AgentRunID string
	ExpiresAt  *time.Time
	Tier       string
	CreatedAt  time.Time
}

func lockDecidableProposal(ctx context.Context, tx pgx.Tx, proposalID string) (lockedDecidableProposal, error) {
	var (
		proposal  lockedDecidableProposal
		status    string
		expiresAt pgtype.Timestamptz
	)
	err := tx.QueryRow(ctx,
		`SELECT status, version, case_id::text, agent_run_id::text, expires_at,
		        COALESCE(risk_tier, ''), created_at
		   FROM proposals
		  WHERE id = $1::uuid
		 FOR UPDATE`, proposalID).
		Scan(&status, &proposal.Version, &proposal.CaseID, &proposal.AgentRunID,
			&expiresAt, &proposal.Tier, &proposal.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return lockedDecidableProposal{}, fmt.Errorf("%w: %s", ErrProposalNotFound, proposalID)
	}
	if err != nil {
		return lockedDecidableProposal{}, fmt.Errorf("approval: lock proposal %s: %w", proposalID, err)
	}
	proposal.Status = state.Status(status)
	if !proposal.Status.Valid() {
		return lockedDecidableProposal{}, fmt.Errorf("%w: stored status %q",
			state.ErrUnknownStatus, proposal.Status)
	}
	if expiresAt.Valid {
		if expiresAt.InfinityModifier != pgtype.Finite {
			return lockedDecidableProposal{}, fmt.Errorf("%w: proposal %s expires_at is %s",
				state.ErrNonFiniteExpiry, proposalID, expiresAt.InfinityModifier)
		}
		at := expiresAt.Time
		proposal.ExpiresAt = &at
	}
	return proposal, nil
}

// insertApproval appends the append-only approvals row. A zero-row insert
// means the (proposal, approver) key already exists; the caller decides whether
// that is a replay or a conflict.
func insertApproval(
	ctx context.Context,
	tx pgx.Tx,
	proposalID, channel, approverID string,
	d Decision,
	decidedAt time.Time,
) (time.Time, bool, error) {
	var stored time.Time
	err := tx.QueryRow(ctx,
		`INSERT INTO approvals
		     (proposal_id, channel, external_ref, approver_id, decision,
		      decided_at, signature_valid)
		 VALUES ($1::uuid, $2, NULL, $3::uuid, $4, $5, true)
		 ON CONFLICT (proposal_id, approver_id) DO NOTHING
		 RETURNING decided_at`,
		proposalID, channel, approverID, string(d), decidedAt).Scan(&stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("approval: insert approval: %w", err)
	}
	return stored, true, nil
}

// storedApproval is the projection needed to replay a decision.
type storedApproval struct {
	Decision  Decision
	DecidedAt time.Time
}

func loadApprovalDecision(ctx context.Context, tx pgx.Tx, proposalID, approverID string) (storedApproval, error) {
	var (
		decision  string
		decidedAt time.Time
	)
	err := tx.QueryRow(ctx,
		`SELECT decision, decided_at
		   FROM approvals
		  WHERE proposal_id = $1::uuid AND approver_id = $2::uuid`,
		proposalID, approverID).Scan(&decision, &decidedAt)
	if err != nil {
		return storedApproval{}, err
	}
	return storedApproval{Decision: Decision(decision), DecidedAt: decidedAt}, nil
}

// hasCoMakerAudit reports whether the approver is already a human actor on the
// proposal, its case, or its agent run. Both the approver UUID and the optional
// API key id are identities the same human can leave in audit_log.
func (s *Service) hasCoMakerAudit(
	ctx context.Context,
	tx pgx.Tx,
	approver approverIdentity,
	proposalID, caseID, agentRunID string,
) (bool, error) {
	identities := []string{approver.ID}
	if approver.APIKeyID != nil && strings.TrimSpace(*approver.APIKeyID) != "" {
		identities = append(identities, *approver.APIKeyID)
	}
	var exists bool
	err := tx.QueryRow(ctx,
		`SELECT EXISTS (
		     SELECT 1
		       FROM audit_log
		      WHERE actor_type = 'human'
		        AND actor_id = ANY($1::text[])
		        AND ((entity_type = 'proposal' AND entity_id = $2)
		          OR (entity_type = 'case' AND entity_id = $3)
		          OR ($4 <> '' AND entity_type = 'agent_run' AND entity_id = $4))
		 )`, identities, proposalID, caseID, agentRunID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("approval: check co-maker audit: %w", err)
	}
	return exists, nil
}

const approverColumns = `id::text, role, active, api_key_id`

// loadApproverByID resolves an approver UUID and enforces the approver/admin
// role and active state.
func (s *Service) loadApproverByID(ctx context.Context, approverID string) (approverIdentity, error) {
	approver, err := scanApprover(s.pool.QueryRow(ctx,
		`SELECT `+approverColumns+` FROM approvers WHERE id = $1::uuid`, approverID))
	if errors.Is(err, pgx.ErrNoRows) {
		return approverIdentity{}, fmt.Errorf("%w: %s", ErrApproverNotFound, approverID)
	}
	if err != nil {
		return approverIdentity{}, fmt.Errorf("approval: load approver %s: %w", approverID, err)
	}
	return validateApprover(approver)
}

// loadApproverByAPIKey resolves the configured approver.api_key_id mapping.
// The key value is never echoed in an error.
func (s *Service) loadApproverByAPIKey(ctx context.Context, apiKeyID string) (approverIdentity, error) {
	approver, err := scanApprover(s.pool.QueryRow(ctx,
		`SELECT `+approverColumns+` FROM approvers WHERE api_key_id = $1`, apiKeyID))
	if errors.Is(err, pgx.ErrNoRows) {
		return approverIdentity{}, fmt.Errorf("%w: no approver is mapped to that API key", ErrApproverNotFound)
	}
	if err != nil {
		return approverIdentity{}, fmt.Errorf("approval: load approver by API key: %w", err)
	}
	return validateApprover(approver)
}

// ApproverBySlackUserID resolves a Slack user id to its approvers row. The
// returned Approver exposes only the internal id, role, and active flag; API
// key material and external ids never leave the service. A missing row,
// non-approver role, or inactive row is a typed unauthorized outcome, so
// channel handlers can audit the denial without calling Decide.
func (s *Service) ApproverBySlackUserID(ctx context.Context, slackUserID string) (Approver, error) {
	if s == nil {
		return Approver{}, fmt.Errorf("%w: nil service", ErrInvalidRequest)
	}
	if slackUserID == "" || strings.TrimSpace(slackUserID) != slackUserID ||
		utf8.RuneCountInString(slackUserID) > maxSlackUserIDRunes {
		return Approver{}, fmt.Errorf(
			"%w: slack user id must be non-empty, unpadded, and at most %d characters",
			ErrInvalidRequest, maxSlackUserIDRunes)
	}
	approver, err := scanApprover(s.pool.QueryRow(ctx,
		`SELECT `+approverColumns+` FROM approvers WHERE slack_user_id = $1`, slackUserID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Approver{}, fmt.Errorf("%w: no approver is mapped to that Slack user", ErrApproverNotFound)
	}
	if err != nil {
		return Approver{}, fmt.Errorf("approval: load approver by Slack user id: %w", err)
	}
	validated, err := validateApprover(approver)
	if err != nil {
		return Approver{}, err
	}
	return Approver{ID: validated.ID, Role: validated.Role, Active: validated.Active}, nil
}

func scanApprover(row pgx.Row) (approverIdentity, error) {
	var approver approverIdentity
	err := row.Scan(&approver.ID, &approver.Role, &approver.Active, &approver.APIKeyID)
	return approver, err
}

// validateApprover applies the role and active checks in the public error
// order: role first (ErrApproverRole), then active (ErrApproverInactive).
func validateApprover(approver approverIdentity) (approverIdentity, error) {
	if approver.Role != "approver" && approver.Role != "admin" {
		return approverIdentity{}, fmt.Errorf("%w: approver %s has role %s",
			ErrApproverRole, approver.ID, approver.Role)
	}
	if !approver.Active {
		return approverIdentity{}, fmt.Errorf("%w: approver %s", ErrApproverInactive, approver.ID)
	}
	return approver, nil
}
