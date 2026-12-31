#!/bin/sh
# M6-09 demo GIF generator and provenance header.
#
# Produces docs/assets/demo.gif (1000x620, 5 frames, 12.00 s, loop) from real
# local command output captured on the approval UI round trip. No Slack UI or
# Slack delivery is shown or claimed: the frames name the approval service's
# UI channel, which uses the same decide path as Slack.
#
#   scripts/render-demo-gif.sh [render|check|capture]
#
#     render   (default) render docs/assets/demo.gif from the sanitised captured
#              output files under scripts/demo-gif/captured/. Needs python3,
#              an SVG->PNG renderer (resvg, rsvg-convert, magick or convert),
#              ffmpeg with the gif encoder and palettegen/paletteuse filters,
#              and sha256sum or shasum. No network, database, or keys.
#     check    verify the committed GIF (magic, size caps, recorded SHA-256 and
#              byte size) and re-render to a temp file to prove the committed
#              GIF matches the captured inputs and this script/toolchain.
#     capture  re-run the real local flow on a disposable Postgres database:
#              create DB, migrate, seed scripts/seed-ui-roundtrip.sql, start
#              cmd/api on a free loopback port with a random local UI_API_KEY
#              (env only, never printed), run scripts/ui-roundtrip.sh, run
#              `recon audit verify`, collect the real rows, rewrite the
#              sanitised captured files, then render. Needs Docker + Compose
#              Postgres (or host psql plus docker for the database), the Go
#              toolchain (module cache or network for `go build`), curl, and
#              the render tools. Never touches the `recon` demo database and
#              never prints the key or DSNs.
#
# Flow captured (source commit b39c5e10e676efee1fa05dd9fbcc075910462cd6,
# capture date 2026-12-30 UTC):
#   1. psql -f scripts/seed-ui-roundtrip.sql  (synthetic break/case + proposals)
#   2. psql                                    (seeded case and proposal rows)
#   3. scripts/ui-roundtrip.sh                 (UI login, pending queue,
#                                               approve/reject through the
#                                               approval service, channel='ui')
#   4. scripts/ui-roundtrip.sh                 (approvals row + audit assertions,
#                                               replay idempotency)
#   5. recon audit verify                      (hash-chained audit verify OK)
#      psql                                    (approvals rows channel='ui')
# The captured files are small verbatim excerpts of that real output; they
# contain no API keys, DSNs, tokens, or home paths. Raw logs are not committed.
#
# Approval-channel disclosure: approvals were decided through the approval
# service UI channel (`approvals.channel='ui'`, same decide path as Slack).
# The proposals are a seeded synthetic UI-roundtrip fixture; no live LLM call
# and no Slack delivery occurred.
#
# Committed artifact provenance:
#   file:      docs/assets/demo.gif
#   sha256:    b295025304bd5fb3746c6b1861bd71c022d6bd64f4486a47e4a6b4cfcbc5cc9c
#   bytes:     147972
#   canvas:    1000x620, 5 frames, 12.00 s, loop, palette-optimised GIF
#   source:    b39c5e10e676efee1fa05dd9fbcc075910462cd6 (capture-time commit)
#   captured:  2026-12-30 UTC
#   flow:      local approval UI /ui round trip + recon audit verify
#   provenance details: docs/assets/README.md
#   regenerate: scripts/render-demo-gif.sh render
#   verify:     scripts/render-demo-gif.sh check
#   re-capture: scripts/render-demo-gif.sh capture
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

GIF_PATH="docs/assets/demo.gif"
CAPTURED_DIR="scripts/demo-gif/captured"
RENDER_PY="scripts/demo-gif/render_frames.py"
SOURCE_COMMIT="b39c5e10e676efee1fa05dd9fbcc075910462cd6"

RECORDED_GIF_SHA256="b295025304bd5fb3746c6b1861bd71c022d6bd64f4486a47e4a6b4cfcbc5cc9c"
RECORDED_GIF_BYTES="147972"

TARGET_MAX_BYTES=2000000
HARD_MAX_BYTES=5000000

log() { printf '%s\n' "$*"; }
die() { printf 'render-demo-gif: %s\n' "$*" >&2; exit 1; }

sha256_file() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk 'NR == 1 { print $1; exit }' | tr -d '\r' | tr 'A-F' 'a-f'
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | awk 'NR == 1 { print $1; exit }' | tr -d '\r' | tr 'A-F' 'a-f'
	else
		die "need sha256sum or shasum to compute the GIF SHA-256"
	fi
}

