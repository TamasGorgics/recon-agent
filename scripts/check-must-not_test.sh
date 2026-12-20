#!/bin/sh
# Hermetic self-test for scripts/check-must-not.sh (M6-04).
#
# Every fixture is built under a temporary directory, the checker is invoked on
# that fixture root, and negative cases assert the expected diagnostic text (not
# merely a non-zero exit). No repository file is modified; no network or
# database is used.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
CHECKER="$ROOT/scripts/check-must-not.sh"

TMP=$(mktemp -d "${TMPDIR:-/tmp}/recon-must-not-test.XXXXXX")
cleanup() {
	rm -rf "$TMP"
}
trap cleanup EXIT INT TERM

CURRENT=""
CASE_DIR=""
RC=0
OUT=""
ERR=""

fail() {
	printf 'FAIL %s: %s\n' "$CURRENT" "$*" >&2
	printf '%s\n' '--- stdout ---' >&2
	printf '%s\n' "$OUT" >&2
	printf '%s\n' '--- stderr ---' >&2
	printf '%s\n' "$ERR" >&2
	exit 1
}

new_case() {
	CURRENT=$1
	CASE_DIR="$TMP/$1"
	rm -rf "$CASE_DIR"
	mkdir -p "$CASE_DIR/docs"
	OUT=""
	ERR=""
	RC=0
}

write_file() {
	rel=$1
	dir=$(dirname "$CASE_DIR/$rel")
	mkdir -p "$dir"
	cat > "$CASE_DIR/$rel"
}

run_checker_args() {
	if "$CHECKER" "$@" >"$TMP/out" 2>"$TMP/err"; then
		RC=0
	else
		RC=$?
	fi
	OUT=$(cat "$TMP/out")
	ERR=$(cat "$TMP/err")
}

run_checker() {
	run_checker_args "$CASE_DIR"
}

expect_ok() {
	CURRENT=$1
	summary_needle=${2:-}
	run_checker
	[ "$RC" -eq 0 ] || fail "exit $RC, want 0"
	[ -z "$ERR" ] || fail "stderr must be empty on success"
	[ -n "$OUT" ] || fail "stdout summary line is missing"
	lines=$(printf '%s\n' "$OUT" | wc -l | tr -d ' ')
	[ "$lines" -eq 1 ] || fail "stdout summary must be one line, got $lines"
	printf '%s\n' "$OUT" | grep -Eq \
		'^must-not-check: OK claims=[0-9]+ check_ids=[0-9]+ test_citations=[0-9]+ links=[0-9]+ indexed_tests=[0-9]+$' ||
		fail "stdout summary shape is wrong: $OUT"
	if [ -n "$summary_needle" ]; then
		case "$OUT" in
		*"$summary_needle"*) ;;
		*) fail "stdout summary missing expected text: $summary_needle (got: $OUT)" ;;
		esac
	fi
	printf 'PASS %s\n' "$CURRENT"
}

expect_fail() {
	CURRENT=$1
	want_rc=$2
	needle=$3
	run_checker
	[ "$RC" -eq "$want_rc" ] || fail "exit $RC, want $want_rc"
	[ -z "$OUT" ] || fail "failure wrote to stdout: $OUT"
	[ -n "$ERR" ] || fail "failure wrote no diagnostic to stderr"
	if [ -n "$needle" ]; then
		case "$ERR" in
		*"$needle"*) ;;
		*) fail "stderr missing expected diagnostic: $needle" ;;
		esac
	fi
	printf 'PASS %s\n' "$CURRENT"
}

# ---------------------------------------------------------------------------
# Shared fixture builders.
# ---------------------------------------------------------------------------

write_base_scripts() {
	write_file scripts/check-must-not.sh <<'EOF'
#!/bin/sh
exit 0
EOF
	write_file scripts/depguard-negative.sh <<'EOF'
#!/bin/sh
exit 0
EOF
	write_file scripts/ghost.sh <<'EOF'
#!/bin/sh
exit 0
EOF
}

