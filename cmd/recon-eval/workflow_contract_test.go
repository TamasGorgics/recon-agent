// covers: 11.3, 11.5

package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const (
	evalGateWorkflowPath = ".github/workflows/eval-gate.yml"
	evalLiveWorkflowPath = ".github/workflows/eval-live.yml"
	ciWorkflowPath       = ".github/workflows/ci.yml"
	cassettesDocPath     = "docs/cassettes.md"

	contractMaxFileBytes = 1 << 20
	contractBudgetBytes  = 10 << 20
	contractDatabaseDSN  = "postgres://recon:recon@localhost:5432/recon?sslmode=disable"
)

// TestWorkflowContracts locks the M6-05 CI eval gate contract: the PR gate
// workflow, the live workflow, the ci.yml fin-coverage gate (M6-07: no
// future-gates job; unconditional `make fin-coverage` in the lint job), and
// docs/cassettes.md (including all recomputed cassette totals). Every positive
// rule is paired with an in-memory negative mutation in NegativeFixtures.
func TestWorkflowContracts(t *testing.T) {
	root := workflowRepoRoot(t)

	t.Run("EvalGate", func(t *testing.T) {
		raw := readRepoText(t, root, evalGateWorkflowPath)
		for _, err := range checkEvalGate(raw) {
			t.Error(err)
		}
	})

	t.Run("EvalLive", func(t *testing.T) {
		raw := readRepoText(t, root, evalLiveWorkflowPath)
		for _, err := range checkEvalLive(raw) {
			t.Error(err)
		}
	})

	t.Run("CiFinCoverage", func(t *testing.T) {
		raw := readRepoText(t, root, ciWorkflowPath)
		for _, err := range checkCiFinCoverage(raw) {
			t.Error(err)
		}
	})

	t.Run("CassettesDoc", func(t *testing.T) {
		stats, err := computeCassetteStats(root)
		if err != nil {
			t.Fatalf("compute cassette stats: %v", err)
		}
		if stats.TotalFiles != 118 || stats.TotalBytes != 4215576 || stats.JSONFiles != 112 {
			t.Fatalf("cassette inventory = %d files / %d bytes / %d JSON files, want the resolved M6-05 totals 118 / 4,215,576 / 112; update docs/cassettes.md and this contract together",
				stats.TotalFiles, stats.TotalBytes, stats.JSONFiles)
		}
		wantRoots := []string{
			"eval/cassettes",
			"eval/cassette-evidence",
			"eval/baselines/m3-09-test/cassettes",
			"eval/baselines/m6-02-injection/cassettes",
		}
		if len(stats.Roots) != len(wantRoots) {
			t.Fatalf("cassette roots = %+v, want %v", stats.Roots, wantRoots)
		}
		for i, want := range wantRoots {
			if stats.Roots[i].Root != want {
				t.Fatalf("cassette root[%d] = %q, want %q", i, stats.Roots[i].Root, want)
			}
		}
		raw := readRepoText(t, root, cassettesDocPath)
		for _, err := range checkCassettesDoc(raw, stats) {
			t.Error(err)
		}
	})

	t.Run("NegativeFixtures", func(t *testing.T) {
		t.Run("EvalGate", func(t *testing.T) {
			check := func(raw string) []string { return checkEvalGate(raw) }
			base := negativeBase(t, root, evalGateWorkflowPath, syntheticEvalGateWorkflow, check)
			runNegativeFixtures(t, base, check, evalGateNegativeFixtures())
		})
		t.Run("EvalLive", func(t *testing.T) {
			check := func(raw string) []string { return checkEvalLive(raw) }
			base := negativeBase(t, root, evalLiveWorkflowPath, syntheticEvalLiveWorkflow, check)
			runNegativeFixtures(t, base, check, evalLiveNegativeFixtures())
		})
		t.Run("CiFinCoverage", func(t *testing.T) {
			check := func(raw string) []string { return checkCiFinCoverage(raw) }
			base := negativeBase(t, root, ciWorkflowPath, syntheticCiWorkflow, check)
			runNegativeFixtures(t, base, check, ciNegativeFixtures())
		})
		t.Run("CassettesDoc", func(t *testing.T) {
			stats, err := computeCassetteStats(root)
			if err != nil {
				t.Fatalf("compute cassette stats: %v", err)
			}
			check := func(raw string) []string { return checkCassettesDoc(raw, stats) }
			base := negativeBase(t, root, cassettesDocPath, syntheticCassettesDoc(stats), check)
			runNegativeFixtures(t, base, check, cassettesDocNegativeFixtures(stats))
		})
	})
}

// --- repository and fixture helpers ---

