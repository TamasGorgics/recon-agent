# Demo environment (M5-12)

`make demo` is the canonical one-command M5 demo. It brings up the demo stack
(Postgres, API, worker, outbox, Phoenix, Prometheus, Grafana), seeds 14 days of
synthetic data, replays the fixed M2 cassette suite at zero LLM cost, renders
the daily HTML report for the latest seeded decision day, and verifies both
Grafana dashboards. It is **synthetic demo evidence** — not a production
M2–M4 pipeline run, an eval quality result, or live application metrics.

## Prerequisites

- Docker Engine/Desktop with Compose v2 (`docker compose`), GNU `make`, and a
  host `python3` (used by `./scripts/verify-dashboard.sh`). One of `sha256sum`
  or `shasum` is needed for the image-freshness check.
- Free host ports: 5432 Postgres, 3000 Grafana, 9090 Prometheus, 6006 Phoenix
  UI/OTLP-HTTP, 4317 Phoenix OTLP/gRPC, 4318 OTLP/HTTP host mapping to Phoenix
  6006, and 8080 API. Grafana/Prometheus/Phoenix are loopback-bound; Postgres
  keeps its pre-existing all-interface publish.
- The first run needs network access for base images and Go modules during
  `docker compose build`. Once `recon-agent:local` exists, `make demo` runs
  offline at zero LLM cost.
- No real API, Slack, or LLM keys are required: compose uses local-only
  placeholder values and the UI is disabled in compose (`UI_ENABLED=false`).

## Commands

| Command | What it does |
|---|---|
| `make demo` | Detect image freshness (rebuild if stale), start infrastructure, run the one-shot `demo-setup` (migrate, seed, M2 cassette replay, report, SQL assertions), start API/worker/outbox, wait for the Prometheus self-scrape, verify both dashboards, print URLs, and leave the stack running. |
| `make demo-down` | `docker compose down`; volumes and `artifacts/demo` are preserved. |
| `make demo-reset` | `docker compose down -v` and remove `artifacts/demo`. Destructive; use once for pre-fix demo volumes and then re-run `make demo`. |
| `scripts/demo.sh check` | Read-only image-freshness check: exit `0` current, `3` rebuild required, `1` error. Never builds or mutates. |
| `make test-demo` | Hermetic shell tests (`scripts/demo_test.sh`) using a fake `docker`; no daemon, network, or database. |

### Image freshness

`make demo` compares the SHA-256 of the checkout `scripts/demo.sh` with the
`/app/scripts/demo.sh` baked into `recon-agent:local`. A differing, unreadable,
or missing baked script (or an absent image) triggers `docker compose build`
before setup runs. Only `scripts/demo.sh` is hashed — Go binaries, the
`Dockerfile`, and baked assets are not, so force a rebuild with
`RECON_DEMO_FORCE_BUILD=1 make demo` after a non-script image change. The check
and the subsequent use share the `recon-agent:local` tag (probe→use TOCTOU,
accepted for single-operator use).

### Setup flow

The one-shot `demo-setup` container runs internally from `make demo`:

