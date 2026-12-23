package casefile

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/agent/proposal"
	"github.com/TamasGorgics/recon-agent/internal/approval"
	"github.com/TamasGorgics/recon-agent/internal/cases"
	"github.com/TamasGorgics/recon-agent/internal/clock"
	"github.com/TamasGorgics/recon-agent/internal/match"
	"github.com/TamasGorgics/recon-agent/internal/money"
	"github.com/TamasGorgics/recon-agent/internal/policy"
	"github.com/TamasGorgics/recon-agent/internal/traceability"
)

// ErrClockRequired reports a Build call without a time source. The render path
// may never read the wall clock, so the caller must inject one.
var ErrClockRequired = errors.New("casefile: clock is required")

// CaseFile is the complete render model. GeneratedAt and Case are always set;
// every other section is optional and renders a fixed "not recorded" line when
// absent.
type CaseFile struct {
	GeneratedAt time.Time        `json:"generated_at"`
	Case        Identity         `json:"case"`
	Break       *BreakSection    `json:"break"`
	Evidence    []EvidenceItem   `json:"evidence"`
	Trace       *TraceSection    `json:"trace"`
	Proposal    *ProposalSection `json:"proposal"`
	Verifier    *VerifierResult  `json:"verifier"`
	Policy      *PolicyDecision  `json:"policy"`
	Approvals   []ApprovalEntry  `json:"approvals"`
	Outcome     *OutcomeSection  `json:"outcome"`
}

// Identity is the stable identity/status header of the case.
type Identity struct {
	ID         string     `json:"id"`
	Status     string     `json:"status"`
	Priority   int        `json:"priority"`
	ValueMinor int64      `json:"value_minor"`
	Currency   string     `json:"currency"`
	Amount     string     `json:"amount"`
	OpenedAt   time.Time  `json:"opened_at"`
	ClosedAt   *time.Time `json:"closed_at"`
	Refs       []string   `json:"refs"`
}

// BreakSection is the canonical first break of the case.
type BreakSection struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	DetectedAt  time.Time `json:"detected_at"`
	AmountMinor int64     `json:"amount_minor"`
	Currency    string    `json:"currency"`
	Amount      string    `json:"amount"`
	Summary     string    `json:"summary"`
}

// EvidenceItem is one bounded, redacted evidence reference.
type EvidenceItem struct {
	Kind      string    `json:"kind"`
	Label     string    `json:"label"`
	SourceRef string    `json:"source_ref"`
	Snippet   string    `json:"snippet"`
	At        time.Time `json:"at"`
	ID        string    `json:"id"`
}

// TraceSection is the bounded agent trace summary and optional Phoenix link.
type TraceSection struct {
	RunID        string `json:"run_id"`
	ProposalID   string `json:"proposal_id"`
	TraceID      string `json:"trace_id"`
	AuditTraceID string `json:"audit_trace_id"`
	SpanSummary  string `json:"span_summary"`
	PhoenixURL   string `json:"phoenix_url"`
}

// ProposalSection is the latest proposal's bounded summary.
type ProposalSection struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	RiskTier  string `json:"risk_tier"`
	Rationale string `json:"rationale"`
}

// VerifierResult is the deterministic verifier verdict with redacted notes.
type VerifierResult struct {
	Verdict string `json:"verdict"`
	Notes   string `json:"notes"`
}

// PolicyDecision is the stored policy decision, without raw YAML.
type PolicyDecision struct {
	Decision string `json:"decision"`
	Rule     string `json:"rule"`
	Version  string `json:"version"`
	Reason   string `json:"reason"`
}

// ApprovalEntry is one approver decision.
type ApprovalEntry struct {
	ID        string    `json:"id"`
	Approver  string    `json:"approver"`
	Role      string    `json:"role"`
	Decision  string    `json:"decision"`
	Channel   string    `json:"channel"`
	DecidedAt time.Time `json:"decided_at"`
}

// OutcomeSection is the terminal status/resolution and any apply error.
type OutcomeSection struct {
	Status     string `json:"status"`
	Resolution string `json:"resolution"`
	Note       string `json:"note"`
	Error      string `json:"error"`
}

// Input is the lower-level snapshot Build consumes. Each field comes from the
// existing domain packages so the API adapter does not invent a parallel query
// stack. Trace may carry applied-proposal approvals/agent runs; explicit
// Approvals and AgentRuns are merged with them and de-duplicated by id.
type Input struct {
	Case         cases.Case              `json:"case"`
	Breaks       []cases.Break           `json:"breaks"`
	Proposals    []ProposalInput         `json:"proposals"`
	AgentRuns    []traceability.AgentRun `json:"agent_runs"`
	Trace        traceability.Trace      `json:"trace"`
	Approvals    []ApprovalInput         `json:"approvals"`
	Outcome      *OutcomeInput           `json:"outcome"`
	AuditTraceID string                  `json:"audit_trace_id"`
	Phoenix      PhoenixConfig           `json:"phoenix"`
}

