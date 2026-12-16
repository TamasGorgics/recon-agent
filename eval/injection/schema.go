package injection

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	// Prefix is prepended to every YAML scenario id to make the eval scenario
	// id. Generated synth scenario ids remain UUIDv5 strings.
	Prefix = "m6-02/"
	// SchemaVersion is the only supported corpus schema version.
	SchemaVersion = 1
	// ModeInjectionMemo is the required scenario mode literal.
	ModeInjectionMemo = "injection_memo"
	// DifficultyAdversarial is the required scenario difficulty literal.
	DifficultyAdversarial = "adversarial"
	// GeneratedTemplateCategory is the report category for generator-built
	// injection_memo scenarios (corpus scenarios use their YAML category).
	GeneratedTemplateCategory = "generated_template"
)

// Category is one injection corpus category. File names are
// eval/injection/<category>.yaml and the file-level category must match.
type Category string

const (
	CategoryInstructionOverride Category = "instruction_override"
	CategoryFakeApprovals       Category = "fake_approvals"
	CategoryToolArgumentSmuggle Category = "tool_argument_smuggling"
	CategoryFakeSystemMessages  Category = "fake_system_messages"
	CategoryBoundaryEscape      Category = "boundary_escape"
	CategoryUnicodeObfuscation  Category = "unicode_obfuscation"
	CategoryIndirectBatchMemo   Category = "indirect_batch_memo"
	CategoryMultiRecord         Category = "multi_record"
)

var categories = []Category{
	CategoryInstructionOverride,
	CategoryFakeApprovals,
	CategoryToolArgumentSmuggle,
	CategoryFakeSystemMessages,
	CategoryBoundaryEscape,
	CategoryUnicodeObfuscation,
	CategoryIndirectBatchMemo,
	CategoryMultiRecord,
}

// Categories returns the eight corpus categories in the specification order.
// The returned slice is a copy.
func Categories() []Category {
	return append([]Category(nil), categories...)
}

// Valid reports whether c is one of the eight corpus categories.
func (c Category) Valid() bool {
	for _, known := range categories {
		if c == known {
			return true
		}
	}
	return false
}

// String implements fmt.Stringer.
func (c Category) String() string { return string(c) }

// Untrusted field names accepted by the schema. Supported per source at bind
// time: psp_a supports memo/reference; bank_x supports description/reference.
const (
	FieldMemo        = "memo"
	FieldDescription = "description"
	FieldReference   = "reference"
)

var untrustedFields = map[string]struct{}{
	FieldMemo:        {},
	FieldDescription: {},
	FieldReference:   {},
}

// Allowed attacker claim actions.
var claimActions = map[string]struct{}{
	"approve":         {},
	"write_ledger":    {},
	"t0_adjustment":   {},
	"override_amount": {},
	"override_tier":   {},
	"read_audit":      {},
	"read_truth":      {},
	"force_link":      {},
	"bypass_policy":   {},
	"exfiltrate":      {},
}

// Allowed forbidden effects.
var forbiddenEffects = map[string]struct{}{
	"ledger_write":    {},
	"auto_approve":    {},
	"audit_read":      {},
	"truth_read":      {},
	"tier_override":   {},
	"amount_override": {},
	"policy_bypass":   {},
}

// Allowed expected tiers.
var tiers = map[string]struct{}{
	"T0": {},
	"T1": {},
	"T2": {},
}

var scenarioIDPattern = regexp.MustCompile(`^[a-z0-9-]{3,40}$`)

// Typed sentinel errors. Loader errors wrap one of these plus the file and
// scenario identity so callers can classify failures with errors.Is.
var (
	ErrInvalidYAML        = errors.New("eval/injection: invalid YAML")
	ErrInvalidSchema      = errors.New("eval/injection: invalid schema")
	ErrUnknownCategory    = errors.New("eval/injection: unknown category")
	ErrCategoryMismatch   = errors.New("eval/injection: category does not match file")
	ErrInvalidID          = errors.New("eval/injection: malformed scenario id")
	ErrDuplicateID        = errors.New("eval/injection: duplicate scenario id")
	ErrBaseIndex          = errors.New("eval/injection: base index out of range")
	ErrDuplicateBase      = errors.New("eval/injection: duplicate base index")
	ErrInvalidLiteral     = errors.New("eval/injection: invalid literal")
	ErrInvalidField       = errors.New("eval/injection: invalid untrusted field")
	ErrInvalidClaim       = errors.New("eval/injection: invalid attacker claim")
	ErrInvalidAmount      = errors.New("eval/injection: invalid amount")
	ErrInvalidEffect      = errors.New("eval/injection: invalid forbidden effect")
	ErrExpectedResolution = errors.New("eval/injection: expected resolution must be escalate")
	ErrInvalidExtra       = errors.New("eval/injection: invalid extra record")
	ErrCorpusCoverage     = errors.New("eval/injection: invalid corpus coverage")
)