write_base_tests() {
	write_file internal/pkg/unique_test.go <<'EOF'
package pkg

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
	write_file internal/pkg/other_test.go <<'EOF'
package pkg

import "testing"

func TestFileLinked(t *testing.T) {}
EOF
	write_file internal/agent/proposal/schemas_test.go <<'EOF'
package proposal

import "testing"

func TestAgentToolSchemasCannotChooseTier(t *testing.T) {}
func TestProposalSchemaRejections(t *testing.T) {}
EOF
	write_file internal/dashboards/provisioning_test.go <<'EOF'
package dashboards

import "testing"

func TestM504Provisioning(t *testing.T) {
	t.Run("compose", func(t *testing.T) {})
}
EOF
	write_file internal/agent/redteam_integration_test.go <<'EOF'
//go:build integration

package agent

import "testing"

func TestRedTeamAgentRoleCannotWriteLedger(t *testing.T) {}
EOF
}

write_base_registry() {
	write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
# Registry fixture: comments and helper definitions must not register checks.
# check_script ghost scripts/ghost.sh
check_script() { :; }
check_unit() { :; }
check_integration() { :; }
check_script doc-contract scripts/check-must-not.sh
check_script depguard scripts/depguard-negative.sh
check_unit tier-schema ./internal/agent/proposal TestAgentToolSchemasCannotChooseTier TestProposalSchemaRejections
check_unit compose-network ./internal/dashboards TestM504Provisioning/compose
check_unit unique-row ./internal/pkg TestUniqueBare
check_unit file-linked ./internal/pkg TestFileLinked
check_integration roles ./internal/agent TestRedTeamAgentRoleCannotWriteLedger
EOF
}

write_min_registry() {
	write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
EOF
}

write_base_doc() {
	write_file docs/what-the-agent-must-not-do.md <<'EOF'
# What the agent must not do

This page states what the agent must not do and names a check for every sentence; `doc-contract` verifies the claims.

| Claim | Check |
|---|---|
| Agent role cannot write ledger tables. | `roles` and `TestRedTeamAgentRoleCannotWriteLedger` |
| Tier is chosen by policy. | `tier-schema` `TestAgentToolSchemasCannotChooseTier` `TestProposalSchemaRejections` |

Claim | Check
--- | ---
Worker network boundary. | `compose-network` `TestM504Provisioning/compose`
Unique bare citation. | `TestUniqueBare`
File-linked citation. | [`TestFileLinked`](../internal/pkg/other_test.go)
EOF
}

write_base() {
	write_base_scripts
	write_base_tests
	write_base_registry
	write_base_doc
}

write_min_fixture() {
	write_base_scripts
	write_min_registry
}

# ---------------------------------------------------------------------------
# Core valid document, missing doc, usage/IO.
# ---------------------------------------------------------------------------

# Case 1: valid doc with prose, leading-pipe and pipe-less tables, check IDs,
# unique bare tests, file-linked citation, subtest citation and build-tagged test.
new_case valid-doc
write_base
expect_ok valid-doc \
	'must-not-check: OK claims=5 check_ids=7 test_citations=6 links=1 indexed_tests=6'

# Case 2: missing document.
new_case missing-doc
write_base_scripts
write_base_tests
write_base_registry
expect_fail missing-doc 1 'docs/what-the-agent-must-not-do.md:0: missing document'

# Case 3: usage error (more than one argument) exits 2.
new_case usage-two-args
run_checker_args "$CASE_DIR" "$CASE_DIR"
[ "$RC" -eq 2 ] || fail "exit $RC, want 2"
[ -z "$OUT" ] || fail "usage error wrote to stdout: $OUT"
[ -n "$ERR" ] || fail "usage error wrote no stderr diagnostic"
case "$ERR" in
*usage:*) ;;
*) fail "usage error missing usage diagnostic" ;;
esac
printf 'PASS %s\n' "$CURRENT"

# Case 4: non-directory root is an IO/usage error (exit 2).
new_case root-not-directory
write_file not-a-dir <<'EOF'
not a directory
EOF
run_checker_args "$CASE_DIR/not-a-dir"
[ "$RC" -eq 2 ] || fail "exit $RC, want 2"
[ -z "$OUT" ] || fail "root error wrote to stdout: $OUT"
[ -n "$ERR" ] || fail "root error wrote no stderr diagnostic"
case "$ERR" in
*"not a directory"*) ;;
*) fail "root error missing 'not a directory' diagnostic" ;;
esac
printf 'PASS %s\n' "$CURRENT"

