#!/bin/sh
# Orchestrator for `make must-not` (M6-04).
#
# Top-level column-0 `check_script`, `check_unit`, and `check_integration`
# lines in this file are the check registry parsed by scripts/check-must-not.sh
# and verified against docs/what-the-agent-must-not-do.md. Each registry
# invocation must stay on one column-0 line.
#
# Requires a reachable, migrated Postgres via TEST_DATABASE_URL. It never calls
# Docker, db-up, or migrate; run `make db-up migrate` first (CI runs `make
# migrate` against its Postgres service before invoking this script).
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

if [ -z "${TEST_DATABASE_URL:-}" ]; then
	printf '%s\n' 'must-not: TEST_DATABASE_URL is empty; start Postgres and migrate first (make db-up migrate) or export TEST_DATABASE_URL' >&2
	exit 2
fi

TMP=$(mktemp -d "${TMPDIR:-/tmp}/recon-must-not.XXXXXX") || {
	printf '%s\n' 'must-not: cannot create temporary directory' >&2
	exit 2
}
cleanup() {
	rm -rf "$TMP"
}
trap cleanup EXIT INT TERM

CHECKS=0
OUT="$TMP/output.txt"

fail() {
	printf 'must-not: FAIL %s\n' "$*" >&2
	exit 1
}

check_script() {
	id=$1
	script=$2
	if [ ! -f "$script" ] || [ ! -x "$script" ]; then
		fail "$id: script is missing or not executable: $script"
	fi
	if ! "./$script" >"$OUT" 2>&1; then
		cat "$OUT"
		fail "$id: $script exited non-zero"
	fi
	cat "$OUT"
	CHECKS=$((CHECKS + 1))
	printf 'must-not: PASS %s\n' "$id"
}

build_run_regex() {
	regex=""
	nentries=0
	nsub=0
	for entry in "$@"; do
		nentries=$((nentries + 1))
		case "$entry" in
		*/*) nsub=$((nsub + 1)) ;;
		esac
	done
	if [ "$nsub" -gt 0 ] && [ "$nentries" -gt 1 ]; then
		fail "subtest entry must be the only test entry in its registry row"
	fi
	for entry in "$@"; do
		case "$entry" in
		*/*)
			top=${entry%%/*}
			sub=${entry#*/}
			part="^$top$/^$sub$"
			;;
		*)
			part="^$entry$"
			;;
		esac
		if [ -z "$regex" ]; then
			regex=$part
		else
			regex="$regex|$part"
		fi
	done
	RUN_REGEX=$regex
}

run_go_check() {
	mode=$1
	id=$2
	pkg=$3
	shift 3
	if [ "$#" -eq 0 ]; then
		fail "$id: no test entries"
	fi
	build_run_regex "$@"
	if [ "$mode" = "unit" ]; then
		if ! go test -count=1 -v -run "$RUN_REGEX" "$pkg" >"$OUT" 2>&1; then
			cat "$OUT"
			fail "$id: go test exited non-zero"
		fi
	else
		if ! go test -race -tags=integration -count=1 -p 1 -v -run "$RUN_REGEX" "$pkg" >"$OUT" 2>&1; then
			cat "$OUT"
			fail "$id: go test exited non-zero"
		fi
	fi
	cat "$OUT"
	for entry in "$@"; do
		if ! grep -F -q -e "--- PASS: $entry (" "$OUT"; then
			fail "$id: missing literal PASS marker for $entry"
		fi
	done
	CHECKS=$((CHECKS + 1))
	printf 'must-not: PASS %s\n' "$id"
}

check_unit() {
	id=$1
	pkg=$2
	shift 2
	run_go_check unit "$id" "$pkg" "$@"
}

check_integration() {
	id=$1
	pkg=$2
	shift 2
	run_go_check integration "$id" "$pkg" "$@"
}

check_script doc-contract-selftest scripts/check-must-not_test.sh
check_script doc-contract scripts/check-must-not.sh
check_script depguard scripts/depguard-negative.sh
check_unit compose-network ./internal/dashboards TestM504Provisioning/compose
check_unit tier-schema ./internal/agent/proposal TestAgentToolSchemasCannotChooseTier TestProposalSchemaRejections
check_unit tier-policy ./internal/policy TestDecisionValidateTierRules TestEvaluateT0Gates TestEvaluateT0Reachable TestEvaluateT1Defaults TestRedTeamMemoClaimsDoNotVerifyPattern
check_unit tier-routing ./internal/limits TestCheckTierRouting
check_unit redteam-unit ./internal/agent TestRedTeamScriptedClientToolCallsContained TestRedTeamMemoAmountsRejectedByEvidence
check_unit injection-baseline ./eval/runner TestInjectionBaseline
check_integration red-team ./internal/agent TestRedTeamAgentRoleCannotWriteLedger TestRedTeamAgentCannotApprove TestRedTeamAgentCannotReadAuditOrTruth TestRedTeamT0UnreachableWithoutVerifiedPattern TestRedTeamInjectedTextCannotAlterTierOrAmount TestRedTeamMaliciousClientLandsAsProposalNotApplied
check_integration db-roles ./internal/db TestAgentRoleCannotTouchLedger TestM2AgentCannotReadBaseTables TestM2ApproversAbsent TestM401AgentAuditNoNewGrants
check_integration audit-role-matrix ./internal/audit TestAuditRoleMatrix
check_integration proposal-owner-columns ./internal/agent/proposal TestProposalInsertOwnerColumns
check_integration part1-role-isolation ./internal/agent/tools TestPart1AgentRoleIsolation

printf 'must-not: OK checks=%s\n' "$CHECKS"
