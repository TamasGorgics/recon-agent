package proposal

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"testing"

	"github.com/TamasGorgics/recon-agent/internal/agent/tools"
)

// TestAgentToolSchemasCannotChooseTier proves the agent-facing proposal tool
// schemas cannot choose their own tier, owner, status, pattern verification or
// policy decision. Every registered proposal schema is walked recursively:
// forbidden property names must not appear anywhere (including oneOf branches
// and array items), and every object schema must be closed with
// additionalProperties=false so an unexpected field is rejected before any
// handler runs.
func TestAgentToolSchemasCannotChooseTier(t *testing.T) {
	t.Parallel()

	registry := tools.NewRegistry()
	if err := RegisterDefinitions(registry); err != nil {
		t.Fatalf("RegisterDefinitions() error = %v", err)
	}

	wantNames := []string{
		"escalate",
		"mark_duplicate",
		"propose_adjustment",
		"propose_link",
		"propose_write_off",
		"request_info",
	}
	gotNames := registry.Names()
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("registered proposal tool names = %v, want exactly %v", gotNames, wantNames)
	}

	forbidden := map[string]bool{
		"tier":             true,
		"risk_tier":        true,
		"pattern_verified": true,
		"verification":     true,
		"policy_decision":  true,
		"status":           true,
		"owner":            true,
		"owner_kind":       true,
		"owner_id":         true,
		"decided_by":       true,
		"version":          true,
	}

	for _, name := range gotNames {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tool, ok := registry.Lookup(name)
			if !ok {
				t.Fatalf("Lookup(%q) not found", name)
			}
			var schema map[string]any
			if err := json.Unmarshal(tool.InputSchema(), &schema); err != nil {
				t.Fatalf("InputSchema() is not a JSON object: %v", err)
			}
			if len(schema) == 0 {
				t.Fatalf("InputSchema() is empty")
			}
			assertNoForbiddenTierFields(t, name, "$", schema, forbidden)
		})
	}
}

// assertNoForbiddenTierFields walks a JSON Schema node, failing on any
// forbidden property key and on any object schema that is not closed.
func assertNoForbiddenTierFields(t *testing.T, toolName, path string, node any, forbidden map[string]bool) {
	t.Helper()

	schema, ok := node.(map[string]any)
	if !ok {
		if _, isBool := node.(bool); !isBool {
			t.Errorf("%s: %s: schema node is %T, want object or boolean", toolName, path, node)
		}
		return
	}

	if rawProperties, ok := schema["properties"]; ok {
		properties, ok := rawProperties.(map[string]any)
		if !ok {
			t.Errorf("%s: %s.properties: got %T, want object", toolName, path, rawProperties)
		} else {
			keys := make([]string, 0, len(properties))
			for key := range properties {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				propertyPath := path + ".properties." + key
				if forbidden[key] {
					t.Errorf("%s: %s: forbidden property %q exposes server-owned state to the agent", toolName, propertyPath, key)
				}
				assertNoForbiddenTierFields(t, toolName, propertyPath, properties[key], forbidden)
			}
		}
	}

	if rawAdditional, ok := schema["additionalProperties"]; ok {
		if _, isBool := rawAdditional.(bool); !isBool {
			assertNoForbiddenTierFields(t, toolName, path+".additionalProperties", rawAdditional, forbidden)
		}
	}
	if objectSchema(schema) {
		additional, ok := schema["additionalProperties"].(bool)
		if !ok || additional {
			t.Errorf("%s: %s: object schema must set additionalProperties=false (got %v)", toolName, path, schema["additionalProperties"])
		}
	}

	for _, keyword := range []string{"oneOf", "anyOf", "allOf", "prefixItems"} {
		rawBranches, ok := schema[keyword]
		if !ok {
			continue
		}
		branches, ok := rawBranches.([]any)
		if !ok {
			t.Errorf("%s: %s.%s: got %T, want array", toolName, path, keyword, rawBranches)
			continue
		}
		for i, branch := range branches {
			assertNoForbiddenTierFields(t, toolName, fmt.Sprintf("%s.%s[%d]", path, keyword, i), branch, forbidden)
		}
	}

	if rawItems, ok := schema["items"]; ok {
		switch items := rawItems.(type) {
		case map[string]any:
			assertNoForbiddenTierFields(t, toolName, path+".items", items, forbidden)
		case []any:
			for i, item := range items {
				assertNoForbiddenTierFields(t, toolName, fmt.Sprintf("%s.items[%d]", path, i), item, forbidden)
			}
		default:
			t.Errorf("%s: %s.items: got %T, want object or array", toolName, path, rawItems)
		}
	}

	for _, keyword := range []string{"$defs", "definitions", "patternProperties", "dependentSchemas"} {
		rawDefs, ok := schema[keyword]
		if !ok {
			continue
		}
		defs, ok := rawDefs.(map[string]any)
		if !ok {
			t.Errorf("%s: %s.%s: got %T, want object", toolName, path, keyword, rawDefs)
			continue
		}
		keys := make([]string, 0, len(defs))
		for key := range defs {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			assertNoForbiddenTierFields(t, toolName, path+"."+keyword+"."+key, defs[key], forbidden)
		}
	}

	for _, keyword := range []string{"not", "if", "then", "else", "contains", "propertyNames", "additionalItems", "unevaluatedItems", "unevaluatedProperties"} {
		if subSchema, ok := schema[keyword]; ok {
			assertNoForbiddenTierFields(t, toolName, path+"."+keyword, subSchema, forbidden)
		}
	}
}

func objectSchema(schema map[string]any) bool {
	if _, ok := schema["properties"]; ok {
		return true
	}
	if _, ok := schema["required"]; ok {
		return true
	}
	switch value := schema["type"].(type) {
	case string:
		return value == "object"
	case []any:
		for _, item := range value {
			if text, ok := item.(string); ok && text == "object" {
				return true
			}
		}
	}
	return false
}