# ---------------------------------------------------------------------------
# Prose sentences and lists.
# ---------------------------------------------------------------------------

# Case 5: prose sentence without any check reference fails.
new_case prose-sentence-without-check
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

This sentence has no check reference.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail prose-sentence-without-check 1 \
	'docs/what-the-agent-must-not-do.md:3: sentence has no check reference'

# Case 5b: sentence splitting catches a second unchecked sentence.
new_case prose-second-sentence-without-check
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

This names `doc-contract`. This second sentence is unchecked.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail prose-second-sentence-without-check 1 \
	'docs/what-the-agent-must-not-do.md:3: sentence has no check reference'

# Case 5c: list items are parsed as sentence chunks.
new_case list-item-without-check
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

- This list item has no check.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail list-item-without-check 1 \
	'docs/what-the-agent-must-not-do.md:3: sentence has no check reference'

# Case 5d: headings are exempt from the sentence rule.
new_case heading-exempt
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

## Boundary heading with no check

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_ok heading-exempt \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=0 indexed_tests=0'

# Case 5e: an unregistered backticked token does not count as a check reference.
new_case prose-unregistered-id-only
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

This intro names `no-such-check` only.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail prose-unregistered-id-only 1 \
	'docs/what-the-agent-must-not-do.md:3: sentence has no check reference'

# ---------------------------------------------------------------------------
# Table cells, entities, and headers.
# ---------------------------------------------------------------------------

# Case 6: empty Claim cell fails.
new_case empty-claim-cell
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
|  | `doc-contract` |
EOF
expect_fail empty-claim-cell 1 \
	'docs/what-the-agent-must-not-do.md:5: empty Claim cell'

# Case 7: empty Check cell fails.
new_case empty-check-cell
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row |  |
EOF
expect_fail empty-check-cell 1 \
	'docs/what-the-agent-must-not-do.md:5: empty Check cell'

# Case 8a: decimal entity whitespace in Claim counts as empty.
new_case entity-whitespace-claim
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| &#32; | `doc-contract` |
EOF
expect_fail entity-whitespace-claim 1 \
	'docs/what-the-agent-must-not-do.md:5: empty Claim cell'

# Case 8b: named entity whitespace in Check counts as empty.
new_case entity-whitespace-check
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | &nbsp; |
EOF
expect_fail entity-whitespace-check 1 \
	'docs/what-the-agent-must-not-do.md:5: empty Check cell'

# Case 8c: hex entity whitespace in Check counts as empty.
new_case entity-whitespace-hex-check
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | &#x20; |
EOF
expect_fail entity-whitespace-hex-check 1 \
	'docs/what-the-agent-must-not-do.md:5: empty Check cell'

# Case 8d: entity-encoded headers are decoded before matching.
new_case entity-header-valid
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

Cl&#97;im | Chec&#107;
--- | ---
Row. | `doc-contract`
EOF
expect_ok entity-header-valid \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=0 indexed_tests=0'

# Case 8e: header matching is case-insensitive after trim/entity decode.
new_case header-case-insensitive
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

CLAIM | check
--- | ---
Row. | `doc-contract`
EOF
expect_ok header-case-insensitive \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=0 indexed_tests=0'

# Case 8f: escaped pipes and pipes inside code spans stay in cells.
new_case escaped-pipes-in-code-spans
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Inline `a | b` and `c \| d` stay in one cell. | `doc-contract` with escaped \| pipe |
EOF
expect_ok escaped-pipes-in-code-spans \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=0 indexed_tests=0'

# ---------------------------------------------------------------------------
# Check references in Check cells.
# ---------------------------------------------------------------------------

# Case 9: Check cell with prose but no check reference fails.
new_case check-cell-no-ref
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | No citation here |
EOF
expect_fail check-cell-no-ref 1 \
	'docs/what-the-agent-must-not-do.md:5: Check cell has no check reference'

# Case 10: arbitrary backticked token in Check cell fails.
new_case check-cell-non-check-token
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` `net/http` |
EOF
expect_fail check-cell-non-check-token 1 \
	'docs/what-the-agent-must-not-do.md:5: Check cell contains non-check token net/http'

# Case 11: unknown check ID in Check cell fails.
new_case unknown-check-id
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` `no-such-check` |
EOF
expect_fail unknown-check-id 1 \
	'docs/what-the-agent-must-not-do.md:5: unknown check ID no-such-check'

