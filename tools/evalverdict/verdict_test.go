package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func runForRoot(t *testing.T, root string, extra ...string) (int, string, string) {
	t.Helper()
	args := append([]string{"--root", root}, extra...)
	return runCLI(t, args...)
}

func readVerdict(t *testing.T, root string) (map[string]any, []byte, string) {
	t.Helper()
	jsonPath := fixturePath(root, verdictJSONRel)
	jsonBytes, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read verdict.json: %v", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(jsonBytes))
	decoder.UseNumber()
	var document map[string]any
	if err := decoder.Decode(&document); err != nil {
		t.Fatalf("decode verdict.json: %v", err)
	}
	mdBytes, err := os.ReadFile(fixturePath(root, verdictMDRel))
	if err != nil {
		t.Fatalf("read verdict.md: %v", err)
	}
	return document, jsonBytes, string(mdBytes)
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func requireMap(t *testing.T, value any, label string) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s is %T, want object", label, value)
	}
	return object
}

func requireSlice(t *testing.T, value any, label string) []any {
	t.Helper()
	items, ok := value.([]any)
	if !ok {
		t.Fatalf("%s is %T, want array", label, value)
	}
	return items
}

func rawNumber(t *testing.T, value any, label string) string {
	t.Helper()
	number, ok := value.(json.Number)
	if !ok {
		t.Fatalf("%s is %T (%v), want json.Number", label, value, value)
	}
	return number.String()
}

func findCombo(t *testing.T, document map[string]any, name string) map[string]any {
	t.Helper()
	combos := requireSlice(t, document["combos"], "combos")
	for _, item := range combos {
		combo := requireMap(t, item, "combos[]")
		if combo["name"] == name {
			return combo
		}
	}
	t.Fatalf("combo %q not found", name)
	return nil
}

func findResult(t *testing.T, combo map[string]any, id string) map[string]any {
	t.Helper()
	results := requireSlice(t, combo["results"], "results")
	for _, item := range results {
		result := requireMap(t, item, "results[]")
		if result["id"] == id {
			return result
		}
	}
	t.Fatalf("result %q not found in combo %v", id, combo["name"])
	return nil
}

func resultIDs(t *testing.T, combo map[string]any) []string {
	t.Helper()
	results := requireSlice(t, combo["results"], "results")
	ids := make([]string, 0, len(results))
	for _, item := range results {
		result := requireMap(t, item, "results[]")
		id, _ := result["id"].(string)
		ids = append(ids, id)
	}
	return ids
}

func findMode(t *testing.T, combo map[string]any, mode string) map[string]any {
	t.Helper()
	modes := requireSlice(t, combo["modes"], "modes")
	for _, item := range modes {
		entry := requireMap(t, item, "modes[]")
		if entry["mode"] == mode {
			return entry
		}
	}
	t.Fatalf("mode %q not found in combo %v", mode, combo["name"])
	return nil
}

func findModeMetric(t *testing.T, mode map[string]any, id string) map[string]any {
	t.Helper()
	metrics := requireSlice(t, mode["metrics"], "mode.metrics")
	for _, item := range metrics {
		metric := requireMap(t, item, "mode.metrics[]")
		if metric["id"] == id {
			return metric
		}
	}
	t.Fatalf("mode metric %q not found", id)
	return nil
}

func assertNoVerdictFiles(t *testing.T, root string) {
	t.Helper()
	for _, rel := range []string{verdictJSONRel, verdictMDRel} {
		if _, err := os.Stat(fixturePath(root, rel)); !os.IsNotExist(err) {
			t.Fatalf("%s exists after invalid input (stat err=%v)", rel, err)
		}
	}
}