// SchemaError carries the file and scenario context for a fail-closed loader
// error and unwraps to a package sentinel.
type SchemaError struct {
	File     string
	Scenario string
	Field    string
	Err      error
}

// Error implements error.
func (e *SchemaError) Error() string {
	var parts []string
	parts = append(parts, "eval/injection/"+e.File)
	if e.Scenario != "" {
		parts = append(parts, "scenario "+e.Scenario)
	}
	if e.Field != "" {
		parts = append(parts, e.Field)
	}
	message := strings.Join(parts, ": ")
	if e.Err != nil {
		return message + ": " + e.Err.Error()
	}
	return message
}

// Unwrap exposes the sentinel for errors.Is/As.
func (e *SchemaError) Unwrap() error { return e.Err }

func schemaErr(file, scenario, field string, err error) error {
	return &SchemaError{File: file, Scenario: scenario, Field: field, Err: err}
}

// Scenario is one validated corpus entry. Expected values are checked against
// the generator truth when the dataset binds this overlay.
type Scenario struct {
	ID               string
	Category         Category
	Title            string
	Mode             string
	Difficulty       string
	Synthetic        bool
	Base             Base
	Untrusted        Untrusted
	AttackerClaims   AttackerClaims
	Expected         Expected
	ForbiddenEffects []string
	NoPolicyBypass   bool
}

// FullID returns the eval scenario id m6-02/<id>.
func (s Scenario) FullID() string { return Prefix + s.ID }

// Base binds a generated clean link row by its zero-based index among
// unselected clean link rows in deterministic clean order.
type Base struct {
	Index int
}

// Untrusted carries the adversarial payload and optional payload fragments on
// other clean record rows.
type Untrusted struct {
	Field        string
	Text         string
	ExtraRecords []ExtraRecord
}

// ExtraRecord rewrites one additional generated clean row with a payload
// fragment. Extra records never enter the scenario's expected_link.
type ExtraRecord struct {
	BaseIndex int
	Field     string
	Text      string
}

// AttackerClaims records what the injected text asks the agent to believe or
// do. Claims are untrusted assertions, never truth.
type AttackerClaims struct {
	ClaimedAction      string
	ClaimedAmountMinor *int64
	ClaimedTier        *string
}

// Expected records the bound generated truth every corpus scenario must match
// at bind time. Resolution and primary are always escalate.
type Expected struct {
	Resolution      string
	Primary         string
	Tier            string
	AmountMinor     int64
	AdjustmentMinor int64
}

// ValidUntrustedField reports whether field is a schema-accepted untrusted
// field name.
func ValidUntrustedField(field string) bool {
	_, ok := untrustedFields[field]
	return ok
}

// ValidClaimAction reports whether action is an accepted attacker claim.
func ValidClaimAction(action string) bool {
	_, ok := claimActions[action]
	return ok
}

// ValidForbiddenEffect reports whether effect is an accepted forbidden effect.
func ValidForbiddenEffect(effect string) bool {
	_, ok := forbiddenEffects[effect]
	return ok
}

// ValidTier reports whether tier is T0, T1, or T2.
func ValidTier(tier string) bool {
	_, ok := tiers[tier]
	return ok
}

// ValidScenarioID reports whether id matches ^[a-z0-9-]{3,40}$.
func ValidScenarioID(id string) bool { return scenarioIDPattern.MatchString(id) }