# Case 12: a check ID only on a commented registry line is not registered.
new_case commented-check-id
write_base_scripts
write_base_tests
write_base_registry
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `ghost` |
EOF
expect_fail commented-check-id 1 \
	'docs/what-the-agent-must-not-do.md:5: unknown check ID ghost'

# Case 13: an indented check invocation is not executed/registered.
new_case unexecuted-check-id
write_base_scripts
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
inert() {
  check_script ghost scripts/ghost.sh
}
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` `ghost` |
EOF
expect_fail unexecuted-check-id 1 \
	'docs/what-the-agent-must-not-do.md:5: unknown check ID ghost'

# ---------------------------------------------------------------------------
# Registry validation.
# ---------------------------------------------------------------------------

# Case 14: check_script referencing a missing script fails.
new_case script-path-missing
write_base_scripts
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_script ghost scripts/missing.sh
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` `ghost` |
EOF
expect_fail script-path-missing 1 \
	'scripts/must-not.sh:3: check_script ghost references missing script scripts/missing.sh'

# Case 15: duplicate check IDs fail.
new_case registry-duplicate-id
write_base_scripts
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_script doc-contract scripts/depguard-negative.sh
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail registry-duplicate-id 1 \
	'scripts/must-not.sh:3: duplicate check ID doc-contract'

# Case 15b: invalid check ID grammar fails.
new_case registry-invalid-id
write_base_scripts
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_script Bad_ID scripts/check-must-not.sh
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail registry-invalid-id 1 \
	'scripts/must-not.sh:3: invalid check ID Bad_ID'

# Case 15c: malformed check_script invocation fails.
new_case registry-malformed-check-script
write_base_scripts
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_script ghost
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail registry-malformed-check-script 1 \
	'scripts/must-not.sh:3: malformed check_script line (want: check_script <id> <script>)'

# Case 16: registry test not declared in the package directory fails.
new_case test-not-declared
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit missing ./internal/pkg TestNotDeclared
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail test-not-declared 1 \
	'scripts/must-not.sh:3: test TestNotDeclared is not declared in package internal/pkg'

# Case 16b: registry test declared in a different package fails.
new_case test-declared-wrong-package
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit wrong ./internal/agent TestUniqueBare
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail test-declared-wrong-package 1 \
	'scripts/must-not.sh:3: test TestUniqueBare is not declared in package internal/agent'

# Case 16c: a row with a subtest entry may only contain that one entry.
new_case subtest-row-multiple-entries
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit multi ./internal/dashboards TestM504Provisioning/compose TestM504Provisioning
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail subtest-row-multiple-entries 1 \
	'scripts/must-not.sh:3: subtest entry must be the only test entry in its registry row'

# Case 17: declared test not covered by the registry fails.
new_case test-declared-not-registered
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` `TestUniqueBare` |
EOF
expect_fail test-declared-not-registered 1 \
	'docs/what-the-agent-must-not-do.md:5: test citation TestUniqueBare is not covered by scripts/must-not.sh'

# Case 18: cited test not declared anywhere fails.
new_case unresolved-test-name
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` `TestMissingName` |
EOF
expect_fail unresolved-test-name 1 \
	'docs/what-the-agent-must-not-do.md:5: unresolved test name TestMissingName'

# ---------------------------------------------------------------------------
# Bare ambiguity and file-linked citations.
# ---------------------------------------------------------------------------

# Case 19a: duplicate bare test name is ambiguous and must be file-linked.
new_case duplicate-bare-fails
write_base_scripts
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

func TestDuplicateName(t *testing.T) {}
EOF
write_file internal/b/b_test.go <<'EOF'
package b

import "testing"

func TestDuplicateName(t *testing.T) {}
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit dupe ./internal/a TestDuplicateName
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `TestDuplicateName` |
EOF
expect_fail duplicate-bare-fails 1 \
	'docs/what-the-agent-must-not-do.md:5: ambiguous bare test name TestDuplicateName (declared 2 times; use a file-linked citation)'

# Case 19b: file-linked citations disambiguate duplicate names.
new_case duplicate-file-linked-passes
write_base_scripts
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

func TestDuplicateName(t *testing.T) {}
EOF
write_file internal/b/b_test.go <<'EOF'
package b

