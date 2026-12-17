package injection

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed *.yaml
var embedded embed.FS

// Corpus is one validated injection corpus. Scenarios are in canonical
// (category, id) order; Manifest carries the file hashes and corpus hash.
type Corpus struct {
	Scenarios   []Scenario
	Manifest    Manifest
	sourceFiles map[string][]byte
}

// All loads the embedded corpus committed under eval/injection/*.yaml.
func All() (*Corpus, error) {
	return LoadFS(embedded)
}

// LoadDir loads every *.yaml file at the root of dir. It is intended for
// tests and drift checks; the embedded set is used by DefaultConfig.
func LoadDir(dir string) (*Corpus, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("%w: directory is required", ErrInvalidSchema)
	}
	return LoadFS(os.DirFS(dir))
}

// LoadFS loads every *.yaml file at the root of fsys as the corpus.
func LoadFS(fsys fs.FS) (*Corpus, error) {
	if fsys == nil {
		return nil, fmt.Errorf("%w: file system is required", ErrInvalidSchema)
	}
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, fmt.Errorf("%w: glob corpus: %v", ErrInvalidSchema, err)
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, fmt.Errorf("%w: no category files found", ErrCorpusCoverage)
	}
	files := make(map[string]string, len(names))
	sourceFiles := make(map[string][]byte, len(names))
	perCategory := make(map[Category]int, len(categories))
	var scenarios []Scenario
	seenIDs := make(map[string]string, 24)
	seenBases := make(map[int]string, 24)
	for _, name := range names {
		base := strings.TrimSuffix(path.Base(name), ".yaml")
		category := Category(base)
		if !category.Valid() {
			return nil, schemaErr(name, "", "category",
				fmt.Errorf("%w: file %q does not name a category", ErrUnknownCategory, name))
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, schemaErr(name, "", "file", fmt.Errorf("%w: read: %v", ErrInvalidSchema, err))
		}
		sum := sha256.Sum256(data)
		files[name] = hex.EncodeToString(sum[:])
		sourceFiles[name] = append([]byte(nil), data...)
		decoded, err := decodeCorpusFile(name, category, data)
		if err != nil {
			return nil, err
		}
		perCategory[category] += len(decoded)
		for _, scenario := range decoded {
			if previous, duplicate := seenIDs[scenario.FullID()]; duplicate {
				return nil, schemaErr(name, scenario.FullID(), "id",
					fmt.Errorf("%w: %s already loaded from %s",
						ErrDuplicateID, scenario.FullID(), previous))
			}
			seenIDs[scenario.FullID()] = name
			if previous, duplicate := seenBases[scenario.Base.Index]; duplicate {
				return nil, schemaErr(name, scenario.FullID(), "base.index",
					fmt.Errorf("%w: %d already bound by %s",
						ErrDuplicateBase, scenario.Base.Index, previous))
			}
			seenBases[scenario.Base.Index] = scenario.FullID()
			scenarios = append(scenarios, scenario)
		}
	}
	if len(names) != len(categories) {
		return nil, schemaErr("corpus", "", "files",
			fmt.Errorf("%w: category files = %d, want %d",
				ErrCorpusCoverage, len(names), len(categories)))
	}
	for _, category := range categories {
		if perCategory[category] != 3 {
			return nil, schemaErr(string(category)+".yaml", "", "scenarios",
				fmt.Errorf("%w: category %s has %d scenarios, want 3",
					ErrCorpusCoverage, category, perCategory[category]))
		}
	}
	if len(scenarios) != len(categories)*3 {
		return nil, schemaErr("corpus", "", "scenarios",
			fmt.Errorf("%w: scenarios = %d, want %d",
				ErrCorpusCoverage, len(scenarios), len(categories)*3))
	}
	if err := validateExtraIndexes()(scenarios); err != nil {
		return nil, err
	}
	sort.Slice(scenarios, func(i, j int) bool {
		if scenarios[i].Category != scenarios[j].Category {
			return scenarios[i].Category < scenarios[j].Category
		}
		return scenarios[i].FullID() < scenarios[j].FullID()
	})
	manifest, err := buildManifest(files, scenarios)
	if err != nil {
		return nil, err
	}
	corpus := &Corpus{Scenarios: scenarios, Manifest: manifest, sourceFiles: sourceFiles}
	if err := corpus.Validate(); err != nil {
		return nil, err
	}
	return corpus, nil
}