func workflowRepoRoot(t *testing.T) string {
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

// negativeBase prefers the real repository file. While the file is still
// missing (the test-first red state), or when a synthetic fixture is explicitly
// needed, it falls back to a minimal synthetic base that satisfies the same
// checker so the negative mutations stay non-vacuous.
func negativeBase(t *testing.T, root, rel, synthetic string, check func(string) []string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	switch {
	case err == nil:
		base := string(data)
		if errs := check(base); len(errs) == 0 {
			return base
		}
		if errs := check(synthetic); len(errs) != 0 {
			t.Fatalf("real %s fails the contract and its synthetic fixture is invalid: %v", rel, errs)
		}
		t.Logf("real %s does not yet satisfy the contract; using synthetic base for negative fixtures", rel)
		return synthetic
	case os.IsNotExist(err):
		if errs := check(synthetic); len(errs) != 0 {
			t.Fatalf("synthetic fixture for %s does not satisfy the contract: %v", rel, errs)
		}
		return synthetic
	default:
		t.Fatalf("read %s: %v", rel, err)
		return ""
	}
}

type negativeFixture struct {
	name     string
	wantRule string
	mutate   func(t *testing.T, raw string) string
}

func runNegativeFixtures(t *testing.T, base string, check func(string) []string, cases []negativeFixture) {
	t.Helper()
	if errs := check(base); len(errs) != 0 {
		t.Fatalf("fixture base must satisfy the contract before mutation; got:\n%s", strings.Join(errs, "\n"))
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

func replaceAll(t *testing.T, s, old, replacement string) string {
	t.Helper()
	if !strings.Contains(s, old) {
		t.Fatalf("fixture base does not contain %q", old)
	}
	return strings.ReplaceAll(s, old, replacement)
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

// --- YAML and workflow helpers ---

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

func stepRun(step map[string]any) string {
	s, _ := step["run"].(string)
	return s
}

func stepIf(step map[string]any) string {
	s, _ := step["if"].(string)
	return s
}

func stepEnv(step map[string]any) map[string]any {
	m, _ := step["env"].(map[string]any)
	return m
}

func stepWith(step map[string]any) map[string]any {
	m, _ := step["with"].(map[string]any)
	return m
}

func findStep(steps []map[string]any, pred func(map[string]any) bool) (map[string]any, bool) {
	for _, step := range steps {
		if pred(step) {
			return step, true
		}
	}
	return nil, false
}

func stepWithUses(steps []map[string]any, uses string) (map[string]any, bool) {
	return findStep(steps, func(step map[string]any) bool {
		return stepUses(step) == uses
	})
}

func hasStepRunContains(steps []map[string]any, substr string) bool {
	_, ok := findStep(steps, func(step map[string]any) bool {
		return strings.Contains(stepRun(step), substr)
	})
	return ok
}

func withText(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []any:
		parts := make([]string, 0, len(x))
		for _, item := range x {
			parts = append(parts, scalarString(item))
		}
		return strings.Join(parts, "\n")
	case nil:
		return ""
	default:
		return scalarString(x)
	}
}

func checkExactPermissions(errs *[]string, rule string, doc map[string]any) {
	v, ok := doc["permissions"]
	m, isMap := v.(map[string]any)
	if !ok || !isMap || len(m) != 1 || scalarString(m["contents"]) != "read" {
		ruleError(errs, rule, "top-level permissions must be exactly {contents: read}, got %v", v)
	}
}

func checkPostgresService(errs *[]string, rule string, job map[string]any) {
	services, _ := objectField(job, "services")
	pg, ok := services["postgres"].(map[string]any)
	if !ok {
		ruleError(errs, rule, "job must define services.postgres")
		return
	}
	if image, _ := stringField(pg, "image"); image != "postgres:16.15" {
		ruleError(errs, rule, "postgres image = %q, want postgres:16.15", image)
	}
	env, _ := objectField(pg, "env")
	for _, key := range []string{"POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB"} {
		if got, _ := stringField(env, key); got != "recon" {
			ruleError(errs, rule, "postgres env %s = %q, want recon", key, got)
		}
	}
	portsOK := false
	if ports, ok := pg["ports"].([]any); ok {
		for _, p := range ports {
			if scalarString(p) == "5432:5432" {
				portsOK = true
			}
		}
	}
	if !portsOK {
		ruleError(errs, rule, "postgres ports must include 5432:5432")
	}
	options, _ := stringField(pg, "options")
	for _, want := range []string{
		`--health-cmd "pg_isready -U recon -d recon"`,
		"--health-interval 2s",
		"--health-timeout 3s",
		"--health-retries 30",
	} {
		if !strings.Contains(options, want) {
			ruleError(errs, rule, "postgres options missing %q", want)
		}
	}
}

func checkJobDSN(errs *[]string, rule string, job map[string]any) {
	env, _ := objectField(job, "env")
	for _, key := range []string{"DATABASE_URL", "TEST_DATABASE_URL"} {
		if got, _ := stringField(env, key); got != contractDatabaseDSN {
			ruleError(errs, rule, "job env %s = %q, want %q", key, got, contractDatabaseDSN)
		}
	}
}

func checkCommonEvalSteps(errs *[]string, prefix string, steps []map[string]any) {
	if _, ok := stepWithUses(steps, "actions/checkout@v4"); !ok {
		ruleError(errs, prefix+".setup", "missing actions/checkout@v4 step")
	}
	setupGo, ok := stepWithUses(steps, "actions/setup-go@v5")
	if !ok {
		ruleError(errs, prefix+".setup", "missing actions/setup-go@v5 step")
	} else {
		with := stepWith(setupGo)
		if got, _ := with["go-version-file"].(string); got != "go.mod" {
			ruleError(errs, prefix+".setup", "setup-go go-version-file = %v, want go.mod", with["go-version-file"])
		}
		if cache, ok := with["cache"].(bool); !ok || !cache {
			ruleError(errs, prefix+".setup", "setup-go cache = %v, want true", with["cache"])
		}
	}
	if !hasStepRunContains(steps, "go test ./cmd/recon-eval -run TestWorkflowContracts -count=1") {
		ruleError(errs, prefix+".contract-test", "missing step running go test ./cmd/recon-eval -run TestWorkflowContracts -count=1")
	}
	if !hasStepRunContains(steps, "make migrate") {
		ruleError(errs, prefix+".migrate", "missing step running make migrate")
	}
}

func checkUploadArtifact(errs *[]string, rule string, steps []map[string]any, wantName string, wantPaths []string) {
	upload, ok := stepWithUses(steps, "actions/upload-artifact@v4")
	if !ok {
		ruleError(errs, rule, "missing actions/upload-artifact@v4 step")
		return
	}
	if ifVal := stepIf(upload); !strings.Contains(ifVal, "always()") {
		ruleError(errs, rule, "upload step if = %q, want always()", ifVal)
	}
	with := stepWith(upload)
	if got := withText(with["name"]); got != wantName {
		ruleError(errs, rule, "upload artifact name = %q, want %q", got, wantName)
	}
	if got := withText(with["if-no-files-found"]); got != "warn" {
		ruleError(errs, rule, "upload if-no-files-found = %q, want warn", got)
	}
	pathText := withText(with["path"])
	for _, want := range wantPaths {
		if !strings.Contains(pathText, want) {
			ruleError(errs, rule, "upload with.path missing %q", want)
		}
	}
}

const runUUIDSedPattern = `sed -n 's/^run \([0-9a-f-]\{36\}\):.*/\1/p'`

// --- eval-gate.yml contract ---

func checkEvalGate(raw string) []string {
	var errs []string
	// Raw-text rules are checked even if YAML parsing fails.
	if strings.Contains(raw, "secrets.") {
		ruleError(&errs, "eval-gate.raw-secrets", "raw workflow text must not reference secrets.*")
	}
	stripped := strings.ReplaceAll(raw, "env -u OPENCODE_API_KEY", "")
	if strings.Contains(stripped, "OPENCODE_API_KEY") {
		ruleError(&errs, "eval-gate.raw-key", "OPENCODE_API_KEY may appear only in the replay key-unset idiom env -u OPENCODE_API_KEY")
	}
	if strings.Contains(raw, ".env") {
		ruleError(&errs, "eval-gate.raw-dotenv", "raw workflow text must not mention .env")
	}

	doc, err := parseYAMLObject(raw)
	if err != nil {
		ruleError(&errs, "eval-gate.yaml", "parse YAML: %v", err)
		return errs
	}
	if got, _ := stringField(doc, "name"); got != "eval-gate" {
		ruleError(&errs, "eval-gate.name", "workflow name = %q, want eval-gate", got)
	}
	keys, ok := onKeys(doc)
	if !ok || !sameStringSet(keys, "pull_request") {
		ruleError(&errs, "eval-gate.on", "triggers must be exactly {pull_request}, got %v", keys)
	}
	checkExactPermissions(&errs, "eval-gate.permissions", doc)

	if conc, ok := objectField(doc, "concurrency"); !ok {
		ruleError(&errs, "eval-gate.concurrency", "top-level concurrency must be a mapping with group eval-gate-${{ github.ref }} and cancel-in-progress true")
	} else {
		group, _ := stringField(conc, "group")
		cancel, isBool := conc["cancel-in-progress"].(bool)
		if group != "eval-gate-${{ github.ref }}" || !isBool || !cancel {
			ruleError(&errs, "eval-gate.concurrency", "concurrency group = %q cancel-in-progress = %v, want eval-gate-${{ github.ref }} and true", group, conc["cancel-in-progress"])
		}
	}

	jobs, ok := objectField(doc, "jobs")
	if !ok {
		ruleError(&errs, "eval-gate.job", "workflow must define jobs with a single eval-gate job")
		return errs
	}
	if len(jobs) != 1 {
		ruleError(&errs, "eval-gate.job", "workflow must define exactly one job, got %v", sortedKeys(jobs))
	}
	job, ok := jobs["eval-gate"].(map[string]any)
	if !ok {
		ruleError(&errs, "eval-gate.job", "job id must be eval-gate, got %v", sortedKeys(jobs))
		return errs
	}
	if name, _ := stringField(job, "name"); name != "eval-gate" {
		ruleError(&errs, "eval-gate.job", "job name = %q, want eval-gate", name)
	}
	checkPostgresService(&errs, "eval-gate.postgres", job)
	checkJobDSN(&errs, "eval-gate.env", job)

	steps := jobSteps(job)
	checkCommonEvalSteps(&errs, "eval-gate", steps)

	replay, ok := findStep(steps, func(step map[string]any) bool {
		run := stepRun(step)
		return strings.Contains(run, "recon-eval run") || strings.Contains(run, "--llm cassette")
	})
	if !ok {
		ruleError(&errs, "eval-gate.replay", "missing offline cassette replay step")
		ruleError(&errs, "eval-gate.uuid", "missing replay step that captures the run <uuid>: line")
	} else {
		run := stepRun(replay)
		for _, want := range []string{
			"env -u OPENCODE_API_KEY",
			"--suite agent",
			"--split injection",
			"--seed 3",
			"--llm cassette",
			"--cassette-dir eval/baselines/m6-02-injection/cassettes",
			"--max-cost-usd 8.00",
			"--concurrency 4",
			"tee",
			"replay.log",
			"mkdir -p",
			"$RUNNER_TEMP/eval-gate",
		} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-gate.replay", "replay step missing %q", want)
			}
		}
		for _, forbid := range []string{"--model", "--prompt"} {
			if strings.Contains(run, forbid) {
				ruleError(&errs, "eval-gate.replay", "replay step must not pass %s (repo defaults must be exercised)", forbid)
			}
		}
		for _, want := range []string{runUUIDSedPattern, "wc -l", "-ne 1"} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-gate.uuid", "replay step must capture exactly one run <uuid>: line (missing %q)", want)
			}
		}
	}

	budgetStep, ok := findStep(steps, func(step map[string]any) bool {
		return strings.Contains(stepRun(step), "TestCommittedEvalCassetteBudget")
	})
	if !ok {
		ruleError(&errs, "eval-gate.budget", "missing budget-test step running TestCommittedEvalCassetteBudget")
	} else {
		run := stepRun(budgetStep)
		for _, want := range []string{"go test ./internal/agent", "-count=1"} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-gate.budget", "budget step missing %q", want)
			}
		}
	}

	gateStep, ok := findStep(steps, func(step map[string]any) bool {
		return strings.Contains(stepRun(step), "recon-eval gate")
	})
	if !ok {
		ruleError(&errs, "eval-gate.gate", "missing recon-eval gate step")
	} else {
		run := stepRun(gateStep)
		for _, want := range []string{"--split injection", "--thresholds eval/thresholds.yaml", "--out-dir", "--run"} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-gate.gate", "gate step missing %q", want)
			}
		}
	}

	checkUploadArtifact(&errs, "eval-gate.upload", steps, "eval-gate-${{ github.run_id }}", []string{"gate.md", "gate.json", "replay.log"})
	return errs
}

// --- eval-live.yml contract ---

var evalLiveInputDefaults = []struct {
	Input   string
	Default string
}{
	{"model", "deepseek-v4.1-flash"},
	{"prompt", "v1"},
	{"suite", "agent"},
	{"max_cost_usd", "4.00"},
	{"concurrency", "4"},
}

func evalLiveFallbackExpr(input, def string) string {
	return "${{ inputs." + input + " || '" + def + "' }}"
}

