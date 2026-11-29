# 0007 · Daily reconciliation report

**Status:** Accepted
**Date:** 2026-11-29

## Context

M5-07 adds a daily reconciliation report covering totals, match rate, breaks by cause, aging, agent actions, pending approvals, notable exceptions, and integrity and tie-out status. It is delivered as HTML, PDF, and a Slack summary.

Several choices were not forced by the spec and would be expensive to change after users depend on the report: how a break's cause is defined, which database role reads the data, whether reports are stored, what a scheduled run means across UTC midnight, how aging amounts are signed, which approval states count as pending, how PDF is produced, and how Slack delivery avoids duplicates.

## Decision

1. **Cause is the frozen break side.** The "by cause" section groups breaks by the frozen `breaks.side` value: `ledger_only`, `external_only`, `amount_mismatch`, `duplicate`. It does not re-derive a root cause from current data. A break's side is what it was at detection time; the report does not reinterpret history.
2. **No new database role.** The report reads through the existing `recon_app` read path. Adding a report-specific role would buy no isolation the existing role does not already provide and would expand the provisioning surface.
3. **Render on demand, no persistence.** Reports are generated per request from current data. There is no report table and no stored artefact. This keeps the schema and retention story simple and avoids a stale-copy problem; the consequence is that re-rendering a past date reflects the database as it is now, not as it was then.
4. **Scheduled run splits the date.** The 02:30 UTC scheduled run reports **D-1** sections while stamping the integrity run `run_date=D`. The report is about the day that just closed; the integrity run belongs to the day it executes in. An explicit `--date D` / `?date=D` uses **D everywhere**, so an on-demand report is internally consistent.
5. **Aging amounts are signed.** The net aging amount keeps its sign and may be negative. Slack's block validation is configured to accept negative amounts rather than formatting them away, so the summary cannot silently misstate direction.
6. **Pending approvals include `auto_approved`.** The pending-approvals section counts `pending_approval`, `approved`, and `auto_approved` items that have not yet been applied. `auto_approved` items are real work still awaiting application, so excluding them would understate the queue.
7. **PDF via chromedp with a Chrome prerequisite.** PDF is produced by rendering the HTML with chromedp against a local Chrome. `CHROME_PATH` selects the binary. HTML and Slack delivery do not need Chrome, so only PDF-producing environments carry the prerequisite.
8. **Outbox idempotency key `report.daily:<date>`.** The Slack summary is posted through the outbox with a per-date key, so re-running a date does not post a second summary and retries stay safe.

## Consequences

- Detail lists are capped at N=10 rows while the totals above them remain exact; capped sections are samples and are labeled as such in the report.
- Match rate is reported in basis points and shows `n/a` on a zero denominator instead of a fabricated zero.
- Integrity and tie-out status surfaces `checked=0` / `skipped` coverage, so a run that validated nothing is not presented as clean.
- Operational dependencies: `CHROME_PATH` (and Chrome) for PDF, and a running outbox worker for Slack.
- Because nothing is persisted, reproducing a historical report byte-for-byte requires the historical database state.
- Access is gated to a **viewer** Bearer API key.