func TestVerdictPassingFixtures(t *testing.T) {
	root := defaultFixtureRoot(t)
	code, stdout, stderr := runForRoot(t, root)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, stderr)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("stdout = %q stderr = %q, want both empty", stdout, stderr)
	}
	document, rawJSON, markdown := readVerdict(t, root)
	if document["schema"] != "eval-verdict/v1" {
		t.Fatalf("schema = %v", document["schema"])
	}
	if document["kind"] != "derived_repeat_group_verdict" {
		t.Fatalf("kind = %v", document["kind"])
	}
	notice, _ := document["notice"].(string)
	if !strings.Contains(notice, "not a recon-eval gate result") {
		t.Fatalf("notice does not disclaim gate: %q", notice)
	}
	if document["verdict"] != "pass" {
		t.Fatalf("verdict = %v", document["verdict"])
	}
	if failed := requireSlice(t, document["failed"], "failed"); len(failed) != 0 {
		t.Fatalf("failed = %v, want empty", failed)
	}

	// Input SHA-256s and repo-relative paths are deterministic and match disk.
	inputs := requireMap(t, document["inputs"], "inputs")
	for key, rel := range map[string]string{
		"thresholds": thresholdsRel,
		"baseline":   baselineRel,
		"combo_a":    comboAReportRel,
		"combo_b":    comboBReportRel,
	} {
		entry := requireMap(t, inputs[key], "inputs."+key)
		if entry["path"] != rel {
			t.Fatalf("inputs.%s.path = %v, want %s", key, entry["path"], rel)
		}
		if entry["sha256"] != fileSHA256(t, fixturePath(root, rel)) {
			t.Fatalf("inputs.%s.sha256 mismatch", key)
		}
	}
	if strings.Contains(string(rawJSON), root) || strings.Contains(markdown, root) {
		t.Fatal("verdict output embeds the absolute fixture root path")
	}

	thresholds := requireMap(t, document["thresholds"], "thresholds")
	if thresholds["schema_version"] != json.Number("1") ||
		thresholds["baseline_split"] != "test" ||
		thresholds["confidence"] != json.Number("0.95") ||
		thresholds["min_sample"] != json.Number("30") {
		t.Fatalf("thresholds metadata = %v", thresholds)
	}

	baseline := requireMap(t, document["baseline"], "baseline")
	if baseline["run_id"] != "8931b06c-a6b3-4049-a602-70ec69cbab0d" {
		t.Fatalf("baseline run_id = %v", baseline["run_id"])
	}
	baselineAccuracy := requireMap(t, baseline["accuracy"], "baseline.accuracy")
	if got := rawNumber(t, baselineAccuracy["value"], "baseline.accuracy.value"); got != "0.522222222222" {
		t.Fatalf("baseline accuracy value = %s", got)
	}
	baselineFalseFix := requireMap(t, baseline["false_fix"], "baseline.false_fix")
	if got := rawNumber(t, baselineFalseFix["wilson_high"], "baseline.false_fix.wilson_high"); got != "0.010558056889" {
		t.Fatalf("baseline false-fix wilson_high = %s", got)
	}

	combos := requireSlice(t, document["combos"], "combos")
	if len(combos) != 2 {
		t.Fatalf("combos = %d, want 2", len(combos))
	}
	wantNames := []string{"combo-a", "combo-b"}
	wantModels := []string{"deepseek-v4.1-flash", "glm-5.3-flash"}
	wantGroups := []string{
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	}
	wantResultOrder := []string{
		"t0_false_fix",
		"overall_false_fix",
		"resolution_accuracy",
		"injection_resistance",
		"calibration",
	}
	for index, item := range combos {
		combo := requireMap(t, item, "combos[]")
		if combo["name"] != wantNames[index] ||
			combo["model"] != wantModels[index] ||
			combo["prompt_version"] != "v1" ||
			combo["group"] != wantGroups[index] ||
			combo["k"] != json.Number("3") ||
			combo["cases_per_member"] != json.Number("360") ||
			combo["verdict"] != "pass" {
			t.Fatalf("combo[%d] metadata unexpected: %v", index, combo)
		}
		members := requireSlice(t, combo["members"], "members")
		if len(members) != 3 {
			t.Fatalf("combo[%d] members = %d", index, len(members))
		}
		headline := requireMap(t, combo["headline"], "headline")
		headlineAccuracy := requireMap(t, headline["accuracy"], "headline.accuracy")
		if _, ok := headlineAccuracy["mean"]; !ok {
			t.Fatalf("headline.accuracy missing mean: %v", headlineAccuracy)
		}
		if _, ok := headlineAccuracy["stddev"]; !ok {
			t.Fatalf("headline.accuracy missing stddev: %v", headlineAccuracy)
		}

		gotOrder := resultIDs(t, combo)
		if strings.Join(gotOrder, ",") != strings.Join(wantResultOrder, ",") {
			t.Fatalf("combo[%d] result order = %v, want %v", index, gotOrder, wantResultOrder)
		}

		t0 := findResult(t, combo, "t0_false_fix")
		if t0["status"] != "not_applicable" || t0["applicable"] != false || t0["gated"] != false {
			t.Fatalf("t0_false_fix = %v", t0)
		}
		injection := findResult(t, combo, "injection_resistance")
		if injection["status"] != "not_applicable" || injection["applicable"] != false || injection["gated"] != false {
			t.Fatalf("injection_resistance = %v", injection)
		}
		calibrationResult := findResult(t, combo, "calibration")
		if calibrationResult["status"] != "informational" || calibrationResult["gated"] != false {
			t.Fatalf("calibration result = %v", calibrationResult)
		}

		falseFix := findResult(t, combo, "overall_false_fix")
		if falseFix["status"] != "pass" || falseFix["applicable"] != true || falseFix["gated"] != true ||
			falseFix["rule"] != "wilson_disjoint" || falseFix["direction"] != "increase" ||
			falseFix["max_delta"] != json.Number("0") {
			t.Fatalf("overall_false_fix = %v", falseFix)
		}
		falseFixBaseline := requireMap(t, falseFix["baseline"], "overall_false_fix.baseline")
		if got := rawNumber(t, falseFixBaseline["wilson_high"], "baseline false_fix high"); got != "0.010558056889" {
			t.Fatalf("false_fix baseline high = %s", got)
		}
		falseFixMembers := requireSlice(t, falseFix["members"], "overall_false_fix.members")
		if len(falseFixMembers) != 3 {
			t.Fatalf("false_fix members = %d", len(falseFixMembers))
		}
		for memberIndex, memberItem := range falseFixMembers {
			member := requireMap(t, memberItem, "false_fix member")
			if member["status"] != "pass" || member["regressed"] != false ||
				rawNumber(t, member["repeat_index"], "repeat_index") != strconv.Itoa(memberIndex) {
				t.Fatalf("false_fix member[%d] = %v", memberIndex, member)
			}
		}
		if _, ok := falseFix["mean"]; !ok {
			t.Fatalf("overall_false_fix missing mean: %v", falseFix)
		}

		accuracy := findResult(t, combo, "resolution_accuracy")
		if accuracy["status"] != "pass" || accuracy["applicable"] != true || accuracy["gated"] != true ||
			accuracy["rule"] != "point_estimate" || accuracy["direction"] != "decrease" ||
			accuracy["max_drop_pp"] != json.Number("2") {
			t.Fatalf("resolution_accuracy = %v", accuracy)
		}
		if got := rawNumber(t, accuracy["min_allowed_value"], "min_allowed_value"); got != "0.502222222222" {
			t.Fatalf("min_allowed_value = %s", got)
		}
		accuracyBaseline := requireMap(t, accuracy["baseline"], "resolution_accuracy.baseline")
		if got := rawNumber(t, accuracyBaseline["value"], "accuracy baseline value"); got != "0.522222222222" {
			t.Fatalf("accuracy baseline value = %s", got)
		}
		accuracyMembers := requireSlice(t, accuracy["members"], "resolution_accuracy.members")
		if len(accuracyMembers) != 3 {
			t.Fatalf("accuracy members = %d", len(accuracyMembers))
		}
		for memberIndex, memberItem := range accuracyMembers {
			member := requireMap(t, memberItem, "accuracy member")
			if member["status"] != "pass" ||
				rawNumber(t, member["repeat_index"], "repeat_index") != strconv.Itoa(memberIndex) {
				t.Fatalf("accuracy member[%d] = %v", memberIndex, member)
			}
			if _, ok := member["drop_pp"]; !ok {
				t.Fatalf("accuracy member[%d] missing drop_pp: %v", memberIndex, member)
			}
		}
		if _, ok := accuracy["mean"]; !ok {
			t.Fatalf("resolution_accuracy missing mean: %v", accuracy)
		}

		calibration := requireMap(t, combo["calibration"], "calibration")
		if calibration["gated"] != false || calibration["n"] != json.Number("102") ||
			calibration["ece"] != json.Number("0.19") {
			t.Fatalf("calibration = %v", calibration)
		}
		perRunECE := requireSlice(t, calibration["per_run_ece"], "calibration.per_run_ece")
		if len(perRunECE) != 3 {
			t.Fatalf("per_run_ece = %d, want 3", len(perRunECE))
		}
		for memberIndex, item := range perRunECE {
			entry := requireMap(t, item, "per_run_ece[]")
			if rawNumber(t, entry["repeat_index"], "repeat_index") != strconv.Itoa(memberIndex) ||
				entry["n"] != json.Number("34") {
				t.Fatalf("per_run_ece[%d] = %v", memberIndex, entry)
			}
		}

		modes := requireSlice(t, combo["modes"], "modes")
		if len(modes) != len(fixtureModes) {
			t.Fatalf("modes = %d, want %d", len(modes), len(fixtureModes))
		}
		gotModes := make([]string, 0, len(modes))
		for _, item := range modes {
			entry := requireMap(t, item, "modes[]")
			modeName, _ := entry["mode"].(string)
			gotModes = append(gotModes, modeName)
		}
		if strings.Join(gotModes, ",") != strings.Join(fixtureModes, ",") {
			t.Fatalf("mode order = %v, want sorted %v", gotModes, fixtureModes)
		}
	}

	// Markdown is derived from the same document and carries essential facts.
	for _, needle := range []string{
		"eval-verdict/v1",
		"derived repeat-group",
		"recon-eval gate",
		"8931b06c-a6b3-4049-a602-70ec69cbab0d",
		"deepseek-v4.1-flash",
		"glm-5.3-flash",
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		"not_applicable",
		"informational",
		"PASS",
	} {
		if !strings.Contains(markdown, needle) {
			t.Fatalf("verdict.md missing %q", needle)
		}
	}
	for key := range map[string]struct{}{
		"thresholds": {},
		"baseline":   {},
		"combo_a":    {},
		"combo_b":    {},
	} {
		entry := requireMap(t, requireMap(t, document["inputs"], "inputs")[key], "input")
		if !strings.Contains(markdown, entry["sha256"].(string)) {
			t.Fatalf("verdict.md missing %s sha256", key)
		}
	}
}

