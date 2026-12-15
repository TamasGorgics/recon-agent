#!/bin/sh
# M5-12 full-stack demo orchestration.
#
#   scripts/demo.sh up      build if the image is stale, start the stack, seed
#                           the demo database, replay the fixed M2 cassettes and
#                           render the daily HTML report, verify both
#                           dashboards, and leave everything running for the
#                           click path.
#   scripts/demo.sh setup   the one-shot demo-setup container entrypoint; it
#                           is invoked by `up` through
#                           `docker compose run --rm --no-deps demo-setup`.
#   scripts/demo.sh check   report whether recon-agent:local matches the
#                           checkout scripts/demo.sh without building or
#                           mutating anything (exit 0 current, 3 rebuild
#                           required, 1 error).
#   scripts/demo.sh down    `docker compose down` (volumes/reports preserved).
#   scripts/demo.sh reset   `docker compose down -v` and remove artifacts/demo.
#
# The seeded data is synthetic and the LLM is cassette-only. No live key or
# network access is used after the one-time image build. See docs/demo.md for
# the click path and the local-only credentials.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

IMAGE=recon-agent:local
ARTIFACTS_DIR="$ROOT/artifacts/demo"

log() {
	printf '%s\n' "$*"
}

die() {
	printf 'demo: %s\n' "$*" >&2
	exit 1
}

usage() {
	cat <<'EOF'
usage: scripts/demo.sh <up|setup|check|down|reset>

  up      build the image only when it is stale, start the stack, seed the
          demo database, replay the fixed M2 cassettes (12 committed files, no
          live calls), render the daily HTML report, verify both Grafana
          dashboards, print the URLs, and leave the stack running
  setup   internal one-shot step used by `up` inside demo-setup
  check   report whether recon-agent:local matches the checkout scripts/demo.sh
          (exit 0 current, 3 rebuild required, 1 error); never builds
  down    docker compose down; volumes and artifacts are preserved
  reset   docker compose down -v and remove artifacts/demo
EOF
}

# host_script_hash prints the lowercase SHA-256 of the checkout scripts/demo.sh.
# GNU sha256sum is preferred; macOS ships shasum. The caller validates the
# shape and never treats an empty or failed hash as current.
host_script_hash() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$ROOT/scripts/demo.sh" 2>/dev/null | awk 'NR == 1 { print $1; exit }' |
			tr -d '\r' | tr 'A-F' 'a-f'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$ROOT/scripts/demo.sh" 2>/dev/null | awk 'NR == 1 { print $1; exit }' |
			tr -d '\r' | tr 'A-F' 'a-f'
	else
		return 1
	fi
}

# image_script_hash probes the baked copy with no network and no database. It
# takes the first whitespace-separated field and strips CR/LF so a CRLF or
# padded probe still compares; a failed probe prints nothing and the caller
# treats that as stale.
image_script_hash() {
	probe_output=$(docker run --rm --network none --entrypoint sha256sum "$IMAGE" \
		/app/scripts/demo.sh 2>/dev/null) || return 1
	printf '%s\n' "$probe_output" | tr -d '\r' | awk 'NR == 1 { print $1; exit }' |
		tr 'A-F' 'a-f'
}

# image_freshness is the single rebuild decision shared by `up` and `check`.
# It sets image_reason and returns 0 when the image is current, 3 when a build
# is required, and 1 when the decision cannot be made. It runs at most one
# image probe, never builds, and never mutates the image.
image_freshness() {
	image_reason=
	if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
		image_reason="image absent"
		return 3
	fi

	# Force skips the comparison, so a host without a hash tool can still
	# rebuild; only a real comparison requires sha256sum or shasum.
	if [ "${RECON_DEMO_FORCE_BUILD:-0}" = "1" ]; then
		image_reason="RECON_DEMO_FORCE_BUILD=1"
		return 3
	fi

	checkout_hash=$(host_script_hash) || checkout_hash=
	case "$checkout_hash" in
	*[!0-9a-f]*) checkout_hash= ;;
	esac
	if [ "${#checkout_hash}" -ne 64 ]; then
		die "cannot compute the SHA-256 of scripts/demo.sh (need sha256sum or shasum)"
	fi

	image_hash=$(image_script_hash) || image_hash=
	case "$image_hash" in
	*[!0-9a-f]*) image_hash= ;;
	esac
	if [ "${#image_hash}" -ne 64 ]; then
		image_reason="image has no readable /app/scripts/demo.sh"
		return 3
	fi

	if [ "$checkout_hash" != "$image_hash" ]; then
		image_reason="scripts/demo.sh differs (checkout $checkout_hash, image $image_hash)"
		return 3
	fi
	return 0
}

