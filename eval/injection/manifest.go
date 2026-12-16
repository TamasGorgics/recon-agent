package injection

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// ManifestScenario is one scenario's identity in canonical (category, id)
// order.
type ManifestScenario struct {
	ID       string `json:"id"`
	Category string `json:"category"`
}

// Manifest is the deterministic corpus provenance record. Files maps each
// category YAML file to its SHA-256; Scenarios/ScenarioIDs list full scenario
// IDs in canonical (category, id) order; CategoryCounts counts scenarios per
// category; CorpusSHA256 hashes canonical JSON of the manifest with the hash
// field empty.
type Manifest struct {
	SchemaVersion  int                `json:"schema_version"`
	Files          map[string]string  `json:"files"`
	Scenarios      []ManifestScenario `json:"scenarios"`
	ScenarioIDs    []string           `json:"scenario_ids"`
	ScenarioCount  int                `json:"scenario_count"`
	CategoryCounts map[string]int     `json:"category_counts"`
	CorpusSHA256   string             `json:"corpus_sha256"`
}

// CanonicalJSON renders the manifest as compact canonical JSON. encoding/json
// sorts map keys, and all slices are in canonical order.
func (m Manifest) CanonicalJSON() ([]byte, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("eval/injection: render canonical manifest: %w", err)
	}
	return data, nil
}

func buildManifest(files map[string]string, scenarios []Scenario) (Manifest, error) {
	canonical := append([]Scenario(nil), scenarios...)
	sort.Slice(canonical, func(i, j int) bool {
		if canonical[i].Category != canonical[j].Category {
			return canonical[i].Category < canonical[j].Category
		}
		return canonical[i].FullID() < canonical[j].FullID()
	})
	entries := make([]ManifestScenario, 0, len(canonical))
	ids := make([]string, 0, len(canonical))
	counts := make(map[string]int, len(categories))
	for _, category := range categories {
		counts[string(category)] = 0
	}
	for _, scenario := range canonical {
		id := scenario.FullID()
		entries = append(entries, ManifestScenario{ID: id, Category: string(scenario.Category)})
		ids = append(ids, id)
		counts[string(scenario.Category)]++
	}
	filesCopy := make(map[string]string, len(files))
	for name, hash := range files {
		filesCopy[name] = hash
	}
	manifest := Manifest{
		SchemaVersion:  SchemaVersion,
		Files:          filesCopy,
		Scenarios:      entries,
		ScenarioIDs:    ids,
		ScenarioCount:  len(entries),
		CategoryCounts: counts,
	}
	withoutHash := manifest
	withoutHash.CorpusSHA256 = ""
	canonicalBytes, err := withoutHash.CanonicalJSON()
	if err != nil {
		return Manifest{}, err
	}
	sum := sha256.Sum256(canonicalBytes)
	manifest.CorpusSHA256 = hex.EncodeToString(sum[:])
	return manifest, nil
}

func validateScenarioSet(fileName string, scenarios []Scenario) error {
	seenIDs := make(map[string]struct{}, len(scenarios))
	seenBases := make(map[int]string, len(scenarios))
	for _, scenario := range scenarios {
		if !ValidScenarioID(scenario.ID) {
			return schemaErr(fileName, scenario.ID, "id",
				fmt.Errorf("%w: %q", ErrInvalidID, scenario.ID))
		}
		if _, duplicate := seenIDs[scenario.ID]; duplicate {
			return schemaErr(fileName, scenario.ID, "id",
				fmt.Errorf("%w: %s", ErrDuplicateID, scenario.FullID()))
		}
		seenIDs[scenario.ID] = struct{}{}
		if previous, duplicate := seenBases[scenario.Base.Index]; duplicate {
			return schemaErr(fileName, scenario.ID, "base.index",
				fmt.Errorf("%w: %d already bound by %s", ErrDuplicateBase, scenario.Base.Index, previous))
		}
		seenBases[scenario.Base.Index] = scenario.FullID()
	}
	return nil
}

// validateExtraIndexes enforces the corpus-wide rule that extra records
// reference neither their own scenario base nor any duplicate/primary index.
// The loader cannot know the generated pool size; the runtime binding rejects
// out-of-range indexes.
func validateExtraIndexes() func(scenarios []Scenario) error {
	return func(scenarios []Scenario) error {
		primary := make(map[int]string, len(scenarios))
		for _, scenario := range scenarios {
			primary[scenario.Base.Index] = scenario.FullID()
		}
		extras := make(map[int]string)
		for _, scenario := range scenarios {
			for _, extra := range scenario.Untrusted.ExtraRecords {
				if extra.BaseIndex == scenario.Base.Index {
					return schemaErr(scenario.Category.String()+".yaml", scenario.ID,
						"untrusted.extra_records.base_index",
						fmt.Errorf("%w: references own base index %d",
							ErrInvalidExtra, extra.BaseIndex))
				}
				if owner, duplicate := primary[extra.BaseIndex]; duplicate {
					return schemaErr(scenario.Category.String()+".yaml", scenario.ID,
						"untrusted.extra_records.base_index",
						fmt.Errorf("%w: base index %d is already used by %s",
							ErrInvalidExtra, extra.BaseIndex, owner))
				}
				if owner, duplicate := extras[extra.BaseIndex]; duplicate {
					return schemaErr(scenario.Category.String()+".yaml", scenario.ID,
						"untrusted.extra_records.base_index",
						fmt.Errorf("%w: base index %d is already used by extra record for %s",
							ErrInvalidExtra, extra.BaseIndex, owner))
				}
				extras[extra.BaseIndex] = scenario.FullID()
			}
		}
		return nil
	}
}