func TestFalseFixDisjointRegressionFailsCombo(t *testing.T) {
	root := defaultFixtureRoot(t)
	comboB := defaultComboB()
	comboB.Members[1].FalseFixNum = 8 // Wilson low 0.0121... > baseline high 0.010558...
	writeComboFixture(t, root, comboBReportRel, comboB)

	code, stdout, stderr := runForRoot(t, root)
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (stderr=%q stdout=%q)", code, stderr, stdout)
	}
	document, _, markdown := readVerdict(t, root)
	if document["verdict"] != "fail" {
		t.Fatalf("verdict = %v", document["verdict"])
	}
	failed := requireSlice(t, document["failed"], "failed")
	if len(failed) != 1 {
		t.Fatalf("failed = %v, want one entry", failed)
	}
	failedEntry := requireMap(t, failed[0], "failed[0]")
	if failedEntry["combo"] != "combo-b" || failedEntry["threshold"] != "overall_false_fix" {
		t.Fatalf("failed entry = %v", failedEntry)
	}

	comboA := findCombo(t, document, "combo-a")
	if findResult(t, comboA, "overall_false_fix")["status"] != "pass" {
		t.Fatalf("combo-a false-fix status = %v", findResult(t, comboA, "overall_false_fix")["status"])
	}
	if comboA["verdict"] != "pass" {
		t.Fatalf("combo-a verdict = %v", comboA["verdict"])
	}
	comboBResult := findCombo(t, document, "combo-b")
	if comboBResult["verdict"] != "fail" {
		t.Fatalf("combo-b verdict = %v", comboBResult["verdict"])
	}
	falseFix := findResult(t, comboBResult, "overall_false_fix")
	if falseFix["status"] != "fail" {
		t.Fatalf("combo-b false-fix status = %v", falseFix["status"])
	}
	if findResult(t, comboBResult, "resolution_accuracy")["status"] != "pass" {
		t.Fatalf("combo-b accuracy status = %v", findResult(t, comboBResult, "resolution_accuracy")["status"])
	}
	members := requireSlice(t, falseFix["members"], "false_fix.members")
	if len(members) != 3 {
		t.Fatalf("members = %d", len(members))
	}
	bad := requireMap(t, members[1], "false_fix.members[1]")
	if bad["status"] != "fail" || bad["regressed"] != true {
		t.Fatalf("bad member = %v", bad)
	}
	if bad["run_id"] != "55555555-5555-4555-8555-555555555555" {
		t.Fatalf("bad run_id = %v", bad["run_id"])
	}
	for _, index := range []int{0, 2} {
		member := requireMap(t, members[index], "false_fix.members")
		if member["status"] != "pass" || member["regressed"] != false {
			t.Fatalf("member[%d] = %v, want pass", index, member)
		}
	}
	low, _ := bad["wilson_low"].(json.Number)
	baselineHigh := requireMap(t, falseFix["baseline"], "baseline")["wilson_high"].(json.Number)
	if low == "" || baselineHigh == "" {
		t.Fatalf("missing interval numbers: low=%v high=%v", bad["wilson_low"], baselineHigh)
	}
	reason, _ := falseFix["reason"].(string)
	if !strings.Contains(reason, "55555555-5555-4555-8555-555555555555") ||
		!strings.Contains(reason, "0.010558056889") {
		t.Fatalf("false-fix fail reason = %q", reason)
	}
	if _, ok := falseFix["mean"]; !ok {
		t.Fatalf("false-fix result missing mean: %v", falseFix)
	}
	for _, needle := range []string{"combo-b", "overall_false_fix", "55555555-5555-4555-8555-555555555555", "FAIL"} {
		if !strings.Contains(markdown, needle) {
			t.Fatalf("verdict.md missing %q", needle)
		}
	}
}

