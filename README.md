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
