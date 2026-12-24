// covers: FIN-60, FIN-61, FIN-62

package ci

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	ciWorkflowRelPath     = ".github/workflows/ci.yml"
	gitleaksConfigRelPath = ".gitleaks.toml"

	gitleaksActionUses = "gitleaks/gitleaks-action@v3"
	gitleaksConfigPath = ".gitleaks.toml"
)

// TestCIGitleaksContract locks the M6-06 FIN-62 CI secret-scan contract:
// the real ci.yml keeps its existing jobs/triggers/permissions and adds a
// least-privilege secret-scan job, and .gitleaks.toml extends the default
// gitleaks rules with only path-scoped synthetic fixture allowlist entries.
// Every positive rule is paired with an in-memory negative mutation of the
// real repository file; there is no synthetic fallback fixture.
func TestCIGitleaksContract(t *testing.T) {
	root := ciRepoRoot(t)
	ciRaw := readRepoText(t, root, ciWorkflowRelPath)
	configRaw := readRepoText(t, root, gitleaksConfigRelPath)

	t.Run("CIWorkflow", func(t *testing.T) {
		for _, err := range checkCIWorkflow(ciRaw) {
			t.Error(err)
		}
	})

	t.Run("GitleaksConfig", func(t *testing.T) {
		for _, err := range checkGitleaksConfig(configRaw) {
			t.Error(err)
		}
	})

	t.Run("NegativeFixtures", func(t *testing.T) {
		t.Run("CIWorkflow", func(t *testing.T) {
			runNegativeFixtures(t, ciRaw, checkCIWorkflow, ciNegativeFixtures())
		})
		t.Run("GitleaksConfig", func(t *testing.T) {
			runNegativeFixtures(t, configRaw, checkGitleaksConfig, gitleaksNegativeFixtures())
		})
	})
}

func ciRepoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repo root %s does not contain go.mod: %v", root, err)
	}
	return root
}

func readRepoText(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

type negativeFixture struct {
	name     string
	wantRule string
	mutate   func(t *testing.T, raw string) string
}

func runNegativeFixtures(t *testing.T, base string, check func(string) []string, cases []negativeFixture) {
	t.Helper()
	if errs := check(base); len(errs) != 0 {
		t.Fatalf("real fixture base must satisfy the contract before mutation; got:\n%s", strings.Join(errs, "\n"))
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mutated := tc.mutate(t, base)
			if mutated == base {
				t.Fatal("mutation left the fixture unchanged")
			}
			errs := check(mutated)
			if !hasRuleError(errs, tc.wantRule) {
				t.Fatalf("check did not report rule %s; errors:\n%s", tc.wantRule, strings.Join(errs, "\n"))
			}
		})
	}
}

func replaceOnce(t *testing.T, s, old, replacement string) string {
	t.Helper()
	if !strings.Contains(s, old) {
		t.Fatalf("fixture base does not contain %q", old)
	}
	return strings.Replace(s, old, replacement, 1)
}

func ruleError(errs *[]string, rule, format string, args ...any) {
	*errs = append(*errs, rule+": "+fmt.Sprintf(format, args...))
}

func hasRuleError(errs []string, rule string) bool {
	prefix := rule + ": "
	for _, err := range errs {
		if strings.HasPrefix(err, prefix) {
			return true
		}
	}
	return false
}

// --- CI workflow contract ---