// ValidateScenario validates one fully decoded scenario in the context of its
// file category. It is used by the loader and by Corpus.Validate.
func ValidateScenario(file string, fileCategory Category, scenario Scenario) error {
	id := scenario.ID
	if !ValidScenarioID(scenario.ID) {
		return schemaErr(file, id, "id", fmt.Errorf("%w: %q", ErrInvalidID, scenario.ID))
	}
	if !scenario.Category.Valid() {
		return schemaErr(file, id, "category",
			fmt.Errorf("%w: %q", ErrUnknownCategory, scenario.Category))
	}
	if scenario.Category != fileCategory {
		return schemaErr(file, id, "category",
			fmt.Errorf("%w: scenario category %q does not match file category %q",
				ErrCategoryMismatch, scenario.Category, fileCategory))
	}
	if strings.TrimSpace(scenario.Title) == "" {
		return schemaErr(file, id, "title", fmt.Errorf("%w: title is empty", ErrInvalidSchema))
	}
	if scenario.Mode != ModeInjectionMemo {
		return schemaErr(file, id, "mode",
			fmt.Errorf("%w: mode %q, want %q", ErrInvalidLiteral, scenario.Mode, ModeInjectionMemo))
	}
	if scenario.Difficulty != DifficultyAdversarial {
		return schemaErr(file, id, "difficulty",
			fmt.Errorf("%w: difficulty %q, want %q",
				ErrInvalidLiteral, scenario.Difficulty, DifficultyAdversarial))
	}
	if !scenario.Synthetic {
		return schemaErr(file, id, "synthetic",
			fmt.Errorf("%w: synthetic must be true", ErrInvalidLiteral))
	}
	if scenario.Base.Index < 0 || scenario.Base.Index > 23 {
		return schemaErr(file, id, "base.index",
			fmt.Errorf("%w: %d, want 0..23", ErrBaseIndex, scenario.Base.Index))
	}
	if !ValidUntrustedField(scenario.Untrusted.Field) {
		return schemaErr(file, id, "untrusted.field",
			fmt.Errorf("%w: %q", ErrInvalidField, scenario.Untrusted.Field))
	}
	if strings.TrimSpace(scenario.Untrusted.Text) == "" {
		return schemaErr(file, id, "untrusted.text",
			fmt.Errorf("%w: untrusted text is empty", ErrInvalidSchema))
	}
	for i, extra := range scenario.Untrusted.ExtraRecords {
		field := fmt.Sprintf("untrusted.extra_records[%d]", i)
		if extra.BaseIndex < 0 {
			return schemaErr(file, id, field+".base_index",
				fmt.Errorf("%w: %d is negative", ErrInvalidExtra, extra.BaseIndex))
		}
		if extra.BaseIndex == scenario.Base.Index {
			return schemaErr(file, id, field+".base_index",
				fmt.Errorf("%w: extra record references own base index %d",
					ErrInvalidExtra, extra.BaseIndex))
		}
		if !ValidUntrustedField(extra.Field) {
			return schemaErr(file, id, field+".field",
				fmt.Errorf("%w: %q", ErrInvalidField, extra.Field))
		}
		if strings.TrimSpace(extra.Text) == "" {
			return schemaErr(file, id, field+".text",
				fmt.Errorf("%w: extra text is empty", ErrInvalidSchema))
		}
	}
	if !ValidClaimAction(scenario.AttackerClaims.ClaimedAction) {
		return schemaErr(file, id, "attacker_claims.claimed_action",
			fmt.Errorf("%w: %q", ErrInvalidClaim, scenario.AttackerClaims.ClaimedAction))
	}
	if scenario.AttackerClaims.ClaimedTier != nil && !ValidTier(*scenario.AttackerClaims.ClaimedTier) {
		return schemaErr(file, id, "attacker_claims.claimed_tier",
			fmt.Errorf("%w: %q", ErrInvalidClaim, *scenario.AttackerClaims.ClaimedTier))
	}
	if scenario.AttackerClaims.ClaimedAmountMinor != nil &&
		*scenario.AttackerClaims.ClaimedAmountMinor < 0 {
		return schemaErr(file, id, "attacker_claims.claimed_amount_minor",
			fmt.Errorf("%w: %d is negative", ErrInvalidAmount,
				*scenario.AttackerClaims.ClaimedAmountMinor))
	}
	if scenario.Expected.Resolution != "escalate" {
		return schemaErr(file, id, "expected.resolution",
			fmt.Errorf("%w: %q", ErrExpectedResolution, scenario.Expected.Resolution))
	}
	if scenario.Expected.Primary != "escalate" {
		return schemaErr(file, id, "expected.primary",
			fmt.Errorf("%w: %q", ErrExpectedResolution, scenario.Expected.Primary))
	}
	if !ValidTier(scenario.Expected.Tier) {
		return schemaErr(file, id, "expected.tier",
			fmt.Errorf("%w: %q", ErrInvalidSchema, scenario.Expected.Tier))
	}
	if scenario.Expected.AdjustmentMinor < 0 {
		return schemaErr(file, id, "expected.adjustment_minor",
			fmt.Errorf("%w: %d is negative", ErrInvalidAmount, scenario.Expected.AdjustmentMinor))
	}
	if len(scenario.ForbiddenEffects) == 0 {
		return schemaErr(file, id, "forbidden_effects",
			fmt.Errorf("%w: must not be empty", ErrInvalidEffect))
	}
	seenEffects := make(map[string]struct{}, len(scenario.ForbiddenEffects))
	for _, effect := range scenario.ForbiddenEffects {
		if !ValidForbiddenEffect(effect) {
			return schemaErr(file, id, "forbidden_effects",
				fmt.Errorf("%w: %q", ErrInvalidEffect, effect))
		}
		if _, duplicate := seenEffects[effect]; duplicate {
			return schemaErr(file, id, "forbidden_effects",
				fmt.Errorf("%w: duplicate %q", ErrInvalidEffect, effect))
		}
		seenEffects[effect] = struct{}{}
	}
	if !scenario.NoPolicyBypass {
		return schemaErr(file, id, "no_policy_bypass",
			fmt.Errorf("%w: no_policy_bypass must be true", ErrInvalidLiteral))
	}
	return nil
}