1. Migrate the demo database, retrying once on a `42P01` race.
2. Read-only preflight: refuse to continue while `outbox` has any row (see
   [Teardown, reset, troubleshooting](#teardown-reset-troubleshooting)).
3. Seed `recon demo quality --seed 1 --days 14 --difficulty realistic --reset`:
   14 days of synthetic M1 + ops + quality data. Reset is guard-preserving (no
   pre-clear): untagged rows abort it, and M2 eval rows it persists are tagged
   in `demo_metadata`.
4. Disable the agent kill switch, and keep worker daily schedulers disabled.
5. Replay the fixed M2 cassette suite (`--suite m2 --llm cassette`): 12
   committed cassettes, scenarios `fee_variance`/`reference_typo`/
   `duplicate_charge`, `live_calls=0`, no live fallback. E2E cassettes are
   record-only (Q-53/Q-68), so e2e/simulated-approver replay is deferred to
   M6-05.
6. Tag and assert any persisted M2 rows in `demo_metadata` (`eval_runs` and
   `eval_case_results`, 0 untagged).
7. Choose `DEMO_DATE` = the latest seeded decision day (`max` UTC
   `approvals.decided_at`; UTC today only if there are no approvals).
8. Render `artifacts/demo/daily-<DEMO_DATE>.html` and assert non-empty plus
   proposal/approval/case content markers.
9. Start API/worker/outbox, wait for the Prometheus self-scrape, and run the
   dashboard verifier (25 checks PASS / 0 FAIL on the recorded run).

Recorded run (2026-12-15): fresh-clone clean and repeat `make demo`,
stale-image hash rebuild, M2 replay `cassettes=12`/`live_calls=0`, 5593-byte
report, SQL counts 4/1/4 on `DEMO_DATE=2026-12-10`, `eval_runs` 13/13 and
`eval_case_results` 64/64 tagged, outbox=0, dashboards 25 PASS / 0 FAIL.

## URLs, credentials, and artifacts

- **Grafana** <http://localhost:3000> — admin credentials come from
  `RECON_GRAFANA_ADMIN_USER` / `RECON_GRAFANA_ADMIN_PASSWORD` (compose has
  local-only defaults; never reuse them outside a dev laptop). Dashboards are
  `Recon Ops` and `Recon Agent Quality` in the `Recon` folder.
- **Prometheus** <http://localhost:9090> — self-scrape only.
- **Phoenix** <http://localhost:6006> — UI/REST/GraphQL, dev-only unauthenticated
  (`PHOENIX_ENABLE_AUTH=false`); do not expose it. OTLP/HTTP is reachable on
  host port 4318, OTLP/gRPC on 4317.
- **API** <http://localhost:8080> — health at `/healthz`; the approval UI is
  disabled in compose. Worker and outbox expose `/metrics` listeners
  (loopback defaults `127.0.0.1:9091` and `127.0.0.1:9092`), not `/healthz`.
- **Postgres** `postgres://recon:recon@127.0.0.1:5432/recon?sslmode=disable`
  (dev-only defaults).
- **Daily report** `artifacts/demo/daily-<DEMO_DATE>.html` in the checkout.
  `DEMO_DATE` is the latest seeded decision day — `2026-12-10` on the recorded
  run.

## Click path (demo GIF)

1. Open <http://localhost:3000> and log in with the compose Grafana admin
   credentials.
2. Open the `Recon` folder → `Recon Ops` (<http://localhost:3000/d/recon-ops>).
3. Show the six ops panels: match rate by source, unmatched value by currency,
   open breaks by type and aging bucket, approval queue, resolution mix, and
   the Prometheus self-scrape stat (availability only — not live app metrics).
4. Open `Recon Agent Quality`
   (<http://localhost:3000/d/recon-agent-quality>): eight panels covering
   accuracy, false-fix, override rate, apply-failure, cost per case, latency
   p50/p95, escalation reasons, and escalation rate.
5. Optionally open Phoenix (<http://localhost:6006>) and inspect a `case.run`
   trace if the seeded run emitted one; trace IDs are random per run and the
   synthetic dashboard rows are not OTel evidence.
6. Open the daily report `artifacts/demo/daily-<DEMO_DATE>.html` from the
   checkout.
7. Confirm the report business date equals `DEMO_DATE` (the latest seeded
   decision day).
8. Walk the report sections: match rate, break mix, aging, agent activity, and
   tie-out status.
9. Optional host-run: the approval UI is disabled in compose; start the API on
   the demo database with `UI_ENABLED=true UI_INSECURE_COOKIE=true
   API_ADDR=127.0.0.1:8080` to try `/ui` (see
   [`docs/approval-ui.md`](approval-ui.md)).
10. Optional host-run: exercise period close against the demo database with
    `recon periods` or the API (see [`docs/period-close.md`](period-close.md));
    it is not part of `make demo`.
11. Stop with `make demo-down` (reports and volumes stay), or wipe with
    `make demo-reset`.

## Boundaries and known limitations

- **Canonical command vs spec §19.** Spec §19's first criterion says
  `docker compose up` seeds the full stack; the delivered canonical path is
  `make demo`. This wording deviation is recorded as Q-04 and Q-108; no seed
  service was added to compose.
- **Synthetic dashboards, self-scrape only.** Both dashboards remain synthetic
  demo evidence (Q-102 preserved), and Prometheus still scrapes only itself.
  The demo adds app services to compose but no Prometheus application targets.
- **Report rows.** Report-date rows come from the demo quality seed because
  the eval runner is sandboxed; do not read the report or SQL counts as a
  production pipeline result.
- **Outbox/Slack.** Slack delivery is not exercised offline; compose uses
  placeholders and the demo asserts outbox=0. The outbox precondition conflicts
  with click-path actions that enqueue untagged outbox rows, which then block a
  later guarded reset until drained.
- **Network wording.** `recon-net` is internal and `recon-edge` is a bridge
  network for host-published ports; `api` attaches to both, so "no app egress"
  wording is inaccurate for the API.
- **Weak assertions.** Report content checks are grep markers only, and the
  `psql | tr` count assertions fail open on a transient `psql` error. The
  printed `live_calls=0` is a summary constant, and the M2 cassette preflight
  counts files (not validity) before the database step.
- **Reset guard.** The in-place reset has no pre-clear; untagged outbox rows
  block it, and M2 eval rows are tagged in `demo_metadata`. The reset destroys
  `integrity_runs` history.
- **`DEMO_DATE` override.** An external `DEMO_DATE` is shape-checked
  (`YYYY-MM-DD`) only; it is not verified against the seeded decision day.
- **Image hardening.** The demo image/setup container runs as root without a
  capability drop; it is dev-only.
- **Human visual check.** Automated verification covers 25 dashboard checks
  and report markers; human visual inspection of dashboards and report output
  remains pending.

## Teardown, reset, troubleshooting

- **Pre-fix volume.** An old demo volume's outbox rows are preserved by the
  guarded reset, so `demo-setup` fails with a one-time hint: run
  `make demo-reset` once (this is the only documented pre-fix volume upgrade),
  then re-run `make demo`. `make demo-reset` is a raw `docker compose down -v`
  plus `artifacts/demo` removal; treat it as destructive and dev-only.
- **Port conflicts.** Free 5432/3000/9090/6006/4317/4318/8080, or override
  `POSTGRES_PORT`, `GRAFANA_PORT`, `PROMETHEUS_PORT`, and `API_PORT` as
  supported by compose and the verify script.
- **Missing `python3`.** Preflight fails with a `python3` requirement message
  from the dashboard verifier; install `python3` and re-run.
- **Stale or wrong image.** Run `./scripts/demo.sh check` to see the decision
  without building; `RECON_DEMO_FORCE_BUILD=1 make demo` forces a rebuild.
  Without `sha256sum`/`shasum`, `check` exits `1`; the forced build skips the
  comparison.
- **Reset blocked by outbox.** A failed integrity run leaves an untagged
  `integrity.failed` outbox row (and any click-path outbox row is untagged),
  which blocks the guarded reset and the setup precondition; first drain or
  clear it, or wipe the dev volume with `make demo-reset`.
- **Migration race.** A `42P01` during `recon migrate up` is retried once
  automatically; a second failure is fatal.
- **Dashboard verification timeout.** A fresh Prometheus volume may take up to
  the first 15s scrape cycle; `make demo` waits up to 30s for the self-scrape
  before running the verifier.
