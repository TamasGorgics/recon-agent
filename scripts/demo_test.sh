#!/bin/sh
# M5-12 demo image freshness regression test.
#
# Drives scripts/demo.sh with a fake `docker` (and python3) first on PATH so
# the hash-based rebuild decision, the `check` diagnostic, and `up`'s
# build-only-when-required behavior can be tested without a Docker daemon or
# network access. `up` runs against a temporary copy of the script root so the
# real checkout's artifacts/demo is never touched.
set -eu

REPO_ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
DEMO_SCRIPT="$REPO_ROOT/scripts/demo.sh"

TMP=$(mktemp -d "${TMPDIR:-/tmp}/recon-demo-test.XXXXXX")
cleanup() {
	rm -rf "$TMP"
}
trap cleanup EXIT INT TERM

FAKE_BIN="$TMP/bin"
FAKE_DOCKER_STATE="$TMP/docker-state"
FAKE_DOCKER_LOG="$TMP/docker.log"
FAKE_ROOT="$TMP/root"
mkdir -p "$FAKE_BIN" "$FAKE_DOCKER_STATE" "$FAKE_ROOT/scripts"
: > "$FAKE_DOCKER_LOG"

fail() {
	printf 'demo_test: FAIL: %s\n' "$*" >&2
	exit 1
}

pass() {
	printf 'PASS %s\n' "$*"
}

host_hash() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk 'NR == 1 { print $1; exit }' | tr -d '\r' | tr 'A-F' 'a-f'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | awk 'NR == 1 { print $1; exit }' | tr -d '\r' | tr 'A-F' 'a-f'
	else
		fail "host needs sha256sum or shasum"
	fi
}

# Fake docker: answers info, compose version, image inspect, the sha256sum
# probe, and logs every invocation. `compose build` updates the simulated image
# to the current checkout hash; `compose run` writes a fake daily report.
cat > "$FAKE_BIN/docker" <<'SHIM'
#!/bin/sh
set -eu

printf '%s\n' "$*" >> "$FAKE_DOCKER_LOG"

state="$FAKE_DOCKER_STATE"
case "${1:-}" in
info)
	exit 0
	;;
image)
	if [ "${2:-}" = "inspect" ]; then
		if [ "$(cat "$state/exists")" = "1" ]; then
			exit 0
		fi
		printf 'Error: No such image: %s\n' "${3:-}" >&2
		exit 1
	fi
	printf 'fake docker: unsupported image subcommand: %s\n' "${2:-}" >&2
	exit 1
	;;
run)
	mode=$(cat "$state/probe_mode")
	case "$mode" in
	hash)
		printf '%s  /app/scripts/demo.sh\n' "$(cat "$state/image_hash")"
		exit 0
		;;
	crlf)
		printf '%s  /app/scripts/demo.sh\r\n' \
			"$(tr 'a-f' 'A-F' < "$state/image_hash")"
		exit 0
		;;
	fail)
		printf 'sha256sum: /app/scripts/demo.sh: No such file or directory\n' >&2
		exit 1
		;;
	garbage)
		printf 'this is not a sha256 digest\n'
		exit 0
		;;
	esac
	printf 'fake docker: unknown probe mode %s\n' "$mode" >&2
	exit 1
	;;
compose)
	case "${2:-}" in
	version)
		exit 0
		;;
	build)
		printf '1\n' > "$state/exists"
		printf '%s\n' "$FAKE_CHECKOUT_HASH" > "$state/image_hash"
		exit 0
		;;
	run)
		mkdir -p "$FAKE_DEMO_ROOT/artifacts/demo"
		printf '<html><body>fake demo report</body></html>\n' \
			> "$FAKE_DEMO_ROOT/artifacts/demo/daily-2026-01-02.html"
		exit 0
		;;
	up | stop | down)
		exit 0
		;;
	esac
	printf 'fake docker: unsupported compose subcommand: %s\n' "${2:-}" >&2
	exit 1
	;;
esac
printf 'fake docker: unsupported command: %s\n' "${1:-}" >&2
exit 1
SHIM
chmod +x "$FAKE_BIN/docker"

# preflight only checks python3 presence; wait_for_prometheus_self_scrape and
# verify-dashboard must not reach a port or sleep.
cat > "$FAKE_BIN/python3" <<'EOF'
#!/bin/sh
exit 0
EOF
chmod +x "$FAKE_BIN/python3"

# `up` runs in a temporary root copy (byte-identical script) so the real
# checkout's artifacts/demo stays untouched. verify-dashboard is stubbed.
cp "$DEMO_SCRIPT" "$FAKE_ROOT/scripts/demo.sh"
chmod +x "$FAKE_ROOT/scripts/demo.sh"
cat > "$FAKE_ROOT/scripts/verify-dashboard.sh" <<'EOF'
#!/bin/sh
exit 0
EOF
chmod +x "$FAKE_ROOT/scripts/verify-dashboard.sh"
UP_SCRIPT="$FAKE_ROOT/scripts/demo.sh"

CURRENT_HASH=$(host_hash "$FAKE_ROOT/scripts/demo.sh")
[ "${#CURRENT_HASH}" -eq 64 ] || fail "could not compute checkout hash"

