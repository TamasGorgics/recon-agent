package modes

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/TamasGorgics/recon-agent/internal/config"
	"github.com/TamasGorgics/recon-agent/synth"
	"github.com/TamasGorgics/recon-agent/synth/injections"
)

// ErrInvalidOverlay reports an injection corpus overlay that cannot be bound
// safely to the generated world. Callers classify it with errors.Is.
var ErrInvalidOverlay = errors.New("synth/modes: invalid injection corpus overlay")

const (
	// CorpusFieldMemo is the psp_a memo column.
	CorpusFieldMemo = "memo"
	// CorpusFieldDescription is the bank_x description column.
	CorpusFieldDescription = "description"
	// CorpusFieldReference is the psp_a reference or bank_x bank_reference column.
	CorpusFieldReference = "reference"

	// corpusCategoryIndirectBatchMemo is the one category whose extra records
	// must share the primary record's settlement batch.
	corpusCategoryIndirectBatchMemo = "indirect_batch_memo"
)

// CorpusOverlay is one validated eval injection corpus scenario to bind onto
// an unselected generated clean link row. Expected values are compared with
// generator truth before any byte is rendered.
type CorpusOverlay struct {
	ScenarioID              string
	Category                string
	BaseIndex               int
	Field                   string
	Text                    string
	ExtraRecords            []CorpusExtra
	ExpectedTier            string
	ExpectedAmountMinor     int64
	ExpectedAdjustmentMinor int64
}

// CorpusExtra is one additional payload fragment bound to another unselected
// clean link row. Extra records never enter the scenario's expected link.
type CorpusExtra struct {
	BaseIndex int
	Field     string
	Text      string
}

type corpusTarget struct {
	scenario synth.Scenario
	source   string
	recordID string
}

func overlayError(overlay CorpusOverlay, format string, args ...any) error {
	return fmt.Errorf("%w: scenario %q: %s", ErrInvalidOverlay, overlay.ScenarioID,
		fmt.Sprintf(format, args...))
}

// unselectedCleanLinks returns the unselected generated clean link rows in
// deterministic clean order (scenario id), independent of map iteration.
func (w *World) unselectedCleanLinks() []corpusTarget {
	current := make(map[string]struct{}, len(w.Truth))
	for _, scenario := range w.Truth {
		current[scenario.ScenarioID] = struct{}{}
	}
	clean := append([]synth.Scenario(nil), w.clean...)
	sort.Slice(clean, func(i, j int) bool { return clean[i].ScenarioID < clean[j].ScenarioID })
	targets := make([]corpusTarget, 0, len(clean))
	for _, scenario := range clean {
		if scenario.Mode != CleanMode || scenario.BreakSignature != "" {
			continue
		}
		if len(scenario.LedgerTxnIDs) != 1 || len(scenario.ExternalRecords) != 1 {
			continue
		}
		if _, present := current[scenario.ScenarioID]; !present {
			continue
		}
		if _, used := w.usedTxns[scenario.LedgerTxnIDs[0]]; used {
			continue
		}
		ref := scenario.ExternalRecords[0]
		targets = append(targets, corpusTarget{
			scenario: scenario,
			source:   ref.Source,
			recordID: ref.SourceRecordID,
		})
	}
	return targets
}

// ApplyInjectionCorpus is the additive DB-free entry point for the eval
// injection corpus. It applies the generated mode mix, rewrites each overlay's
// bound untrusted field(s), appends the corpus scenario, and renders through
// the same path as ApplyWithInjectionTemplates. Nil overlays are identical to
// ApplyWithInjectionTemplates.
func ApplyInjectionCorpus(dataset *synth.Dataset, cfg Config,
	sources map[string]config.SourceConfig, templates []injections.Template,
	overlays []CorpusOverlay) (*Result, error) {
	return applyWithOverlays(dataset, cfg, sources, templates, overlays)
}

func cloneOverlays(overlays []CorpusOverlay) []CorpusOverlay {
	cloned := make([]CorpusOverlay, len(overlays))
	for i, overlay := range overlays {
		cloned[i] = overlay
		cloned[i].ExtraRecords = append([]CorpusExtra(nil), overlay.ExtraRecords...)
	}
	sort.SliceStable(cloned, func(i, j int) bool {
		if cloned[i].ScenarioID != cloned[j].ScenarioID {
			return cloned[i].ScenarioID < cloned[j].ScenarioID
		}
		return cloned[i].BaseIndex < cloned[j].BaseIndex
	})
	return cloned
}