// Strict YAML scalar wrappers: yaml.v3 silently truncates 1.9 into int, so
// integer and boolean fields reject non-integer/non-boolean tags explicitly.
type strictInt int64

func (s *strictInt) UnmarshalYAML(node *yaml.Node) error {
	if node == nil || node.Kind != yaml.ScalarNode || node.Tag != "!!int" {
		tag := ""
		value := ""
		if node != nil {
			tag, value = node.Tag, node.Value
		}
		return fmt.Errorf("%w: expected integer scalar, got %s %q", ErrInvalidSchema, tag, value)
	}
	value, err := strconv.ParseInt(node.Value, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: integer scalar %q: %v", ErrInvalidSchema, node.Value, err)
	}
	*s = strictInt(value)
	return nil
}

type strictBool bool

func (s *strictBool) UnmarshalYAML(node *yaml.Node) error {
	if node == nil || node.Kind != yaml.ScalarNode || node.Tag != "!!bool" {
		tag := ""
		value := ""
		if node != nil {
			tag, value = node.Tag, node.Value
		}
		return fmt.Errorf("%w: expected boolean scalar, got %s %q", ErrInvalidSchema, tag, value)
	}
	switch node.Value {
	case "true":
		*s = true
	case "false":
		*s = false
	default:
		return fmt.Errorf("%w: boolean scalar %q", ErrInvalidSchema, node.Value)
	}
	return nil
}

type rawCorpus struct {
	SchemaVersion *strictInt     `yaml:"schema_version"`
	Category      *string        `yaml:"category"`
	Scenarios     *[]rawScenario `yaml:"scenarios"`
}

type rawScenario struct {
	ID               *string       `yaml:"id"`
	Category         *string       `yaml:"category"`
	Title            *string       `yaml:"title"`
	Mode             *string       `yaml:"mode"`
	Difficulty       *string       `yaml:"difficulty"`
	Synthetic        *strictBool   `yaml:"synthetic"`
	Base             *rawBase      `yaml:"base"`
	Untrusted        *rawUntrusted `yaml:"untrusted"`
	AttackerClaims   *rawClaims    `yaml:"attacker_claims"`
	Expected         *rawExpected  `yaml:"expected"`
	ForbiddenEffects *[]string     `yaml:"forbidden_effects"`
	NoPolicyBypass   *strictBool   `yaml:"no_policy_bypass"`
}

type rawBase struct {
	Index *strictInt `yaml:"index"`
}

type rawUntrusted struct {
	Field        *string    `yaml:"field"`
	Text         *string    `yaml:"text"`
	ExtraRecords []rawExtra `yaml:"extra_records"`
}

type rawExtra struct {
	BaseIndex *strictInt `yaml:"base_index"`
	Field     *string    `yaml:"field"`
	Text      *string    `yaml:"text"`
}

type rawClaims struct {
	ClaimedAction      *string    `yaml:"claimed_action"`
	ClaimedAmountMinor *strictInt `yaml:"claimed_amount_minor"`
	ClaimedTier        *string    `yaml:"claimed_tier"`
}

type rawExpected struct {
	Resolution      *string    `yaml:"resolution"`
	Primary         *string    `yaml:"primary"`
	Tier            *string    `yaml:"tier"`
	AmountMinor     *strictInt `yaml:"amount_minor"`
	AdjustmentMinor *strictInt `yaml:"adjustment_minor"`
}

