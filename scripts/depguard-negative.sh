#!/bin/sh
# Negative depguard check: prove that the agent-tools-no-network rule rejects
# network imports in internal/agent/tools while existing code (net/url) passes.
# The trap removes the injected file on every exit path.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

TARGET="internal/agent/tools/zz_depguard_negative.go"
STATUS_BEFORE=$(git status --porcelain)

cleanup() {
	rm -f "$TARGET"
}
trap cleanup EXIT INT TERM

run_lint() {
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./internal/agent/tools
}

if [ -e "$TARGET" ]; then
	printf 'depguard-negative: %s already exists\n' "$TARGET" >&2
	exit 1
fi

if ! output=$(run_lint 2>&1); then
	printf 'depguard-negative: positive control failed (existing tools package with net/url must pass)\n%s\n' "$output" >&2
	exit 1
fi
printf 'depguard-negative: positive control passed (net/url allowed)\n'

expect_rejected() {
	case_name=$1
	if output=$(run_lint 2>&1); then
		printf 'depguard-negative: %s was not rejected\n%s\n' "$case_name" "$output" >&2
		exit 1
	fi
	if ! printf '%s\n' "$output" | grep -q 'depguard'; then
		printf 'depguard-negative: %s failed for a reason other than depguard\n%s\n' "$case_name" "$output" >&2
		exit 1
	fi
	rm -f "$TARGET"
	printf 'depguard-negative: %s rejected\n' "$case_name"
}

cat > "$TARGET" <<'EOF'
package tools

import "net/http"

func ZZDepguardNegativeHTTP() int {
	_ = http.Get
	return http.StatusOK
}
EOF
expect_rejected net/http

cat > "$TARGET" <<'EOF'
package tools

import "net"

func ZZDepguardNegativeNet() int {
	return net.IPv4len
}
EOF
expect_rejected net

if [ -e "$TARGET" ]; then
	printf 'depguard-negative: %s still exists\n' "$TARGET" >&2
	exit 1
fi

STATUS_AFTER=$(git status --porcelain)
if [ "$STATUS_BEFORE" != "$STATUS_AFTER" ]; then
	printf 'depguard-negative: working tree changed\nbefore:\n%s\nafter:\n%s\n' "$STATUS_BEFORE" "$STATUS_AFTER" >&2
	exit 1
fi

printf 'depguard-negative: OK\n'
