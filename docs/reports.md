# Daily reconciliation report

The daily reconciliation report is a single, self-contained view of one reconciliation day: match rate, break mix, aging, agent activity, pending approvals, a bounded list of notable exceptions, and integrity/tie-out status. It is rendered on demand as HTML or PDF, and a summary variant is delivered to Slack.

The per-case counterpart is the [case file report](case-file.md), served at `GET /v1/cases/{id}/file` as HTML or PDF. It uses the same Chrome PDF path; this page covers only the daily report.

## Invocation

**CLI**

```
recon report daily --date YYYY-MM-DD [--format html|pdf] [--out PATH]
```

**API**

```
GET /v1/reports/daily?date=YYYY-MM-DD&format=html|pdf
```

The API requires a **viewer** Bearer API key. `--format` defaults to HTML; `--out` chooses the destination file.

**Scheduled** — the worker scheduler runs the report at **02:30 UTC** every day.

## What the report contains

**Totals** — transaction and match counts for the day.

**Match rate** — expressed in basis points. When the denominator is zero, the rate is shown as `n/a` rather than `0` or a division error.

**By cause (break side)** — breaks grouped by the frozen `breaks.side` value: `ledger_only`, `external_only`, `amount_mismatch`, `duplicate`. This is the break's **side**, not a root-cause classification; the report does not re-derive cause from current data.

**Aging buckets** — outstanding items bucketed as `0-1`, `2-3`, `4-7`, `>7`, and `unknown`. The bucket comes from the linked item's **minimum** `value_date`.

**Agent actions** — four mutually exclusive categories: `auto-applied`, `human-approved`, `rejected`, `proposed`. Every counted action falls in exactly one of them.

**Pending approvals** — includes items in `pending_approval`, `approved`, and `auto_approved` that have not yet been applied. Age is bucketed `0-24h`, `24-48h`, `>48h`.

**Notable exceptions** — a bounded sample for human review, not an exhaustive list.

**Integrity and tie-out status** — includes the integrity check outcome and tie-out status, and surfaces `checked=0` / `skipped` coverage explicitly so a run that checked nothing is not mistaken for a clean run.

## Date semantics (UTC)

All dates are UTC calendar dates.

- The scheduled 02:30 UTC run reports **D-1** sections, but the integrity run it writes is stamped `run_date=D`.
- An explicit `--date D` (CLI) or `?date=D` (API) asks for **D everywhere**: sections and integrity.
- Future dates are rejected.

## Delivery

- **HTML** — rendered inline, returned or written to `--out`.
- **PDF** — rendered with chromedp and requires a Chrome installation; set `CHROME_PATH` to the binary.
- **Slack** — a `report.daily` summary is delivered through the outbox.
- **Outbox idempotency** — the summary uses the key `report.daily:<date>`, so re-running the same day does not post twice.

## Limits and behavior to know

- **Caps** — detail lists are capped at N=10 rows, but the totals above them are exact. Capped sections are samples, not the full population.
- **No persistence** — reports are rendered on demand; nothing is stored, so the same date renders from whatever the database holds at that moment.
- **Signed aging amounts** — the net aging amount is signed and may be negative. Slack validation accepts negative amounts.
- **Chrome is only needed for PDF** — HTML and Slack delivery work without it.

## Operational notes

- Set `CHROME_PATH` in any environment that produces PDFs.
- HTML and Slack delivery do not need Chrome.
- The outbox worker must be running for the Slack summary to leave the system.