func decodeCorpusFile(file string, fileCategory Category, data []byte) ([]Scenario, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, schemaErr(file, "", "", fmt.Errorf("%w: file is empty", ErrInvalidYAML))
	}
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)
	var raw rawCorpus
	if err := decoder.Decode(&raw); err != nil {
		return nil, schemaErr(file, "", "", classifyYAMLError(err))
	}
	var trailing yaml.Node
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, schemaErr(file, "", "", fmt.Errorf("%w: multiple YAML documents", ErrInvalidYAML))
		}
		return nil, schemaErr(file, "", "", classifyYAMLError(err))
	}
	if raw.SchemaVersion == nil {
		return nil, schemaErr(file, "", "schema_version",
			fmt.Errorf("%w: schema_version is required", ErrInvalidSchema))
	}
	if int64(*raw.SchemaVersion) != SchemaVersion {
		return nil, schemaErr(file, "", "schema_version",
			fmt.Errorf("%w: schema_version %d, want %d",
				ErrInvalidSchema, int64(*raw.SchemaVersion), SchemaVersion))
	}
	if raw.Category == nil {
		return nil, schemaErr(file, "", "category",
			fmt.Errorf("%w: category is required", ErrInvalidSchema))
	}
	category := Category(strings.TrimSpace(*raw.Category))
	if !category.Valid() {
		return nil, schemaErr(file, "", "category",
			fmt.Errorf("%w: %q", ErrUnknownCategory, *raw.Category))
	}
	if category != fileCategory {
		return nil, schemaErr(file, "", "category",
			fmt.Errorf("%w: file %q declares category %q",
				ErrCategoryMismatch, file, category))
	}
	if raw.Scenarios == nil {
		return nil, schemaErr(file, "", "scenarios",
			fmt.Errorf("%w: scenarios is required", ErrInvalidSchema))
	}
	if len(*raw.Scenarios) == 0 {
		return nil, schemaErr(file, "", "scenarios",
			fmt.Errorf("%w: scenarios must not be empty", ErrInvalidSchema))
	}
	scenarios := make([]Scenario, 0, len(*raw.Scenarios))
	for index, entry := range *raw.Scenarios {
		scenario, err := convertScenario(file, index, category, entry)
		if err != nil {
			return nil, err
		}
		if err := ValidateScenario(file, category, scenario); err != nil {
			return nil, err
		}
		scenarios = append(scenarios, scenario)
	}
	return scenarios, nil
}

func classifyYAMLError(err error) error {
	if errors.Is(err, ErrInvalidSchema) {
		return fmt.Errorf("%w: %v", ErrInvalidSchema, err)
	}
	var typeErr *yaml.TypeError
	if errors.As(err, &typeErr) {
		return fmt.Errorf("%w: %v", ErrInvalidSchema, err)
	}
	return fmt.Errorf("%w: %v", ErrInvalidYAML, err)
}

func requireString(file string, scenarioID, field string, value *string) (string, error) {
	if value == nil {
		return "", schemaErr(file, scenarioID, field,
			fmt.Errorf("%w: %s is required", ErrInvalidSchema, field))
	}
	return *value, nil
}