// ProposalInput combines the persisted proposal row with the verifier and
// policy documents loaded alongside it.
type ProposalInput struct {
	Proposal        proposal.Proposal    `json:"proposal"`
	Status          string               `json:"status"`
	RiskTier        *string              `json:"risk_tier"`
	PatternVerified *string              `json:"pattern_verified"`
	Verification    *policy.Verification `json:"verification"`
	Policy          *policy.Decision     `json:"policy"`
}

// ApprovalInput is one approvals row plus its approver identity.
type ApprovalInput struct {
	ID        string                `json:"id"`
	Channel   string                `json:"channel"`
	Decision  approval.Decision     `json:"decision"`
	DecidedAt time.Time             `json:"decided_at"`
	Approver  traceability.Approver `json:"approver"`
}

// OutcomeInput overrides the outcome synthesized from the terminal case row.
type OutcomeInput struct {
	Status     string `json:"status"`
	Resolution string `json:"resolution"`
	Note       string `json:"note"`
	Error      string `json:"error"`
}

// PhoenixConfig is the optional Phoenix UI base and project.
type PhoenixConfig struct {
	BaseURL string `json:"base_url"`
	Project string `json:"project"`
}

// Build assembles the redacted, canonically ordered case file. It is pure: the
// only time source is the injected clock and it never reads the database.
func Build(input Input, now clock.Clock) (CaseFile, error) {
	if now == nil {
		return CaseFile{}, ErrClockRequired
	}
	file := CaseFile{
		GeneratedAt: now.Now().UTC(),
		Case:        buildIdentity(input.Case),
		Evidence:    buildEvidence(input.Proposals),
		Approvals:   buildApprovals(input),
		Outcome:     buildOutcome(input),
	}

	breaks := sortedBreaks(input.Breaks)
	if len(breaks) > 0 {
		file.Break = buildBreak(breaks[0])
	}

	proposals := sortedProposals(input.Proposals)
	file.Trace = buildTrace(input, sortedAgentRuns(mergedAgentRuns(input)), proposals)
	if len(proposals) > 0 {
		latest := proposals[len(proposals)-1]
		file.Proposal = buildProposal(latest)
		file.Verifier = buildVerifier(latest)
		file.Policy = buildPolicy(latest)
	}
	return file, nil
}

func buildIdentity(c cases.Case) Identity {
	return Identity{
		ID:         c.ID,
		Status:     redactMax(string(c.Status), 64),
		Priority:   c.Priority,
		ValueMinor: c.ValueMinor,
		Currency:   safeCurrency(c.Currency),
		Amount:     formatAmount(c.ValueMinor, c.Currency),
		OpenedAt:   c.CreatedAt.UTC(),
		ClosedAt:   utcTimePtr(c.ResolvedAt),
		Refs:       sortedStrings(c.BreakIDs),
	}
}

func buildBreak(item cases.Break) *BreakSection {
	currency := safeCurrency(item.Currency)
	summary := fmt.Sprintf("Delta %s %s; status %s", formatAmount(item.DeltaMinor, item.Currency), currency, item.Status)
	return &BreakSection{
		ID:          item.ID,
		Title:       breakTitle(item.Side),
		DetectedAt:  item.DetectedAt.UTC(),
		AmountMinor: item.DeltaMinor,
		Currency:    currency,
		Amount:      formatAmount(item.DeltaMinor, item.Currency),
		Summary:     redactMax(summary, 500),
	}
}

func breakTitle(side match.BreakSide) string {
	switch side {
	case match.SideLedgerOnly:
		return "Ledger-only break"
	case match.SideExternalOnly:
		return "External-only break"
	case match.SideAmountMismatch:
		return "Amount mismatch"
	case match.SideDuplicate:
		return "Duplicate"
	default:
		return "Unclassified break"
	}
}

