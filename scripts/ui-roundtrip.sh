#!/bin/sh
# M5-10 approval-queue UI manual round trip.
#
# Logs in through the real UI form, reads the queue, approves one proposal,
# rejects the other, replays the approval, and asserts the database outcome:
# proposal status/version, approvals.channel='ui', the approver identity, the
# audit actor, and replay without a second approvals/audit row.
#
# Prerequisites:
#   make db-up
#   make migrate
#   DATABASE_URL=postgres://recon:recon@localhost:5432/recon?sslmode=disable
#   UI_API_KEY=<the approver API key configured in API_KEYS>
#   # optional: UI_API_KEY_ID (default dev-approver) must equal that entry's id
#
# API process environment (the script does NOT start the API):
#   DATABASE_APP_URL=postgres://recon_dev_app:recon_dev_app_local_only@localhost:5432/recon?sslmode=disable
#   API_KEYS='[{"id":"dev-approver","role":"approver","key":"<UI_API_KEY>"}]'
#   SLACK_BOT_TOKEN=xoxb-local-ui-roundtrip
#   SLACK_SIGNING_SECRET=local-ui-roundtrip-signing-secret
#   UI_ENABLED=true UI_INSECURE_COOKIE=true API_ADDR=127.0.0.1:8080
#   go run ./cmd/api
#
# UI_INSECURE_COOKIE=true is loopback-only; keep API_ADDR on 127.0.0.1,
# localhost, or ::1. The synthetic seed has stable UUIDs and is one-shot: reset
# the demo database before rerunning.
#
# The script reads DATABASE_URL, API_BASE_URL (default http://127.0.0.1:8080),
# UI_API_KEY, and UI_API_KEY_ID. It never prints UI_API_KEY. When the host has
# no psql it falls back to `docker compose exec -T postgres psql`, so the local
# compose Postgres works without a host client.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