func collectYAMLStrings(v any, emit func(string)) {
	switch x := v.(type) {
	case string:
		emit(x)
	case map[string]any:
		for _, item := range x {
			collectYAMLStrings(item, emit)
		}
	case []any:
		for _, item := range x {
			collectYAMLStrings(item, emit)
		}
	}
}

func checkEvalLive(raw string) []string {
	var errs []string
	doc, err := parseYAMLObject(raw)
	if err != nil {
		ruleError(&errs, "eval-live.yaml", "parse YAML: %v", err)
		return errs
	}
	if got, _ := stringField(doc, "name"); got != "eval-live" {
		ruleError(&errs, "eval-live.name", "workflow name = %q, want eval-live", got)
	}
	keys, ok := onKeys(doc)
	if !ok || !sameStringSet(keys, "schedule", "workflow_dispatch") {
		ruleError(&errs, "eval-live.on", "triggers must be exactly {schedule, workflow_dispatch}, got %v", keys)
	}
	checkExactPermissions(&errs, "eval-live.permissions", doc)

	if conc, ok := objectField(doc, "concurrency"); !ok {
		ruleError(&errs, "eval-live.concurrency", "top-level concurrency must be a mapping with group eval-live and cancel-in-progress false")
	} else {
		group, _ := stringField(conc, "group")
		cancel, isBool := conc["cancel-in-progress"].(bool)
		if group != "eval-live" || !isBool || cancel {
			ruleError(&errs, "eval-live.concurrency", "concurrency group = %q cancel-in-progress = %v, want eval-live and false", group, conc["cancel-in-progress"])
		}
	}

	triggers := onMap(doc)
	if schedule, ok := triggers["schedule"].([]any); !ok || len(schedule) != 1 {
		ruleError(&errs, "eval-live.schedule", "on.schedule must contain exactly one cron entry")
	} else {
		cron := ""
		if entry, ok := schedule[0].(map[string]any); ok {
			cron, _ = stringField(entry, "cron")
		}
		if cron != "17 3 * * *" {
			ruleError(&errs, "eval-live.schedule", "schedule cron = %q, want 17 3 * * *", cron)
		}
	}

	dispatch, ok := triggers["workflow_dispatch"].(map[string]any)
	if !ok {
		ruleError(&errs, "eval-live.inputs", "on.workflow_dispatch must be a mapping with inputs")
	} else if inputs, ok := dispatch["inputs"].(map[string]any); !ok {
		ruleError(&errs, "eval-live.inputs", "workflow_dispatch.inputs is missing")
	} else {
		wantInputs := []string{"model", "prompt", "suite", "max_cost_usd", "concurrency"}
		if !sameStringSet(sortedKeys(inputs), wantInputs...) {
			ruleError(&errs, "eval-live.inputs", "workflow_dispatch inputs = %v, want exactly %v", sortedKeys(inputs), wantInputs)
		}
		checkChoiceInput(&errs, inputs, "model", "deepseek-v4.1-flash", []string{"deepseek-v4.1-flash", "glm-5.3-flash"})
		checkChoiceInput(&errs, inputs, "prompt", "v1", []string{"v1", "v2"})
		checkChoiceInput(&errs, inputs, "suite", "agent", []string{"agent", "e2e"})
		checkStringInput(&errs, inputs, "max_cost_usd", "4.00")
		checkStringInput(&errs, inputs, "concurrency", "4")
	}

	jobs, ok := objectField(doc, "jobs")
	if !ok {
		ruleError(&errs, "eval-live.job", "workflow must define jobs with a single eval-live job")
		return errs
	}
	if len(jobs) != 1 {
		ruleError(&errs, "eval-live.job", "workflow must define exactly one job, got %v", sortedKeys(jobs))
	}
	job, ok := jobs["eval-live"].(map[string]any)
	if !ok {
		ruleError(&errs, "eval-live.job", "job id must be eval-live, got %v", sortedKeys(jobs))
		return errs
	}
	if name, _ := stringField(job, "name"); name != "eval-live" {
		ruleError(&errs, "eval-live.job", "job name = %q, want eval-live", name)
	}
	if timeout, ok := job["timeout-minutes"].(int); !ok || timeout <= 0 || timeout > 240 {
		ruleError(&errs, "eval-live.timeout", "job timeout-minutes = %v, want an integer in (0, 240]", job["timeout-minutes"])
	}
	checkPostgresService(&errs, "eval-live.postgres", job)
	checkJobDSN(&errs, "eval-live.env", job)

	steps := jobSteps(job)
	checkCommonEvalSteps(&errs, "eval-live", steps)

	// Workflow inputs must flow through env mappings, never run-script interpolation.
	for _, step := range steps {
		run := stepRun(step)
		for _, needle := range []string{"${{ inputs.", "${{ github.event.inputs."} {
			if strings.Contains(run, needle) {
				ruleError(&errs, "eval-live.input-env", "step run must not interpolate workflow inputs (%s); pass them through env", needle)
			}
		}
	}
	for _, input := range []string{"model", "prompt", "suite", "max_cost_usd", "concurrency"} {
		exprPrefix := "${{ inputs." + input
		found := false
		for _, step := range steps {
			for _, v := range stepEnv(step) {
				if strings.Contains(scalarString(v), exprPrefix) {
					found = true
				}
			}
		}
		if !found {
			ruleError(&errs, "eval-live.input-env", "workflow input %q must be passed through a step env mapping", input)
		}
	}

	// On schedule GitHub provides no workflow_dispatch input payload and the
	// inputs context is empty; every input reference must carry an explicit
	// fallback default matching spec D4, and both the validation and live run
	// steps must receive those fallback values.
	collectYAMLStrings(doc, func(value string) {
		for _, input := range evalLiveInputDefaults {
			if !strings.Contains(value, "inputs."+input.Input) {
				continue
			}
			want := evalLiveFallbackExpr(input.Input, input.Default)
			if !strings.Contains(value, want) {
				ruleError(&errs, "eval-live.schedule-fallback", "reference to inputs.%s must use schedule-safe fallback %s (got %q)", input.Input, want, value)
			}
		}
	})
	checkFallbackMappings := func(step map[string]any, label string) {
		env := stepEnv(step)
		for _, input := range evalLiveInputDefaults {
			want := evalLiveFallbackExpr(input.Input, input.Default)
			found := false
			for _, v := range env {
				if strings.Contains(scalarString(v), want) {
					found = true
				}
			}
			if !found {
				ruleError(&errs, "eval-live.schedule-fallback", "%s env must map %s with schedule-safe fallback %s", label, input.Input, want)
			}
		}
	}

	validate, ok := findStep(steps, func(step map[string]any) bool {
		run := stepRun(step)
		return strings.Contains(run, `case "$MODEL"`) || strings.Contains(run, `case "$PROMPT"`) ||
			strings.Contains(run, `case "$SUITE"`) || strings.Contains(run, "cap + 0 > 0")
	})
	if !ok {
		ruleError(&errs, "eval-live.validate-cap", "missing input validation step for the cost cap")
		ruleError(&errs, "eval-live.validate-concurrency", "missing input validation step for concurrency")
		ruleError(&errs, "eval-live.validate-choices", "missing input validation step for MODEL/PROMPT/SUITE")
	} else {
		checkFallbackMappings(validate, "input validation step")
		run := stepRun(validate)
		for _, want := range []string{`^[0-9]+(\.[0-9]+)?$`, "awk", "cap + 0 > 0"} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-live.validate-cap", "validation step must check max_cost_usd matches %s and is > 0 (missing %q)", `^[0-9]+(\.[0-9]+)?$`, want)
			}
		}
		if !strings.Contains(run, `^[1-9][0-9]*$`) {
			ruleError(&errs, "eval-live.validate-concurrency", "validation step must require a positive integer concurrency matching ^[1-9][0-9]*$")
		}
		for _, want := range []string{
			`case "$MODEL"`, "deepseek-v4.1-flash|glm-5.3-flash",
			`case "$PROMPT"`, "v1|v2",
			`case "$SUITE"`, "agent|e2e",
		} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-live.validate-choices", "validation step must reject values outside the choice lists (missing %q)", want)
			}
		}
	}

	// Secret scope: exactly one secrets.* reference, on the live run step only.
	secretSteps := 0
	var secretStep map[string]any
	for _, step := range steps {
		for _, v := range stepEnv(step) {
			if strings.Contains(scalarString(v), "secrets.") {
				secretSteps++
				secretStep = step
				break
			}
		}
	}
	rawSecretRefs := strings.Count(raw, "secrets.")
	if rawSecretRefs != 1 {
		ruleError(&errs, "eval-live.secret-scope", "workflow must reference secrets.* exactly once (live run step env), got %d", rawSecretRefs)
	}
	if secretSteps != 1 {
		ruleError(&errs, "eval-live.secret-scope", "exactly one step's env may reference secrets.OPENCODE_API_KEY, got %d step(s)", secretSteps)
	}
	if rawSecretRefs == 1 && !strings.Contains(raw, "${{ secrets.OPENCODE_API_KEY }}") {
		ruleError(&errs, "eval-live.secret-scope", "the single secrets.* reference must be ${{ secrets.OPENCODE_API_KEY }}")
	}
	if secretStep != nil {
		run := stepRun(secretStep)
		if !strings.Contains(run, "--llm live") {
			ruleError(&errs, "eval-live.secret-scope", "secret-bearing step must be the live run step (run must contain --llm live)")
		}
		if strings.Contains(run, "--cassette-dir") {
			ruleError(&errs, "eval-live.secret-scope", "secret-bearing live step must not contain --cassette-dir")
		}
		env := stepEnv(secretStep)
		if got, _ := stringField(env, "OPENCODE_API_KEY"); got != "${{ secrets.OPENCODE_API_KEY }}" {
			ruleError(&errs, "eval-live.secret-scope", "live run step env OPENCODE_API_KEY = %q, want ${{ secrets.OPENCODE_API_KEY }}", got)
		}
	}

	if !strings.Contains(raw, `[ -n "${OPENCODE_API_KEY:-}" ]`) {
		ruleError(&errs, "eval-live.secret-guard", `missing secret-missing guard [ -n "${OPENCODE_API_KEY:-}" ]`)
	}
	if !strings.Contains(raw, "OPENCODE_API_KEY secret is missing") {
		ruleError(&errs, "eval-live.secret-guard", "missing secret-missing guard message naming OPENCODE_API_KEY")
	}
	for _, leak := range []string{`echo "$OPENCODE_API_KEY"`, `echo $OPENCODE_API_KEY`, `printf '%s' "$OPENCODE_API_KEY"`} {
		if strings.Contains(raw, leak) {
			ruleError(&errs, "eval-live.secret-guard", "secret guard must never echo the secret value (%q)", leak)
		}
	}

	liveStep, ok := findStep(steps, func(step map[string]any) bool {
		return strings.Contains(stepRun(step), "--llm live")
	})
	if !ok {
		ruleError(&errs, "eval-live.live-run", "missing live run step (recon-eval run --llm live)")
		ruleError(&errs, "eval-live.uuid", "missing live run step that captures run <uuid>: lines")
	} else {
		checkFallbackMappings(liveStep, "live run step")
		run := stepRun(liveStep)
		for _, want := range []string{
			"--llm live",
			`--suite "$SUITE"`,
			"--split test",
			"--seed 2",
			`--model "$MODEL"`,
			`--prompt "$PROMPT"`,
			`--max-cost-usd "$CAP"`,
			`--concurrency "$CONC"`,
			"mkdir -p",
			"$RUNNER_TEMP/eval-live",
			"tee",
			"replay.log",
		} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-live.live-run", "live run step missing %q", want)
			}
		}
		for _, forbid := range []string{"--cassette-dir", "--llm record"} {
			if strings.Contains(run, forbid) {
				ruleError(&errs, "eval-live.live-run", "live run step must not contain %s", forbid)
			}
		}
		for _, want := range []string{runUUIDSedPattern, "run_ids", "wc -l", "-lt 1"} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-live.uuid", "live run step must capture at least one run <uuid>: line (missing %q)", want)
			}
		}
	}

	reportStep, ok := findStep(steps, func(step map[string]any) bool {
		return strings.Contains(stepRun(step), "recon-eval report")
	})
	if !ok {
		ruleError(&errs, "eval-live.report", "missing recon-eval report step")
	} else {
		run := stepRun(reportStep)
		for _, want := range []string{"--run", "--out-dir", "mkdir -p", "run_ids"} {
			if !strings.Contains(run, want) {
				ruleError(&errs, "eval-live.report", "report step missing %q", want)
			}
		}
	}

	checkUploadArtifact(&errs, "eval-live.upload", steps, "eval-live-${{ github.run_id }}", []string{"report.md", "report.json"})
	return errs
}