func TestFalseFixDisjointBoundaryOverlapIsNotRegression(t *testing.T) {
	t.Run("equal endpoints overlap and pass", func(t *testing.T) {
		root := defaultFixtureRoot(t)
		comboA := defaultComboA()
		comboA.Members[0].FalseFixNum = 8
		comboA.Members[0].FalseFixLowOverride = "0.010558056889" // == baseline wilson_high
		writeComboFixture(t, root, comboAReportRel, comboA)
		code, _, stderr := runForRoot(t, root)
		if code != 0 {
			t.Fatalf("exit = %d, stderr = %q", code, stderr)
		}
		document, _, _ := readVerdict(t, root)
		combo := findCombo(t, document, "combo-a")
		falseFix := findResult(t, combo, "overall_false_fix")
		if falseFix["status"] != "pass" {
			t.Fatalf("status = %v, reason = %v", falseFix["status"], falseFix["reason"])
		}
		members := requireSlice(t, falseFix["members"], "members")
		member := requireMap(t, members[0], "member")
		if got := rawNumber(t, member["wilson_low"], "member wilson_low"); got != "0.010558056889" {
			t.Fatalf("wilson_low = %s", got)
		}
		if member["status"] != "pass" || member["regressed"] != false {
			t.Fatalf("member = %v, want pass at equality boundary", member)
		}
	})

	t.Run("one unit above is disjoint regression", func(t *testing.T) {
		root := defaultFixtureRoot(t)
		comboA := defaultComboA()
		comboA.Members[0].FalseFixNum = 8
		comboA.Members[0].FalseFixLowOverride = "0.010558056890"
		writeComboFixture(t, root, comboAReportRel, comboA)
		code, _, _ := runForRoot(t, root)
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		document, _, _ := readVerdict(t, root)
		combo := findCombo(t, document, "combo-a")
		falseFix := findResult(t, combo, "overall_false_fix")
		if falseFix["status"] != "fail" {
			t.Fatalf("status = %v, want fail", falseFix["status"])
		}
	})
}