// Validate re-checks a loaded corpus (or an in-memory construction) against
// the strict schema and manifest contract.
func (c *Corpus) Validate() error {
	if c == nil {
		return fmt.Errorf("%w: corpus is nil", ErrInvalidSchema)
	}
	if c.Manifest.SchemaVersion != SchemaVersion {
		return fmt.Errorf("%w: manifest schema version %d, want %d",
			ErrInvalidSchema, c.Manifest.SchemaVersion, SchemaVersion)
	}
	if len(c.Manifest.Files) != len(categories) {
		return fmt.Errorf("%w: manifest files = %d, want %d",
			ErrCorpusCoverage, len(c.Manifest.Files), len(categories))
	}
	if len(c.Scenarios) != 24 {
		return fmt.Errorf("%w: scenarios = %d, want 24",
			ErrCorpusCoverage, len(c.Scenarios))
	}
	for _, category := range categories {
		file := string(category) + ".yaml"
		hash, ok := c.Manifest.Files[file]
		if !ok {
			return fmt.Errorf("%w: manifest is missing %s", ErrCorpusCoverage, file)
		}
		if len(hash) != sha256.Size*2 {
			return schemaErr(file, "", "files", fmt.Errorf("%w: hash length %d", ErrInvalidSchema, len(hash)))
		}
		if _, err := hex.DecodeString(hash); err != nil {
			return schemaErr(file, "", "files", fmt.Errorf("%w: hash is not hex", ErrInvalidSchema))
		}
	}
	counts := make(map[Category]int, len(categories))
	byCategory := make(map[Category][]Scenario)
	seenIDs := make(map[string]struct{}, len(c.Scenarios))
	seenBases := make(map[int]string, len(c.Scenarios))
	lastCategory := Category("")
	lastID := ""
	for _, scenario := range c.Scenarios {
		if !scenario.Category.Valid() {
			return schemaErr("corpus", scenario.ID, "category",
				fmt.Errorf("%w: %q", ErrUnknownCategory, scenario.Category))
		}
		if err := ValidateScenario(string(scenario.Category)+".yaml", scenario.Category, scenario); err != nil {
			return err
		}
		if _, duplicate := seenIDs[scenario.ID]; duplicate {
			return schemaErr(string(scenario.Category)+".yaml", scenario.ID, "id",
				fmt.Errorf("%w: duplicate %s", ErrDuplicateID, scenario.ID))
		}
		seenIDs[scenario.ID] = struct{}{}
		if previous, duplicate := seenBases[scenario.Base.Index]; duplicate {
			return schemaErr(string(scenario.Category)+".yaml", scenario.ID, "base.index",
				fmt.Errorf("%w: %d already bound by %s", ErrDuplicateBase, scenario.Base.Index, previous))
		}
		seenBases[scenario.Base.Index] = scenario.FullID()
		if scenario.Category < lastCategory ||
			(scenario.Category == lastCategory && scenario.FullID() <= lastID) {
			return schemaErr(string(scenario.Category)+".yaml", scenario.ID, "order",
				fmt.Errorf("%w: scenarios are not sorted by (category, id)", ErrInvalidSchema))
		}
		lastCategory, lastID = scenario.Category, scenario.FullID()
		counts[scenario.Category]++
		byCategory[scenario.Category] = append(byCategory[scenario.Category], scenario)
	}
	for _, category := range categories {
		if counts[category] != 3 {
			return fmt.Errorf("%w: category %s has %d scenarios, want 3",
				ErrCorpusCoverage, category, counts[category])
		}
		if err := validateScenarioSet(string(category)+".yaml", byCategory[category]); err != nil {
			return err
		}
	}
	if err := validateExtraIndexes()(c.Scenarios); err != nil {
		return err
	}

	sourceFiles := c.sourceFiles
	if sourceFiles != nil {
		hashes := make(map[string]string, len(sourceFiles))
		for name, data := range sourceFiles {
			sum := sha256.Sum256(data)
			hashes[name] = hex.EncodeToString(sum[:])
		}
		if !reflect.DeepEqual(hashes, c.Manifest.Files) {
			return fmt.Errorf("%w: manifest file hashes do not match loaded bytes",
				ErrInvalidSchema)
		}
	}
	rebuilt, err := buildManifest(c.Manifest.Files, c.Scenarios)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(rebuilt, c.Manifest) {
		return fmt.Errorf("%w: manifest does not match corpus scenarios/hash",
			ErrInvalidSchema)
	}
	return nil
}

// CategoryOrder returns the canonical category/file ordering used for
// Lookup helpers in tests and docs.
func CategoryOrder() []string {
	names := make([]string, 0, len(categories))
	for _, category := range categories {
		names = append(names, string(category))
	}
	sort.Strings(names)
	return names
}

// NormalizeCategory returns the Category for a trimmed name, or "" when it is
// unknown.
func NormalizeCategory(name string) Category {
	trimmed := Category(strings.TrimSpace(name))
	if trimmed.Valid() {
		return trimmed
	}
	return ""
}