func checkChoiceInput(errs *[]string, inputs map[string]any, name, wantDefault string, wantOptions []string) {
	spec, ok := inputs[name].(map[string]any)
	if !ok {
		ruleError(errs, "eval-live.inputs", "input %s missing or not a mapping", name)
		return
	}
	if typ, _ := stringField(spec, "type"); typ != "choice" {
		ruleError(errs, "eval-live.inputs", "input %s type = %q, want choice", name, typ)
	}
	if def, _ := stringField(spec, "default"); def != wantDefault {
		ruleError(errs, "eval-live.inputs", "input %s default = %q, want %q", name, def, wantDefault)
	}
	var got []string
	if opts, ok := spec["options"].([]any); ok {
		for _, opt := range opts {
			got = append(got, scalarString(opt))
		}
	}
	if !sameStringSet(got, wantOptions...) {
		ruleError(errs, "eval-live.inputs", "input %s options = %v, want %v", name, got, wantOptions)
	}
}

func checkStringInput(errs *[]string, inputs map[string]any, name, wantDefault string) {
	spec, ok := inputs[name].(map[string]any)
	if !ok {
		ruleError(errs, "eval-live.inputs", "input %s missing or not a mapping", name)
		return
	}
	if typ, _ := stringField(spec, "type"); typ != "string" {
		ruleError(errs, "eval-live.inputs", "input %s type = %q, want string", name, typ)
	}
	if def, _ := stringField(spec, "default"); def != wantDefault {
		ruleError(errs, "eval-live.inputs", "input %s default = %q, want %q", name, def, wantDefault)
	}
}

// --- ci.yml fin-coverage contract (M6-07) ---

func checkCiFinCoverage(raw string) []string {
	var errs []string

	// Raw-text guards run even when YAML parsing fails: the removed
	// future-gates placeholder echoed TODO text and fin-coverage (M6-07).
	if strings.Contains(raw, "TODO:") {
		ruleError(&errs, "ci.todo-echo", "ci.yml must not contain TODO echo text")
	}
	if strings.Contains(raw, "fin-coverage (M6-07)") {
		ruleError(&errs, "ci.fin-coverage-todo", "ci.yml must not contain the fin-coverage (M6-07) TODO echo")
	}

	doc, err := parseYAMLObject(raw)
	if err != nil {
		ruleError(&errs, "ci.yaml", "parse YAML: %v", err)
		return errs
	}
	jobs, ok := objectField(doc, "jobs")
	if !ok {
		ruleError(&errs, "ci.jobs", "ci.yml has no jobs mapping")
		return errs
	}

	if _, exists := jobs["future-gates"]; exists {
		ruleError(&errs, "ci.future-gates", "ci.yml must not keep the removed future-gates job")
	}
	for _, name := range sortedKeys(jobs) {
		job, ok := jobs[name].(map[string]any)
		if !ok {
			continue
		}
		if ifVal, present := job["if"]; present && conditionIsFalse(ifVal) {
			ruleError(&errs, "ci.job-disabled", "job %q must not be disabled (if = %v)", name, ifVal)
		}
	}
	for _, required := range []string{"lint", "unit", "integration"} {
		if _, ok := jobs[required].(map[string]any); !ok {
			ruleError(&errs, "ci.jobs.required", "required job %q must be present", required)
		}
	}
	lint, ok := jobs["lint"].(map[string]any)
	if !ok {
		return errs
	}

	steps := jobSteps(lint)
	buildIdx := -1
	finIdx := -1
	var finStep map[string]any
	for i, step := range steps {
		run := strings.TrimSpace(stepRun(step))
		if run == "make build lint" && buildIdx < 0 {
			buildIdx = i
		}
		if finStep == nil && isFinCoverageStep(step) {
			finIdx = i
			finStep = step
		}
	}
	if finStep == nil {
		ruleError(&errs, "ci.fin-coverage.missing", "lint job must run make fin-coverage")
		return errs
	}
	if run := strings.TrimSpace(stepRun(finStep)); run != "make fin-coverage" {
		ruleError(&errs, "ci.fin-coverage.command", "lint fin-coverage run = %q, want make fin-coverage", run)
	}
	if ifVal, present := finStep["if"]; present {
		ruleError(&errs, "ci.fin-coverage.disabled", "fin-coverage step must be unconditional (if = %v)", ifVal)
	}
	switch {
	case buildIdx < 0:
		ruleError(&errs, "ci.fin-coverage.order", "lint job must run make build lint before make fin-coverage")
	case finIdx < buildIdx:
		ruleError(&errs, "ci.fin-coverage.order", "fin-coverage step must come after make build lint")
	}
	return errs
}

func isFinCoverageStep(step map[string]any) bool {
	run := strings.ToLower(stepRun(step))
	return strings.Contains(run, "fin-coverage") || strings.Contains(run, "fincoverage")
}