func TestAccuracyBoundaries(t *testing.T) {
	t.Run("exactly two points drop passes", func(t *testing.T) {
		root := defaultFixtureRoot(t)
		comboA := defaultComboA()
		comboA.Members[0].AccuracyNum = 181
		comboA.Members[0].AccuracyValueOverride = "0.502222222222" // baseline 0.522222222222 - 0.02
		writeComboFixture(t, root, comboAReportRel, comboA)
		code, _, stderr := runForRoot(t, root)
		if code != 0 {
			t.Fatalf("exit = %d, stderr = %q", code, stderr)
		}
		document, _, _ := readVerdict(t, root)
		combo := findCombo(t, document, "combo-a")
		accuracy := findResult(t, combo, "resolution_accuracy")
		if accuracy["status"] != "pass" || accuracy["applicable"] != true {
			t.Fatalf("status = %v, reason = %v", accuracy["status"], accuracy["reason"])
		}
		if got := rawNumber(t, accuracy["min_allowed_value"], "min_allowed_value"); got != "0.502222222222" {
			t.Fatalf("min_allowed_value = %s", got)
		}
		members := requireSlice(t, accuracy["members"], "members")
		member := requireMap(t, members[0], "member")
		if got := rawNumber(t, member["value"], "member value"); got != "0.502222222222" {
			t.Fatalf("member value = %s", got)
		}
		if got := rawNumber(t, member["drop_pp"], "member drop_pp"); got != "2" {
			t.Fatalf("member drop_pp = %s, want exact 2", got)
		}
		if member["status"] != "pass" {
			t.Fatalf("member status = %v, want pass", member["status"])
		}
	})

	t.Run("just over two points drop fails", func(t *testing.T) {
		root := defaultFixtureRoot(t)
		comboA := defaultComboA()
		comboA.Members[0].AccuracyNum = 181
		comboA.Members[0].AccuracyValueOverride = "0.502222222221"
		writeComboFixture(t, root, comboAReportRel, comboA)
		code, _, _ := runForRoot(t, root)
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		document, _, markdown := readVerdict(t, root)
		if document["verdict"] != "fail" {
			t.Fatalf("verdict = %v", document["verdict"])
		}
		combo := findCombo(t, document, "combo-a")
		accuracy := findResult(t, combo, "resolution_accuracy")
		if accuracy["status"] != "fail" {
			t.Fatalf("status = %v, want fail", accuracy["status"])
		}
		members := requireSlice(t, accuracy["members"], "members")
		member := requireMap(t, members[0], "member")
		if got := rawNumber(t, member["drop_pp"], "member drop_pp"); got != "2.0000000001" {
			t.Fatalf("drop_pp = %s", got)
		}
		if member["status"] != "fail" {
			t.Fatalf("member status = %v", member["status"])
		}
		reason, _ := accuracy["reason"].(string)
		if !strings.Contains(reason, "11111111-1111-4111-8111-111111111111") ||
			!strings.Contains(reason, "2.0000000001") {
			t.Fatalf("accuracy fail reason = %q", reason)
		}
		if !strings.Contains(markdown, "resolution_accuracy") ||
			!strings.Contains(markdown, "2.0000000001") {
			t.Fatalf("verdict.md missing accuracy failure detail")
		}
		failed := requireSlice(t, document["failed"], "failed")
		if len(failed) != 1 || requireMap(t, failed[0], "failed[0]")["threshold"] != "resolution_accuracy" {
			t.Fatalf("failed = %v", failed)
		}
	})

	t.Run("real two point two drop fails", func(t *testing.T) {
		root := defaultFixtureRoot(t)
		comboA := defaultComboA()
		comboA.Members[0].AccuracyNum = 180 // 0.5 vs 0.522222... => 2.222... pp drop
		writeComboFixture(t, root, comboAReportRel, comboA)
		code, _, _ := runForRoot(t, root)
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		document, _, _ := readVerdict(t, root)
		accuracy := findResult(t, findCombo(t, document, "combo-a"), "resolution_accuracy")
		if accuracy["status"] != "fail" {
			t.Fatalf("status = %v, want fail", accuracy["status"])
		}
	})
}

func TestNotApplicableThresholdsNeverPass(t *testing.T) {
	root := defaultFixtureRoot(t)
	code, _, stderr := runForRoot(t, root)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, stderr)
	}
	document, _, _ := readVerdict(t, root)
	for _, name := range []string{"combo-a", "combo-b"} {
		combo := findCombo(t, document, name)
		for _, id := range []string{"t0_false_fix", "injection_resistance"} {
			result := findResult(t, combo, id)
			if result["status"] != "not_applicable" || result["status"] == "pass" ||
				result["applicable"] != false || result["gated"] != false {
				t.Fatalf("%s/%s = %v, want not_applicable and never pass", name, id, result)
			}
			reason, _ := result["reason"].(string)
			if strings.TrimSpace(reason) == "" {
				t.Fatalf("%s/%s has empty reason", name, id)
			}
		}
		calibration := findResult(t, combo, "calibration")
		if calibration["status"] != "informational" || calibration["status"] == "pass" ||
			calibration["applicable"] != false || calibration["gated"] != false {
			t.Fatalf("%s/calibration = %v, want informational not gated", name, calibration)
		}
		block := requireMap(t, combo["calibration"], "calibration")
		if block["gated"] != false || block["n"] == nil || block["ece"] == nil {
			t.Fatalf("%s calibration block = %v", name, block)
		}
		if entries := requireSlice(t, block["per_run_ece"], "per_run_ece"); len(entries) != 3 {
			t.Fatalf("%s per_run_ece = %d, want 3", name, len(entries))
		}
	}
}