file_size() {
	wc -c < "$1" | tr -d ' '
}

svg_to_png() { # svg png
	if command -v resvg >/dev/null 2>&1; then
		resvg "$1" "$2" >/dev/null 2>&1
	elif command -v rsvg-convert >/dev/null 2>&1; then
		rsvg-convert -o "$2" "$1"
	elif command -v magick >/dev/null 2>&1; then
		magick "$1" "$2"
	elif command -v convert >/dev/null 2>&1; then
		convert "$1" "$2"
	else
		die "need an SVG->PNG renderer: resvg, rsvg-convert, magick, or convert"
	fi
}

check_render_tools() {
	command -v python3 >/dev/null 2>&1 || die "python3 is required for scripts/demo-gif/render_frames.py"
	command -v ffmpeg >/dev/null 2>&1 || die "ffmpeg is required to encode the GIF"
	ffmpeg -hide_banner -encoders 2>/dev/null | grep -q ' gif ' ||
		die "this ffmpeg has no gif encoder (required)"
	ffmpeg -hide_banner -filters 2>/dev/null | grep -q 'palettegen' ||
		die "this ffmpeg has no palettegen filter (required)"
	ffmpeg -hide_banner -filters 2>/dev/null | grep -q 'paletteuse' ||
		die "this ffmpeg has no paletteuse filter (required)"
	command -v resvg >/dev/null 2>&1 ||
		command -v rsvg-convert >/dev/null 2>&1 ||
		command -v magick >/dev/null 2>&1 ||
		command -v convert >/dev/null 2>&1 ||
		die "need an SVG->PNG renderer: resvg, rsvg-convert, magick, or convert"
	command -v sha256sum >/dev/null 2>&1 ||
		command -v shasum >/dev/null 2>&1 ||
		die "need sha256sum or shasum"
	if command -v fc-match >/dev/null 2>&1; then
		fc-match monospace >/dev/null 2>&1 ||
			die "no monospace font resolved by fc-match; install a monospace font"
	fi
}

render_gif() { # out_path
	out_path=$1
	render_tmp=$(mktemp -d "${TMPDIR:-/tmp}/recon-demo-gif-render.XXXXXX")
	python3 "$RENDER_PY" "$CAPTURED_DIR" "$render_tmp" ||
		{ rm -rf "$render_tmp"; die "frame rendering failed"; }
	frame_count=0
	for svg in "$render_tmp"/frame-*.svg; do
		[ -f "$svg" ] || continue
		png=${svg%.svg}.png
		svg_to_png "$svg" "$png" ||
			{ rm -rf "$render_tmp"; die "SVG->PNG rendering failed for $svg (check the SVG renderer and menlo/monospace font)"; }
		frame_count=$((frame_count + 1))
	done
	[ "$frame_count" -eq 5 ] ||
		{ rm -rf "$render_tmp"; die "expected 5 rendered frames, got $frame_count"; }
	if ! ffmpeg -hide_banner -loglevel error -y -f concat -safe 0 -i "$render_tmp/list.txt" \
		-filter_complex "[0:v]split[a][b];[a]palettegen=stats_mode=full:max_colors=64[p];[b][p]paletteuse=dither=none" \
		-map_metadata -1 -fflags +bitexact -flags:v +bitexact -loop 0 -fps_mode vfr -f gif "$out_path"; then
		rm -rf "$render_tmp"
		die "ffmpeg GIF encode failed"
	fi
	rm -rf "$render_tmp"
}