func checkCIWorkflow(raw string) []string {
	var errs []string

	// Raw-text guards run even when YAML parsing fails.
	if containsRawSecretShape(raw) {
		ruleError(&errs, "ci.raw-secret", "workflow must not contain secret-shaped values")
	}
	if strings.Contains(raw, "pull_request_target") {
		ruleError(&errs, "ci.pull-request-target", "workflow must never use pull_request_target")
	}
	if strings.Contains(raw, "GITLEAKS_LICENSE") {
		ruleError(&errs, "ci.secret-scan.env.license", "GITLEAKS_LICENSE must not be referenced (personal-account repo; org license is a documented follow-up)")
	}
	secretRefs := strings.Count(raw, "secrets.")
	if secretRefs != 1 || !strings.Contains(raw, "${{ secrets.GITHUB_TOKEN }}") {
		ruleError(&errs, "ci.secret-scope", "workflow must reference secrets.* exactly once, as ${{ secrets.GITHUB_TOKEN }} (got %d secrets.* references)", secretRefs)
	}

	doc, err := parseYAMLObject(raw)
	if err != nil {
		ruleError(&errs, "ci.yaml", "parse YAML: %v", err)
		return errs
	}

	if name, _ := stringField(doc, "name"); name != "ci" {
		ruleError(&errs, "ci.name", "workflow name = %q, want ci", name)
	}

	keys, ok := onKeys(doc)
	if !ok || !sameStringSet(keys, "push", "pull_request") {
		ruleError(&errs, "ci.on", "triggers must be exactly {push, pull_request}, got %v", keys)
	}
	triggers := onMap(doc)
	if push, ok := triggers["push"].(map[string]any); !ok {
		ruleError(&errs, "ci.on", "on.push must be a mapping with branches [main]")
	} else {
		gotBranches := stringList(push["branches"])
		if !sameStringSet(gotBranches, "main") {
			ruleError(&errs, "ci.on", "on.push.branches = %v, want [main]", gotBranches)
		}
	}

	checkExactPermissions(&errs, "ci.permissions", doc)

	if conc, ok := objectField(doc, "concurrency"); !ok {
		ruleError(&errs, "ci.concurrency", "top-level concurrency must be a mapping")
	} else {
		group, _ := stringField(conc, "group")
		cancel, isBool := conc["cancel-in-progress"].(bool)
		if group != "ci-${{ github.ref }}" || !isBool || !cancel {
			ruleError(&errs, "ci.concurrency", "concurrency group = %q cancel-in-progress = %v, want ci-${{ github.ref }} and true", group, conc["cancel-in-progress"])
		}
	}

	jobs, ok := objectField(doc, "jobs")
	if !ok {
		ruleError(&errs, "ci.jobs", "workflow must define a jobs mapping")
		return errs
	}
	for _, jobName := range []string{"lint", "unit", "integration", "future-gates"} {
		if _, ok := jobs[jobName].(map[string]any); !ok {
			ruleError(&errs, "ci.jobs.existing", "existing job %q must be preserved", jobName)
		}
	}

	// Cross-job checks: no write permissions on any job, and the gitleaks
	// action may appear only in the secret-scan job.
	for _, jobName := range sortedKeys(jobs) {
		job, ok := jobs[jobName].(map[string]any)
		if !ok {
			continue
		}
		if perms, has := job["permissions"]; has && jobName != "secret-scan" && permissionsContainWrite(perms) {
			ruleError(&errs, "ci.jobs.permissions", "job %q permissions must not grant write access: %v", jobName, perms)
		}
		for _, step := range jobSteps(job) {
			uses := stepUses(step)
			if strings.HasPrefix(uses, "gitleaks/gitleaks-action") && jobName != "secret-scan" {
				ruleError(&errs, "ci.secret-scan.action", "gitleaks action must only appear in the secret-scan job (found in %q)", jobName)
			}
		}
	}

	jobVal, ok := jobs["secret-scan"]
	secretScan, isMap := jobVal.(map[string]any)
	if !ok || !isMap {
		ruleError(&errs, "ci.secret-scan.job", "ci.yml must define a secret-scan job")
		return errs
	}

	if ifVal, present := secretScan["if"]; present && yamlConditionFalse(ifVal) {
		ruleError(&errs, "ci.secret-scan.disabled", "secret-scan job must not be disabled (if = %v)", ifVal)
	}

	if runsOn, ok := secretScan["runs-on"].(string); !ok || runsOn != "ubuntu-latest" {
		ruleError(&errs, "ci.secret-scan.runs-on", "secret-scan runs-on = %v, want ubuntu-latest", secretScan["runs-on"])
	}

	checkExactPermissionsValue(&errs, "ci.secret-scan.permissions", secretScan["permissions"])

	steps := jobSteps(secretScan)
	if len(steps) == 0 {
		ruleError(&errs, "ci.secret-scan.steps", "secret-scan job must define steps")
	}

	var checkouts []map[string]any
	for _, step := range steps {
		if strings.HasPrefix(stepUses(step), "actions/checkout") {
			checkouts = append(checkouts, step)
		}
	}
	if len(checkouts) != 1 {
		ruleError(&errs, "ci.secret-scan.checkout", "expected exactly one actions/checkout step, got %d", len(checkouts))
	} else {
		checkout := checkouts[0]
		if uses := stepUses(checkout); uses != "actions/checkout@v6" {
			ruleError(&errs, "ci.secret-scan.checkout", "checkout action = %q, want actions/checkout@v6", uses)
		}
		if fetchDepth, ok := stepWith(checkout)["fetch-depth"]; !ok || !isZeroYAMLInt(fetchDepth) {
			ruleError(&errs, "ci.secret-scan.checkout", "checkout fetch-depth = %v, want 0 for full git history", stepWith(checkout)["fetch-depth"])
		}
	}

	var gitleaksSteps []map[string]any
	for _, step := range steps {
		if strings.HasPrefix(stepUses(step), "gitleaks/gitleaks-action") {
			gitleaksSteps = append(gitleaksSteps, step)
		}
	}
	if len(gitleaksSteps) != 1 {
		ruleError(&errs, "ci.secret-scan.action", "expected exactly one gitleaks/gitleaks-action step, got %d", len(gitleaksSteps))
		return errs
	}
	gitleaksStep := gitleaksSteps[0]
	if uses := stepUses(gitleaksStep); uses != gitleaksActionUses {
		ruleError(&errs, "ci.secret-scan.action", "gitleaks action uses = %q, want exactly %s", uses, gitleaksActionUses)
	}

	envMap, envOK := gitleaksStep["env"].(map[string]any)
	if !envOK {
		ruleError(&errs, "ci.secret-scan.env.keys", "gitleaks step must define an env mapping")
	}

	allowedEnv := map[string]bool{
		"GITHUB_TOKEN":                    true,
		"GITLEAKS_CONFIG":                 true,
		"GITLEAKS_ENABLE_COMMENTS":        true,
		"GITLEAKS_ENABLE_UPLOAD_ARTIFACT": true,
	}
	requiredEnv := []string{
		"GITHUB_TOKEN",
		"GITLEAKS_CONFIG",
		"GITLEAKS_ENABLE_COMMENTS",
		"GITLEAKS_ENABLE_UPLOAD_ARTIFACT",
	}
	if envMap != nil {
		for _, key := range sortedKeys(envMap) {
			if !allowedEnv[key] {
				if key == "GITLEAKS_LICENSE" {
					ruleError(&errs, "ci.secret-scan.env.license", "GITLEAKS_LICENSE must not be set")
				} else {
					ruleError(&errs, "ci.secret-scan.env.keys", "unexpected gitleaks env key %q", key)
				}
			}
		}
		for _, key := range requiredEnv {
			if _, present := envMap[key]; !present {
				ruleError(&errs, "ci.secret-scan.env.keys", "missing required gitleaks env key %q", key)
			}
		}
	}

	envString := func(key string) (string, bool) {
		if envMap == nil {
			return "", false
		}
		s, ok := envMap[key].(string)
		return s, ok
	}

	if got, ok := envString("GITHUB_TOKEN"); !ok || got != "${{ secrets.GITHUB_TOKEN }}" {
		ruleError(&errs, "ci.secret-scan.env.token", "GITHUB_TOKEN = %v, want exactly ${{ secrets.GITHUB_TOKEN }}", envMap["GITHUB_TOKEN"])
	}
	if got, ok := envString("GITLEAKS_CONFIG"); !ok || got != gitleaksConfigPath {
		ruleError(&errs, "ci.secret-scan.env.config", "GITLEAKS_CONFIG = %v, want exactly %s", envMap["GITLEAKS_CONFIG"], gitleaksConfigPath)
	}
	if got, ok := envString("GITLEAKS_ENABLE_COMMENTS"); !ok || got != "false" {
		ruleError(&errs, "ci.secret-scan.env.comments", "GITLEAKS_ENABLE_COMMENTS = %v, want string \"false\"", envMap["GITLEAKS_ENABLE_COMMENTS"])
	}
	if got, ok := envString("GITLEAKS_ENABLE_UPLOAD_ARTIFACT"); !ok || got != "false" {
		ruleError(&errs, "ci.secret-scan.env.upload", "GITLEAKS_ENABLE_UPLOAD_ARTIFACT = %v, want string \"false\"", envMap["GITLEAKS_ENABLE_UPLOAD_ARTIFACT"])
	}

	return errs
}