FAKE_DEMO_ROOT="$FAKE_ROOT"
FAKE_CHECKOUT_HASH="$CURRENT_HASH"
export FAKE_DOCKER_STATE FAKE_DOCKER_LOG FAKE_DEMO_ROOT FAKE_CHECKOUT_HASH
PATH="$FAKE_BIN:$PATH"
export PATH
unset RECON_DEMO_FORCE_BUILD || true

reset_state() {
	exists=$1
	hash=$2
	mode=$3
	rm -rf "$FAKE_DOCKER_STATE"
	mkdir -p "$FAKE_DOCKER_STATE"
	printf '%s\n' "$exists" > "$FAKE_DOCKER_STATE/exists"
	printf '%s\n' "$hash" > "$FAKE_DOCKER_STATE/image_hash"
	printf '%s\n' "$mode" > "$FAKE_DOCKER_STATE/probe_mode"
	: > "$FAKE_DOCKER_LOG"
	rm -rf "$FAKE_ROOT/artifacts"
}

log_count() {
	pattern=$1
	if [ -f "$FAKE_DOCKER_LOG" ]; then
		count=$(grep -c "$pattern" "$FAKE_DOCKER_LOG" || true)
		printf '%s\n' "${count:-0}"
	else
		printf '0\n'
	fi
}

run_demo() {
	script=$1
	action=$2
	force=$3
	if [ "$force" = "1" ]; then
		if ( RECON_DEMO_FORCE_BUILD=1 "$script" "$action" ) >"$TMP/out" 2>"$TMP/err"; then
			RUN_RC=0
		else
			RUN_RC=$?
		fi
	else
		if ( unset RECON_DEMO_FORCE_BUILD; "$script" "$action" ) >"$TMP/out" 2>"$TMP/err"; then
			RUN_RC=0
		else
			RUN_RC=$?
		fi
	fi
	RUN_OUT=$(cat "$TMP/out")
	RUN_ERR=$(cat "$TMP/err")
}

expect_rc() {
	label=$1
	want=$2
	[ "$RUN_RC" -eq "$want" ] || fail "$label: exit $RUN_RC, want $want; stdout:
$RUN_OUT
stderr:
$RUN_ERR"
}

expect_contains() {
	label=$1
	haystack=$2
	needle=$3
	case "$haystack" in
	*"$needle"*) ;;
	*) fail "$label: output missing '$needle':
$haystack" ;;
	esac
}

expect_count() {
	label=$1
	pattern=$2
	want=$3
	got=$(log_count "$pattern")
	[ "$got" -eq "$want" ] || fail "$label: docker calls matching '$pattern' = $got, want $want; log:
$(cat "$FAKE_DOCKER_LOG")"
}

PROBE_PATTERN='^run --rm --network none --entrypoint sha256sum recon-agent:local /app/scripts/demo.sh$'
BUILD_PATTERN='^compose build$'
INSPECT_PATTERN='^image inspect recon-agent:local$'
STALE_HASH=0000000000000000000000000000000000000000000000000000000000000000

# --- check matrix -----------------------------------------------------------

# 1. stale image (hash mismatch) => 3
reset_state 1 "$STALE_HASH" hash
run_demo "$DEMO_SCRIPT" check 0
expect_rc "check stale" 3
expect_contains "check stale" "$RUN_OUT" "image: rebuild required"
expect_contains "check stale" "$RUN_OUT" "scripts/demo.sh differs"
expect_count "check stale" "$INSPECT_PATTERN" 1
expect_count "check stale" "$PROBE_PATTERN" 1
expect_count "check stale" "$BUILD_PATTERN" 0
pass "check stale image exits 3 (hash mismatch, one probe, no build)"

# 2. matching image => 0
reset_state 1 "$CURRENT_HASH" hash
run_demo "$DEMO_SCRIPT" check 0
expect_rc "check matching" 0
expect_contains "check matching" "$RUN_OUT" "image: current"
expect_count "check matching" "$INSPECT_PATTERN" 1
expect_count "check matching" "$PROBE_PATTERN" 1
expect_count "check matching" "$BUILD_PATTERN" 0
pass "check matching image exits 0 (one probe, no build)"

# 3. absent image => 3, inspect only (no probe)
reset_state 0 "$CURRENT_HASH" hash
run_demo "$DEMO_SCRIPT" check 0
expect_rc "check absent" 3
expect_contains "check absent" "$RUN_OUT" "image: rebuild required"
expect_contains "check absent" "$RUN_OUT" "image absent"
expect_count "check absent" "$INSPECT_PATTERN" 1
expect_count "check absent" "$PROBE_PATTERN" 0
expect_count "check absent" "$BUILD_PATTERN" 0
pass "check absent image exits 3 after inspect only"

# 4. missing/unreadable baked script => 3
reset_state 1 "$CURRENT_HASH" fail
run_demo "$DEMO_SCRIPT" check 0
expect_rc "check missing script" 3
expect_contains "check missing script" "$RUN_OUT" "image: rebuild required"
expect_contains "check missing script" "$RUN_OUT" "image has no readable /app/scripts/demo.sh"
expect_count "check missing script" "$INSPECT_PATTERN" 1
expect_count "check missing script" "$PROBE_PATTERN" 1
expect_count "check missing script" "$BUILD_PATTERN" 0
pass "check missing image script exits 3"