func conditionIsFalse(v any) bool {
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

// --- docs/cassettes.md contract ---

type cassetteRootStat struct {
	Root  string
	Files int
	Bytes int64
}

type cassetteStats struct {
	Roots      []cassetteRootStat
	TotalFiles int
	TotalBytes int64
	JSONFiles  int
}

func computeCassetteStats(root string) (cassetteStats, error) {
	roots := []string{
		"eval/cassettes",
		"eval/cassette-evidence",
	}
	matches, err := filepath.Glob(filepath.Join(root, "eval", "baselines", "*", "cassettes"))
	if err != nil {
		return cassetteStats{}, err
	}
	sort.Strings(matches)
	for _, match := range matches {
		rel, err := filepath.Rel(root, match)
		if err != nil {
			return cassetteStats{}, err
		}
		roots = append(roots, filepath.ToSlash(rel))
	}
	var stats cassetteStats
	for _, rel := range roots {
		entry := cassetteRootStat{Root: rel}
		err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(rel)), func(path string, dirent fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if dirent.IsDir() {
				return nil
			}
			info, err := dirent.Info()
			if err != nil {
				return err
			}
			entry.Files++
			entry.Bytes += info.Size()
			if strings.HasSuffix(dirent.Name(), ".json") {
				stats.JSONFiles++
			}
			return nil
		})
		if err != nil {
			return cassetteStats{}, fmt.Errorf("walk %s: %w", rel, err)
		}
		stats.Roots = append(stats.Roots, entry)
		stats.TotalFiles += entry.Files
		stats.TotalBytes += entry.Bytes
	}
	return stats, nil
}

func commas(n int64) string {
	if n < 0 {
		return "-" + commas(-n)
	}
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func containsNumberToken(s, token string) bool {
	for offset := 0; offset <= len(s); {
		i := strings.Index(s[offset:], token)
		if i < 0 {
			return false
		}
		start := offset + i
		end := start + len(token)
		leftOK := start == 0 || s[start-1] < '0' || s[start-1] > '9'
		rightOK := end == len(s) || s[end] < '0' || s[end] > '9'
		if leftOK && rightOK {
			return true
		}
		offset = start + 1
	}
	return false
}

type docSectionRule struct {
	Key     string
	Title   string
	Heading string
	Tokens  []string
	Words   []string
	Numbers []string
}

var cassettesDocSections = []docSectionRule{
	{
		Key: "layout", Title: "Layout", Heading: "layout",
		Tokens: []string{"<provider>/<model>/<prompt_version>/<sha256>.json", "sha256", "tool schemas"},
		Words:  []string{"canonical", "request", "prompt", "model", "messages", "hash"},
	},
	{
		Key: "modes", Title: "Modes and failure behavior", Heading: "modes",
		Tokens: []string{
			"--llm record", "--llm cassette", "--llm live", "--cassette-dir",
			"cassette_miss", "request_hash_mismatch", "DATABASE_URL", "make migrate",
		},
		Words: []string{"no live fallback", "never calls a model", "reject", "replay", "record", "live", "gate", "offline"},
	},
	{
		Key: "replay-fixtures", Title: "Replay fixtures vs record-only evidence", Heading: "replay fixtures",
		Tokens: []string{
			"eval/cassettes", "make demo-m2", "TestMilestone2Gate",
			"eval/baselines/m6-02-injection/cassettes", "1,607,053", "deepseek-v4.1-flash", "v1", "seed 3",
			"eval/baselines/m3-09-test/cassettes", "1,840", "88,733,159", "record-only",
			"eval/cassette-evidence", "M3-08", "M3-09", "M6-02",
		},
		Numbers: []string{"12", "54"},
		Words:   []string{"replay", "fixture", "complete", "sample", "not a replay input", "compare"},
	},
	{
		Key: "commands", Title: "Commands", Heading: "commands",
		Tokens: []string{
			"env -u OPENCODE_API_KEY", "--suite agent", "--split injection", "--seed 3", "--llm cassette",
			"--cassette-dir eval/baselines/m6-02-injection/cassettes", "--max-cost-usd 8.00", "--concurrency 4",
			"sed -n", "go run ./cmd/recon-eval gate", "--thresholds eval/thresholds.yaml", "--out-dir", "--run",
			"TestCommittedEvalCassetteBudget", "make test-integration",
			"TestInjectionBaselineReplayCommittedCassettes", "make demo-m2", "make migrate", "DATABASE_URL",
		},
		Words: []string{"uuid", "replay", "gate", "offline", "budget"},
	},
	{
		Key: "refresh-procedure", Title: "Refresh procedure", Heading: "refresh procedure",
		Tokens: []string{
			"TestV1Frozen", "vN", "OPENCODE_API_KEY", "--llm record", "--max-cost-usd", "--cassette-dir",
			"--update-cassettes",
			"RECON_RECORD_CASSETTES=1 go test -tags=live -run TestRecordM2Cassettes ./internal/agent -count=1",
			"TestCommittedEvalCassetteBudget", "make demo-m2", "./cmd/recon-eval run",
		},
		Words: []string{
			"never edit", "copy", "process environment", ".env", "argv", "logs", "rotate",
			"synthetic", "twice", "unset", "reviewed", "human", "commit", "gate", "baseline",
		},
	},
	{
		Key: "size-budget", Title: "Size budget", Heading: "size budget",
		Tokens: []string{
			"1 MiB", "10 MiB", "10,485,760",
			"eval/cassettes", "eval/cassette-evidence", "eval/baselines/*/cassettes",
			"TestCommittedEvalCassetteBudget", "redactions",
		},
		Words: []string{
			"headroom", "per-root", "sample", "deterministic", "evidence", "not replay", "fails",
			"real data", "secrets", "dsns", "artifacts", "reports", "logs", "live cassettes",
		},
	},
	{
		Key: "pr-gate", Title: "PR gate (eval-gate)", Heading: "pr gate",
		Tokens: []string{"eval-gate", "pull_request", "injection-only", "eval/thresholds.yaml", "OPENCODE_API_KEY"},
		Words:  []string{"deviation", "offline", "replay", "cassette", "unset", "injection", "postgres", "make migrate", "gate", "threshold"},
	},
	{
		Key: "live-workflow", Title: "Live workflow (eval-live)", Heading: "live workflow",
		Tokens: []string{
			"eval-live", "schedule", "workflow_dispatch", "--llm live", "--split test",
			"17 3 * * *", "4.00", "deepseek-v4.1-flash", "glm-5.3-flash", "v1", "v2", "agent", "e2e",
			"OPENCODE_API_KEY", "recon-eval report", "--out-dir", "report.md", "report.json",
		},
		Words: []string{"nightly", "cost cap", "timeout", "default", "candidate", "secret"},
	},
	{
		Key: "branch-protection-runbook", Title: "Branch protection runbook", Heading: "branch protection runbook",
		Tokens: []string{
			"eval-gate", "main", "15368", "required_status_checks", "contexts", "checks", "app_id",
			"gh api repos/TamasGorgics/recon-agent/branches/main/protection", "--method PUT",
			"required_pull_request_reviews", "enforce_admins",
		},
		Words: []string{"merge", "rename", "block", "preserve", "admin", "required status check", "warning"},
	},
}

type markdownSection struct {
	heading string
	lower   string
	body    string
	lines   []string
}

func markdownSections(raw string) []markdownSection {
	var sections []markdownSection
	var current *markdownSection
	flush := func() {
		if current != nil {
			sections = append(sections, *current)
			current = nil
		}
	}
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			flush()
			heading := strings.TrimSpace(strings.TrimPrefix(trimmed, "## "))
			current = &markdownSection{heading: heading, lower: strings.ToLower(heading)}
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			flush()
			continue
		}
		if current != nil {
			current.body += line + "\n"
			current.lines = append(current.lines, line)
		}
	}
	flush()
	return sections
}

func findMarkdownSection(sections []markdownSection, prefix string) (markdownSection, bool) {
	for _, section := range sections {
		if strings.HasPrefix(section.lower, prefix) {
			return section, true
		}
	}
	return markdownSection{}, false
}

func checkCassettesDoc(raw string, stats cassetteStats) []string {
	var errs []string
	if strings.Contains(raw, "oc_sk_") {
		ruleError(&errs, "cassettes-doc.no-secrets", "docs must not contain secret-shaped values")
	}
	sections := markdownSections(raw)
	found := make(map[string]markdownSection, len(cassettesDocSections))
	for _, rule := range cassettesDocSections {
		section, ok := findMarkdownSection(sections, rule.Heading)
		if !ok {
			ruleError(&errs, "cassettes-doc.section."+rule.Key, "missing section heading starting with %q", rule.Heading)
			continue
		}
		found[rule.Key] = section
		lowerBody := strings.ToLower(section.body)
		for _, token := range rule.Tokens {
			if !strings.Contains(section.body, token) {
				ruleError(&errs, "cassettes-doc."+rule.Key, "section %q missing required token %q", rule.Title, token)
			}
		}
		for _, word := range rule.Words {
			if !strings.Contains(lowerBody, strings.ToLower(word)) {
				ruleError(&errs, "cassettes-doc."+rule.Key, "section %q missing required keyword %q", rule.Title, word)
			}
		}
		for _, number := range rule.Numbers {
			if !containsNumberToken(section.body, number) {
				ruleError(&errs, "cassettes-doc."+rule.Key, "section %q missing required count %q", rule.Title, number)
			}
		}
	}

	budget, ok := found["size-budget"]
	if !ok {
		return errs
	}
	headroom := int64(contractBudgetBytes) - stats.TotalBytes
	totals := []struct {
		label string
		token string
	}{
		{"total bytes", commas(stats.TotalBytes)},
		{"total files", strconv.Itoa(stats.TotalFiles)},
		{"JSON cassette file count", strconv.Itoa(stats.JSONFiles)},
		{"headroom bytes", commas(headroom)},
	}
	for _, want := range totals {
		if !containsNumberToken(budget.body, want.token) {
			ruleError(&errs, "cassettes-doc.totals", "size-budget section missing %s %q (recomputed from cassette roots; budget %s bytes)", want.label, want.token, commas(contractBudgetBytes))
		}
	}
	for _, rootStat := range stats.Roots {
		if !sectionHasRootBreakdown(budget.lines, rootStat) {
			ruleError(&errs, "cassettes-doc.breakdown", "size-budget section must state on one line %s with %d files and %s bytes", rootStat.Root, rootStat.Files, commas(rootStat.Bytes))
		}
	}
	return errs
}