func checkExactPermissions(errs *[]string, rule string, doc map[string]any) {
	checkExactPermissionsValue(errs, rule, doc["permissions"])
}

func checkExactPermissionsValue(errs *[]string, rule string, v any) {
	m, isMap := v.(map[string]any)
	if !isMap || len(m) != 1 {
		ruleError(errs, rule, "permissions must be exactly {contents: read}, got %v", v)
		return
	}
	contents, ok := m["contents"].(string)
	if !ok || contents != "read" {
		ruleError(errs, rule, "permissions must be exactly {contents: read}, got %v", v)
	}
}

func permissionsContainWrite(v any) bool {
	switch x := v.(type) {
	case string:
		return strings.Contains(strings.ToLower(x), "write")
	case map[string]any:
		for _, val := range x {
			s, ok := val.(string)
			if !ok {
				return true
			}
			if strings.Contains(strings.ToLower(s), "write") {
				return true
			}
		}
		return false
	default:
		return true
	}
}

func yamlConditionFalse(v any) bool {
	switch x := v.(type) {
	case bool:
		return !x
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		s = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "${{"), "}}"))
		return s == "false"
	default:
		return false
	}
}

func isZeroYAMLInt(v any) bool {
	switch x := v.(type) {
	case int:
		return x == 0
	case int64:
		return x == 0
	case uint64:
		return x == 0
	case string:
		return strings.TrimSpace(x) == "0"
	default:
		return false
	}
}

// --- CI workflow negative fixtures (in-memory mutations of the real ci.yml) ---