cmd_render() {
	check_render_tools
	mkdir -p "$(dirname "$GIF_PATH")"
	render_tmp_gif=$(mktemp "${TMPDIR:-/tmp}/recon-demo-gif-out.XXXXXX")
	if render_gif "$render_tmp_gif"; then :; else
		rm -f "$render_tmp_gif"
		exit 1
	fi
	mv "$render_tmp_gif" "$GIF_PATH"
	chmod 0644 "$GIF_PATH"
	bytes=$(file_size "$GIF_PATH")
	sha=$(sha256_file "$GIF_PATH")
	[ "$bytes" -le "$HARD_MAX_BYTES" ] ||
		die "rendered GIF is $bytes bytes, above the $HARD_MAX_BYTES hard cap"
	if [ "$bytes" -gt "$TARGET_MAX_BYTES" ]; then
		log "render-demo-gif: warning: $bytes bytes exceeds the $TARGET_MAX_BYTES target (hard cap $HARD_MAX_BYTES)"
	fi
	log "rendered $GIF_PATH"
	log "  sha256: $sha"
	log "  bytes:  $bytes"
	if [ "$sha" != "$RECORDED_GIF_SHA256" ] || [ "$bytes" != "$RECORDED_GIF_BYTES" ]; then
		log "  note: recorded provenance in this script header/docs/assets/README.md differs;"
		log "        update RECORDED_GIF_SHA256 and RECORDED_GIF_BYTES to the values above."
	fi
}

cmd_check() {
	check_render_tools
	[ -f "$GIF_PATH" ] || die "missing $GIF_PATH; run scripts/render-demo-gif.sh render"
	magic=$(od -An -tx1 -N6 "$GIF_PATH" | tr -d ' \n')
	case "$magic" in
	474946383961|474946383761) ;;
	*) die "$GIF_PATH is not a GIF (magic bytes $magic)" ;;
	esac
	bytes=$(file_size "$GIF_PATH")
	[ "$bytes" -le "$HARD_MAX_BYTES" ] ||
		die "$GIF_PATH is $bytes bytes, above the $HARD_MAX_BYTES hard cap"
	if [ "$bytes" -gt "$TARGET_MAX_BYTES" ]; then
		log "render-demo-gif: warning: $bytes bytes exceeds the $TARGET_MAX_BYTES target"
	fi
	sha=$(sha256_file "$GIF_PATH")
	if [ "$RECORDED_GIF_SHA256" != "TBD" ] && [ "$sha" != "$RECORDED_GIF_SHA256" ]; then
		die "committed GIF SHA-256 $sha differs from recorded $RECORDED_GIF_SHA256"
	fi
	if [ "$RECORDED_GIF_BYTES" != "TBD" ] && [ "$bytes" != "$RECORDED_GIF_BYTES" ]; then
		die "committed GIF size $bytes differs from recorded $RECORDED_GIF_BYTES"
	fi

	check_tmp=$(mktemp -d "${TMPDIR:-/tmp}/recon-demo-gif-check.XXXXXX")
	check_out="$check_tmp/demo.gif"
	if render_gif "$check_out"; then :; else
		rm -rf "$check_tmp"
		exit 1
	fi
	rerender_sha=$(sha256_file "$check_out")
	rm -rf "$check_tmp"
	[ "$rerender_sha" = "$sha" ] ||
		die "re-render SHA-256 $rerender_sha differs from committed $sha (toolchain/font drift or captured inputs changed)"

	log "check: OK"
	log "  file:   $GIF_PATH"
	log "  sha256: $sha"
	log "  bytes:  $bytes"
	log "  source: $SOURCE_COMMIT (capture-time commit)"
	if command -v ffprobe >/dev/null 2>&1; then
		if probe=$(ffprobe -v error -show_entries stream=width,height,nb_frames,avg_frame_rate:format=duration,size -of default=nw=1 "$GIF_PATH" 2>/dev/null); then
			printf '%s\n' "$probe" | sed 's/^/  ffprobe /'
		fi
	fi
}

# --- capture mode helpers -------------------------------------------------

have_psql() { command -v psql >/dev/null 2>&1; }

db_psql() { # dsn [psql args...]
	dsn=$1
	shift
	if have_psql; then
		psql "$dsn" -X -q -w -v ON_ERROR_STOP=1 "$@"
	else
		docker compose exec -T postgres psql "$dsn" -X -q -w -v ON_ERROR_STOP=1 "$@"
	fi
}

free_loopback_port() {
	python3 - <<'PY'
import socket
import sys
for port in range(28080, 28180):
    sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    try:
        sock.bind(("127.0.0.1", port))
    except OSError:
        sock.close()
        continue
    sock.close()
    print(port)
    sys.exit(0)
sys.exit(1)
PY
}