func buildEvidence(proposals []ProposalInput) []EvidenceItem {
	// The raw ref stays the dedup and ordering key so duplicate refs collapse
	// and canonical ordering matches the unmasked evidence set; only the
	// exported ID/SourceRef/Snippet fields carry redacted text.
	type evidenceEntry struct {
		rawRef string
		item   EvidenceItem
	}
	entries := make([]evidenceEntry, 0)
	seen := make(map[string]struct{})
	for _, item := range sortedProposals(proposals) {
		refs := append([]string(nil), item.Proposal.Evidence...)
		slices.Sort(refs)
		for _, ref := range refs {
			ref = strings.TrimSpace(ref)
			if ref == "" {
				continue
			}
			if _, ok := seen[ref]; ok {
				continue
			}
			seen[ref] = struct{}{}
			kind, label := evidenceKind(ref)
			redactedRef := redactMax(ref, 1000)
			entries = append(entries, evidenceEntry{
				rawRef: ref,
				item: EvidenceItem{
					Kind:      kind,
					Label:     label,
					SourceRef: redactedRef,
					Snippet:   redactMax(evidenceSnippet(ref), 500),
					At:        item.Proposal.CreatedAt.UTC(),
					ID:        redactedRef,
				},
			})
		}
	}
	slices.SortStableFunc(entries, func(a, b evidenceEntry) int {
		return compareTimeID(a.item.At, a.rawRef, b.item.At, b.rawRef)
	})
	items := make([]EvidenceItem, len(entries))
	for index, entry := range entries {
		items[index] = entry.item
	}
	return items
}

func evidenceKind(ref string) (string, string) {
	prefix := ref
	if index := strings.IndexByte(ref, ':'); index >= 0 {
		prefix = ref[:index]
	}
	switch prefix {
	case "ledger_txn":
		return "ledger_txn", "Ledger transaction"
	case "case":
		return "case", "Case"
	case "ext":
		return "ext", "External record"
	case "batch":
		return "batch", "Ingest batch"
	case "fx":
		return "fx", "FX rate"
	case "fee_schedule":
		return "fee_schedule", "Fee schedule"
	default:
		return "reference", "Reference"
	}
}

func evidenceSnippet(ref string) string {
	if index := strings.IndexByte(ref, ':'); index >= 0 && index+1 < len(ref) {
		return ref[index+1:]
	}
	return ref
}

func buildTrace(input Input, runs []traceability.AgentRun, proposals []ProposalInput) *TraceSection {
	if len(runs) == 0 && len(input.Trace.Chains) == 0 && len(proposals) == 0 && input.AuditTraceID == "" {
		return nil
	}
	traceID := ""
	for index := len(runs) - 1; index >= 0; index-- {
		if runs[index].TraceID != nil && phoenixTracePattern.MatchString(*runs[index].TraceID) {
			traceID = *runs[index].TraceID
			break
		}
	}
	runID := ""
	if len(runs) > 0 {
		runID = runs[len(runs)-1].ID
	}
	proposalID := ""
	if len(proposals) > 0 {
		proposalID = proposals[len(proposals)-1].Proposal.ID
	}
	return &TraceSection{
		RunID:        runID,
		ProposalID:   proposalID,
		TraceID:      traceID,
		AuditTraceID: redactMax(input.AuditTraceID, 128),
		SpanSummary: fmt.Sprintf("%d agent run(s), %d applied trace chain(s)",
			len(runs), len(input.Trace.Chains)),
		PhoenixURL: BuildPhoenixURL(input.Phoenix.BaseURL, input.Phoenix.Project, traceID),
	}
}

func buildProposal(item ProposalInput) *ProposalSection {
	riskTier := ""
	if item.RiskTier != nil {
		riskTier = *item.RiskTier
	}
	return &ProposalSection{
		ID:        item.Proposal.ID,
		Type:      redactMax(item.Proposal.Type, 100),
		Status:    redactMax(item.Status, 64),
		RiskTier:  redactMax(riskTier, 64),
		Rationale: redactMax(item.Proposal.Rationale, MaxRedactedRunes),
	}
}

func buildVerifier(item ProposalInput) *VerifierResult {
	if item.Verification == nil {
		return nil
	}
	verdict := "failed"
	if item.Verification.Passed {
		verdict = "passed"
	}
	return &VerifierResult{
		Verdict: verdict,
		Notes:   redactMax(item.Verification.Pattern, 1000),
	}
}

func buildPolicy(item ProposalInput) *PolicyDecision {
	if item.Policy == nil {
		return nil
	}
	return &PolicyDecision{
		Decision: redactMax(string(item.Policy.Tier), 64),
		Rule:     redactMax(item.Policy.Rule, 200),
		Version:  redactMax(item.Policy.ConfigHash, 128),
		Reason:   redactMax(strings.Join(item.Policy.Reasons, ", "), 2000),
	}
}