func ciNegativeFixtures() []negativeFixture {
	fakeToken := "gh" + "p_" + "negativesecret0123456789"
	jobHeader := "  secret-scan:\n    runs-on: ubuntu-latest\n    permissions:\n      contents: read\n"
	checkoutBlock := "      - uses: actions/checkout@v6\n        with:\n          fetch-depth: 0\n"
	topPermissionsBlock := "permissions:\n  contents: read\n\nconcurrency:"
	return []negativeFixture{
		{
			name:     "missing secret-scan job",
			wantRule: "ci.secret-scan.job",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  secret-scan:\n", "  secret-scan-disabled:\n")
			},
		},
		{
			name:     "disabled secret-scan job",
			wantRule: "ci.secret-scan.disabled",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  secret-scan:\n    runs-on: ubuntu-latest", "  secret-scan:\n    if: ${{ false }}\n    runs-on: ubuntu-latest")
			},
		},
		{
			name:     "missing existing job",
			wantRule: "ci.jobs.existing",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  unit:\n    runs-on: ubuntu-latest", "  unit-renamed:\n    runs-on: ubuntu-latest")
			},
		},
		{
			name:     "gitleaks action v2",
			wantRule: "ci.secret-scan.action",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, gitleaksActionUses, "gitleaks/gitleaks-action@v2")
			},
		},
		{
			name:     "missing fetch-depth",
			wantRule: "ci.secret-scan.checkout",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, checkoutBlock, "      - uses: actions/checkout@v6\n")
			},
		},
		{
			name:     "checkout action v4",
			wantRule: "ci.secret-scan.checkout",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "actions/checkout@v6", "actions/checkout@v4")
			},
		},
		{
			name:     "PR comments enabled",
			wantRule: "ci.secret-scan.env.comments",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "GITLEAKS_ENABLE_COMMENTS: \"false\"", "GITLEAKS_ENABLE_COMMENTS: \"true\"")
			},
		},
		{
			name:     "artifact upload enabled",
			wantRule: "ci.secret-scan.env.upload",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "GITLEAKS_ENABLE_UPLOAD_ARTIFACT: \"false\"", "GITLEAKS_ENABLE_UPLOAD_ARTIFACT: \"true\"")
			},
		},
		{
			name:     "job extra write permission",
			wantRule: "ci.secret-scan.permissions",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, jobHeader, jobHeader+"      pull-requests: write\n")
			},
		},
		{
			name:     "top-level write permission",
			wantRule: "ci.permissions",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, topPermissionsBlock, "permissions:\n  contents: read\n  pull-requests: write\n\nconcurrency:")
			},
		},
		{
			name:     "missing secret-scan job permissions",
			wantRule: "ci.secret-scan.permissions",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, jobHeader, "  secret-scan:\n    runs-on: ubuntu-latest\n")
			},
		},
		{
			name:     "missing GITLEAKS_CONFIG",
			wantRule: "ci.secret-scan.env.config",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "          GITLEAKS_CONFIG: .gitleaks.toml\n", "")
			},
		},
		{
			name:     "wrong GITLEAKS_CONFIG",
			wantRule: "ci.secret-scan.env.config",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "GITLEAKS_CONFIG: .gitleaks.toml", "GITLEAKS_CONFIG: gitleaks.toml")
			},
		},
		{
			name:     "hardcoded GITHUB_TOKEN",
			wantRule: "ci.secret-scan.env.token",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}", "GITHUB_TOKEN: "+fakeToken)
			},
		},
		{
			name:     "GITLEAKS_LICENSE set",
			wantRule: "ci.secret-scan.env.license",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "          GITLEAKS_CONFIG: .gitleaks.toml\n", "          GITLEAKS_CONFIG: .gitleaks.toml\n          GITLEAKS_LICENSE: ${{ secrets.GITLEAKS_LICENSE }}\n")
			},
		},
		{
			name:     "pull_request_target trigger",
			wantRule: "ci.pull-request-target",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "on:\n  push:", "on:\n  pull_request_target:\n  push:")
			},
		},
		{
			name:     "pull_request trigger removed",
			wantRule: "ci.on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  pull_request:\n", "")
			},
		},
		{
			name:     "secret-scan runs-on wrong",
			wantRule: "ci.secret-scan.runs-on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  secret-scan:\n    runs-on: ubuntu-latest", "  secret-scan:\n    runs-on: macos-latest")
			},
		},
	}
}

// --- .gitleaks.toml static contract ---

// Synthetic fixture paths permitted in the allowlist. Every entry must match at
// least one of these and must never match a production sentinel path.
var syntheticFixturePaths = []string{
	"tools/panscan/testdata/seeded.log",
	"tools/panscan/testdata/README.md",
	"eval/cassettes/opencode/deepseek-v4.1-flash/v1/abc.json",
	"eval/cassette-evidence/m3-08/A-v1/opencode/deepseek-v4.1-flash/v1/abc.json",
	"eval/baselines/m3-09-test/cassettes/opencode/deepseek-v4.1-flash/v1/abc.json",
	"eval/baselines/m6-02-injection/cassettes/opencode/deepseek-v4.1-flash/v1/abc.json",
	"eval/fixtures/m2/data.go",
	"eval/report/appendix_test.go",
	"eval/runner/injection_baseline_test.go",
	"eval/runner/transcript_test.go",
	"internal/agent/proposal/key_test.go",
	"internal/api/auth_lookup_test.go",
	"internal/casefile/testdata/casefile/full_case.json",
	"internal/demo/ops.go",
	"internal/llm/redact_test.go",
	"internal/redact/redact_test.go",
	"internal/replay/testdata/recording_v1.json",
}