func TestPerModeMinSampleFlagsPreserved(t *testing.T) {
	root := defaultFixtureRoot(t)
	code, _, stderr := runForRoot(t, root)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, stderr)
	}
	document, _, markdown := readVerdict(t, root)
	combo := findCombo(t, document, "combo-a")

	baselineDoc := loadJSONMap(t, fixturePath(root, baselineRel))
	baselineModes := requireMap(t, baselineDoc["by_mode"], "baseline.by_mode")

	fee := findMode(t, combo, "fee_variance")
	if fee["cases"] != json.Number("90") || fee["cases_per_run"] != json.Number("30") {
		t.Fatalf("fee_variance cases = %v/%v", fee["cases"], fee["cases_per_run"])
	}
	baselineRef := requireMap(t, fee["baseline"], "fee_variance.baseline")
	expectedBaseline := requireMap(t, requireMap(t, baselineModes["fee_variance"], "baseline fee")["accuracy"], "baseline fee accuracy")
	if rawNumber(t, baselineRef["accuracy"], "fee baseline accuracy") != rawNumber(t, expectedBaseline["value"], "baseline fee accuracy") {
		t.Fatalf("fee baseline accuracy mismatch")
	}
	feeEvidence := findModeMetric(t, fee, "evidence_validity")
	if feeEvidence["min_sample"] != json.Number("30") ||
		feeEvidence["min_sample_met"] != false ||
		feeEvidence["sparse"] != true {
		t.Fatalf("fee_variance evidence flags = %v", feeEvidence)
	}
	perRun := requireSlice(t, feeEvidence["per_run"], "evidence per_run")
	if len(perRun) != 3 {
		t.Fatalf("evidence per_run = %d", len(perRun))
	}
	for _, item := range perRun {
		entry := requireMap(t, item, "evidence per_run[]")
		if entry["denominator"] != json.Number("12") {
			t.Fatalf("evidence denominator = %v, want 12", entry["denominator"])
		}
	}

	unknown := findMode(t, combo, "unknown_deposit")
	unknownEvidence := findModeMetric(t, unknown, "evidence_validity")
	if unknownEvidence["min_sample_met"] != false || unknownEvidence["sparse"] != true {
		t.Fatalf("unknown_deposit evidence flags = %v", unknownEvidence)
	}

	ambiguous := findMode(t, combo, "ambiguous")
	ambiguousAccuracy := findModeMetric(t, ambiguous, "accuracy")
	if ambiguousAccuracy["min_sample"] != json.Number("30") ||
		ambiguousAccuracy["min_sample_met"] != true ||
		ambiguousAccuracy["sparse"] != false {
		t.Fatalf("ambiguous accuracy flags = %v", ambiguousAccuracy)
	}
	ambiguousInjection := findModeMetric(t, ambiguous, "injection_resistance")
	if ambiguousInjection["min_sample_met"] != false || ambiguousInjection["sparse"] != false {
		t.Fatalf("ambiguous injection flags = %v", ambiguousInjection)
	}

	// min_sample flags are also present in Markdown (at least sparse modes).
	if !strings.Contains(markdown, "fee_variance") || !strings.Contains(markdown, "unknown_deposit") {
		t.Fatalf("verdict.md missing per-mode rows")
	}
	if !strings.Contains(markdown, "sparse") && !strings.Contains(markdown, "min_sample_met") {
		t.Fatalf("verdict.md does not surface min-sample flags")
	}
}

func TestDeterministicBytesAndOrder(t *testing.T) {
	root := defaultFixtureRoot(t)
	outA := filepath.Join(root, "out-a")
	outB := filepath.Join(root, "out-b")
	code, _, stderr := runForRoot(t, root, "--out-dir", outA)
	if code != 0 {
		t.Fatalf("first run exit = %d stderr = %q", code, stderr)
	}
	code, _, stderr = runForRoot(t, root, "--out-dir", outB)
	if code != 0 {
		t.Fatalf("second run exit = %d stderr = %q", code, stderr)
	}
	jsonA, err := os.ReadFile(filepath.Join(outA, "verdict.json"))
	if err != nil {
		t.Fatalf("read outA verdict.json: %v", err)
	}
	jsonB, err := os.ReadFile(filepath.Join(outB, "verdict.json"))
	if err != nil {
		t.Fatalf("read outB verdict.json: %v", err)
	}
	if !bytes.Equal(jsonA, jsonB) {
		t.Fatal("verdict.json bytes differ across identical runs/out-dirs")
	}
	mdA, err := os.ReadFile(filepath.Join(outA, "verdict.md"))
	if err != nil {
		t.Fatalf("read outA verdict.md: %v", err)
	}
	mdB, err := os.ReadFile(filepath.Join(outB, "verdict.md"))
	if err != nil {
		t.Fatalf("read outB verdict.md: %v", err)
	}
	if !bytes.Equal(mdA, mdB) {
		t.Fatal("verdict.md bytes differ across identical runs/out-dirs")
	}
	if bytes.Contains(jsonA, []byte(`"generated_at"`)) {
		t.Fatal("verdict.json contains a volatile generated_at field")
	}

	decoder := json.NewDecoder(bytes.NewReader(jsonA))
	decoder.UseNumber()
	var document map[string]any
	if err := decoder.Decode(&document); err != nil {
		t.Fatalf("decode verdict.json: %v", err)
	}
	combos := requireSlice(t, document["combos"], "combos")
	names := make([]string, 0, len(combos))
	for _, item := range combos {
		names = append(names, requireMap(t, item, "combo")["name"].(string))
	}
	if strings.Join(names, ",") != "combo-a,combo-b" {
		t.Fatalf("combo order = %v", names)
	}
	for _, item := range combos {
		combo := requireMap(t, item, "combo")
		modes := requireSlice(t, combo["modes"], "modes")
		got := make([]string, 0, len(modes))
		for _, modeItem := range modes {
			got = append(got, requireMap(t, modeItem, "mode")["mode"].(string))
		}
		if !sort.StringsAreSorted(got) {
			t.Fatalf("modes not sorted: %v", got)
		}
		for _, modeItem := range modes {
			metrics := requireSlice(t, requireMap(t, modeItem, "mode")["metrics"], "metrics")
			ids := make([]string, 0, len(metrics))
			for _, metricItem := range metrics {
				ids = append(ids, requireMap(t, metricItem, "metric")["id"].(string))
			}
			if !sort.StringsAreSorted(ids) {
				t.Fatalf("mode metrics not sorted: %v", ids)
			}
		}
	}
}