func buildApprovals(input Input) []ApprovalEntry {
	entries := make([]ApprovalEntry, 0)
	seen := make(map[string]struct{})
	add := func(id, channel string, decision approval.Decision, at time.Time, approver traceability.Approver) {
		key := id
		if key == "" {
			key = channel + "|" + approver.ID + "|" + at.UTC().Format(time.RFC3339Nano)
		}
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		entries = append(entries, ApprovalEntry{
			ID:        id,
			Approver:  redactMax(approver.DisplayName, 200),
			Role:      redactMax(approver.Role, 100),
			Decision:  redactMax(string(decision), 64),
			Channel:   redactMax(channel, 64),
			DecidedAt: at.UTC(),
		})
	}
	for _, item := range input.Approvals {
		add(item.ID, item.Channel, item.Decision, item.DecidedAt, item.Approver)
	}
	for _, chain := range input.Trace.Chains {
		for _, item := range chain.Approvals {
			add(item.ID, item.Channel, approval.Decision(item.Decision),
				item.DecidedAt, item.Approver)
		}
	}
	slices.SortStableFunc(entries, func(a, b ApprovalEntry) int {
		return compareTimeID(a.DecidedAt, a.ID, b.DecidedAt, b.ID)
	})
	return entries
}

func buildOutcome(input Input) *OutcomeSection {
	c := input.Case
	fromInput := input.Outcome != nil
	terminal := c.Status == cases.StatusResolved || c.Status == cases.StatusEscalated
	if !fromInput && !terminal {
		return nil
	}

	status, resolution, note, errorText := "", "", "", ""
	if fromInput {
		status = input.Outcome.Status
		resolution = input.Outcome.Resolution
		note = input.Outcome.Note
		errorText = input.Outcome.Error
	} else {
		status = string(c.Status)
		if c.ResolutionType != nil {
			resolution = *c.ResolutionType
		}
		if c.EscalationReason != nil {
			note = *c.EscalationReason
		}
	}
	if status == "" {
		status = string(c.Status)
	}
	return &OutcomeSection{
		Status:     redactMax(status, 64),
		Resolution: redactMax(resolution, 500),
		Note:       redactMax(note, MaxRedactedRunes),
		Error:      redactMax(errorText, MaxRedactedRunes),
	}
}

func mergedAgentRuns(input Input) []traceability.AgentRun {
	runs := make([]traceability.AgentRun, 0, len(input.AgentRuns)+len(input.Trace.Chains))
	seen := make(map[string]struct{}, len(input.AgentRuns))
	for _, run := range input.AgentRuns {
		if _, ok := seen[run.ID]; ok {
			continue
		}
		seen[run.ID] = struct{}{}
		runs = append(runs, run)
	}
	for _, chain := range input.Trace.Chains {
		if chain.AgentRun == nil {
			continue
		}
		if _, ok := seen[chain.AgentRun.ID]; ok {
			continue
		}
		seen[chain.AgentRun.ID] = struct{}{}
		runs = append(runs, *chain.AgentRun)
	}
	return runs
}

func sortedBreaks(items []cases.Break) []cases.Break {
	out := append([]cases.Break(nil), items...)
	slices.SortStableFunc(out, func(a, b cases.Break) int {
		return compareTimeID(a.DetectedAt, a.ID, b.DetectedAt, b.ID)
	})
	return out
}

func sortedProposals(items []ProposalInput) []ProposalInput {
	out := append([]ProposalInput(nil), items...)
	slices.SortStableFunc(out, func(a, b ProposalInput) int {
		return compareTimeID(a.Proposal.CreatedAt, a.Proposal.ID,
			b.Proposal.CreatedAt, b.Proposal.ID)
	})
	return out
}

func sortedAgentRuns(items []traceability.AgentRun) []traceability.AgentRun {
	out := append([]traceability.AgentRun(nil), items...)
	slices.SortStableFunc(out, func(a, b traceability.AgentRun) int {
		return compareTimeID(a.StartedAt, a.ID, b.StartedAt, b.ID)
	})
	return out
}

func sortedStrings(values []string) []string {
	out := append([]string(nil), values...)
	slices.Sort(out)
	unique := out[:0]
	for _, value := range out {
		if len(unique) == 0 || unique[len(unique)-1] != value {
			unique = append(unique, value)
		}
	}
	return unique
}

func compareTimeID(aAt time.Time, aID string, bAt time.Time, bID string) int {
	switch {
	case !aAt.Equal(bAt) && aAt.Before(bAt):
		return -1
	case !aAt.Equal(bAt):
		return 1
	case aID < bID:
		return -1
	case aID > bID:
		return 1
	default:
		return 0
	}
}

func utcTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func safeCurrency(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 3 {
		return ""
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return code
}

func formatAmount(minor int64, currency string) string {
	code, err := money.ParseCurrency(safeCurrency(currency))
	if err != nil {
		return fmt.Sprintf("%d", minor)
	}
	return money.FromMinor(minor, code).DecimalString()
}