preflight() {
	command -v docker >/dev/null 2>&1 || die "docker is required (https://docs.docker.com/get-docker/)"
	docker info >/dev/null 2>&1 || die "the docker daemon is not reachable; start Docker Desktop or the docker service"
	docker compose version >/dev/null 2>&1 || die "docker compose v2 is required (the 'docker compose' plugin)"
	command -v python3 >/dev/null 2>&1 || die "python3 is required for ./scripts/verify-dashboard.sh"
}

build_image() {
	log "Building $IMAGE (uncached base images and Go modules need network)..."
	docker compose build
}

# latest_report prints the newest daily report path, or nothing when the setup
# step did not write one.
latest_report() {
	ls -1t "$ARTIFACTS_DIR"/daily-*.html 2>/dev/null | head -n 1 || true
}

# wait_for_prometheus_self_scrape waits for the first 15s scrape cycle so the
# self-scrape stat panel has a sample before verify-dashboard runs. A fresh
# volume starts Prometheus at the same time as the demo, and a zero-row panel is
# a failure by contract.
wait_for_prometheus_self_scrape() {
	prometheus_port=${PROMETHEUS_PORT:-9090}
	attempts=0
	while [ "$attempts" -lt 30 ]; do
		attempts=$((attempts + 1))
		if python3 - "$prometheus_port" <<'PY' >/dev/null 2>&1
import json
import sys
import urllib.request

port = sys.argv[1]
url = f"http://127.0.0.1:{port}/api/v1/query?query=up%7Bjob%3D%22prometheus%22%7D"
with urllib.request.urlopen(url, timeout=2) as response:
    body = json.load(response)
if body.get("status") != "success" or not body.get("data", {}).get("result"):
    raise SystemExit(1)
PY
		then
			return 0
		fi
		sleep 1
	done
	die "Prometheus did not report a self-scrape within 30s; check docker compose logs prometheus"
}

