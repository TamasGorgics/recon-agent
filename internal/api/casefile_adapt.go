package api

import (
	"encoding/json"

	"github.com/TamasGorgics/recon-agent/internal/agent/proposal"
	"github.com/TamasGorgics/recon-agent/internal/casefile"
	"github.com/TamasGorgics/recon-agent/internal/cases"
	"github.com/TamasGorgics/recon-agent/internal/match"
	"github.com/TamasGorgics/recon-agent/internal/policy"
	"github.com/TamasGorgics/recon-agent/internal/traceability"
)

// caseFileInput maps the already-loaded GET /v1/cases/{id} read assembly into
// the renderer's input. It issues no query of its own: the case document is the
// single snapshot, and applied-proposal verifier/policy data comes from the
// same snapshot's traceability chains. Proposals without an applied chain keep
// the optional verifier/policy sections nil, so the renderer prints the fixed
// "not recorded" line instead of inventing a decision.
func caseFileInput(document CaseFile, phoenix casefile.PhoenixConfig) casefile.Input {
	input := casefile.Input{
		Case: cases.Case{
			ID:               document.Case.ID,
			Priority:         document.Case.Priority,
			ValueMinor:       document.Case.ValueMinor,
			Currency:         document.Case.Currency,
			Status:           cases.Status(document.Case.Status),
			Version:          document.Case.Version,
			Attempts:         document.Case.Attempts,
			EscalationReason: document.Case.EscalationReason,
			CreatedAt:        document.Case.CreatedAt,
			ResolvedAt:       document.Case.ResolvedAt,
			ResolutionType:   document.Case.ResolutionType,
			BreakIDs:         append([]string(nil), document.Case.BreakIDs...),
		},
		Breaks:    caseFileBreaks(document.Breaks),
		Proposals: caseFileProposals(document),
		AgentRuns: caseFileAgentRuns(document.AgentRuns),
		Trace: traceability.Trace{
			Chains:  append([]traceability.Chain(nil), document.Trace.Chains...),
			Missing: append([]string(nil), document.Trace.Missing...),
		},
		Phoenix: phoenix,
	}
	if document.Trace.Case.ID != "" {
		traceCase := document.Trace.Case
		input.Trace.Case = &traceCase
	}
	return input
}

func caseFileBreaks(items []Break) []cases.Break {
	if len(items) == 0 {
		return nil
	}
	out := make([]cases.Break, 0, len(items))
	for _, item := range items {
		out = append(out, cases.Break{
			ID:           item.ID,
			Signature:    item.Signature,
			ScopeID:      item.ScopeID,
			MatchRunID:   item.MatchRunID,
			Side:         match.BreakSide(item.Side),
			LedgerTxnIDs: append([]string(nil), item.LedgerTxnIDs...),
			ExternalRefs: append([]match.RecordRef(nil), item.ExternalRefs...),
			DeltaMinor:   item.DeltaMinor,
			Currency:     item.Currency,
			Status:       cases.BreakStatus(item.Status),
			DetectedAt:   item.DetectedAt,
		})
	}
	return out
}

func caseFileProposals(document CaseFile) []casefile.ProposalInput {
	if len(document.Proposals) == 0 {
		return nil
	}
	chains := make(map[string]traceability.Chain, len(document.Trace.Chains))
	for _, chain := range document.Trace.Chains {
		if chain.Proposal != nil {
			chains[chain.Proposal.ID] = chain
		}
	}

	out := make([]casefile.ProposalInput, 0, len(document.Proposals))
	for _, detail := range document.Proposals {
		item := casefile.ProposalInput{
			Proposal: proposal.Proposal{
				ID:        detail.ID,
				CaseID:    document.Case.ID,
				Type:      detail.Type,
				Rationale: detail.Rationale,
				Evidence:  append([]string(nil), detail.EvidenceRefs...),
				CreatedAt: detail.CreatedAt,
			},
			Status:          detail.Status,
			RiskTier:        detail.RiskTier,
			PatternVerified: detail.PatternVerified,
		}
		if chain, ok := chains[detail.ID]; ok {
			item.Verification = caseFileVerification(detail, chain)
			item.Policy = caseFilePolicy(chain)
		}
		out = append(out, item)
	}
	return out
}

// caseFileVerification reconstructs the policy hand-off shape from the chain.
// proposals.verification stores only the verifier's versioned Details document;
// the pass flag and dispatched pattern are the pattern_verified/pattern_claimed
// columns, which the case read already loads. Details stays opaque and is never
// rendered.
func caseFileVerification(detail ProposalDetail, chain traceability.Chain) *policy.Verification {
	if len(chain.Verification) == 0 {
		return nil
	}
	pattern := ""
	if detail.PatternVerified != nil {
		pattern = *detail.PatternVerified
	} else if detail.PatternClaimed != nil {
		pattern = *detail.PatternClaimed
	}
	return &policy.Verification{
		Pattern: pattern,
		Passed:  detail.PatternVerified != nil,
		Details: append(json.RawMessage(nil), chain.Verification...),
	}
}

// caseFilePolicy maps the stored decision and its config hash. The proposal's
// risk_tier column is written from policy.Decision.Tier, so the chain's
// RiskTier is the decision tier. Raw policy YAML never leaves traceability.
func caseFilePolicy(chain traceability.Chain) *policy.Decision {
	if chain.Policy == nil {
		return nil
	}
	decision := &policy.Decision{
		SchemaVersion: policy.SchemaVersion,
		Rule:          chain.Policy.Rule,
		Reasons:       append([]string(nil), chain.Policy.Reasons...),
		ConfigHash:    chain.Policy.ConfigHash,
	}
	if chain.Policy.RiskTier != nil {
		decision.Tier = policy.Tier(*chain.Policy.RiskTier)
	}
	return decision
}

func caseFileAgentRuns(items []AgentRun) []traceability.AgentRun {
	if len(items) == 0 {
		return nil
	}
	out := make([]traceability.AgentRun, 0, len(items))
	for _, item := range items {
		out = append(out, traceability.AgentRun{
			ID:            item.ID,
			Model:         item.Model,
			PromptVersion: item.PromptVersion,
			StartedAt:     item.StartedAt,
			EndedAt:       item.EndedAt,
			Outcome:       item.Outcome,
			TraceID:       item.TraceID,
		})
	}
	return out
}