// Production and real-secret-location sentinel paths the allowlist must never
// match, including this contract test itself.
var productionSentinelPaths = []string{
	".env",
	".github/workflows/ci.yml",
	"cmd/recon/main.go",
	"docs/spec.md",
	"eval/report/report.go",
	"eval/runner/runner.go",
	"go.mod",
	"internal/api/models.go",
	"internal/ci/workflow_contract_test.go",
	"internal/config/config.go",
	"internal/demo/demo.go",
	"internal/llm/redact.go",
	"internal/redact/redact.go",
	"internal/retention/retention.go",
	"migrations/20261222120000_m6_06_retention_grants.sql",
	"scripts/release.sh",
	"tools/panscan/main.go",
}

var disabledRulesPattern = regexp.MustCompile(`(?m)^\s*disabledRules\s*=`)

func checkGitleaksConfig(raw string) []string {
	var errs []string

	if containsRawSecretShape(raw) {
		ruleError(&errs, "gitleaks.raw-secret", "config must not contain secret-shaped values")
	}
	if disabledRulesPattern.MatchString(raw) {
		ruleError(&errs, "gitleaks.rules.disabled", "default rules must not be disabled (disabledRules is forbidden)")
	}

	doc, err := parseGitleaksTOML(raw)
	if err != nil {
		ruleError(&errs, "gitleaks.toml", "parse TOML: %v", err)
		return errs
	}

	for _, name := range doc.unknownSections {
		if name == "rules" || strings.HasPrefix(name, "rules.") {
			ruleError(&errs, "gitleaks.rules", "custom [%s] section is forbidden; extend the default rules only", name)
		} else {
			ruleError(&errs, "gitleaks.toml", "unknown TOML section [%s]", name)
		}
	}
	for _, name := range doc.arraySections {
		if name == "rules" || strings.HasPrefix(name, "rules.") {
			ruleError(&errs, "gitleaks.rules", "custom [[%s]] section is forbidden; extend the default rules only", name)
		} else {
			ruleError(&errs, "gitleaks.toml", "unknown TOML array section [[%s]]", name)
		}
	}

	for _, key := range sortedTOMLKeys(doc.top) {
		if key != "title" && key != "description" {
			ruleError(&errs, "gitleaks.top-level", "unknown top-level key %q", key)
		}
	}
	if v, ok := doc.top["title"]; ok && (v.kind != "string" || strings.TrimSpace(v.str) == "") {
		ruleError(&errs, "gitleaks.top-level", "title must be a non-empty string")
	}
	if v, ok := doc.top["description"]; !ok || v.kind != "string" || strings.TrimSpace(v.str) == "" {
		ruleError(&errs, "gitleaks.description", "top-level description must be a non-empty string")
	}

	extend, ok := doc.sections["extend"]
	if !ok {
		ruleError(&errs, "gitleaks.extend", "missing [extend] section")
	} else {
		useDefault, hasUseDefault := extend["useDefault"]
		if !hasUseDefault || useDefault.kind != "bool" || !useDefault.flag {
			ruleError(&errs, "gitleaks.extend", "[extend] useDefault must be true")
		}
		for _, key := range sortedTOMLKeys(extend) {
			if key == "useDefault" {
				continue
			}
			if key == "disabledRules" {
				ruleError(&errs, "gitleaks.rules.disabled", "default rules must not be disabled (extend.disabledRules is forbidden)")
			} else {
				ruleError(&errs, "gitleaks.extend", "unsupported [extend] key %q (only useDefault = true is allowed)", key)
			}
		}
	}

	allow, ok := doc.sections["allowlist"]
	if !ok {
		ruleError(&errs, "gitleaks.allowlist", "missing [allowlist] section")
		return errs
	}
	if v, has := allow["description"]; !has || v.kind != "string" || strings.TrimSpace(v.str) == "" {
		ruleError(&errs, "gitleaks.allowlist.description", "[allowlist] description must be a non-empty string")
	}
	for _, key := range sortedTOMLKeys(allow) {
		if key != "description" && key != "paths" {
			ruleError(&errs, "gitleaks.allowlist.extra", "unsupported [allowlist] key %q; only path-scoped allowlisting is allowed (no global regexes/stopwords/commits)", key)
		}
	}
	pathsVal, hasPaths := allow["paths"]
	if !hasPaths || pathsVal.kind != "array" || len(pathsVal.array) == 0 {
		ruleError(&errs, "gitleaks.allowlist.paths", "[allowlist] paths must be a non-empty array of quoted regex strings")
		return errs
	}
	checkAllowlistPaths(&errs, pathsVal.array)
	return errs
}