cmd_capture() {
	check_render_tools
	command -v go >/dev/null 2>&1 || die "capture needs the Go toolchain (go build ./cmd/api ./cmd/recon)"
	command -v curl >/dev/null 2>&1 || die "capture needs curl"
	if ! have_psql; then
		command -v docker >/dev/null 2>&1 || die "capture needs host psql or docker compose Postgres"
		docker info >/dev/null 2>&1 || die "capture needs a reachable Docker daemon for the compose Postgres container"
		docker compose version >/dev/null 2>&1 || die "capture needs docker compose v2"
	fi
	[ -f scripts/seed-ui-roundtrip.sql ] || die "missing scripts/seed-ui-roundtrip.sql"
	[ -x scripts/ui-roundtrip.sh ] || die "missing executable scripts/ui-roundtrip.sh"
	[ -f "$RENDER_PY" ] || die "missing $RENDER_PY"

	CAPTURE_TMP=$(mktemp -d "${TMPDIR:-/tmp}/recon-demo-gif-capture.XXXXXX")
	DB_NAME="recon_demo_gif_$$"
	API_PID=
	PG_PORT=${POSTGRES_PORT:-5432}
	ADMIN_MAINT_URL="postgres://recon:recon@localhost:$PG_PORT/postgres?sslmode=disable"
	ADMIN_DB_URL="postgres://recon:recon@localhost:$PG_PORT/$DB_NAME?sslmode=disable"
	APP_DB_URL="postgres://recon_dev_app:recon_dev_app_local_only@localhost:$PG_PORT/$DB_NAME?sslmode=disable"

	cleanup_capture() {
		if [ -n "${API_PID:-}" ]; then
			kill "$API_PID" 2>/dev/null || true
			wait "$API_PID" 2>/dev/null || true
			API_PID=
		fi
		if [ -n "${DB_NAME:-}" ]; then
			db_psql "$ADMIN_MAINT_URL" -c "DROP DATABASE IF EXISTS $DB_NAME" >/dev/null 2>&1 || true
		fi
		if [ -n "${CAPTURE_TMP:-}" ]; then
			rm -rf "$CAPTURE_TMP"
		fi
	}
	trap cleanup_capture EXIT INT TERM

	log "capture: creating disposable database $DB_NAME"
	db_psql "$ADMIN_MAINT_URL" -c "CREATE DATABASE $DB_NAME" >/dev/null ||
		die "could not create disposable database (is the compose Postgres container up on port $PG_PORT?)"

	log "capture: building cmd/api and cmd/recon"
	go build -o "$CAPTURE_TMP/api" ./cmd/api || die "go build ./cmd/api failed"
	go build -o "$CAPTURE_TMP/recon" ./cmd/recon || die "go build ./cmd/recon failed"

	log "capture: migrating disposable database"
	if ! DATABASE_URL="$ADMIN_DB_URL" "$CAPTURE_TMP/recon" migrate up >"$CAPTURE_TMP/migrate.log" 2>&1; then
		tail -n 20 "$CAPTURE_TMP/migrate.log" >&2 || true
		die "migration failed on the disposable database"
	fi

	log "capture: seeding scripts/seed-ui-roundtrip.sql"
	db_psql "$ADMIN_DB_URL" -A -t -v approver_key_id=dev-approver -f - \
		< scripts/seed-ui-roundtrip.sql >"$CAPTURE_TMP/seed.out" ||
		die "seed failed"

	if ! db_psql "$ADMIN_DB_URL" -A -t -f - >"$CAPTURE_TMP/01-cases.txt" <<'SQL'
SELECT 'case ' || id::text || '  priority=' || priority::text || '  value=' || value_minor::text || ' ' || currency || '  status=' || status
  FROM cases
 WHERE id IN ('5eed0000-0000-4000-8000-0000000000c1'::uuid,
              '5eed0000-0000-4000-8000-0000000000c2'::uuid)
 ORDER BY id;
SQL
	then
		die "case context query failed"
	fi

	if ! db_psql "$ADMIN_DB_URL" -A -t -f - >"$CAPTURE_TMP/02-proposals.txt" <<'SQL'
SELECT line FROM (
    SELECT id, 1 AS ord,
           'proposal ' || id::text || '  type=' || type || '  risk_tier=' || risk_tier || '  status=' || status AS line
      FROM proposals
     WHERE id IN ('5eed0000-0000-4000-8000-0000000000d1'::uuid,
                  '5eed0000-0000-4000-8000-0000000000d2'::uuid)
    UNION ALL
    SELECT id, 2 AS ord, '  rationale: ' || rationale AS line
      FROM proposals
     WHERE id IN ('5eed0000-0000-4000-8000-0000000000d1'::uuid,
                  '5eed0000-0000-4000-8000-0000000000d2'::uuid)
) rows ORDER BY id, ord;
SQL
	then
		die "proposal context query failed"
	fi

	UI_API_KEY=$(python3 -c 'import secrets; print(secrets.token_urlsafe(32))')
	[ "${#UI_API_KEY}" -ge 32 ] || die "generated UI_API_KEY is shorter than 32 characters"
	API_KEYS=$(UI_API_KEY="$UI_API_KEY" python3 -c 'import json, os; print(json.dumps([{"id": "dev-approver", "role": "approver", "key": os.environ["UI_API_KEY"]}]))')
	API_PORT=$(free_loopback_port) || die "could not find a free loopback port in 28080-28179"

	export UI_API_KEY API_KEYS
	export UI_API_KEY_ID=dev-approver
	export DATABASE_URL="$ADMIN_DB_URL"
	export DATABASE_APP_URL="$APP_DB_URL"
	export SLACK_BOT_TOKEN="xoxb-local-demo-gif-placeholder"
	export SLACK_SIGNING_SECRET="local-demo-gif-signing-placeholder"
	export UI_ENABLED=true
	export UI_INSECURE_COOKIE=true
	export API_ADDR="127.0.0.1:$API_PORT"
	export API_BASE_URL="http://127.0.0.1:$API_PORT"

	log "capture: starting cmd/api on 127.0.0.1:$API_PORT (loopback only)"
	"$CAPTURE_TMP/api" >"$CAPTURE_TMP/api.log" 2>&1 &
	API_PID=$!
	ready=0
	attempt=0
	while [ "$attempt" -lt 60 ]; do
		attempt=$((attempt + 1))
		if curl -sS -o /dev/null --max-time 2 "$API_BASE_URL/ui/login" 2>/dev/null; then
			ready=1
			break
		fi
		if ! kill -0 "$API_PID" 2>/dev/null; then
			tail -n 20 "$CAPTURE_TMP/api.log" >&2 || true
			die "cmd/api exited before becoming ready"
		fi
		sleep 0.5
	done
	[ "$ready" -eq 1 ] || { tail -n 20 "$CAPTURE_TMP/api.log" >&2 || true; die "cmd/api did not answer /ui/login within 30s"; }

	log "capture: running scripts/ui-roundtrip.sh (UI_ROUNDTRIP_SKIP_SEED=1)"
	if ! UI_ROUNDTRIP_SKIP_SEED=1 scripts/ui-roundtrip.sh >"$CAPTURE_TMP/roundtrip.out" 2>"$CAPTURE_TMP/roundtrip.err"; then
		cat "$CAPTURE_TMP/roundtrip.out" "$CAPTURE_TMP/roundtrip.err" >&2 || true
		die "scripts/ui-roundtrip.sh failed"
	fi
	grep -qx 'ui-roundtrip: OK' "$CAPTURE_TMP/roundtrip.out" ||
		die "ui-roundtrip output is missing the OK marker"
	if grep -qF "$UI_API_KEY" "$CAPTURE_TMP/roundtrip.out" "$CAPTURE_TMP/roundtrip.err" "$CAPTURE_TMP/api.log"; then
		die "captured output contains the UI API key; refusing to continue"
	fi

	log "capture: running recon audit verify"
	if ! "$CAPTURE_TMP/recon" audit verify >"$CAPTURE_TMP/audit.out" 2>"$CAPTURE_TMP/audit.err"; then
		cat "$CAPTURE_TMP/audit.out" "$CAPTURE_TMP/audit.err" >&2 || true
		die "recon audit verify failed"
	fi
	grep -q '^audit verify: OK ' "$CAPTURE_TMP/audit.out" ||
		die "recon audit verify did not report OK"

	if ! db_psql "$ADMIN_DB_URL" -A -t -f - >"$CAPTURE_TMP/07-approval-channels.txt" <<'SQL'
SELECT p.id::text || '|' || a.channel || '|' || a.decision || '|' || a.signature_valid::text
  FROM approvals a
  JOIN proposals p ON p.id = a.proposal_id
 WHERE p.id IN ('5eed0000-0000-4000-8000-0000000000d1'::uuid,
                '5eed0000-0000-4000-8000-0000000000d2'::uuid)
 ORDER BY p.id;
SQL
	then
		die "approvals channel query failed"
	fi

	# Build the sanitised excerpts shown in the frames (exact lines only).
	grep -v '^[[:space:]]*$' "$CAPTURE_TMP/seed.out" >"$CAPTURE_TMP/01-seed.txt"
	awk '/^== log in through the real UI form$/ { p = 1 } p { print } /^PASS queue lists decision form for 5eed0000-0000-4000-8000-0000000000d2$/ { exit }' \
		"$CAPTURE_TMP/roundtrip.out" | grep -v '^[[:space:]]*$' >"$CAPTURE_TMP/03-ui-login-queue.txt"
	{
		awk '/^== approve proposal one$/ { p = 1 } /^== the queue no longer lists decided proposals$/ { p = 0 } p { print }' \
			"$CAPTURE_TMP/roundtrip.out"
		awk '/^== assert proposal and approval state$/ { p = 1 } p { print } /^PASS proposal two approvals row = / { exit }' \
			"$CAPTURE_TMP/roundtrip.out"
	} | grep -v '^[[:space:]]*$' >"$CAPTURE_TMP/04-decisions.txt"
	{
		grep '^PASS proposal one decision audit = ' "$CAPTURE_TMP/roundtrip.out" || true
		grep '^PASS proposal two decision audit = ' "$CAPTURE_TMP/roundtrip.out" || true
		grep '^PASS replay wrote no duplicate approval or audit row$' "$CAPTURE_TMP/roundtrip.out" || true
		grep '^ui-roundtrip: OK$' "$CAPTURE_TMP/roundtrip.out" || true
	} >"$CAPTURE_TMP/05-decision-audit.txt"
	grep -v '^[[:space:]]*$' "$CAPTURE_TMP/audit.out" >"$CAPTURE_TMP/06-audit-verify.txt"

	for name in 01-seed.txt 01-cases.txt 02-proposals.txt 03-ui-login-queue.txt \
		04-decisions.txt 05-decision-audit.txt 06-audit-verify.txt 07-approval-channels.txt; do
		[ -s "$CAPTURE_TMP/$name" ] || die "capture produced an empty $name"
	done

	# Sanitisation gate before anything is written into the repository.
	if grep -qF "$UI_API_KEY" "$CAPTURE_TMP"/0*.txt 2>/dev/null ||
		grep -Eq 'postgres://|/Users/|/home/|xoxb-|api_key|password|secret' "$CAPTURE_TMP"/0*.txt ||
		grep -qF "${HOME:-/nonexistent-home}" "$CAPTURE_TMP"/0*.txt; then
		die "captured files failed the secret/path sanitisation gate; nothing was written"
	fi
	grep -q 'ui|approved' "$CAPTURE_TMP/04-decisions.txt" ||
		die "captured decisions do not show the channel='ui' approvals row"
	grep -q 'audit verify: OK' "$CAPTURE_TMP/06-audit-verify.txt" ||
		die "captured audit verify output is missing the OK line"

	mkdir -p "$CAPTURED_DIR"
	for name in 01-seed.txt 01-cases.txt 02-proposals.txt 03-ui-login-queue.txt \
		04-decisions.txt 05-decision-audit.txt 06-audit-verify.txt 07-approval-channels.txt; do
		cp "$CAPTURE_TMP/$name" "$CAPTURED_DIR/$name"
	done
	log "capture: wrote sanitised captured outputs to $CAPTURED_DIR"

	# Stop the API and drop the disposable database before rendering.
	cleanup_capture
	trap - EXIT INT TERM
	DB_NAME=
	CAPTURE_TMP=

	cmd_render
}

usage() {
	cat <<'EOF'
usage: scripts/render-demo-gif.sh [render|check|capture]

  render   render docs/assets/demo.gif from scripts/demo-gif/captured/*
           (default; no network, database, or keys)
  check    verify committed GIF magic/size/SHA-256 and re-render to compare
  capture  re-run the real local approval UI round trip on a disposable
           Postgres DB, rewrite the sanitised captured files, then render

See the header of this script and docs/assets/README.md for provenance.
EOF
}

case "${1:-render}" in
render)
	cmd_render
	;;
check)
	cmd_check
	;;
capture)
	cmd_capture
	;;
help | -h | --help)
	usage
	;;
*)
	usage >&2
	exit 2
	;;
esac