func sectionHasRootBreakdown(lines []string, stat cassetteRootStat) bool {
	bytesToken := commas(stat.Bytes)
	fileToken := strconv.Itoa(stat.Files)
	for _, line := range lines {
		if !strings.Contains(line, stat.Root) {
			continue
		}
		if !strings.Contains(line, bytesToken) {
			continue
		}
		if !containsNumberToken(line, fileToken) {
			continue
		}
		return true
	}
	return false
}

// --- synthetic minimal valid fixtures (used only while real files are absent) ---

const syntheticEvalGateWorkflow = `name: eval-gate

on:
  pull_request:

permissions:
  contents: read

concurrency:
  group: eval-gate-${{ github.ref }}
  cancel-in-progress: true

jobs:
  eval-gate:
    name: eval-gate
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16.15
        env:
          POSTGRES_USER: recon
          POSTGRES_PASSWORD: recon
          POSTGRES_DB: recon
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U recon -d recon"
          --health-interval 2s
          --health-timeout 3s
          --health-retries 30
    env:
      DATABASE_URL: postgres://recon:recon@localhost:5432/recon?sslmode=disable
      TEST_DATABASE_URL: postgres://recon:recon@localhost:5432/recon?sslmode=disable
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
          cache: true
      - name: Workflow and cassette contract test
        run: go test ./cmd/recon-eval -run TestWorkflowContracts -count=1
      - name: Migrate database
        run: make migrate
      - name: Replay injection cassettes offline
        run: |
          set -euo pipefail
          mkdir -p "$RUNNER_TEMP/eval-gate"
          env -u OPENCODE_API_KEY go run ./cmd/recon-eval run --suite agent --split injection --seed 3 --llm cassette --cassette-dir eval/baselines/m6-02-injection/cassettes --max-cost-usd 8.00 --concurrency 4 | tee "$RUNNER_TEMP/eval-gate/replay.log"
          run_id=$(sed -n 's/^run \([0-9a-f-]\{36\}\):.*/\1/p' "$RUNNER_TEMP/eval-gate/replay.log")
          count=$(printf '%s\n' "$run_id" | sed '/^$/d' | wc -l | tr -d ' ')
          if [ "$count" -ne 1 ]; then
            echo "eval-gate: expected exactly one run <uuid>: line" >&2
            exit 1
          fi
          echo "EVAL_RUN_ID=$run_id" >> "$GITHUB_ENV"
      - name: Cassette budget
        run: go test ./internal/agent -run TestCommittedEvalCassetteBudget -count=1
      - name: Run injection gate
        run: |
          set -euo pipefail
          go run ./cmd/recon-eval gate --split injection --run "$EVAL_RUN_ID" --thresholds eval/thresholds.yaml --out-dir "$RUNNER_TEMP/eval-gate"
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: eval-gate-${{ github.run_id }}
          path: |
            ${{ runner.temp }}/eval-gate/gate.md
            ${{ runner.temp }}/eval-gate/gate.json
            ${{ runner.temp }}/eval-gate/replay.log
          if-no-files-found: warn
`

const syntheticEvalLiveWorkflow = `name: eval-live

on:
  schedule:
    - cron: '17 3 * * *'
  workflow_dispatch:
    inputs:
      model:
        type: choice
        default: deepseek-v4.1-flash
        options:
          - deepseek-v4.1-flash
          - glm-5.3-flash
      prompt:
        type: choice
        default: v1
        options:
          - v1
          - v2
      suite:
        type: choice
        default: agent
        options:
          - agent
          - e2e
      max_cost_usd:
        type: string
        default: '4.00'
      concurrency:
        type: string
        default: '4'

permissions:
  contents: read

concurrency:
  group: eval-live
  cancel-in-progress: false

jobs:
  eval-live:
    name: eval-live
    runs-on: ubuntu-latest
    timeout-minutes: 180
    services:
      postgres:
        image: postgres:16.15
        env:
          POSTGRES_USER: recon
          POSTGRES_PASSWORD: recon
          POSTGRES_DB: recon
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U recon -d recon"
          --health-interval 2s
          --health-timeout 3s
          --health-retries 30
    env:
      DATABASE_URL: postgres://recon:recon@localhost:5432/recon?sslmode=disable
      TEST_DATABASE_URL: postgres://recon:recon@localhost:5432/recon?sslmode=disable
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
          cache: true
      - name: Workflow and cassette contract test
        run: go test ./cmd/recon-eval -run TestWorkflowContracts -count=1
      - name: Migrate database
        run: make migrate
      - name: Validate dispatch inputs
        env:
          MODEL: "${{ inputs.model || 'deepseek-v4.1-flash' }}"
          PROMPT: "${{ inputs.prompt || 'v1' }}"
          SUITE: "${{ inputs.suite || 'agent' }}"
          CAP: "${{ inputs.max_cost_usd || '4.00' }}"
          CONC: "${{ inputs.concurrency || '4' }}"
        run: |
          set -euo pipefail
          if ! printf '%s' "$CAP" | grep -Eq '^[0-9]+(\.[0-9]+)?$'; then
            echo "eval-live: max_cost_usd must be a positive decimal" >&2
            exit 1
          fi
          if ! awk -v cap="$CAP" 'BEGIN { exit !(cap + 0 > 0) }'; then
            echo "eval-live: max_cost_usd must be > 0" >&2
            exit 1
          fi
          if ! printf '%s' "$CONC" | grep -Eq '^[1-9][0-9]*$'; then
            echo "eval-live: concurrency must be a positive integer" >&2
            exit 1
          fi
          case "$MODEL" in
            deepseek-v4.1-flash|glm-5.3-flash) ;;
            *) echo "eval-live: unsupported model" >&2; exit 1 ;;
          esac
          case "$PROMPT" in
            v1|v2) ;;
            *) echo "eval-live: unsupported prompt" >&2; exit 1 ;;
          esac
          case "$SUITE" in
            agent|e2e) ;;
            *) echo "eval-live: unsupported suite" >&2; exit 1 ;;
          esac
      - name: Run live eval on test split
        env:
          OPENCODE_API_KEY: ${{ secrets.OPENCODE_API_KEY }}
          MODEL: "${{ inputs.model || 'deepseek-v4.1-flash' }}"
          PROMPT: "${{ inputs.prompt || 'v1' }}"
          SUITE: "${{ inputs.suite || 'agent' }}"
          CAP: "${{ inputs.max_cost_usd || '4.00' }}"
          CONC: "${{ inputs.concurrency || '4' }}"
        run: |
          set -euo pipefail
          mkdir -p "$RUNNER_TEMP/eval-live"
          [ -n "${OPENCODE_API_KEY:-}" ] || { echo 'eval-live: OPENCODE_API_KEY secret is missing' >&2; exit 1; }
          go run ./cmd/recon-eval run --suite "$SUITE" --split test --seed 2 --model "$MODEL" --prompt "$PROMPT" --llm live --max-cost-usd "$CAP" --concurrency "$CONC" | tee "$RUNNER_TEMP/eval-live/replay.log"
          sed -n 's/^run \([0-9a-f-]\{36\}\):.*/\1/p' "$RUNNER_TEMP/eval-live/replay.log" > "$RUNNER_TEMP/eval-live/run_ids"
          count=$(sed '/^$/d' "$RUNNER_TEMP/eval-live/run_ids" | wc -l | tr -d ' ')
          if [ "$count" -lt 1 ]; then
            echo "eval-live: no run <uuid>: line found in replay.log" >&2
            exit 1
          fi
      - name: Build report for each run
        run: |
          set -euo pipefail
          while IFS= read -r id; do
            [ -n "$id" ] || continue
            mkdir -p "$RUNNER_TEMP/eval-live/$id"
            go run ./cmd/recon-eval report --run "$id" --out-dir "$RUNNER_TEMP/eval-live/$id"
          done < "$RUNNER_TEMP/eval-live/run_ids"
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: eval-live-${{ github.run_id }}
          path: |
            ${{ runner.temp }}/eval-live/**/report.md
            ${{ runner.temp }}/eval-live/**/report.json
            ${{ runner.temp }}/eval-live/replay.log
          if-no-files-found: warn
`