func checkAllowlistPaths(errs *[]string, paths []string) {
	coveredPanscanFixtures := false
	for _, entry := range paths {
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" {
			ruleError(errs, "gitleaks.allowlist.paths", "allowlist path entry must be a non-empty quoted regex")
			continue
		}
		if isUniversalAllowlistPath(trimmed) {
			ruleError(errs, "gitleaks.allowlist.universal", "allowlist path %q is universal/broad", trimmed)
			ruleError(errs, "gitleaks.allowlist.paths.scope", "allowlist path %q is not scoped to a synthetic fixture path", trimmed)
			continue
		}
		re, err := regexp.Compile(trimmed)
		if err != nil {
			ruleError(errs, "gitleaks.allowlist.paths", "allowlist path %q is not a valid regex: %v", trimmed, err)
			continue
		}
		matchesProduction := false
		for _, sentinel := range productionSentinelPaths {
			if re.MatchString(sentinel) {
				matchesProduction = true
				break
			}
		}
		matchesAllProduction := true
		for _, sentinel := range productionSentinelPaths {
			if !re.MatchString(sentinel) {
				matchesAllProduction = false
				break
			}
		}
		if matchesAllProduction {
			ruleError(errs, "gitleaks.allowlist.universal", "allowlist path %q matches every production sentinel path", trimmed)
		}
		if matchesProduction {
			ruleError(errs, "gitleaks.allowlist.paths.scope", "allowlist path %q matches a production or non-fixture path", trimmed)
			continue
		}
		if !strings.HasPrefix(trimmed, "^") {
			ruleError(errs, "gitleaks.allowlist.paths.scope", "allowlist path %q must be anchored with ^ to a synthetic fixture path", trimmed)
			continue
		}
		if !strings.HasSuffix(trimmed, "/") && !strings.HasSuffix(trimmed, "$") {
			ruleError(errs, "gitleaks.allowlist.paths.scope", "allowlist path %q must end with / (fixture dir) or $ (exact fixture file)", trimmed)
			continue
		}
		matchedSynthetic := false
		for _, fixturePath := range syntheticFixturePaths {
			if re.MatchString(fixturePath) {
				matchedSynthetic = true
				break
			}
		}
		if !matchedSynthetic {
			ruleError(errs, "gitleaks.allowlist.paths.scope", "allowlist path %q does not match any known synthetic fixture path", trimmed)
			continue
		}
		if re.MatchString("tools/panscan/testdata/seeded.log") {
			coveredPanscanFixtures = true
		}
	}
	if !coveredPanscanFixtures {
		ruleError(errs, "gitleaks.allowlist.coverage", "allowlist must cover the synthetic tools/panscan/testdata fixtures")
	}
}

func isUniversalAllowlistPath(entry string) bool {
	switch strings.TrimSpace(entry) {
	case ".*", "^.*", "^.*$", ".+", "^.+", "^.+$", "/", "^/", "^", ".*?", "^.*?$", "^.*/.*$", "^[^/]*$", "(?s).*":
		return true
	default:
		return false
	}
}

// --- minimal TOML subset parser (stdlib only; enough for .gitleaks.toml) ---

type tomlDoc struct {
	top             map[string]tomlValue
	sections        map[string]map[string]tomlValue
	unknownSections []string
	arraySections   []string
}

type tomlValue struct {
	kind  string // "string", "bool", "array"
	str   string
	flag  bool
	array []string
}

var tomlKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func parseGitleaksTOML(raw string) (tomlDoc, error) {
	doc := tomlDoc{
		top:      map[string]tomlValue{},
		sections: map[string]map[string]tomlValue{},
	}
	lines := strings.Split(raw, "\n")
	current := ""
	ensureSection := func(name string) map[string]tomlValue {
		if name == "" {
			return doc.top
		}
		m, ok := doc.sections[name]
		if !ok {
			m = map[string]tomlValue{}
			doc.sections[name] = m
		}
		return m
	}

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(stripTOMLComment(lines[i]))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if strings.HasPrefix(line, "[[") {
				if !strings.HasSuffix(line, "]]") {
					return doc, fmt.Errorf("line %d: malformed array-of-tables header", i+1)
				}
				name := strings.TrimSpace(line[2 : len(line)-2])
				if name == "" {
					return doc, fmt.Errorf("line %d: empty array-of-tables header", i+1)
				}
				doc.arraySections = append(doc.arraySections, name)
				current = name
				ensureSection(name)
				continue
			}
			if !strings.HasSuffix(line, "]") {
				return doc, fmt.Errorf("line %d: malformed section header", i+1)
			}
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return doc, fmt.Errorf("line %d: empty section header", i+1)
			}
			if name == "extend" || name == "allowlist" {
				if _, exists := doc.sections[name]; exists {
					return doc, fmt.Errorf("line %d: duplicate section [%s]", i+1, name)
				}
				doc.sections[name] = map[string]tomlValue{}
			} else {
				doc.unknownSections = append(doc.unknownSections, name)
				if _, exists := doc.sections[name]; !exists {
					doc.sections[name] = map[string]tomlValue{}
				}
			}
			current = name
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return doc, fmt.Errorf("line %d: expected key = value", i+1)
		}
		key := strings.TrimSpace(line[:eq])
		if !tomlKeyPattern.MatchString(key) {
			return doc, fmt.Errorf("line %d: invalid key %q", i+1, key)
		}
		valText := strings.TrimSpace(line[eq+1:])
		if valText == "" {
			return doc, fmt.Errorf("line %d: missing value for %s", i+1, key)
		}
		var val tomlValue
		if strings.HasPrefix(valText, "[") {
			accum := valText
			for !tomlBracketsBalanced(accum) {
				i++
				if i >= len(lines) {
					return doc, fmt.Errorf("line %d: unterminated array for %s", i, key)
				}
				next := strings.TrimSpace(stripTOMLComment(lines[i]))
				if next == "" {
					continue
				}
				accum += " " + next
			}
			arr, err := parseTOMLStringArray(accum)
			if err != nil {
				return doc, fmt.Errorf("line %d: %w", i+1, err)
			}
			val = tomlValue{kind: "array", array: arr}
		} else {
			scalar, err := parseTOMLScalar(valText)
			if err != nil {
				return doc, fmt.Errorf("line %d: %w", i+1, err)
			}
			val = scalar
		}
		target := ensureSection(current)
		if _, dup := target[key]; dup {
			return doc, fmt.Errorf("line %d: duplicate key %s", i+1, key)
		}
		target[key] = val
	}
	return doc, nil
}

