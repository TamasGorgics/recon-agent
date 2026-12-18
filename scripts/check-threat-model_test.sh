#!/bin/sh
# Hermetic self-test for scripts/check-threat-model.sh (M6-03).
#
# Every fixture is built under a temporary directory, the checker is invoked on
# that fixture root, and negative cases assert the expected diagnostic text (not
# merely a non-zero exit). No repository file is modified; no network or
# database is used.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
CHECKER="$ROOT/scripts/check-threat-model.sh"

TMP=$(mktemp -d "${TMPDIR:-/tmp}/recon-threat-model-test.XXXXXX")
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

run_checker() {
	if "$CHECKER" "$CASE_DIR" >"$TMP/out" 2>"$TMP/err"; then
		RC=0
	else
		RC=$?
	fi
	OUT=$(cat "$TMP/out")
	ERR=$(cat "$TMP/err")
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
	case "$OUT" in
	*threat-model-check*) ;;
	*) fail "stdout summary does not identify the check: $OUT" ;;
	esac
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

# A minimal valid document plus unique test, linked test, and markdown guide.
# Used as the base for cases that mutate one property.
write_valid_base() {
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
	write_file docs/guide.md <<'EOF'
# Guide Heading

## Guide `code` (v1), **bold**

Body text.
EOF
	write_file docs/other.md <<'EOF'
# Other page
EOF
	write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [the guide](guide.md#guide-heading), [formatted heading](guide.md#guide-code-v1-bold),
[other page](other.md), and [`TestFileLinked`](../internal/pkg/other_test.go).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Bare unique citation | Mitigated | `TestUniqueBare` |
| File-linked citation | Mitigated | [`TestFileLinked`](../internal/pkg/other_test.go) (unit) |

| Gap | Why not proven here | Owning task / Q |
|---|---|---|
| Not proven here | Out of scope | Q-1 |
EOF
}

# Case 1: valid doc (bare unique + file-linked + relative .md link + valid anchor)
new_case valid-doc
write_valid_base
expect_ok valid-doc

# Case 2: missing bare test name.
new_case missing-bare-test
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Missing test | Mitigated | `TestMissingName` |
EOF
expect_fail missing-bare-test 1 \
	'docs/threat-model.md:5: unresolved test name TestMissingName'

# Case 3: linked test file does not exist.
new_case missing-linked-file
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Missing linked file | Mitigated | [`TestMissingFile`](../internal/missing/missing_test.go) |
EOF
expect_fail missing-linked-file 1 \
	'docs/threat-model.md:5: linked test file not found: internal/missing/missing_test.go'

# Case 4: linked file exists but does not declare the named test.
new_case linked-file-without-test
write_valid_base
write_file internal/pkg/other_test.go <<'EOF'
package pkg

import "testing"

func TestSomethingElse(t *testing.T) {}
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Wrong test name | Mitigated | [`TestNotDeclaredThere`](../internal/pkg/other_test.go) |
EOF
expect_fail linked-file-without-test 1 \
	'docs/threat-model.md:5: test TestNotDeclaredThere is not declared in internal/pkg/other_test.go'

# Case 5a: duplicate bare test name across two packages fails.
new_case duplicate-bare-fails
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
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Duplicate bare name | Mitigated | `TestDuplicateName` |
EOF
expect_fail duplicate-bare-fails 1 \
	'docs/threat-model.md:5: ambiguous bare test name TestDuplicateName'

# Case 5b: file-linked disambiguation of the same duplicate name passes.
new_case duplicate-file-linked-passes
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
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Duplicate linked A | Mitigated | [`TestDuplicateName`](../internal/a/a_test.go) |
| Duplicate linked B | Mitigated | [`TestDuplicateName`](../internal/b/b_test.go) |
EOF
expect_ok duplicate-file-linked-passes

# Case 6: mitigation row with no test citation fails.
new_case mitigation-row-no-test
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Unproven row | Some prose only | No citation |
EOF
expect_fail mitigation-row-no-test 1 \
	'docs/threat-model.md:5: mitigation row has no resolved test citation'

# Case 6b: a non-mitigation table with no tests is fine, but its Test* token
# must still resolve.
new_case gap-table-unresolved-test
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Valid row | Mitigated | `TestUniqueBare` |

| Gap | Why not proven here | Owning task / Q |
|---|---|---|
| Browse `TestNoSuchTest` | Out of scope | Q-1 |
EOF
expect_fail gap-table-unresolved-test 1 \
	'docs/threat-model.md:9: unresolved test name TestNoSuchTest'

# Case 7a: bad column count in a mitigation row.
new_case table-column-mismatch
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Short row | Only two cells |
EOF
expect_fail table-column-mismatch 1 \
	'docs/threat-model.md:5: table row has 2 columns, expected 3'

# Case 7b: missing separator row.
new_case table-missing-separator
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
| Row with no separator | Mitigated | `TestUniqueBare` |
EOF
expect_fail table-missing-separator 1 \
	'docs/threat-model.md:4: table separator row is missing or invalid'

# Case 7c: invalid separator cell.
new_case table-invalid-separator
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|nope|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail table-invalid-separator 1 \
	'docs/threat-model.md:4: table separator row is missing or invalid'

# Case 7d: empty Threat and empty Mitigation cells fail.
new_case table-empty-threat-cell
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
|  | Mitigated | `TestUniqueBare` |
EOF
expect_fail table-empty-threat-cell 1 \
	'docs/threat-model.md:5: empty Threat cell'

new_case table-empty-mitigation-cell
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row |  | `TestUniqueBare` |
EOF
expect_fail table-empty-mitigation-cell 1 \
	'docs/threat-model.md:5: empty Mitigation cell'

# Case 7e: malformed non-mitigation table also fails structurally.
new_case non-mitigation-table-column-mismatch
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |

| Gap | Why | Owner |
|---|---|---|
| only two cells | |
EOF
expect_fail non-mitigation-table-column-mismatch 1 \
	'docs/threat-model.md:9: table row has 2 columns, expected 3'

# Case 8: broken markdown anchor.
new_case broken-anchor
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [missing anchor](guide.md#no-such-heading).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail broken-anchor 1 \
	'docs/threat-model.md:3: broken anchor #no-such-heading in guide.md'

# Case 9: missing document.
new_case missing-doc
write_file internal/pkg/unique_test.go <<'EOF'
package pkg

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
expect_fail missing-doc 1 'docs/threat-model.md:0: missing document'

# Case 10a: commented-out declaration does not satisfy a citation.
new_case commented-out-test
write_file internal/a/a_test.go <<'EOF'
package a

// func TestCommentedOut(t *testing.T) {}
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Commented test | Mitigated | `TestCommentedOut` |
EOF
expect_fail commented-out-test 1 \
	'docs/threat-model.md:5: unresolved test name TestCommentedOut'

# Case 10b: indented declaration does not satisfy a citation.
new_case indented-test
write_file internal/a/a_test.go <<'EOF'
package a

func outer() {
	func TestIndented(t *testing.T) {}
}
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Indented test | Mitigated | `TestIndented` |
EOF
expect_fail indented-test 1 \
	'docs/threat-model.md:5: unresolved test name TestIndented'

# Case 11: build-tagged integration/faultinject test files still resolve.
new_case build-tagged-tests-resolve
write_file internal/integrationonly/integration_test.go <<'EOF'
//go:build integration

package integrationonly

import "testing"

func TestIntegrationTagged(t *testing.T) {}
EOF
write_file internal/faultinjectonly/fault_test.go <<'EOF'
//go:build integration && faultinject

package faultinjectonly

import "testing"

func TestFaultInjectedTagged(t *testing.T) {}
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Integration-tagged | Mitigated | [`TestIntegrationTagged`](../internal/integrationonly/integration_test.go) (integration) |
| Faultinject-tagged | Mitigated | [`TestFaultInjectedTagged`](../internal/faultinjectonly/fault_test.go) (integration/faultinject) |
EOF
expect_ok build-tagged-tests-resolve

# Case 12: row with multiple tests, backticks, and an escaped pipe passes.
new_case multiple-citations-and-pipes
write_file internal/multi/multi_test.go <<'EOF'
package multi

import "testing"

func TestMultiOne(t *testing.T) {}
func TestMultiTwo(t *testing.T) {}
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Multiple tests in one row with `code` and an escaped \| pipe | Mitigated by layered controls | [`TestMultiOne`](../internal/multi/multi_test.go), [`TestMultiTwo`](../internal/multi/multi_test.go) (unit) |
EOF
expect_ok multiple-citations-and-pipes

# Case 13: `.git` test files are excluded from the index (no false ambiguity).
new_case git-directory-ignored
write_file .git/fake_test.go <<'EOF'
package fake

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
write_file internal/pkg/unique_test.go <<'EOF'
package pkg

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Git metadata ignored | Mitigated | `TestUniqueBare` |
EOF
expect_ok git-directory-ignored

# Case 14a: missing ordinary markdown link target.
new_case missing-link-target
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [gone](does-not-exist.md).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail missing-link-target 1 \
	'docs/threat-model.md:3: missing link target: does-not-exist.md'

# Case 14b: http(s) link is rejected.
new_case absolute-http-link
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [site](https://example.invalid/page).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail absolute-http-link 1 \
	'docs/threat-model.md:3: link target must be repo-relative'

# Case 14c: mailto link is rejected.
new_case mailto-link
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [mail](mailto:test@example.invalid).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail mailto-link 1 \
	'docs/threat-model.md:3: link target must be repo-relative'

# Case 14d: absolute filesystem path is rejected.
new_case absolute-path-link
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [root](/etc/passwd).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail absolute-path-link 1 \
	'docs/threat-model.md:3: link target must be repo-relative'

# Case 14e: root-escaping link is rejected.
new_case escaping-link
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [escape](../../outside.md).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail escaping-link 1 \
	'docs/threat-model.md:3: link target escapes repository root'

# Case 14f: fragment on a non-markdown target is rejected.
new_case non-md-fragment
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [test line](../internal/pkg/other_test.go#L1).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail non-md-fragment 1 \
	'docs/threat-model.md:3: fragment not allowed on non-markdown link'

# Case 14g: file-linked citation must target a *_test.go file.
new_case citation-target-not-go-test
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Wrong target kind | Mitigated | [`TestUniqueBare`](guide.md) |
EOF
expect_fail citation-target-not-go-test 1 \
	'docs/threat-model.md:5: file-linked test citation must target a *_test.go file'

# Case 15: usage error (more than one argument) exits 2.
new_case usage-two-args
if "$CHECKER" "$CASE_DIR" "$CASE_DIR" >"$TMP/out" 2>"$TMP/err"; then
	RC=0
else
	RC=$?
fi
OUT=$(cat "$TMP/out")
ERR=$(cat "$TMP/err")
[ "$RC" -eq 2 ] || fail "exit $RC, want 2"
[ -z "$OUT" ] || fail "usage error wrote to stdout: $OUT"
[ -n "$ERR" ] || fail "usage error wrote no stderr diagnostic"
printf 'PASS %s\n' "$CURRENT"

# Case 16: non-directory root is an IO/usage error (exit 2).
new_case root-not-directory
write_file not-a-dir <<'EOF'
not a directory
EOF
if "$CHECKER" "$CASE_DIR/not-a-dir" >"$TMP/out" 2>"$TMP/err"; then
	RC=0
else
	RC=$?
fi
OUT=$(cat "$TMP/out")
ERR=$(cat "$TMP/err")
[ "$RC" -eq 2 ] || fail "exit $RC, want 2"
[ -z "$OUT" ] || fail "root error wrote to stdout: $OUT"
[ -n "$ERR" ] || fail "root error wrote no stderr diagnostic"
printf 'PASS %s\n' "$CURRENT"

# ---------------------------------------------------------------------------
# Go lexical filtering of test declarations (round-2 hardening).
# ---------------------------------------------------------------------------

# Case 17a: fake test in a single-line block comment is not indexed.
new_case block-comment-single-line-test
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

/* func TestBlockSingleLine(t *testing.T) {} */
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Commented test | Mitigated | `TestBlockSingleLine` |
EOF
expect_fail block-comment-single-line-test 1 \
	'docs/threat-model.md:5: unresolved test name TestBlockSingleLine'

# Case 17b: fake test line inside a multi-line block comment is not indexed.
new_case block-comment-multiline-test
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

/*
func TestBlockMultiLine(t *testing.T) {}
*/
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Commented test | Mitigated | `TestBlockMultiLine` |
EOF
expect_fail block-comment-multiline-test 1 \
	'docs/threat-model.md:5: unresolved test name TestBlockMultiLine'

# Case 17c: fake test line inside a multi-line raw string is not indexed.
new_case raw-string-multiline-test
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

var fixture = `package a

func TestRawStringFake(t *testing.T) {}
`
EOF
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Raw string fixture | Mitigated | `TestRawStringFake` |
EOF
expect_fail raw-string-multiline-test 1 \
	'docs/threat-model.md:5: unresolved test name TestRawStringFake'

# Case 17d: real tests after strings/runes, block comments, and raw strings
# are indexed while fake declarations inside them are not.
new_case lexer-ignores-comments-strings-raw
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
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Lexical noise | Mitigated | `TestRealAfterStringNoise`, `TestRealAfterBlockComment`, `TestRealAfterRawString` |
EOF
expect_ok lexer-ignores-comments-strings-raw \
	'tables=1 mitigation_tables=1 mitigation_rows=1 links=0 test_citations=3 indexed_tests=3'

# ---------------------------------------------------------------------------
# GFM pipe-less tables, entity decoding, and cell splitting (round-2 hardening).
# ---------------------------------------------------------------------------

# Case 18a: valid pipe-less GFM table with optional leading/trailing pipes
# and a pipe-less non-mitigation gap table passes.
new_case pipe-less-valid-table
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Supporting defense / tests
--- | --- | ---
Bare unique citation | Mitigated | `TestUniqueBare`
File-linked citation | Mitigated | [`TestFileLinked`](../internal/pkg/other_test.go) (unit)

Gap | Why not proven here | Owning task / Q
--- | --- | ---
Out of scope | Not proven | Q-1
EOF
expect_ok pipe-less-valid-table \
	'tables=2 mitigation_tables=1 mitigation_rows=2 links=1 test_citations=2 indexed_tests=2'

# Case 18b: pipe-less table with a bad column count fails.
new_case pipe-less-bad-column-count
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Supporting defense / tests
--- | --- | ---
Row | Mitigated | `TestUniqueBare` | extra
EOF
expect_fail pipe-less-bad-column-count 1 \
	'docs/threat-model.md:5: table row has 4 columns, expected 3'

# Case 18c: pipe-less table with an empty Mitigation cell fails.
new_case pipe-less-empty-mitigation-cell
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Supporting defense / tests
--- | --- | ---
Row |  | `TestUniqueBare`
EOF
expect_fail pipe-less-empty-mitigation-cell 1 \
	'docs/threat-model.md:5: empty Mitigation cell'

# Case 18d: pipe-less table with an empty Threat cell fails.
new_case pipe-less-empty-threat-cell
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Supporting defense / tests
--- | --- | ---
| | Mitigated | `TestUniqueBare`
EOF
expect_fail pipe-less-empty-threat-cell 1 \
	'docs/threat-model.md:5: empty Threat cell'

# Case 18e: pipe-less mitigation row with no resolved citation fails.
new_case pipe-less-mitigation-row-no-test
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests
--- | --- | ---
Row | Mitigated | No citation
EOF
expect_fail pipe-less-mitigation-row-no-test 1 \
	'docs/threat-model.md:5: mitigation row has no resolved test citation'

# Case 19a: entity-encoded Mitigation header is detected; uncited row fails.
new_case entity-header-uncited-row
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitig&#97;tion | Tests
--- | --- | ---
Row | Mitigated | No citation
EOF
expect_fail entity-header-uncited-row 1 \
	'docs/threat-model.md:5: mitigation row has no resolved test citation'

# Case 19b: hex entity-encoded Mitigation header is detected; empty cell fails.
new_case entity-header-empty-row
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitig&#x61;tion | Tests
--- | --- | ---
Row |  | `TestUniqueBare`
EOF
expect_fail entity-header-empty-row 1 \
	'docs/threat-model.md:5: empty Mitigation cell'

# Case 19c: entity-encoded Mitigation header with a valid citation passes.
new_case entity-header-valid-row
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitig&#97;tion | Tests
--- | --- | ---
Row | Mitigated | `TestUniqueBare`
EOF
expect_ok entity-header-valid-row \
	'tables=1 mitigation_tables=1 mitigation_rows=1 links=0 test_citations=1 indexed_tests=2'

# Case 20a: decimal entity whitespace Threat cell counts as empty.
new_case entity-whitespace-threat-cell
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Tests |
|---|---|---|
| &#32; | Mitigated | `TestUniqueBare` |
EOF
expect_fail entity-whitespace-threat-cell 1 \
	'docs/threat-model.md:5: empty Threat cell'

# Case 20b: named entity whitespace Mitigation cell counts as empty.
new_case entity-whitespace-mitigation-cell
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Tests |
|---|---|---|
| Row | &nbsp; | `TestUniqueBare` |
EOF
expect_fail entity-whitespace-mitigation-cell 1 \
	'docs/threat-model.md:5: empty Mitigation cell'

# Case 20c: hex entity whitespace Threat cell counts as empty.
new_case entity-whitespace-hex-cell
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests
--- | --- | ---
&#x20; | Mitigated | `TestUniqueBare`
EOF
expect_fail entity-whitespace-hex-cell 1 \
	'docs/threat-model.md:5: empty Threat cell'

# Case 21: pipes inside backtick code spans (raw and escaped) stay in cells.
new_case escaped-pipes-in-code-spans
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests
--- | --- | ---
Inline code `a | b` and `c \| d` stay in one cell | Mitigation with `x | y` | `TestUniqueBare`
EOF
expect_ok escaped-pipes-in-code-spans \
	'tables=1 mitigation_tables=1 mitigation_rows=1 links=0 test_citations=1 indexed_tests=2'

# Case 22: optional trailing pipes in pipe-less tables are accepted.
new_case optional-trailing-pipe
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests |
--- | --- | --- |
Row | Mitigated | `TestUniqueBare` |
EOF
expect_ok optional-trailing-pipe \
	'tables=1 mitigation_tables=1 mitigation_rows=1 links=0 test_citations=1 indexed_tests=2'

# Case 23a: pipe-less separator column count mismatch fails.
new_case pipe-less-separator-column-mismatch
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests
--- | ---
Row | Mitigated | `TestUniqueBare`
EOF
expect_fail pipe-less-separator-column-mismatch 1 \
	'docs/threat-model.md:4: table separator row is missing or invalid'

# Case 23b: pipe-less table missing its separator row fails.
new_case pipe-less-missing-separator
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests
Row | Mitigated | `TestUniqueBare`
EOF
expect_fail pipe-less-missing-separator 1 \
	'docs/threat-model.md:4: table separator row is missing or invalid'

# Case 23c: pipe-less invalid separator cell fails.
new_case pipe-less-invalid-separator
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests
--- | nope | ---
Row | Mitigated | `TestUniqueBare`
EOF
expect_fail pipe-less-invalid-separator 1 \
	'docs/threat-model.md:4: table separator row is missing or invalid'

# Case 23d: pipe-less table row without separator pipes fails column count.
new_case pipe-less-row-without-pipes
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

Threat | Mitigation | Tests
--- | --- | ---
Row without pipes
EOF
expect_fail pipe-less-row-without-pipes 1 \
	'docs/threat-model.md:5: table row has 1 columns, expected 3'

# Case 24: pipe-less non-mitigation table still resolves tokens globally.
new_case pipe-less-gap-table-unresolved-test
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Valid row | Mitigated | `TestUniqueBare` |

Gap | Why not proven here | Owning task / Q
--- | --- | ---
Browse `TestNoSuchTest` | Out of scope | Q-1
EOF
expect_fail pipe-less-gap-table-unresolved-test 1 \
	'docs/threat-model.md:9: unresolved test name TestNoSuchTest'

# ---------------------------------------------------------------------------
# Link-text test tokens, symlink containment, and case isolation.
# ---------------------------------------------------------------------------

# Case 25a: link text with backticked Test + suffix must resolve in target.
new_case link-suffix-wrong-file
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Suffix link wrong file | Mitigated | [`TestUniqueBare` (unit)](../internal/pkg/other_test.go) |
EOF
expect_fail link-suffix-wrong-file 1 \
	'docs/threat-model.md:5: test TestUniqueBare is not declared in internal/pkg/other_test.go'

# Case 25b: suffix link to the correct declaring file passes.
new_case link-suffix-correct-file
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Suffix link right file | Mitigated | [`TestFileLinked` (unit)](../internal/pkg/other_test.go) |
EOF
expect_ok link-suffix-correct-file 'test_citations=1'

# Case 25c: every backticked Test* in link text must resolve in the target.
new_case link-multiple-tests-missing-one
write_valid_base
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Multi link missing one | Mitigated | [`TestFileLinked` and `TestUniqueBare`](../internal/pkg/other_test.go) |
EOF
expect_fail link-multiple-tests-missing-one 1 \
	'docs/threat-model.md:5: test TestUniqueBare is not declared in internal/pkg/other_test.go'

# Case 26a: a symlinked file target resolving outside the repo root fails.
new_case symlink-file-link-escape
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
OUTSIDE_FILE="$TMP/symlink-outside-file.md"
printf '# outside\n' > "$OUTSIDE_FILE"
ln -s "$OUTSIDE_FILE" "$CASE_DIR/docs/escape.md"
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [escape](escape.md).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail symlink-file-link-escape 1 \
	'docs/threat-model.md:3: link target escapes repository root'

# Case 26b: a symlinked directory target resolving outside the repo root fails.
new_case symlink-dir-link-escape
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
OUT_DIR="$TMP/symlink-outside-dir"
mkdir -p "$OUT_DIR"
printf '# outside\n' > "$OUT_DIR/outside.md"
ln -s "$OUT_DIR" "$CASE_DIR/docs/escape-dir"
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [escape](escape-dir/outside.md).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_fail symlink-dir-link-escape 1 \
	'docs/threat-model.md:3: link target escapes repository root'

# Case 26c: a symlink target staying inside the repo root is accepted.
new_case symlink-internal-link-ok
write_file internal/a/a_test.go <<'EOF'
package a

import "testing"

func TestUniqueBare(t *testing.T) {}
EOF
write_file docs/guide.md <<'EOF'
# Guide
EOF
ln -s guide.md "$CASE_DIR/docs/alias.md"
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

See [alias](alias.md).

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Row | Mitigated | `TestUniqueBare` |
EOF
expect_ok symlink-internal-link-ok 'links=1 test_citations=1'

# Case 26d: a symlinked test citation resolving outside the root fails.
new_case symlink-citation-escape
mkdir -p "$CASE_DIR/internal/a"
OUT_DIR="$TMP/symlink-outside-tests"
mkdir -p "$OUT_DIR"
printf 'package outside\n\nimport "testing"\n\nfunc TestOutside(t *testing.T) {}\n' \
	> "$OUT_DIR/outside_test.go"
ln -s "$OUT_DIR/outside_test.go" "$CASE_DIR/internal/a/escape_test.go"
write_file docs/threat-model.md <<'EOF'
# Fixture threat model

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Symlinked test | Mitigated | [`TestOutside`](../internal/a/escape_test.go) |
EOF
expect_fail symlink-citation-escape 1 \
	'docs/threat-model.md:5: file-linked test citation escapes repository root'

printf '%s\n' 'check-threat-model_test: OK'