DATABASE_URL=${DATABASE_URL:-postgres://recon:recon@localhost:5432/recon?sslmode=disable}
API_BASE_URL=${API_BASE_URL:-http://127.0.0.1:8080}
API_BASE_URL=${API_BASE_URL%/}
UI_API_KEY_ID=${UI_API_KEY_ID:-dev-approver}

: "${UI_API_KEY:?UI_API_KEY is required (the approver key configured in API_KEYS)}"
if [ "${#UI_API_KEY}" -lt 32 ]; then
    echo "ui-roundtrip: UI_API_KEY must be at least 32 characters (API_KEYS minimum)" >&2
    exit 2
fi

PROPOSAL_ONE=5eed0000-0000-4000-8000-0000000000d1
PROPOSAL_TWO=5eed0000-0000-4000-8000-0000000000d2
CASE_ONE=5eed0000-0000-4000-8000-0000000000c1
CASE_TWO=5eed0000-0000-4000-8000-0000000000c2

TMP_BASE=${TMPDIR:-/tmp}
JAR=$(mktemp "$TMP_BASE/recon-ui-roundtrip-jar.XXXXXX")
BODY=$(mktemp "$TMP_BASE/recon-ui-roundtrip-body.XXXXXX")
HEADERS=$(mktemp "$TMP_BASE/recon-ui-roundtrip-headers.XXXXXX")
KEY_FORM=$(mktemp "$TMP_BASE/recon-ui-roundtrip-key.XXXXXX")
cleanup() { rm -f "$JAR" "$BODY" "$HEADERS" "$KEY_FORM"; }
trap cleanup EXIT INT TERM

step() { printf '\n== %s\n' "$*"; }
pass() { printf 'PASS %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*" >&2; exit 1; }

have_psql() { command -v psql >/dev/null 2>&1; }

db_psql() {
    if have_psql; then
        psql "$DATABASE_URL" -X -q -w -v ON_ERROR_STOP=1 "$@"
    else
        docker compose exec -T postgres psql "$DATABASE_URL" -X -q -w -v ON_ERROR_STOP=1 "$@"
    fi
}

db_file() { # path [psql args...]
    db_path=$1
    shift
    if have_psql; then
        psql "$DATABASE_URL" -X -q -w -A -t -v ON_ERROR_STOP=1 "$@" -f "$db_path"
    else
        docker compose exec -T postgres psql "$DATABASE_URL" -X -q -w -A -t -v ON_ERROR_STOP=1 "$@" -f - < "$db_path"
    fi
}

db_scalar() { db_psql -A -t -c "$1"; }

# psql only interpolates -v variables when it reads commands from stdin or a
# file, not from -c. Feed the query through stdin so a key id containing SQL
# metacharacters stays a literal psql variable, never SQL text.
db_scalar_var() { # name value sql
    if have_psql; then
        printf '%s\n' "$3" | psql "$DATABASE_URL" -X -q -w -A -t -v "$1=$2" -f -
    else
        printf '%s\n' "$3" | docker compose exec -T postgres psql "$DATABASE_URL" -X -q -w -A -t -v "$1=$2" -f -
    fi
}

header_value() { # name
    grep -i "^$1:" "$HEADERS" | head -n 1 | sed 's/^[^:]*:[[:space:]]*//' | tr -d '\r'
}

csrf_from_body() {
    sed -n 's/.*name="_csrf" value="\([^"]*\)".*/\1/p' "$BODY" | head -n 1
}

http_request() { # method path [curl args...]
    http_method=$1
    http_path=$2
    shift 2
    : > "$HEADERS"
    HTTP_STATUS=$(curl -sS --max-time 30 -b "$JAR" -c "$JAR" -X "$http_method" \
        -H "Origin: $API_BASE_URL" -H "Sec-Fetch-Site: same-origin" \
        -D "$HEADERS" -o "$BODY" -w '%{http_code}' \
        "$@" "$API_BASE_URL$http_path") ||
        fail "cannot reach $API_BASE_URL$http_path; start cmd/api with UI_ENABLED=true UI_INSECURE_COOKIE=true API_ADDR=127.0.0.1:8080"
    HTTP_LOCATION=$(header_value Location)
}

assert_eq() { # actual expected label
    if [ "$1" = "$2" ]; then
        pass "$3 = $1"
    else
        fail "$3 = '$1', want '$2'"
    fi
}

expect_status() { # want label
    if [ "$HTTP_STATUS" = "$1" ]; then
        pass "$2: HTTP $HTTP_STATUS"
    else
        fail "$2: HTTP $HTTP_STATUS, want $1 (body: $(head -c 400 "$BODY" | tr '\n' ' '))"
    fi
}

if ! have_psql && ! command -v docker >/dev/null 2>&1; then
    fail "psql is not installed and docker is unavailable; install psql or run from the compose environment"
fi

step "preflight: wait for the UI"
attempt=0
until curl -sS -o /dev/null --max-time 2 "$API_BASE_URL/ui/login" 2>/dev/null; do
    attempt=$((attempt + 1))
    if [ "$attempt" -ge 10 ]; then
        fail "API is not reachable at $API_BASE_URL; start cmd/api with UI_ENABLED=true UI_INSECURE_COOKIE=true API_ADDR=127.0.0.1:8080"
    fi
    sleep 1
done
pass "API reachable at $API_BASE_URL"

step "seed synthetic roundtrip rows"
if [ "${UI_ROUNDTRIP_SKIP_SEED:-0}" = "1" ]; then
    pass "skipped seed (UI_ROUNDTRIP_SKIP_SEED=1)"
else
    db_file scripts/seed-ui-roundtrip.sql -v "approver_key_id=$UI_API_KEY_ID"
    pass "seed applied with approver_key_id=$UI_API_KEY_ID"
fi

APPROVER_ID=$(db_scalar_var key_id "$UI_API_KEY_ID" \
    "SELECT id::text FROM approvers WHERE api_key_id = :'key_id' AND active AND role = 'approver'")
[ -n "$APPROVER_ID" ] ||
    fail "no active approver row maps api_key_id '$UI_API_KEY_ID'; check the seed and API_KEYS"
pass "approver $APPROVER_ID maps api_key_id $UI_API_KEY_ID"

for spec in "$PROPOSAL_ONE|proposal one" "$PROPOSAL_TWO|proposal two"; do
    seed_pid=${spec%%|*}
    seed_label=${spec#*|}
    seed_state=$(db_scalar "SELECT status || '/' || version FROM proposals WHERE id = '$seed_pid'::uuid")
    if [ "$seed_state" != "pending_approval/0" ]; then
        fail "$seed_label $seed_pid is '$seed_state', want pending_approval/0; rerun on a freshly reset demo database"
    fi
    pass "$seed_label $seed_pid is pending_approval/0"
done

step "log in through the real UI form"
http_request GET /ui/login
expect_status 200 "GET /ui/login"
grep -Fq 'name="api_key"' "$BODY" || fail "login page has no api_key field"
LOGIN_CSRF=$(csrf_from_body)
[ -n "$LOGIN_CSRF" ] || fail "login page has no hidden _csrf field"
printf '%s' "$UI_API_KEY" > "$KEY_FORM"
http_request POST /ui/login \
    --data-urlencode "_csrf=$LOGIN_CSRF" \
    --data-urlencode "api_key@$KEY_FORM"
expect_status 303 "POST /ui/login"
assert_eq "$HTTP_LOCATION" "/ui/queue" "login Location"

step "read the pending queue"
http_request GET /ui/queue
expect_status 200 "GET /ui/queue"
grep -Fq 'Signed in with role <strong>approver</strong>' "$BODY" ||
    fail "queue does not show an approver session"
for decision_pid in "$PROPOSAL_ONE" "$PROPOSAL_TWO"; do
    grep -Fq "action=\"/ui/proposals/$decision_pid/decision\"" "$BODY" ||
        fail "queue has no decision form for $decision_pid"
    pass "queue lists decision form for $decision_pid"
done
SESSION_CSRF=$(csrf_from_body)
[ -n "$SESSION_CSRF" ] || fail "queue has no hidden _csrf field"

step "approve proposal one"
http_request POST "/ui/proposals/$PROPOSAL_ONE/decision" \
    --data-urlencode "_csrf=$SESSION_CSRF" \
    --data-urlencode "decision=approved" \
    --data-urlencode "reason=ui roundtrip approved reason"
expect_status 303 "approve $PROPOSAL_ONE"
assert_eq "$HTTP_LOCATION" "/ui/cases/$CASE_ONE?recorded=1" "approve Location"

step "reject proposal two"
http_request POST "/ui/proposals/$PROPOSAL_TWO/decision" \
    --data-urlencode "_csrf=$SESSION_CSRF" \
    --data-urlencode "decision=rejected" \
    --data-urlencode "reason=ui roundtrip rejected reason"
expect_status 303 "reject $PROPOSAL_TWO"
assert_eq "$HTTP_LOCATION" "/ui/cases/$CASE_TWO?recorded=1" "reject Location"

step "the queue no longer lists decided proposals"
http_request GET /ui/queue
expect_status 200 "GET /ui/queue after decisions"
for decided_pid in "$PROPOSAL_ONE" "$PROPOSAL_TWO"; do
    if grep -Fq "action=\"/ui/proposals/$decided_pid/decision\"" "$BODY"; then
        fail "decided proposal $decided_pid still has a decision form"
    fi
    pass "queue removed decision form for $decided_pid"
done

step "assert proposal and approval state"
assert_eq "$(db_scalar "SELECT status || '/' || version FROM proposals WHERE id = '$PROPOSAL_ONE'::uuid")" \
    "approved/1" "proposal one status/version"
assert_eq "$(db_scalar "SELECT status || '/' || version FROM proposals WHERE id = '$PROPOSAL_TWO'::uuid")" \
    "rejected/1" "proposal two status/version"
assert_eq "$(db_scalar "SELECT channel || '|' || decision || '|' || approver_id::text || '|' || signature_valid FROM approvals WHERE proposal_id = '$PROPOSAL_ONE'::uuid")" \
    "ui|approved|$APPROVER_ID|true" "proposal one approvals row"
assert_eq "$(db_scalar "SELECT channel || '|' || decision || '|' || approver_id::text || '|' || signature_valid FROM approvals WHERE proposal_id = '$PROPOSAL_TWO'::uuid")" \
    "ui|rejected|$APPROVER_ID|true" "proposal two approvals row"

step "assert decision audit actor, source, and reason"
assert_eq "$(db_scalar "SELECT actor_type || '|' || actor_id || '|' || (after->>'decision') || '|' || (after->>'source') || '|' || COALESCE(after->>'reason','') FROM audit_log WHERE entity_type = 'proposal' AND entity_id = '$PROPOSAL_ONE' AND action = 'approval.decided' ORDER BY seq ASC LIMIT 1")" \
    "human|$APPROVER_ID|approved|ui|ui roundtrip approved reason" "proposal one decision audit"
assert_eq "$(db_scalar "SELECT actor_type || '|' || actor_id || '|' || (after->>'decision') || '|' || (after->>'source') || '|' || COALESCE(after->>'reason','') FROM audit_log WHERE entity_type = 'proposal' AND entity_id = '$PROPOSAL_TWO' AND action = 'approval.decided' ORDER BY seq ASC LIMIT 1")" \
    "human|$APPROVER_ID|rejected|ui|ui roundtrip rejected reason" "proposal two decision audit"

step "replay the approval"
approvals_before=$(db_scalar "SELECT count(*) FROM approvals WHERE proposal_id = '$PROPOSAL_ONE'::uuid")
audits_before=$(db_scalar "SELECT count(*) FROM audit_log WHERE entity_type = 'proposal' AND entity_id = '$PROPOSAL_ONE' AND action = 'approval.decided'")
assert_eq "$approvals_before" "1" "proposal one approvals before replay"
assert_eq "$audits_before" "1" "proposal one decision audits before replay"
http_request POST "/ui/proposals/$PROPOSAL_ONE/decision" \
    --data-urlencode "_csrf=$SESSION_CSRF" \
    --data-urlencode "decision=approved" \
    --data-urlencode "reason=ui roundtrip approved reason"
expect_status 303 "replay $PROPOSAL_ONE"
assert_eq "$HTTP_LOCATION" "/ui/cases/$CASE_ONE?recorded=1" "replay Location"
assert_eq "$(db_scalar "SELECT count(*) FROM approvals WHERE proposal_id = '$PROPOSAL_ONE'::uuid")" \
    "$approvals_before" "replay approvals count"
assert_eq "$(db_scalar "SELECT count(*) FROM audit_log WHERE entity_type = 'proposal' AND entity_id = '$PROPOSAL_ONE' AND action = 'approval.decided'")" \
    "$audits_before" "replay decision audit count"
assert_eq "$(db_scalar "SELECT status || '/' || version FROM proposals WHERE id = '$PROPOSAL_ONE'::uuid")" \
    "approved/1" "replay proposal status/version"
pass "replay wrote no duplicate approval or audit row"

printf '\nui-roundtrip: OK\n'