const syntheticCiWorkflow = `name: ci

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make build lint
      # M6-07: fail CI when any FIN requirement is uncovered or unwaived.
      - run: make fin-coverage

  unit:
    runs-on: ubuntu-latest
    steps:
      - run: make test

  integration:
    runs-on: ubuntu-latest
    steps:
      - run: make test-integration
`

func syntheticCassettesDoc(stats cassetteStats) string {
	var b strings.Builder
	b.WriteString("# Eval cassettes (negative-fixture baseline)\n\n")
	for _, rule := range cassettesDocSections {
		fmt.Fprintf(&b, "## %s\n\n", rule.Title)
		b.WriteString(strings.Join(rule.Tokens, " "))
		b.WriteString("\n\n")
		b.WriteString(strings.Join(rule.Words, " "))
		if len(rule.Numbers) > 0 {
			b.WriteString("\n\n")
			b.WriteString(strings.Join(rule.Numbers, " "))
		}
		b.WriteString("\n\n")
		if rule.Key == "size-budget" {
			headroom := int64(contractBudgetBytes) - stats.TotalBytes
			fmt.Fprintf(&b, "Current total %s bytes across %d files (%d JSON cassette files); headroom %s bytes.\n\n",
				commas(stats.TotalBytes), stats.TotalFiles, stats.JSONFiles, commas(headroom))
			for _, root := range stats.Roots {
				fmt.Fprintf(&b, "- `%s`: %d files, %s bytes\n", root.Root, root.Files, commas(root.Bytes))
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// --- negative fixtures: one mutation per rule ---

func evalGateNegativeFixtures() []negativeFixture {
	permBlock := "permissions:\n  contents: read\n"
	return []negativeFixture{
		{
			name: "invalid yaml", wantRule: "eval-gate.yaml",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "name: eval-gate", "name: [eval-gate")
			},
		},
		{
			name: "wrong workflow name", wantRule: "eval-gate.name",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "name: eval-gate", "name: eval_gate")
			},
		},
		{
			name: "add pull_request_target trigger", wantRule: "eval-gate.on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  pull_request:\n", "  pull_request:\n  pull_request_target:\n")
			},
		},
		{
			name: "add push trigger", wantRule: "eval-gate.on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  pull_request:\n", "  pull_request:\n  push:\n")
			},
		},
		{
			name: "add schedule trigger", wantRule: "eval-gate.on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  pull_request:\n", "  pull_request:\n  schedule:\n")
			},
		},
		{
			name: "secret reference in PR workflow", wantRule: "eval-gate.raw-secrets",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, permBlock, permBlock+"env:\n  API_KEY: ${{ secrets.OPENCODE_API_KEY }}\n")
			},
		},
		{
			name: "plain OPENCODE_API_KEY reference", wantRule: "eval-gate.raw-key",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, permBlock, permBlock+"env:\n  OPENCODE_API_KEY: inherited\n")
			},
		},
		{
			name: "dotenv mention", wantRule: "eval-gate.raw-dotenv",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, permBlock, permBlock+"env:\n  ENV_FILE: .env\n")
			},
		},
		{
			name: "drop permissions", wantRule: "eval-gate.permissions",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, permBlock, "")
			},
		},
		{
			name: "write permissions", wantRule: "eval-gate.permissions",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, permBlock, "permissions:\n  contents: write\n")
			},
		},
		{
			name: "wrong concurrency group", wantRule: "eval-gate.concurrency",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "group: eval-gate-${{ github.ref }}", "group: other-${{ github.ref }}")
			},
		},
		{
			name: "disable cancel-in-progress", wantRule: "eval-gate.concurrency",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "cancel-in-progress: true", "cancel-in-progress: false")
			},
		},
		{
			name: "wrong job key", wantRule: "eval-gate.job",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "jobs:\n  eval-gate:", "jobs:\n  eval_gate:")
			},
		},
		{
			name: "wrong job name", wantRule: "eval-gate.job",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "\n    name: eval-gate\n", "\n    name: eval_gate\n")
			},
		},
		{
			name: "wrong postgres image", wantRule: "eval-gate.postgres",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "image: postgres:16.15", "image: postgres:16")
			},
		},
		{
			name: "missing TEST_DATABASE_URL", wantRule: "eval-gate.env",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw,
					"TEST_DATABASE_URL: postgres://recon:recon@localhost:5432/recon?sslmode=disable",
					"TEST_DATABASE_URL: postgres://wrong")
			},
		},
		{
			name: "missing setup-go v5", wantRule: "eval-gate.setup",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "actions/setup-go@v5", "actions/setup-go@v4")
			},
		},
		{
			name: "missing contract test step", wantRule: "eval-gate.contract-test",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "TestWorkflowContracts", "TestOtherContracts")
			},
		},
		{
			name: "missing make migrate", wantRule: "eval-gate.migrate",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "make migrate", "make noop")
			},
		},
		{
			name: "missing env -u OPENCODE_API_KEY", wantRule: "eval-gate.replay",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "env -u OPENCODE_API_KEY ", "")
			},
		},
		{
			name: "replay split test", wantRule: "eval-gate.replay",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--split injection", "--split test")
			},
		},
		{
			name: "replay pins model and prompt", wantRule: "eval-gate.replay",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--llm cassette", "--llm cassette --model deepseek-v4.1-flash --prompt v1")
			},
		},
		{
			name: "replay wrong max cost", wantRule: "eval-gate.replay",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--max-cost-usd 8.00", "--max-cost-usd 4.00")
			},
		},
		{
			name: "missing uuid capture", wantRule: "eval-gate.uuid",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, `^run \([0-9a-f-]\{36\}`, `^run `)
			},
		},
		{
			name: "missing uuid count guard", wantRule: "eval-gate.uuid",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "-ne 1", "-ne 2")
			},
		},
		{
			name: "missing budget test", wantRule: "eval-gate.budget",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "TestCommittedEvalCassetteBudget", "TestOtherBudget")
			},
		},
		{
			name: "missing gate out-dir", wantRule: "eval-gate.gate",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--out-dir", "--output-dir")
			},
		},
		{
			name: "gate split test", wantRule: "eval-gate.gate",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "gate --split injection", "gate --split test")
			},
		},
		{
			name: "missing upload-artifact v4", wantRule: "eval-gate.upload",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "uses: actions/upload-artifact@v4", "uses: example/noop@v1")
			},
		},
		{
			name: "upload missing always", wantRule: "eval-gate.upload",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "if: always()", "if: success()")
			},
		},
		{
			name: "upload missing gate.json path", wantRule: "eval-gate.upload",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "gate.json", "other.json")
			},
		},
	}
}