cmd_up() {
	preflight

	# One decision per `up`: build at most once, and do not re-probe after a
	# build. The next `up` sees the freshly baked script and does not rebuild.
	if image_freshness; then
		log "Image $IMAGE matches the checkout scripts/demo.sh"
	else
		decision=$?
		[ "$decision" -eq 3 ] || die "could not decide whether $IMAGE is current"
		log "Rebuilding $IMAGE: $image_reason"
		build_image
	fi

	mkdir -p "$ARTIFACTS_DIR"

	log "Starting infrastructure (postgres, phoenix, prometheus, grafana)..."
	docker compose up -d --wait postgres phoenix prometheus grafana

	# Tolerate "not created yet" on the first run; never let old app containers
	# race the destructive seed or observe the pre-disable agent switch.
	log "Stopping old app services (api, worker, outbox) if present..."
	docker compose stop api worker outbox >/dev/null 2>&1 || true

	log "Running demo setup (migrate, seed, M2 cassette replay, daily report)..."
	docker compose run --rm --no-deps -T demo-setup

	log "Starting app services (api, worker, outbox)..."
	docker compose up -d --wait api worker outbox

	wait_for_prometheus_self_scrape

	log "Verifying both Grafana dashboards..."
	./scripts/verify-dashboard.sh

	report=$(latest_report)
	[ -n "$report" ] || die "demo setup did not write artifacts/demo/daily-*.html"
	[ -s "$report" ] || die "demo report is empty: $report"

	report_date=${report##*/daily-}
	report_date=${report_date%.html}
	api_port=${API_PORT:-8080}
	grafana_port=${GRAFANA_PORT:-3000}
	prometheus_port=${PROMETHEUS_PORT:-9090}

	cat <<EOF

Demo stack is running (synthetic data; cassette LLM; no live calls).

  Grafana       http://127.0.0.1:$grafana_port
                user: ${RECON_GRAFANA_ADMIN_USER:-admin}
                password: ${RECON_GRAFANA_ADMIN_PASSWORD:-recon_admin_local_only}
                dashboards: Recon Ops, Recon Agent Quality (folder "Recon")
  Phoenix       http://127.0.0.1:6006
  Prometheus    http://127.0.0.1:$prometheus_port
  API           http://127.0.0.1:$api_port (health: /healthz)
  Postgres      postgres://recon:recon@127.0.0.1:${POSTGRES_PORT:-5432}/recon?sslmode=disable

  Daily report  $report
  Business date $report_date

Stop the stack with: make demo-down
Wipe volumes and reports with: make demo-reset

Upgrading a pre-fix demo volume? Its old outbox rows are preserved by the
guarded reset, so run \`make demo-reset\` once before the next \`make demo\`.

The image rebuilds automatically when the committed scripts/demo.sh changes.
Force a rebuild with \`RECON_DEMO_FORCE_BUILD=1 make demo\`, and inspect the
decision without building with \`scripts/demo.sh check\`.
EOF
}

cmd_check() {
	preflight
	if image_freshness; then
		log "image: current"
		return 0
	else
		decision=$?
	fi
	[ "$decision" -eq 3 ] || die "could not decide whether $IMAGE is current"
	log "image: rebuild required ($image_reason)"
	return 3
}

migrate_with_retry() {
	if output=$(recon migrate up 2>&1); then
		printf '%s\n' "$output"
		return 0
	fi
	printf '%s\n' "$output" >&2
	case "$output" in
	*42P01*)
		log "recon migrate up hit a 42P01 race; retrying once" >&2
		recon migrate up
		;;
	*)
		die "recon migrate up failed (see the log above)"
		;;
	esac
}

cmd_setup() {
	[ -n "${DATABASE_URL:-}" ] || die "demo setup: DATABASE_URL is required"

	mkdir -p /artifacts/demo

	log "Migrating the demo database..."
	migrate_with_retry

	# The guarded reset is the authority on what may be dropped: it refuses any
	# untagged outbox or eval row and preserves the database. This read-only
	# check gives an upgraded (pre-scheduler-switch) volume a clear one-time
	# hint before the seed; it never deletes anything. With the demo worker's
	# daily schedulers disabled, a normal demo run creates no outbox rows.
	outbox_rows=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -c 'SELECT count(*) FROM outbox' |
		tr -d '[:space:]')
	if [ "${outbox_rows:-0}" -ne 0 ]; then
		die "demo setup: outbox contains ${outbox_rows} untagged row(s) from an earlier or real run; the guarded reset will not delete them. Upgrade an old demo volume once with 'make demo-reset', then re-run 'make demo'."
	fi

	log "Seeding 14 days of synthetic demo data..."
	TZ=UTC recon demo quality --seed 1 --days 14 --difficulty realistic --reset

	log "Disabling the agent kill switch before app services start..."
	psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c \
		"UPDATE system_switches SET enabled = false, reason = 'demo-setup', updated_by = 'demo-setup', updated_at = now() WHERE name = 'agent_enabled';"

	# eval_runs.id is a UUID, so the rows a replay creates cannot be recognized
	# by id ordering. Capture the database clock immediately before the replay
	# and use it as a conservative lower bound; assign one batch id for both the
	# eval_runs and eval_case_results markers. A re-run gets a fresh baseline,
	# so it never adopts an earlier row.
	m2_baseline=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -c 'SELECT now()')
	[ -n "$m2_baseline" ] || die "demo setup: could not capture the pre-replay M2 baseline"
	m2_batch_id=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -c 'SELECT gen_random_uuid()')
	[ -n "$m2_batch_id" ] || die "demo setup: could not allocate the M2 demo batch id"

	# The e2e cassettes are record-only (Q-53/Q-68); the replayable corpus is
	# the fixed M2 fixture. Capture the output so the demo can assert the
	# summary without losing stdout/stderr on failure.
	log "Replaying the fixed M2 cassette suite (12 committed cassettes)..."
	if m2_output=$(TZ=UTC recon-eval run --suite m2 --llm cassette 2>&1); then
		printf '%s\n' "$m2_output"
	else
		printf '%s\n' "$m2_output" >&2
		die "recon-eval run --suite m2 failed (see the output above); no live fallback"
	fi
	printf '%s\n' "$m2_output" | grep -q 'suite=m2' ||
		die "M2 replay summary is missing suite=m2"
	printf '%s\n' "$m2_output" | grep -q 'scenarios=fee_variance,reference_typo,duplicate_charge' ||
		die "M2 replay summary is missing the three scenarios"
	printf '%s\n' "$m2_output" | grep -q 'cassettes=12' ||
		die "M2 replay summary is missing cassettes=12"
	printf '%s\n' "$m2_output" | grep -q 'llm=cassette' ||
		die "M2 replay summary is missing llm=cassette"
	printf '%s\n' "$m2_output" | grep -q 'live_calls=0' ||
		die "M2 replay summary is missing live_calls=0"

	# Prove the demo-owned eval rows for the next guarded reset. The fixed M2
	# replay normally runs in its own eval sandbox and persists no eval_runs in
	# this database; if a future path does persist suite=m2 rows, tag only the
	# ones started at/after the pre-replay baseline. Pre-baseline, non-M2, and
	# real rows are never adopted, and an existing marker keeps its first owner.
	log "Tagging M2 eval rows created after the pre-replay baseline (if any)..."
	psql "$DATABASE_URL" -v ON_ERROR_STOP=1 \
		-v baseline="$m2_baseline" -v batch="$m2_batch_id" <<'SQL'
BEGIN;
WITH new_m2_runs AS (
    SELECT id
      FROM eval_runs
     WHERE suite = 'm2'
       AND started_at >= :'baseline'::timestamptz
)
INSERT INTO demo_metadata (table_name, row_key, layer, batch_id)
SELECT 'eval_runs', id::text, 'quality', :'batch'::uuid
  FROM new_m2_runs
ON CONFLICT (table_name, row_key) DO NOTHING;

WITH new_m2_runs AS (
    SELECT id
      FROM eval_runs
     WHERE suite = 'm2'
       AND started_at >= :'baseline'::timestamptz
)
INSERT INTO demo_metadata (table_name, row_key, layer, batch_id)
SELECT 'eval_case_results', result.id::text, 'quality', :'batch'::uuid
  FROM eval_case_results AS result
  JOIN new_m2_runs AS run ON run.id = result.eval_run_id
ON CONFLICT (table_name, row_key) DO NOTHING;
COMMIT;
SQL

	untagged_m2_rows=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA \
		-v baseline="$m2_baseline" <<'SQL' | tr -d '[:space:]'
SELECT count(*)
  FROM eval_runs AS run
 WHERE run.suite = 'm2'
   AND run.started_at >= :'baseline'::timestamptz
   AND NOT EXISTS (
         SELECT 1
           FROM demo_metadata AS marker
          WHERE marker.table_name = 'eval_runs'
            AND marker.row_key = run.id::text);
SQL
)
	[ "${untagged_m2_rows:-0}" -eq 0 ] ||
		die "demo setup: ${untagged_m2_rows} new M2 eval_runs row(s) are still untagged"

	untagged_m2_case_rows=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA \
		-v baseline="$m2_baseline" <<'SQL' | tr -d '[:space:]'
SELECT count(*)
  FROM eval_case_results AS result
  JOIN eval_runs AS run ON run.id = result.eval_run_id
 WHERE run.suite = 'm2'
   AND run.started_at >= :'baseline'::timestamptz
   AND NOT EXISTS (
         SELECT 1
           FROM demo_metadata AS marker
          WHERE marker.table_name = 'eval_case_results'
            AND marker.row_key = result.id::text);
SQL
)
	[ "${untagged_m2_case_rows:-0}" -eq 0 ] ||
		die "demo setup: ${untagged_m2_case_rows} new M2 eval_case_results row(s) are still untagged"
	log "M2 eval tag assertions: eval_runs=${untagged_m2_rows:-0} untagged, eval_case_results=${untagged_m2_case_rows:-0} untagged"

	if [ -n "${DEMO_DATE:-}" ]; then
		log "Using external DEMO_DATE override $DEMO_DATE (must match the seeded decision day)"
	else
		# The latest seeded decision day, not the wall clock. UTC is pinned so a
		# setup crossing UTC midnight still reports the same day it seeded.
		DEMO_DATE=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -c \
			"SELECT COALESCE(max((decided_at AT TIME ZONE 'UTC')::date)::text, '') FROM approvals" |
			tr -d '[:space:]')
		if [ -z "$DEMO_DATE" ]; then
			DEMO_DATE=$(date -u +%F)
			log "No approval rows: falling back to UTC today ($DEMO_DATE)"
		fi
	fi
	export DEMO_DATE

	case "$DEMO_DATE" in
	[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]) ;;
	*) die "demo setup: invalid DEMO_DATE '$DEMO_DATE' (want YYYY-MM-DD)" ;;
	esac

	report="/artifacts/demo/daily-$DEMO_DATE.html"
	log "Rendering the daily report for $DEMO_DATE..."
	TZ=UTC recon report daily --date "$DEMO_DATE" --format html --out "$report"

	[ -s "$report" ] || die "demo setup: report is empty: $report"
	grep -q "Business date $DEMO_DATE" "$report" ||
		die "demo setup: report does not name business date $DEMO_DATE"
	grep -qi "proposal" "$report" || die "demo setup: report has no proposal content"
	grep -qi "approval" "$report" || die "demo setup: report has no approval content"
	grep -qi "case" "$report" || die "demo setup: report has no case content"

	# DEMO_DATE is shape-validated above, so it is safe to inline in these
	# read-only assertions. psql -c does not perform :'var' interpolation.
	proposals=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -c \
		"SELECT count(*) FROM proposals WHERE (created_at AT TIME ZONE 'UTC')::date = DATE '$DEMO_DATE'" |
		tr -d '[:space:]')
	approvals=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -c \
		"SELECT count(*) FROM approvals WHERE (decided_at AT TIME ZONE 'UTC')::date = DATE '$DEMO_DATE'" |
		tr -d '[:space:]')
	cases=$(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -c \
		"SELECT count(*) FROM cases WHERE (created_at AT TIME ZONE 'UTC')::date = DATE '$DEMO_DATE'" |
		tr -d '[:space:]')

	[ "${proposals:-0}" -gt 0 ] || die "demo setup: no proposals on $DEMO_DATE (count=${proposals:-0})"
	[ "${approvals:-0}" -gt 0 ] || die "demo setup: no approvals on $DEMO_DATE (count=${approvals:-0})"
	[ "${cases:-0}" -gt 0 ] || die "demo setup: no cases on $DEMO_DATE (count=${cases:-0})"

	log ""
	log "Demo setup complete for $DEMO_DATE"
	log "  proposals on date: $proposals"
	log "  approvals on date: $approvals"
	log "  cases on date:     $cases"
	log "  report:            $report"
}

cmd_down() {
	log "Stopping the demo stack (volumes and artifacts are preserved)..."
	docker compose down
}

cmd_reset() {
	log "Stopping the demo stack and removing its volumes..."
	docker compose down -v
	log "Removing artifacts/demo..."
	rm -rf "$ARTIFACTS_DIR"
}

case "${1:-}" in
up)
	cmd_up
	;;
setup)
	cmd_setup
	;;
check)
	cmd_check
	;;
down)
	cmd_down
	;;
reset)
	cmd_reset
	;;
help | -h | --help)
	usage
	;;
*)
	usage >&2
	exit 2
	;;
esac