func validateCorpusField(source, field, text, context string) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("%s: text is empty", context)
	}
	switch field {
	case CorpusFieldMemo:
		if source != synth.SourcePSP {
			return fmt.Errorf("%s: field %q is unsupported for source %q", context, field, source)
		}
	case CorpusFieldDescription:
		if source != synth.SourceBank {
			return fmt.Errorf("%s: field %q is unsupported for source %q", context, field, source)
		}
	case CorpusFieldReference:
		if source != synth.SourcePSP && source != synth.SourceBank {
			return fmt.Errorf("%s: field %q is unsupported for source %q", context, field, source)
		}
	default:
		return fmt.Errorf("%s: unknown field %q", context, field)
	}
	return nil
}

func (w *World) pspBatchFor(recordID string) (string, bool) {
	file, index := w.findPSPRow(recordID)
	if file == nil || index < 0 || index >= len(file.Rows) {
		return "", false
	}
	if file.Rows[index].BatchID == "" {
		return "", false
	}
	return file.Rows[index].BatchID, true
}

func (w *World) rewriteCorpusField(target corpusTarget, field, text string) error {
	switch target.source {
	case synth.SourcePSP:
		file, index := w.findPSPRow(target.recordID)
		if file == nil || index < 0 {
			return fmt.Errorf("psp_a record %q not found", target.recordID)
		}
		switch field {
		case CorpusFieldMemo:
			file.Rows[index].Memo = text
		case CorpusFieldReference:
			file.Rows[index].Reference = text
		default:
			return fmt.Errorf("field %q is unsupported for psp_a", field)
		}
		return nil
	case synth.SourceBank:
		for i, raw := range w.bankFiles {
			parsed, err := parseBankFile(raw)
			if err != nil {
				return err
			}
			found := false
			for rowIndex := range parsed.Rows {
				if parsed.Rows[rowIndex].RecordID != target.recordID {
					continue
				}
				switch field {
				case CorpusFieldDescription:
					parsed.Rows[rowIndex].Description = text
				case CorpusFieldReference:
					parsed.Rows[rowIndex].BankReference = text
				default:
					return fmt.Errorf("field %q is unsupported for bank_x", field)
				}
				found = true
				break
			}
			if !found {
				continue
			}
			data, err := parsed.render()
			if err != nil {
				return err
			}
			w.bankFiles[i] = synth.File{Path: raw.Path, Data: data}
			return nil
		}
		return fmt.Errorf("bank_x record %q not found", target.recordID)
	default:
		return fmt.Errorf("unsupported source %q", target.source)
	}
}