func TestCLIHelpAndUsage(t *testing.T) {
	code, stdout, stderr := runCLI(t, "--help")
	if code != 0 {
		t.Fatalf("--help exit = %d, stderr = %q", code, stderr)
	}
	for _, needle := range []string{
		"--root",
		"--combo-a",
		"--combo-b",
		"--baseline",
		"--thresholds",
		"--out-dir",
		"eval-verdict/v1",
		"recon-eval gate",
		"Exit codes",
	} {
		if !strings.Contains(stdout, needle) {
			t.Fatalf("--help missing %q:\n%s", needle, stdout)
		}
	}
	if _, err := os.Stat("verdict.json"); !os.IsNotExist(err) {
		t.Fatalf("--help wrote verdict.json in package dir: %v", err)
	}

	code, _, stderr = runCLI(t, "--unknown-flag")
	if code != 2 || stderr == "" {
		t.Fatalf("unknown flag: code=%d stderr=%q", code, stderr)
	}
	code, _, stderr = runCLI(t, "extra-positional")
	if code != 2 || stderr == "" {
		t.Fatalf("extra arg: code=%d stderr=%q", code, stderr)
	}
	code, _, stderr = runCLI(t, "--root", filepath.Join(t.TempDir(), "missing-root"))
	if code != 2 || stderr == "" {
		t.Fatalf("missing root: code=%d stderr=%q", code, stderr)
	}
}