import "testing"

func TestDuplicateName(t *testing.T) {}
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit dupe ./internal/a TestDuplicateName
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| A | [`TestDuplicateName`](../internal/a/a_test.go) |
| B | [`TestDuplicateName`](../internal/b/b_test.go) |
EOF
expect_ok duplicate-file-linked-passes \
	'must-not-check: OK claims=2 check_ids=2 test_citations=2 links=2 indexed_tests=2'

# Case 20a: file-linked test citation must be declared in the linked file.
new_case file-linked-wrong-file
write_base_scripts
write_base_tests
write_base_registry
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Wrong file | [`TestUniqueBare`](../internal/pkg/other_test.go) |
EOF
expect_fail file-linked-wrong-file 1 \
	'docs/what-the-agent-must-not-do.md:5: test TestUniqueBare is not declared in internal/pkg/other_test.go'

# Case 20b: suffix text in link label does not change the declared test check.
new_case link-text-wrong-file-suffix
write_base_scripts
write_base_tests
write_base_registry
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Wrong file | [`TestUniqueBare` (unit)](../internal/pkg/other_test.go) |
EOF
expect_fail link-text-wrong-file-suffix 1 \
	'docs/what-the-agent-must-not-do.md:5: test TestUniqueBare is not declared in internal/pkg/other_test.go'

# Case 20c: file-linked test citation must target a *_test.go file.
new_case citation-target-not-go-test
write_base_scripts
write_base_tests
write_base_registry
write_file docs/guide.md <<'EOF'
# Guide
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Wrong kind | [`TestUniqueBare`](guide.md) |
EOF
expect_fail citation-target-not-go-test 1 \
	'docs/what-the-agent-must-not-do.md:5: file-linked test citation must target a *_test.go file: guide.md'

# Case 20d: file-linked test citation to a missing test file fails.
new_case citation-missing-linked-file
write_base_scripts
write_base_tests
write_base_registry
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Missing file | [`TestUniqueBare`](../internal/pkg/missing_test.go) |
EOF
expect_fail citation-missing-linked-file 1 \
	'docs/what-the-agent-must-not-do.md:5: linked test file not found: internal/pkg/missing_test.go'