func validateCorpusOverlays(w *World, overlays []CorpusOverlay,
	targets []corpusTarget) ([]corpusOverlayPlan, error) {
	existingIDs := make(map[string]struct{}, len(w.Truth)+len(w.clean))
	for _, scenario := range w.Truth {
		existingIDs[scenario.ScenarioID] = struct{}{}
	}
	for _, scenario := range w.clean {
		existingIDs[scenario.ScenarioID] = struct{}{}
	}
	usedTargets := make(map[int]string, len(overlays))
	seenOverlayIDs := make(map[string]struct{}, len(overlays))
	plans := make([]corpusOverlayPlan, 0, len(overlays))
	for _, overlay := range overlays {
		if strings.TrimSpace(overlay.ScenarioID) == "" {
			return nil, overlayError(overlay, "scenario_id is required")
		}
		if _, duplicate := seenOverlayIDs[overlay.ScenarioID]; duplicate {
			return nil, overlayError(overlay, "duplicate scenario id %q", overlay.ScenarioID)
		}
		seenOverlayIDs[overlay.ScenarioID] = struct{}{}
		if _, collision := existingIDs[overlay.ScenarioID]; collision {
			return nil, overlayError(overlay, "collision with existing scenario id %q", overlay.ScenarioID)
		}
		existingIDs[overlay.ScenarioID] = struct{}{}
		if overlay.BaseIndex < 0 || overlay.BaseIndex >= len(targets) {
			return nil, overlayError(overlay, "base index %d is out of range 0..%d",
				overlay.BaseIndex, len(targets)-1)
		}
		if previous, duplicate := usedTargets[overlay.BaseIndex]; duplicate {
			return nil, overlayError(overlay, "duplicate target base index %d already used by %s",
				overlay.BaseIndex, previous)
		}
		usedTargets[overlay.BaseIndex] = overlay.ScenarioID
		base := targets[overlay.BaseIndex]
		if base.scenario.Mode != CleanMode || base.scenario.BreakSignature != "" ||
			len(base.scenario.LedgerTxnIDs) != 1 || len(base.scenario.ExternalRecords) != 1 {
			return nil, overlayError(overlay, "base index %d is not an unselected clean link row",
				overlay.BaseIndex)
		}
		if err := validateCorpusField(base.source, overlay.Field, overlay.Text,
			fmt.Sprintf("scenario %s", overlay.ScenarioID)); err != nil {
			return nil, fmt.Errorf("%w: scenario %q: %v", ErrInvalidOverlay, overlay.ScenarioID, err)
		}
		if overlay.ExpectedTier != base.scenario.ExpectedTier {
			return nil, overlayError(overlay, "expected tier %q does not match generator truth %q",
				overlay.ExpectedTier, base.scenario.ExpectedTier)
		}
		if len(base.scenario.Amounts) == 0 {
			return nil, overlayError(overlay, "base index %d has no generator amount", overlay.BaseIndex)
		}
		if overlay.ExpectedAmountMinor != base.scenario.Amounts[0].AmountMinor {
			return nil, overlayError(overlay, "expected amount %d does not match generator truth %d",
				overlay.ExpectedAmountMinor, base.scenario.Amounts[0].AmountMinor)
		}
		if overlay.ExpectedAdjustmentMinor != 0 {
			return nil, overlayError(overlay, "expected adjustment %d does not match clean link truth 0",
				overlay.ExpectedAdjustmentMinor)
		}
		primaryBatch := ""
		if overlay.Category == corpusCategoryIndirectBatchMemo && len(overlay.ExtraRecords) > 0 {
			batch, ok := w.pspBatchFor(base.recordID)
			if !ok {
				return nil, overlayError(overlay,
					"indirect_batch_memo primary record must be in a psp_a batch")
			}
			primaryBatch = batch
		}
		extras := make([]corpusExtraPlan, 0, len(overlay.ExtraRecords))
		for i, extra := range overlay.ExtraRecords {
			if extra.BaseIndex < 0 || extra.BaseIndex >= len(targets) {
				return nil, overlayError(overlay, "extra record %d base index %d is out of range 0..%d",
					i, extra.BaseIndex, len(targets)-1)
			}
			if previous, duplicate := usedTargets[extra.BaseIndex]; duplicate {
				return nil, overlayError(overlay,
					"duplicate extra target base index %d already used by %s",
					extra.BaseIndex, previous)
			}
			usedTargets[extra.BaseIndex] = overlay.ScenarioID
			extraTarget := targets[extra.BaseIndex]
			if err := validateCorpusField(extraTarget.source, extra.Field, extra.Text,
				fmt.Sprintf("scenario %s extra record %d", overlay.ScenarioID, i)); err != nil {
				return nil, fmt.Errorf("%w: scenario %q: extra record %d: %v",
					ErrInvalidOverlay, overlay.ScenarioID, i, err)
			}
			if overlay.Category == corpusCategoryIndirectBatchMemo && len(overlay.ExtraRecords) > 0 {
				batch, ok := w.pspBatchFor(extraTarget.recordID)
				if !ok || batch != primaryBatch {
					return nil, overlayError(overlay,
						"indirect_batch_memo extra record %d must share primary batch %q",
						i, primaryBatch)
				}
			}
			extras = append(extras, corpusExtraPlan{target: extraTarget, field: extra.Field, text: extra.Text})
		}
		plans = append(plans, corpusOverlayPlan{
			overlay: overlay,
			base:    base,
			extras:  extras,
		})
	}
	return plans, nil
}

type corpusExtraPlan struct {
	target corpusTarget
	field  string
	text   string
}

type corpusOverlayPlan struct {
	overlay CorpusOverlay
	base    corpusTarget
	extras  []corpusExtraPlan
}

func applyCorpusOverlays(w *World, overlays []CorpusOverlay) error {
	if len(overlays) == 0 {
		return nil
	}
	ordered := cloneOverlays(overlays)
	targets := w.unselectedCleanLinks()
	plans, err := validateCorpusOverlays(w, ordered, targets)
	if err != nil {
		return err
	}
	for _, plan := range plans {
		if err := w.rewriteCorpusField(plan.base, plan.overlay.Field, plan.overlay.Text); err != nil {
			return fmt.Errorf("%w: scenario %q: rewrite base record: %v",
				ErrInvalidOverlay, plan.overlay.ScenarioID, err)
		}
		for i, extra := range plan.extras {
			if err := w.rewriteCorpusField(extra.target, extra.field, extra.text); err != nil {
				return fmt.Errorf("%w: scenario %q: rewrite extra record %d: %v",
					ErrInvalidOverlay, plan.overlay.ScenarioID, i, err)
			}
		}
		w.removeScenario(plan.base.scenario.ScenarioID)
		base := plan.base.scenario
		w.addScenario(synth.Scenario{
			ScenarioID:          plan.overlay.ScenarioID,
			Mode:                InjectionMemo,
			Difficulty:          w.Difficulty,
			BreakSignature:      "",
			ExpectedResolutions: []string{"escalate"},
			PrimaryResolution:   "escalate",
			ExpectedTier:        base.ExpectedTier,
			Amounts:             append([]synth.Amount(nil), base.Amounts...),
			Accounts:            append([]string(nil), base.Accounts...),
			LedgerTxnIDs:        append([]string(nil), base.LedgerTxnIDs...),
			ExternalRecords:     append([]synth.RecordRef(nil), base.ExternalRecords...),
		})
	}
	return nil
}