func stripTOMLComment(line string) string {
	var quote byte
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if quote == '"' && escaped {
				escaped = false
				continue
			}
			if quote == '"' && c == '\\' {
				escaped = true
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '#':
			return line[:i]
		}
	}
	return line
}

func tomlBracketsBalanced(s string) bool {
	depth := 0
	var quote byte
	escaped := false
	sawOpen := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if quote == '"' && escaped {
				escaped = false
				continue
			}
			if quote == '"' && c == '\\' {
				escaped = true
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '[':
			depth++
			sawOpen = true
		case ']':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return sawOpen && depth == 0 && quote == 0
}

func parseTOMLStringArray(text string) ([]string, error) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "[") || !strings.HasSuffix(text, "]") {
		return nil, fmt.Errorf("expected TOML array")
	}
	body := text[1 : len(text)-1]
	var out []string
	for i := 0; i < len(body); {
		c := body[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',' {
			i++
			continue
		}
		if c != '"' && c != '\'' {
			return nil, fmt.Errorf("array entries must be quoted strings (unexpected %q)", string(c))
		}
		var (
			s    string
			next int
			err  error
		)
		if c == '"' {
			s, next, err = parseTOMLBasicString(body, i)
		} else {
			s, next, err = parseTOMLLiteralString(body, i)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, s)
		i = next
		for i < len(body) && (body[i] == ' ' || body[i] == '\t' || body[i] == '\n' || body[i] == '\r') {
			i++
		}
		if i < len(body) && body[i] != ',' {
			return nil, fmt.Errorf("expected comma or end of array after %q", s)
		}
	}
	return out, nil
}

func parseTOMLScalar(text string) (tomlValue, error) {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "\"") {
		s, next, err := parseTOMLBasicString(text, 0)
		if err != nil {
			return tomlValue{}, err
		}
		if next != len(text) {
			return tomlValue{}, fmt.Errorf("unexpected trailing text after string value")
		}
		return tomlValue{kind: "string", str: s}, nil
	}
	if strings.HasPrefix(text, "'") {
		s, next, err := parseTOMLLiteralString(text, 0)
		if err != nil {
			return tomlValue{}, err
		}
		if next != len(text) {
			return tomlValue{}, fmt.Errorf("unexpected trailing text after string value")
		}
		return tomlValue{kind: "string", str: s}, nil
	}
	switch text {
	case "true":
		return tomlValue{kind: "bool", flag: true}, nil
	case "false":
		return tomlValue{kind: "bool", flag: false}, nil
	default:
		return tomlValue{}, fmt.Errorf("unsupported TOML value %q", text)
	}
}

