# recon-agent

## Daily reconciliation report

One report answers "how did yesterday reconcile?" — match rate, break mix, aging, agent activity, and tie-out status — as HTML, PDF, or a Slack summary.

**CLI**

```
recon report daily --date YYYY-MM-DD [--format html|pdf] [--out PATH]
```

**API**

```
GET /v1/reports/daily?date=YYYY-MM-DD&format=html|pdf
```

Requires a viewer Bearer API key.

**Slack** — a `report.daily` summary is delivered through the outbox.

**Scheduled** — the worker scheduler runs at 02:30 UTC and reports D-1 sections, while the integrity run is stamped `run_date=D`.

**PDF** needs Chrome; point `CHROME_PATH` at the binary. HTML and Slack delivery do not need Chrome.

Full behaviour, date semantics, and limitations: [`docs/reports.md`](docs/reports.md).

## Case file report

One report answers "what happened on this case?" — identity and status, break and evidence, agent trace summary with a Phoenix link, proposal, verifier, policy decision, approvers, and outcome — as HTML or PDF.

**API**

```
GET /v1/cases/{id}/file?format=html|pdf
```

Requires a viewer Bearer API key. HTML is the default and is served inline; PDF is an attachment and needs Chrome (`CHROME_PATH`). Slack approval messages link to the same endpoint. PANs and memo text are redacted before rendering.

Full behaviour, redaction, and limitations: [`docs/case-file.md`](docs/case-file.md).

## Period close

Close a period once every scope ties out or its remaining difference is covered by an open case or the suspense account, the integrity run passes, and no targeting proposal is outstanding. Postings into a closed period are rejected by a database trigger; late adjustments post to the current open period with `adjusts_period_id`. Reopen is an admin action with a reason, and it is audited.

**CLI**

```
recon periods list
recon periods report --id <period-id> --format csv|pdf
```

**API**

```
GET  /v1/periods
POST /v1/periods/{id}/close
POST /v1/periods/{id}/reopen
```

Listing needs a viewer key; close and reopen need admin. A refused close is `409 period_close_blocked` with the blockers under `error.blockers`; a not-yet-ended or already-closed period returns `period_not_ended` or `period_not_open`.

Coverage definitions, report contents, and known limitations: [`docs/period-close.md`](docs/period-close.md).

## Approval queue UI

An opt-in, server-rendered Go + htmx page for humans to work the pending queue, open a case, and approve or reject through the same approval service as Slack. It is disabled by default (`UI_ENABLED=false`) and served at `/ui`; a viewer key is read-only, and approver/admin keys can decide. Decisions record `channel='ui'`.

**Enable (local HTTP example)**

```
UI_ENABLED=true UI_INSECURE_COOKIE=true API_ADDR=127.0.0.1:8080 go run ./cmd/api
```

`UI_INSECURE_COOKIE` is loopback-only; in any other deployment terminate TLS at the API or at a proxy that preserves the external scheme and host. Sessions are process-local and expire after `UI_SESSION_TTL` (default 8h, bounds 1m..24h).

Configuration, routes, CSRF/session behaviour, limitations, rollback, and the manual round trip: [`docs/approval-ui.md`](docs/approval-ui.md).

## Weekly eval report

A developer-facing rolling report answers "did the last seven days of evals regress against the week before?" — accuracy, false-fix, escalation, cost, latency, and steps, plus a 14-day cost trend and top failure modes — as Markdown or PDF.

**CLI**

```
recon-eval report --weekly [--end YYYY-MM-DD] [--format markdown|pdf] [--out PATH]
```

Markdown goes to stdout by default; PDF needs `--out` and Chrome (`CHROME_PATH`). Read-only over `DATABASE_URL` base tables. Full windows, cohort, metrics, scheduling, and limitations: [`docs/weekly-eval-report.md`](docs/weekly-eval-report.md).

## Demo

`make demo` brings up the full M5 demo stack (Postgres, API, worker, outbox, Phoenix, Prometheus, Grafana), seeds 14 days of synthetic data, replays the fixed M2 cassettes, renders the daily HTML report, and verifies both dashboards. It needs Docker + Compose v2 and host `python3`; after the image exists it runs offline at zero LLM cost. `make demo-down` stops the stack and `make demo-reset` wipes its volumes and report artifacts. Prerequisites, click path, credentials, boundaries, and troubleshooting: [`docs/demo.md`](docs/demo.md).