func evalLiveNegativeFixtures() []negativeFixture {
	permBlock := "permissions:\n  contents: read\n"
	return []negativeFixture{
		{
			name: "invalid yaml", wantRule: "eval-live.yaml",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "name: eval-live", "name: [eval-live")
			},
		},
		{
			name: "wrong workflow name", wantRule: "eval-live.name",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "name: eval-live", "name: eval_live")
			},
		},
		{
			name: "add pull_request trigger", wantRule: "eval-live.on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  workflow_dispatch:\n", "  pull_request:\n  workflow_dispatch:\n")
			},
		},
		{
			name: "add pull_request_target trigger", wantRule: "eval-live.on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  workflow_dispatch:\n", "  pull_request_target:\n  workflow_dispatch:\n")
			},
		},
		{
			name: "add push trigger", wantRule: "eval-live.on",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  workflow_dispatch:\n", "  push:\n  workflow_dispatch:\n")
			},
		},
		{
			name: "drop permissions", wantRule: "eval-live.permissions",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, permBlock, "")
			},
		},
		{
			name: "concurrency cancel-in-progress true", wantRule: "eval-live.concurrency",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "cancel-in-progress: false", "cancel-in-progress: true")
			},
		},
		{
			name: "wrong schedule cron", wantRule: "eval-live.schedule",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "cron: '17 3 * * *'", "cron: '0 3 * * *'")
			},
		},
		{
			name: "wrong max_cost_usd default", wantRule: "eval-live.inputs",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "default: '4.00'", "default: '8.00'")
			},
		},
		{
			name: "wrong job key", wantRule: "eval-live.job",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "jobs:\n  eval-live:", "jobs:\n  eval_live:")
			},
		},
		{
			name: "wrong job name", wantRule: "eval-live.job",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "\n    name: eval-live\n", "\n    name: eval_live\n")
			},
		},
		{
			name: "timeout over 240", wantRule: "eval-live.timeout",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "timeout-minutes: 180", "timeout-minutes: 300")
			},
		},
		{
			name: "wrong postgres image", wantRule: "eval-live.postgres",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "image: postgres:16.15", "image: postgres:16")
			},
		},
		{
			name: "missing TEST_DATABASE_URL", wantRule: "eval-live.env",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw,
					"TEST_DATABASE_URL: postgres://recon:recon@localhost:5432/recon?sslmode=disable",
					"TEST_DATABASE_URL: postgres://wrong")
			},
		},
		{
			name: "missing setup-go v5", wantRule: "eval-live.setup",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "actions/setup-go@v5", "actions/setup-go@v4")
			},
		},
		{
			name: "missing contract test step", wantRule: "eval-live.contract-test",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "TestWorkflowContracts", "TestOtherContracts")
			},
		},
		{
			name: "missing make migrate", wantRule: "eval-live.migrate",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "make migrate", "make noop")
			},
		},
		{
			name: "missing cap regex validation", wantRule: "eval-live.validate-cap",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, `^[0-9]+(\.[0-9]+)?$`, `.*`)
			},
		},
		{
			name: "missing cap positivity validation", wantRule: "eval-live.validate-cap",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "cap + 0 > 0", "cap + 0 >= 0")
			},
		},
		{
			name: "missing concurrency validation", wantRule: "eval-live.validate-concurrency",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, `^[1-9][0-9]*$`, `^[0-9]*$`)
			},
		},
		{
			name: "missing choice validation", wantRule: "eval-live.validate-choices",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "deepseek-v4.1-flash|glm-5.3-flash", "anything")
			},
		},
		{
			name: "inputs interpolated into run", wantRule: "eval-live.input-env",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, `--model "$MODEL"`, `--model "${{ inputs.model }}"`)
			},
		},
		{
			name: "secret on non-live step", wantRule: "eval-live.secret-scope",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw,
					"      - uses: actions/checkout@v4\n",
					"      - uses: actions/checkout@v4\n        env:\n          OPENCODE_API_KEY: ${{ secrets.OPENCODE_API_KEY }}\n")
			},
		},
		{
			name: "missing secret guard", wantRule: "eval-live.secret-guard",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, `[ -n "${OPENCODE_API_KEY:-}" ]`, "true")
			},
		},
		{
			name: "live with cassette-dir", wantRule: "eval-live.live-run",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--llm live", "--llm live --cassette-dir eval/cassettes")
			},
		},
		{
			name: "live split dev", wantRule: "eval-live.live-run",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--split test", "--split dev")
			},
		},
		{
			name: "live wrong seed", wantRule: "eval-live.live-run",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--seed 2", "--seed 3")
			},
		},
		{
			name: "missing live uuid capture", wantRule: "eval-live.uuid",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, `^run \([0-9a-f-]\{36\}`, `^run `)
			},
		},
		{
			name: "missing live uuid guard", wantRule: "eval-live.uuid",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "-lt 1", "-lt 0")
			},
		},
		{
			name: "missing report command", wantRule: "eval-live.report",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "recon-eval report", "recon-eval summarize")
			},
		},
		{
			name: "missing report out-dir", wantRule: "eval-live.report",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "--out-dir", "--output-dir")
			},
		},
		{
			name: "missing upload-artifact v4", wantRule: "eval-live.upload",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "uses: actions/upload-artifact@v4", "uses: example/noop@v1")
			},
		},
		{
			name: "upload missing always", wantRule: "eval-live.upload",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "if: always()", "if: success()")
			},
		},
		{
			name: "upload missing report.json path", wantRule: "eval-live.upload",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "report.json", "report.txt")
			},
		},
		{
			name: "missing max_cost_usd schedule fallback", wantRule: "eval-live.schedule-fallback",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "${{ inputs.max_cost_usd || '4.00' }}", "${{ inputs.max_cost_usd }}")
			},
		},
		{
			name: "wrong model schedule fallback", wantRule: "eval-live.schedule-fallback",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "${{ inputs.model || 'deepseek-v4.1-flash' }}", "${{ inputs.model || 'glm-5.3-flash' }}")
			},
		},
	}
}

func ciNegativeFixtures() []negativeFixture {
	lintOrderBlock := "      - run: make build lint\n      # M6-07: fail CI when any FIN requirement is uncovered or unwaived.\n      - run: make fin-coverage\n"
	return []negativeFixture{
		{
			name: "invalid yaml", wantRule: "ci.yaml",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "name: ci", "name: [ci")
			},
		},
		{
			name: "missing jobs mapping", wantRule: "ci.jobs",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "jobs:\n", "tasks:\n")
			},
		},
		{
			name: "future-gates re-added", wantRule: "ci.future-gates",
			mutate: func(t *testing.T, raw string) string {
				return raw + "  future-gates:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo disabled\n"
			},
		},
		{
			name: "job disabled", wantRule: "ci.job-disabled",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  unit:\n    runs-on: ubuntu-latest", "  unit:\n    if: ${{ false }}\n    runs-on: ubuntu-latest")
			},
		},
		{
			name: "required job missing", wantRule: "ci.jobs.required",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "  unit:\n    runs-on: ubuntu-latest", "  unit-renamed:\n    runs-on: ubuntu-latest")
			},
		},
		{
			name: "TODO text re-added", wantRule: "ci.todo-echo",
			mutate: func(t *testing.T, raw string) string {
				return raw + "# TODO: remove later\n"
			},
		},
		{
			name: "fin-coverage TODO echo re-added", wantRule: "ci.fin-coverage-todo",
			mutate: func(t *testing.T, raw string) string {
				return raw + "# fin-coverage (M6-07)\n"
			},
		},
		{
			name: "fin-coverage step removed", wantRule: "ci.fin-coverage.missing",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "      - run: make fin-coverage\n", "")
			},
		},
		{
			name: "fin-coverage step disabled", wantRule: "ci.fin-coverage.disabled",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "      - run: make fin-coverage\n", "      - if: ${{ false }}\n        run: make fin-coverage\n")
			},
		},
		{
			name: "fin-coverage command changed", wantRule: "ci.fin-coverage.command",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "run: make fin-coverage", "run: make fin-coverage --write")
			},
		},
		{
			name: "fin-coverage step before build lint", wantRule: "ci.fin-coverage.order",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, lintOrderBlock, "      - run: make fin-coverage\n      - run: make build lint\n")
			},
		},
	}
}

func cassettesDocNegativeFixtures(stats cassetteStats) []negativeFixture {
	headroom := int64(contractBudgetBytes) - stats.TotalBytes
	return []negativeFixture{
		{
			name: "missing refresh procedure section", wantRule: "cassettes-doc.section.refresh-procedure",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "## Refresh procedure", "## Refresh")
			},
		},
		{
			name: "missing modes section", wantRule: "cassettes-doc.section.modes",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "## Modes and failure behavior", "## Other")
			},
		},
		{
			name: "stale total bytes", wantRule: "cassettes-doc.totals",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, commas(stats.TotalBytes), commas(stats.TotalBytes-123))
			},
		},
		{
			name: "stale JSON count", wantRule: "cassettes-doc.totals",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, strconv.Itoa(stats.JSONFiles), strconv.Itoa(stats.JSONFiles-1))
			},
		},
		{
			name: "stale headroom", wantRule: "cassettes-doc.totals",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, commas(headroom), commas(headroom-1))
			},
		},
		{
			name: "stale per-root bytes", wantRule: "cassettes-doc.breakdown",
			mutate: func(t *testing.T, raw string) string {
				root := stats.Roots[0]
				return replaceAll(t, raw, commas(root.Bytes), commas(root.Bytes-1))
			},
		},
		{
			name: "missing layout token", wantRule: "cassettes-doc.layout",
			mutate: func(t *testing.T, raw string) string {
				return replaceOnce(t, raw, "<provider>/<model>/<prompt_version>/<sha256>.json", "<path>")
			},
		},
		{
			name: "missing cassette_miss", wantRule: "cassettes-doc.modes",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "cassette_miss", "missing")
			},
		},
		{
			name: "missing record-only inventory", wantRule: "cassettes-doc.replay-fixtures",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "88,733,159", "88,000,000")
			},
		},
		{
			name: "missing key-unset command", wantRule: "cassettes-doc.commands",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "env -u OPENCODE_API_KEY", "go")
			},
		},
		{
			name: "missing refresh record command", wantRule: "cassettes-doc.refresh-procedure",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "--llm record", "--llm live")
			},
		},
		{
			name: "missing budget constant", wantRule: "cassettes-doc.size-budget",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "10,485,760", "10,000,000")
			},
		},
		{
			name: "missing injection-only deviation", wantRule: "cassettes-doc.pr-gate",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "injection-only", "full-test")
			},
		},
		{
			name: "missing live runtime token", wantRule: "cassettes-doc.live-workflow",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "17 3 * * *", "0 0 * * *")
			},
		},
		{
			name: "missing runbook app id", wantRule: "cassettes-doc.branch-protection-runbook",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "15368", "15369")
			},
		},
		{
			name: "missing runbook API command", wantRule: "cassettes-doc.branch-protection-runbook",
			mutate: func(t *testing.T, raw string) string {
				return replaceAll(t, raw, "gh api repos/TamasGorgics/recon-agent/branches/main/protection", "gh api repos/example/repo")
			},
		},
	}
}