# 5. RECON_DEMO_FORCE_BUILD=1 on matching image => 3
reset_state 1 "$CURRENT_HASH" hash
run_demo "$DEMO_SCRIPT" check 1
expect_rc "check forced" 3
expect_contains "check forced" "$RUN_OUT" "image: rebuild required"
expect_contains "check forced" "$RUN_OUT" "RECON_DEMO_FORCE_BUILD=1"
expect_count "check forced" "$INSPECT_PATTERN" 1
expect_count "check forced" "$PROBE_PATTERN" 0
expect_count "check forced" "$BUILD_PATTERN" 0
pass "check forced-equal exits 3 with force reason"

# Probe edge cases: CRLF + uppercase first field matches, garbage is stale.
reset_state 1 "$CURRENT_HASH" crlf
run_demo "$DEMO_SCRIPT" check 0
expect_rc "check crlf uppercase" 0
expect_contains "check crlf uppercase" "$RUN_OUT" "image: current"
expect_count "check crlf uppercase" "$BUILD_PATTERN" 0
pass "check accepts uppercase/CRLF probe digest"

reset_state 1 "$CURRENT_HASH" garbage
run_demo "$DEMO_SCRIPT" check 0
expect_rc "check garbage probe" 3
expect_contains "check garbage probe" "$RUN_OUT" "image has no readable /app/scripts/demo.sh"
expect_count "check garbage probe" "$BUILD_PATTERN" 0
pass "check treats garbage probe output as stale"

# --- up build decisions -----------------------------------------------------

# Current image: no build.
reset_state 1 "$CURRENT_HASH" hash
run_demo "$UP_SCRIPT" up 0
expect_rc "up current" 0
expect_contains "up current" "$RUN_OUT" "matches the checkout scripts/demo.sh"
expect_count "up current" "$INSPECT_PATTERN" 1
expect_count "up current" "$PROBE_PATTERN" 1
expect_count "up current" "$BUILD_PATTERN" 0
[ -s "$FAKE_ROOT/artifacts/demo/daily-2026-01-02.html" ] ||
	fail "up current: fake setup did not produce a report"
pass "up on matching image skips build"

# Stale image: one build, one probe (never re-probed after build), then the
# next up and check see the current image with no rebuild loop.
reset_state 1 "$STALE_HASH" hash
run_demo "$UP_SCRIPT" up 0
expect_rc "up stale" 0
expect_contains "up stale" "$RUN_OUT" "Rebuilding recon-agent:local: scripts/demo.sh differs"
expect_count "up stale" "$PROBE_PATTERN" 1
expect_count "up stale" "$BUILD_PATTERN" 1

run_demo "$UP_SCRIPT" up 0
expect_rc "up after build" 0
expect_contains "up after build" "$RUN_OUT" "matches the checkout scripts/demo.sh"
expect_count "up after build" "$PROBE_PATTERN" 2
expect_count "up after build" "$BUILD_PATTERN" 1

run_demo "$UP_SCRIPT" check 0
expect_rc "check after build" 0
expect_contains "check after build" "$RUN_OUT" "image: current"
expect_count "check after build" "$PROBE_PATTERN" 3
expect_count "check after build" "$BUILD_PATTERN" 1
pass "up on stale image builds once, then current (no rebuild loop)"

# Absent image: builds without probing.
reset_state 0 "$CURRENT_HASH" hash
run_demo "$UP_SCRIPT" up 0
expect_rc "up absent" 0
expect_contains "up absent" "$RUN_OUT" "Rebuilding recon-agent:local: image absent"
expect_count "up absent" "$INSPECT_PATTERN" 1
expect_count "up absent" "$PROBE_PATTERN" 0
expect_count "up absent" "$BUILD_PATTERN" 1
pass "up on absent image builds once without probing"

# Missing baked script: builds after probe failure.
reset_state 1 "$CURRENT_HASH" fail
run_demo "$UP_SCRIPT" up 0
expect_rc "up missing script" 0
expect_contains "up missing script" "$RUN_OUT" "Rebuilding recon-agent:local: image has no readable /app/scripts/demo.sh"
expect_count "up missing script" "$PROBE_PATTERN" 1
expect_count "up missing script" "$BUILD_PATTERN" 1
pass "up rebuilds when baked script cannot be hashed"

# Forced build on an otherwise current image.
reset_state 1 "$CURRENT_HASH" hash
run_demo "$UP_SCRIPT" up 1
expect_rc "up forced" 0
expect_contains "up forced" "$RUN_OUT" "Rebuilding recon-agent:local: RECON_DEMO_FORCE_BUILD=1"
expect_count "up forced" "$PROBE_PATTERN" 0
expect_count "up forced" "$BUILD_PATTERN" 1
pass "up honors RECON_DEMO_FORCE_BUILD=1 on matching image"

printf 'demo_test: OK\n'