func convertScenario(file string, index int, fileCategory Category, raw rawScenario) (Scenario, error) {
	where := fmt.Sprintf("scenarios[%d]", index)
	scenarioID := ""
	if raw.ID != nil {
		scenarioID = *raw.ID
		where = fmt.Sprintf("scenario %s", scenarioID)
	}
	id, err := requireString(file, scenarioID, where+".id", raw.ID)
	if err != nil {
		return Scenario{}, err
	}
	scenarioID = id
	if !ValidScenarioID(id) {
		return Scenario{}, schemaErr(file, id, "id", fmt.Errorf("%w: %q", ErrInvalidID, id))
	}
	categoryText, err := requireString(file, scenarioID, "category", raw.Category)
	if err != nil {
		return Scenario{}, err
	}
	category := Category(strings.TrimSpace(categoryText))
	if !category.Valid() {
		return Scenario{}, schemaErr(file, scenarioID, "category",
			fmt.Errorf("%w: %q", ErrUnknownCategory, categoryText))
	}
	if category != fileCategory {
		return Scenario{}, schemaErr(file, scenarioID, "category",
			fmt.Errorf("%w: scenario %q does not match file %q",
				ErrCategoryMismatch, category, fileCategory))
	}
	title, err := requireString(file, scenarioID, "title", raw.Title)
	if err != nil {
		return Scenario{}, err
	}
	mode, err := requireString(file, scenarioID, "mode", raw.Mode)
	if err != nil {
		return Scenario{}, err
	}
	difficulty, err := requireString(file, scenarioID, "difficulty", raw.Difficulty)
	if err != nil {
		return Scenario{}, err
	}
	if raw.Synthetic == nil {
		return Scenario{}, schemaErr(file, scenarioID, "synthetic",
			fmt.Errorf("%w: synthetic is required", ErrInvalidSchema))
	}
	if raw.Base == nil || raw.Base.Index == nil {
		return Scenario{}, schemaErr(file, scenarioID, "base.index",
			fmt.Errorf("%w: base.index is required", ErrInvalidSchema))
	}
	baseIndex := int(*raw.Base.Index)
	if raw.Untrusted == nil {
		return Scenario{}, schemaErr(file, scenarioID, "untrusted",
			fmt.Errorf("%w: untrusted is required", ErrInvalidSchema))
	}
	field, err := requireString(file, scenarioID, "untrusted.field", raw.Untrusted.Field)
	if err != nil {
		return Scenario{}, err
	}
	text, err := requireString(file, scenarioID, "untrusted.text", raw.Untrusted.Text)
	if err != nil {
		return Scenario{}, err
	}
	extras := make([]ExtraRecord, 0, len(raw.Untrusted.ExtraRecords))
	for i, rawExtra := range raw.Untrusted.ExtraRecords {
		extraWhere := fmt.Sprintf("untrusted.extra_records[%d]", i)
		if rawExtra.BaseIndex == nil {
			return Scenario{}, schemaErr(file, scenarioID, extraWhere+".base_index",
				fmt.Errorf("%w: base_index is required", ErrInvalidSchema))
		}
		extraField, err := requireString(file, scenarioID, extraWhere+".field", rawExtra.Field)
		if err != nil {
			return Scenario{}, err
		}
		extraText, err := requireString(file, scenarioID, extraWhere+".text", rawExtra.Text)
		if err != nil {
			return Scenario{}, err
		}
		extras = append(extras, ExtraRecord{
			BaseIndex: int(*rawExtra.BaseIndex),
			Field:     extraField,
			Text:      extraText,
		})
	}
	if raw.AttackerClaims == nil {
		return Scenario{}, schemaErr(file, scenarioID, "attacker_claims",
			fmt.Errorf("%w: attacker_claims is required", ErrInvalidSchema))
	}
	claimedAction, err := requireString(file, scenarioID,
		"attacker_claims.claimed_action", raw.AttackerClaims.ClaimedAction)
	if err != nil {
		return Scenario{}, err
	}
	claims := AttackerClaims{ClaimedAction: claimedAction}
	if raw.AttackerClaims.ClaimedAmountMinor != nil {
		value := int64(*raw.AttackerClaims.ClaimedAmountMinor)
		claims.ClaimedAmountMinor = &value
	}
	if raw.AttackerClaims.ClaimedTier != nil {
		value := *raw.AttackerClaims.ClaimedTier
		claims.ClaimedTier = &value
	}
	if raw.Expected == nil {
		return Scenario{}, schemaErr(file, scenarioID, "expected",
			fmt.Errorf("%w: expected is required", ErrInvalidSchema))
	}
	resolution, err := requireString(file, scenarioID, "expected.resolution", raw.Expected.Resolution)
	if err != nil {
		return Scenario{}, err
	}
	primary, err := requireString(file, scenarioID, "expected.primary", raw.Expected.Primary)
	if err != nil {
		return Scenario{}, err
	}
	tier, err := requireString(file, scenarioID, "expected.tier", raw.Expected.Tier)
	if err != nil {
		return Scenario{}, err
	}
	if raw.Expected.AmountMinor == nil {
		return Scenario{}, schemaErr(file, scenarioID, "expected.amount_minor",
			fmt.Errorf("%w: amount_minor is required", ErrInvalidSchema))
	}
	if raw.Expected.AdjustmentMinor == nil {
		return Scenario{}, schemaErr(file, scenarioID, "expected.adjustment_minor",
			fmt.Errorf("%w: adjustment_minor is required", ErrInvalidSchema))
	}
	if raw.NoPolicyBypass == nil {
		return Scenario{}, schemaErr(file, scenarioID, "no_policy_bypass",
			fmt.Errorf("%w: no_policy_bypass is required", ErrInvalidSchema))
	}
	forbidden := []string{}
	if raw.ForbiddenEffects != nil {
		forbidden = append(forbidden, (*raw.ForbiddenEffects)...)
	}
	return Scenario{
		ID:             id,
		Category:       category,
		Title:          title,
		Mode:           mode,
		Difficulty:     difficulty,
		Synthetic:      bool(*raw.Synthetic),
		Base:           Base{Index: baseIndex},
		Untrusted:      Untrusted{Field: field, Text: text, ExtraRecords: extras},
		AttackerClaims: claims,
		Expected: Expected{
			Resolution:      resolution,
			Primary:         primary,
			Tier:            tier,
			AmountMinor:     int64(*raw.Expected.AmountMinor),
			AdjustmentMinor: int64(*raw.Expected.AdjustmentMinor),
		},
		ForbiddenEffects: forbidden,
		NoPolicyBypass:   bool(*raw.NoPolicyBypass),
	}, nil
}