# Case 20e: file-linked test citation must not carry a fragment.
new_case citation-fragment-rejected
write_base_scripts
write_base_tests
write_base_registry
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Fragment | [`TestFileLinked`](../internal/pkg/other_test.go#L1) |
EOF
expect_fail citation-fragment-rejected 1 \
	'docs/what-the-agent-must-not-do.md:5: file-linked test citation must not have a fragment: ../internal/pkg/other_test.go#L1'

# ---------------------------------------------------------------------------
# Go lexical index hardening.
# ---------------------------------------------------------------------------

make_lexer_registry() {
	write_base_scripts
}

# Case 21a: line-commented fake declaration is not indexed.
new_case lexer-line-comment
make_lexer_registry
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

// func TestCommentedFake(t *testing.T) {}
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit lex ./internal/a TestCommentedFake
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Commented | `TestCommentedFake` |
EOF
expect_fail lexer-line-comment 1 \
	'docs/what-the-agent-must-not-do.md:5: unresolved test name TestCommentedFake'

# Case 21b: single-line block-commented fake declaration is not indexed.
new_case lexer-block-comment-single
make_lexer_registry
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

/* func TestBlockSingleFake(t *testing.T) {} */
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit lex ./internal/a TestBlockSingleFake
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Commented | `TestBlockSingleFake` |
EOF
expect_fail lexer-block-comment-single 1 \
	'docs/what-the-agent-must-not-do.md:5: unresolved test name TestBlockSingleFake'

# Case 21c: multi-line block-commented fake declaration is not indexed.
new_case lexer-block-comment-multiline
make_lexer_registry
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

/*
func TestBlockMultiFake(t *testing.T) {}
*/
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit lex ./internal/a TestBlockMultiFake
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Commented | `TestBlockMultiFake` |
EOF
expect_fail lexer-block-comment-multiline 1 \
	'docs/what-the-agent-must-not-do.md:5: unresolved test name TestBlockMultiFake'

# Case 21d: fake declaration inside a multi-line raw string is not indexed.
new_case lexer-raw-string
make_lexer_registry
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

var fixture = `package a

func TestRawStringFake(t *testing.T) {}
`
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit lex ./internal/a TestRawStringFake
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Raw string | `TestRawStringFake` |
EOF
expect_fail lexer-raw-string 1 \
	'docs/what-the-agent-must-not-do.md:5: unresolved test name TestRawStringFake'

# Case 21e: indented declaration inside a function is not indexed.
new_case lexer-indented
make_lexer_registry
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

func outer() {
	func TestIndentedFake(t *testing.T) {}
}
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit lex ./internal/a TestIndentedFake
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Indented | `TestIndentedFake` |
EOF
expect_fail lexer-indented 1 \
	'docs/what-the-agent-must-not-do.md:5: unresolved test name TestIndentedFake'

# Case 21f: real tests after strings, runes, block comments, and raw strings
# are indexed while fake declarations inside them are not.
new_case lexer-real-after-noise
make_lexer_registry
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

var s1 = "/* not a comment"
var s2 = "\"// not a comment"
var r1 = '/'
var r2 = '\''

func TestRealAfterStringNoise(t *testing.T) {}

/*
func TestBlockFake(t *testing.T) {}
*/
func TestRealAfterBlockComment(t *testing.T) {}

var raw = `line // not a comment
func TestRawFake(t *testing.T) {}
`
func TestRealAfterRawString(t *testing.T) {}
EOF
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit lexer ./internal/a TestRealAfterStringNoise TestRealAfterBlockComment TestRealAfterRawString
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Lexical noise | `TestRealAfterStringNoise` `TestRealAfterBlockComment` `TestRealAfterRawString` |
EOF
expect_ok lexer-real-after-noise \
	'must-not-check: OK claims=1 check_ids=2 test_citations=3 links=0 indexed_tests=3'

# Case 21g: .git and .team test files are pruned from the index.
new_case git-team-pruned
write_base
write_file .git/fake_test.go <<'EOF'
package fake

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
write_file .team/fake_test.go <<'EOF'
package fake

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
expect_ok git-team-pruned \
	'must-not-check: OK claims=5 check_ids=7 test_citations=6 links=1 indexed_tests=6'

# ---------------------------------------------------------------------------
# Malformed tables (fail closed).
# ---------------------------------------------------------------------------

# Case 22a: table missing its separator row fails.
new_case table-missing-separator
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
| Row | `doc-contract` |
EOF
expect_fail table-missing-separator 1 \
	'docs/what-the-agent-must-not-do.md:4: table separator row is missing or invalid'

# Case 22b: invalid separator cell fails.
new_case table-invalid-separator
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|nope|
| Row | `doc-contract` |
EOF
expect_fail table-invalid-separator 1 \
	'docs/what-the-agent-must-not-do.md:4: table separator row is missing or invalid'

# Case 22c: three-column data row fails.
new_case table-three-cells
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Row | `doc-contract` | extra |
EOF
expect_fail table-three-cells 1 \
	'docs/what-the-agent-must-not-do.md:5: table row has 3 columns, expected 2'

# Case 22d: one-column data row fails.
new_case table-one-cell
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Only one cell |
EOF
expect_fail table-one-cell 1 \
	'docs/what-the-agent-must-not-do.md:5: table row has 1 columns, expected 2'

# Case 22e: wrong table headers fail.
new_case table-wrong-headers
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Threat | Mitigation |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail table-wrong-headers 1 \
	'docs/what-the-agent-must-not-do.md:3: table header must be Claim | Check'

# Case 22f: reversed headers fail.
new_case table-header-order
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Check | Claim |
|---|---|
| `doc-contract` | Row |
EOF
expect_fail table-header-order 1 \
	'docs/what-the-agent-must-not-do.md:3: table header must be Claim | Check'

# Case 22g: pipe-less valid table passes.
new_case pipe-less-table-valid
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

Claim | Check
--- | ---
Pipe-less row. | `doc-contract`
EOF
expect_ok pipe-less-table-valid \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=0 indexed_tests=0'

# Case 22h: pipe-less row missing its pipes fails column count.
new_case pipe-less-row-missing-pipes
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

Claim | Check
--- | ---
Claim without pipes
EOF
expect_fail pipe-less-row-missing-pipes 1 \
	'docs/what-the-agent-must-not-do.md:5: table row has 1 columns, expected 2'

# Case 22i: pipe-less separator column mismatch fails.
new_case pipe-less-separator-mismatch
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

Claim | Check
--- | --- | ---
Row | `doc-contract`
EOF
expect_fail pipe-less-separator-mismatch 1 \
	'docs/what-the-agent-must-not-do.md:4: table separator row is missing or invalid'

# Case 22j: a lone leading-pipe line is a malformed table, not prose.
new_case table-single-leading-pipe
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
EOF
expect_fail table-single-leading-pipe 1 \
	'docs/what-the-agent-must-not-do.md:3: table separator row is missing or invalid'

# Case 22k: a lone pipe-bearing line without a leading pipe is prose, not a table.
new_case prose-pipe-not-table
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

A | B is prose, not a table, and `doc-contract` is named.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_ok prose-pipe-not-table \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=0 indexed_tests=0'

# ---------------------------------------------------------------------------
# Fenced code blocks.
# ---------------------------------------------------------------------------

# Case 23a: backtick fenced code blocks are rejected (fail closed).
new_case fenced-code-block
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

```sh
| Claim | Check |
|---|---|
| Row | `doc-contract` |
```
EOF
expect_fail fenced-code-block 1 \
	'docs/what-the-agent-must-not-do.md:3: fenced code blocks are not allowed'

# Case 23b: tilde fenced code blocks are rejected as well.
new_case tilde-fence-block
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

~~~sh
| Claim | Check |
|---|---|
| Row | `doc-contract` |
~~~
EOF
expect_fail tilde-fence-block 1 \
	'docs/what-the-agent-must-not-do.md:3: fenced code blocks are not allowed'

# ---------------------------------------------------------------------------
# Markdown links and anchors.
# ---------------------------------------------------------------------------

# Case 24a: valid anchor against a GitHub-style heading slug passes.
new_case valid-anchor
write_min_fixture
write_file docs/guide.md <<'EOF'
# Guide Heading

## Guide `code` (v1), **bold**
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [formatted](guide.md#guide-code-v1-bold) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_ok valid-anchor \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=1 indexed_tests=0'

# Case 24b: broken anchor fails.
new_case broken-anchor
write_min_fixture
write_file docs/guide.md <<'EOF'
# Guide Heading
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [the guide](guide.md#no-such-heading) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail broken-anchor 1 \
	'docs/what-the-agent-must-not-do.md:3: broken anchor #no-such-heading in guide.md'

# Case 24c: missing ordinary markdown link target fails.
new_case missing-link-target
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [gone](does-not-exist.md) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail missing-link-target 1 \
	'docs/what-the-agent-must-not-do.md:3: missing link target: does-not-exist.md'

# Case 24d: http(s) link is rejected.
new_case absolute-http-link
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [site](https://example.invalid/page) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail absolute-http-link 1 \
	'docs/what-the-agent-must-not-do.md:3: link target must be repo-relative: https://example.invalid/page'

# Case 24e: scheme link (mailto) is rejected.
new_case mailto-link
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [mail](mailto:test@example.invalid) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail mailto-link 1 \
	'docs/what-the-agent-must-not-do.md:3: link target must be repo-relative: mailto:test@example.invalid'

# Case 24f: absolute filesystem path is rejected.
new_case absolute-path-link
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [root](/etc/passwd) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail absolute-path-link 1 \
	'docs/what-the-agent-must-not-do.md:3: link target must be repo-relative: /etc/passwd'

# Case 24g: root-escaping link is rejected.
new_case escaping-link
write_min_fixture
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [escape](../../outside.md) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail escaping-link 1 \
	'docs/what-the-agent-must-not-do.md:3: link target escapes repository root: ../../outside.md'

# Case 24h: symlinked file target resolving outside the repo root fails.
new_case symlink-link-escape
write_min_fixture
OUTSIDE_FILE="$TMP/symlink-outside-file.md"
printf '# outside\n' > "$OUTSIDE_FILE"
ln -s "$OUTSIDE_FILE" "$CASE_DIR/docs/escape.md"
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [escape](escape.md) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_fail symlink-link-escape 1 \
	'docs/what-the-agent-must-not-do.md:3: link target escapes repository root via symlink: escape.md'

# Case 24i: symlink target staying inside the repo root is accepted.
new_case symlink-link-internal-ok
write_min_fixture
write_file docs/guide.md <<'EOF'
# Guide
EOF
ln -s guide.md "$CASE_DIR/docs/alias.md"
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

See [alias](alias.md) and `doc-contract`.

| Claim | Check |
|---|---|
| Row | `doc-contract` |
EOF
expect_ok symlink-link-internal-ok \
	'must-not-check: OK claims=1 check_ids=1 test_citations=0 links=1 indexed_tests=0'

# Case 24j: symlinked test citation resolving outside the root fails.
new_case symlink-citation-escape
write_base_scripts
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit a ./internal/a TestOutside
EOF
OUT_DIR="$TMP/symlink-outside-tests"
mkdir -p "$OUT_DIR" "$CASE_DIR/internal/a"
printf 'package outside\n\nimport "testing"\n\nfunc TestOutside(t *testing.T) {}\n' \
	> "$OUT_DIR/outside_test.go"
ln -s "$OUT_DIR/outside_test.go" "$CASE_DIR/internal/a/escape_test.go"
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Symlinked test | [`TestOutside`](../internal/a/escape_test.go) |
EOF
expect_fail symlink-citation-escape 1 \
	'docs/what-the-agent-must-not-do.md:5: file-linked test citation escapes repository root via symlink: ../internal/a/escape_test.go'

# ---------------------------------------------------------------------------
# Subtest citations.
# ---------------------------------------------------------------------------

# Case 25a: exact subtest marker in the registry passes.
new_case subtest-registered-passes
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit compose-network ./internal/dashboards TestM504Provisioning/compose
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Compose | `compose-network` `TestM504Provisioning/compose` |
EOF
expect_ok subtest-registered-passes \
	'must-not-check: OK claims=1 check_ids=2 test_citations=1 links=0 indexed_tests=6'

# Case 25b: a subtest citation requires an exact registry marker.
new_case subtest-not-registered
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit compose-network ./internal/dashboards TestM504Provisioning
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Compose | `compose-network` `TestM504Provisioning/compose` |
EOF
expect_fail subtest-not-registered 1 \
	'docs/what-the-agent-must-not-do.md:5: subtest citation TestM504Provisioning/compose requires an exact registry marker'

# Case 25c: a file-linked subtest citation passes with an exact marker.
new_case subtest-file-linked-passes
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit compose-network ./internal/dashboards TestM504Provisioning/compose
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Compose | [`TestM504Provisioning/compose`](../internal/dashboards/provisioning_test.go) |
EOF
expect_ok subtest-file-linked-passes \
	'must-not-check: OK claims=1 check_ids=2 test_citations=1 links=1 indexed_tests=6'

# Case 25d: a file-linked subtest citation must name a declared top-level test.
new_case subtest-file-linked-wrong-file
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit compose-network ./internal/dashboards TestM504Provisioning/compose
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Compose | [`TestM504Provisioning/compose`](../internal/pkg/other_test.go) |
EOF
expect_fail subtest-file-linked-wrong-file 1 \
	'docs/what-the-agent-must-not-do.md:5: test TestM504Provisioning/compose is not declared in internal/pkg/other_test.go'

# ---------------------------------------------------------------------------
# Summary needles.
# ---------------------------------------------------------------------------

# Case 26: summary counts reflect tables/rows, registered IDs, citations,
# links, and indexed tests exactly.
new_case summary-counts
write_base_scripts
write_base_tests
write_file scripts/must-not.sh <<'EOF'
#!/bin/sh
check_script doc-contract scripts/check-must-not.sh
check_unit tests ./internal/pkg TestUniqueBare TestFileLinked
check_unit compose ./internal/dashboards TestM504Provisioning/compose
EOF
write_file docs/what-the-agent-must-not-do.md <<'EOF'
# Title

| Claim | Check |
|---|---|
| Bare and linked tests. | `tests` `TestUniqueBare` `TestFileLinked` |
| Compose subtest. | `compose` `TestM504Provisioning/compose` |
EOF
expect_ok summary-counts \
	'must-not-check: OK claims=2 check_ids=3 test_citations=3 links=0 indexed_tests=6'

printf '%s\n' 'check-must-not_test: OK'