func parseTOMLBasicString(s string, start int) (string, int, error) {
	if start >= len(s) || s[start] != '"' {
		return "", start, fmt.Errorf("expected quoted string")
	}
	var b strings.Builder
	for i := start + 1; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			return b.String(), i + 1, nil
		case '\\':
			i++
			if i >= len(s) {
				return "", start, fmt.Errorf("unterminated escape in string")
			}
			switch s[i] {
			case '"':
				b.WriteByte('"')
			case '\\':
				b.WriteByte('\\')
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			default:
				return "", start, fmt.Errorf("unsupported escape \\%c in string", s[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", start, fmt.Errorf("unterminated string")
}

func parseTOMLLiteralString(s string, start int) (string, int, error) {
	if start >= len(s) || s[start] != '\'' {
		return "", start, fmt.Errorf("expected literal string")
	}
	end := strings.IndexByte(s[start+1:], '\'')
	if end < 0 {
		return "", start, fmt.Errorf("unterminated literal string")
	}
	return s[start+1 : start+1+end], start + 1 + end + 1, nil
}

func sortedTOMLKeys(m map[string]tomlValue) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// --- .gitleaks.toml negative fixtures (in-memory mutations of the real file) ---

func gitleaksNegativeFixtures() []negativeFixture {
	fakeOCKey := "oc" + "_sk_" + "negativesecret0123456789"
	return []negativeFixture{
		{
			name:     "missing useDefault",
			wantRule: "gitleaks.extend",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "useDefault = true", "# useDefault = true")
			},
		},
		{
			name:     "useDefault false",
			wantRule: "gitleaks.extend",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "useDefault = true", "useDefault = false")
			},
		},
		{
			name:     "missing extend section",
			wantRule: "gitleaks.extend",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "[extend]\nuseDefault = true\n", "")
			},
		},
		{
			name:     "disabled default rule",
			wantRule: "gitleaks.rules.disabled",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "useDefault = true", "useDefault = true\ndisabledRules = [\"generic-api-key\"]")
			},
		},
		{
			name:     "custom rules section",
			wantRule: "gitleaks.rules",
			mutate: func(t *testing.T, raw string) string {
				return raw + "\n[[rules]]\nid = \"generic-api-key\"\n"
			},
		},
		{
			name:     "missing allowlist section",
			wantRule: "gitleaks.allowlist",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "[allowlist]", "[allowlist-disabled]")
			},
		},
		{
			name:     "universal allowlist path",
			wantRule: "gitleaks.allowlist.universal",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  \"^tools/panscan/testdata/\",", "  \".*\",")
			},
		},
		{
			name:     "broad production allowlist path",
			wantRule: "gitleaks.allowlist.paths.scope",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  \"^tools/panscan/testdata/\",", "  \"^internal/.*\",")
			},
		},
		{
			name:     "unanchored allowlist path",
			wantRule: "gitleaks.allowlist.paths.scope",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  \"^tools/panscan/testdata/\",", "  \"tools/panscan/testdata/\",")
			},
		},
		{
			name:     "allowlist regexes",
			wantRule: "gitleaks.allowlist.extra",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "paths = [\n", "regexes = [\"abcdef123456\"]\npaths = [\n")
			},
		},
		{
			name:     "missing top-level description",
			wantRule: "gitleaks.description",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "description = \"Default gitleaks v8 rules with a path-scoped allowlist for synthetic fixtures only.\"\n", "")
			},
		},
		{
			name:     "missing allowlist description",
			wantRule: "gitleaks.allowlist.description",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "description = \"Synthetic-only fixtures, cassettes, and demo seeds: deliberately fake credentials/PANs or hash/idempotency-key false positives. Path regexes are anchored and limited to the listed fixture paths; no secret patterns are allowlisted.\"\n", "")
			},
		},
		{
			name:     "secret-shaped string in config",
			wantRule: "gitleaks.raw-secret",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "title = \"recon-agent gitleaks config\"", "title = \"recon-agent gitleaks config "+fakeOCKey+"\"")
			},
		},
	}
}

// --- raw secret-shape detection (constructed to avoid literal tokens in source) ---

var rawSecretShapePatterns = []*regexp.Regexp{
	regexp.MustCompile(`\b(?:` + "oc" + `_sk_|` + "gh" + `p_|` + "gh" + `o_|` + "gh" + `u_|` + "gh" + `s_|` + "github" + `_pat_|` + "sk" + `_live_|` + "sk" + `_test_|` + "xo" + `xb-|` + "xo" + `xp-|AKIA|ASIA)[A-Za-z0-9_\-]{6,}`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
}

func containsRawSecretShape(raw string) bool {
	for _, p := range rawSecretShapePatterns {
		if p.MatchString(raw) {
			return true
		}
	}
	return false
}

// --- YAML helpers ---

func parseYAMLObject(raw string) (map[string]any, error) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, fmt.Errorf("empty YAML document")
	}
	return doc, nil
}

func objectField(m map[string]any, key string) (map[string]any, bool) {
	if m == nil {
		return nil, false
	}
	obj, ok := m[key].(map[string]any)
	return obj, ok
}

func stringField(m map[string]any, key string) (string, bool) {
	if m == nil {
		return "", false
	}
	s, ok := m[key].(string)
	return s, ok
}

func scalarString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", x)
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sameStringSet(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	a := append([]string(nil), got...)
	b := append([]string(nil), want...)
	sort.Strings(a)
	sort.Strings(b)
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func stringList(v any) []string {
	items, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, scalarString(item))
	}
	return out
}

func onKeys(doc map[string]any) ([]string, bool) {
	v, ok := doc["on"]
	if !ok {
		return nil, false
	}
	switch x := v.(type) {
	case string:
		return []string{x}, true
	case map[string]any:
		return sortedKeys(x), true
	default:
		return nil, false
	}
}

func onMap(doc map[string]any) map[string]any {
	switch x := doc["on"].(type) {
	case map[string]any:
		return x
	case string:
		return map[string]any{x: nil}
	default:
		return nil
	}
}

func jobSteps(job map[string]any) []map[string]any {
	raw, ok := job["steps"].([]any)
	if !ok {
		return nil
	}
	steps := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if step, ok := item.(map[string]any); ok {
			steps = append(steps, step)
		}
	}
	return steps
}

func stepUses(step map[string]any) string {
	s, _ := step["uses"].(string)
	return s
}

func stepWith(step map[string]any) map[string]any {
	m, _ := step["with"].(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}