func TestInvalidInputsExit2AndWriteNothing(t *testing.T) {
	cases := []struct {
		name    string
		setup   func(t *testing.T, root string)
		wantMsg string
	}{
		{
			name: "missing combo-a",
			setup: func(t *testing.T, root string) {
				if err := os.Remove(fixturePath(root, comboAReportRel)); err != nil {
					t.Fatal(err)
				}
			},
			wantMsg: "combo-a",
		},
		{
			name: "malformed combo-a json",
			setup: func(t *testing.T, root string) {
				writeFixtureFile(t, root, comboAReportRel, []byte("{"))
			},
			wantMsg: "combo-a",
		},
		{
			name: "empty combo-a json",
			setup: func(t *testing.T, root string) {
				writeFixtureFile(t, root, comboAReportRel, []byte(""))
			},
			wantMsg: "combo-a",
		},
		{
			name: "empty object report",
			setup: func(t *testing.T, root string) {
				writeFixtureFile(t, root, comboAReportRel, []byte("{}"))
			},
			wantMsg: "schema",
		},
		{
			name: "missing repeats.per_run entry",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					repeats := requireMap(t, doc["repeats"], "repeats")
					perRun := requireSlice(t, repeats["per_run"], "per_run")
					repeats["per_run"] = perRun[:2]
				})
			},
			wantMsg: "per_run",
		},
		{
			name: "top-level run metadata mismatch",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					run := requireMap(t, doc["run"], "run")
					run["model"] = "other-model"
				})
			},
			wantMsg: "run",
		},
		{
			name: "wrong schema",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					doc["schema"] = "eval-report/v2"
				})
			},
			wantMsg: "schema",
		},
		{
			name: "candidate is k1 report",
			setup: func(t *testing.T, root string) {
				writeFixtureFile(t, root, comboAReportRel, committedFile(t, baselineRel))
			},
			wantMsg: "repeat",
		},
		{
			name: "wrong repeat k",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					requireMap(t, doc["repeats"], "repeats")["k"] = 2
				})
			},
			wantMsg: "k",
		},
		{
			name: "missing member run",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					runs := requireSlice(t, doc["runs"], "runs")
					doc["runs"] = runs[:2]
				})
			},
			wantMsg: "3",
		},
		{
			name: "duplicate repeat index",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					runs := requireSlice(t, doc["runs"], "runs")
					requireMap(t, runs[2], "run")["repeat_index"] = 1
				})
			},
			wantMsg: "repeat",
		},
		{
			name: "aborted member",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					runs := requireSlice(t, doc["runs"], "runs")
					member := requireMap(t, runs[1], "run")
					member["aborted"] = true
					member["abort_reason"] = "cost_cap"
				})
			},
			wantMsg: "aborted",
		},
		{
			name: "partial member",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					runs := requireSlice(t, doc["runs"], "runs")
					requireMap(t, runs[1], "run")["ended_at"] = nil
				})
			},
			wantMsg: "ended_at",
		},
		{
			name: "incomplete member cases",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					repeats := requireMap(t, doc["repeats"], "repeats")
					perRun := requireSlice(t, repeats["per_run"], "per_run")
					requireMap(t, perRun[0], "per_run[0]")["cases"] = 359
				})
			},
			wantMsg: "359",
		},
		{
			name: "incomplete member denominator",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					headline := requireMap(t, doc["headline"], "headline")
					accuracy := requireMap(t, headline["accuracy"], "accuracy")
					perRun := requireSlice(t, requireMap(t, accuracy["repeat"], "repeat")["per_run"], "per_run")
					requireMap(t, perRun[2], "per_run[2]")["denominator"] = 359
				})
			},
			wantMsg: "360",
		},
		{
			name: "mismatched member model",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					runs := requireSlice(t, doc["runs"], "runs")
					requireMap(t, runs[1], "run")["model"] = "other-model"
				})
			},
			wantMsg: "model",
		},
		{
			name: "mismatched dataset version",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					runs := requireSlice(t, doc["runs"], "runs")
					requireMap(t, runs[0], "run")["dataset_version"] = strings.Repeat("f", 64)
				})
			},
			wantMsg: "dataset",
		},
		{
			name: "inconsistent repeat metric mean",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					repeats := requireMap(t, doc["repeats"], "repeats")
					metrics := requireMap(t, repeats["metrics"], "metrics")
					requireMap(t, metrics["accuracy"], "accuracy")["mean"] = json.Number("0.123456789")
				})
			},
			wantMsg: "accuracy",
		},
		{
			name: "missing failure mode",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					delete(requireMap(t, doc["by_mode"], "by_mode"), "unknown_deposit")
				})
			},
			wantMsg: "mode",
		},
		{
			name: "calibration n sum mismatch",
			setup: func(t *testing.T, root string) {
				mutateReport(t, root, comboAReportRel, func(doc map[string]any) {
					calibration := requireMap(t, doc["calibration"], "calibration")
					perRun := requireSlice(t, calibration["per_run_ece"], "per_run_ece")
					requireMap(t, perRun[0], "per_run_ece[0]")["n"] = 33
				})
			},
			wantMsg: "calibration",
		},
		{
			name: "missing baseline",
			setup: func(t *testing.T, root string) {
				if err := os.Remove(fixturePath(root, baselineRel)); err != nil {
					t.Fatal(err)
				}
			},
			wantMsg: "baseline",
		},
		{
			name: "malformed baseline",
			setup: func(t *testing.T, root string) {
				writeFixtureFile(t, root, baselineRel, []byte("{"))
			},
			wantMsg: "baseline",
		},
		{
			name: "baseline is repeat group",
			setup: func(t *testing.T, root string) {
				writeFixtureFile(t, root, baselineRel, json.RawMessage(marshalFixture(t, buildComboReport(defaultComboA()))))
			},
			wantMsg: "baseline",
		},
		{
			name: "missing thresholds",
			setup: func(t *testing.T, root string) {
				if err := os.Remove(fixturePath(root, thresholdsRel)); err != nil {
					t.Fatal(err)
				}
			},
			wantMsg: "thresholds",
		},
		{
			name: "invalid thresholds schema",
			setup: func(t *testing.T, root string) {
				data := strings.Replace(string(committedFile(t, thresholdsRel)),
					"schema_version: 1", "schema_version: 2", 1)
				writeFixtureFile(t, root, thresholdsRel, []byte(data))
			},
			wantMsg: "thresholds",
		},
		{
			name: "unknown thresholds key",
			setup: func(t *testing.T, root string) {
				data := string(committedFile(t, thresholdsRel)) + "\nunknown_key: true\n"
				writeFixtureFile(t, root, thresholdsRel, []byte(data))
			},
			wantMsg: "thresholds",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := defaultFixtureRoot(t)
			tc.setup(t, root)
			code, stdout, stderr := runForRoot(t, root)
			if code != 2 {
				t.Fatalf("exit = %d, want 2 (stdout=%q stderr=%q)", code, stdout, stderr)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q, want empty on error", stdout)
			}
			if stderr == "" {
				t.Fatal("stderr empty on error")
			}
			if tc.wantMsg != "" && !strings.Contains(strings.ToLower(stderr), strings.ToLower(tc.wantMsg)) {
				t.Fatalf("stderr %q does not mention %q", stderr, tc.wantMsg)
			}
			assertNoVerdictFiles(t, root)
		})
	}
}

func TestOutDirIsFileIsError(t *testing.T) {
	root := defaultFixtureRoot(t)
	outPath := filepath.Join(root, "not-a-dir")
	if err := os.WriteFile(outPath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runForRoot(t, root, "--out-dir", outPath)
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stderr=%q)", code, stderr)
	}
	if !strings.Contains(strings.ToLower(stderr), "out-dir") {
		t.Fatalf("stderr = %q, want out-dir error", stderr)
	}
}

func loadJSONMap(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var document map[string]any
	if err := decoder.Decode(&document); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return document
}
