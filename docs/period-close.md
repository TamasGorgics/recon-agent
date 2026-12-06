# Period close

A **period** is a fixed UTC date range whose ledger activity is closed for accounting. Closing a period is an attested statement that every reconciliation scope tied out, or that each remaining difference is deliberately covered, and that the integrity checks passed for that range. This page covers the period model, the close rule, coverage, the report, the API and CLI, and the known limitations. The controlling requirements are FIN-56 and FIN-57.

## Purpose

- **Open periods** accept postings. **Closed periods** do not: a database trigger rejects any ledger write that would land a transaction in a closed period, so the boundary is enforced below the application, not just in a service check.
- A **late adjustment** for a closed period is never back-dated. It posts to the current open period and stores `adjusts_period_id` pointing at the period it economically belongs to. The original closed period's stored decision and totals are unchanged.
- **Close** requires every in-scope reconciliation to be `tied_out` or `covered`, a passing integrity run for the range, and no unresolved targeting proposal. Anything else blocks with a named blocker.
- **Reopen** is an admin action that requires a reason and is audited. It is the only supported way to post into a period again.

## Period model

| Field | Meaning |
|---|---|
| `id` | Period identifier used by the API, CLI, and `adjusts_period_id`. |
| `start_date`, `end_date` | UTC calendar dates. The range is **inclusive** at both ends. |
| `status` | `open` or `closed`. |
| `closed_at`, `closed_by` | Set on close, cleared on reopen; null while open. |

Dates are plain UTC dates with no time component, and a transaction belongs to exactly one period by its value date. There is **no snapshot**: the report is recomputed from live data each time, so a late adjustment posted into a later period changes the numbers a closed period's report shows. The close decision itself is preserved in `audit_log`; the report is a current view, not a frozen artifact.

## Close rule

Close evaluates the period only after it has ended; a period whose `end_date` is in the future is rejected up front with `409 period_not_ended` and no other check runs or blockers are reported. For each reconciliation scope it then derives one outcome:

| Outcome | Condition |
|---|---|
| `tied_out` | Unexplained difference is zero. |
| `covered` | Unexplained is non-zero and case coverage **or** suspense coverage is at least `ABS(U)`. |
| `uncovered` | Anything else. |

A scope with no statement for the range blocks as `tie_out_missing`. An uncovered scope blocks as `tie_out_unexplained`, and the blocker carries the coverage detail that was considered. The period closes only when every scope is `tied_out` or `covered` and the other gates below also pass.

### Coverage

Coverage answers "why is this non-zero difference acceptable at close?" without pretending it is zero. A scope can qualify through either route.

**Case coverage** — open cases that own a break in the scope:

- the break is a member of the case (`case_breaks`), and
- the case status is `escalated` or `waiting_info`, and
- the case's proposal type is `amount_mismatch` or `duplicate`, and
- the sum of `ABS(delta)` over those case breaks is at least `ABS(U)`.

Terminal, rejected, and merely `in_case` cases do not count; only the two active statuses above are treated as live coverage.

**Suspense coverage** — ledger entries parked in a suspense account:

- the account code is listed in `PeriodCloseSuspenseAccounts` (default `["suspense"]`),
- the entry is in the scope currency,
- the transaction's `period_id` is the period being closed **or** its `adjusts_period_id` is,
- the transaction also touches a ledger account belonging to the scope, and
- `ABS(SUM)` over those entries is at least `ABS(U)`.

Case coverage is a sum of absolute break amounts; suspense coverage is the absolute value of a signed sum. Both must reach the full unexplained amount; partial coverage leaves the scope `uncovered`.

## Integrity

The gate reads the **latest** `integrity_runs` row ordered by `started_at DESC, id DESC`. Close is blocked when there is no run, when the latest run failed, or when the latest passing run is stale — `run_date < period.end_date`. A stale pass is not evidence about the period, so it blocks exactly like a missing run.

## Targeting proposals

A proposal targets the period when its type is `adjustment`, `write_off`, or `duplicate` and its status is `pending_approval` or `approved`. Such a proposal blocks close only if its **executor value date** falls inside the period:

1. the earliest external date on its breaks, else
2. the date of the ledger evidence it cites, else
3. today's date from the injected clock.

`link` and `request_info` proposals are ignored. The point is that an approved or pending write that will land in this period means the period is not yet final.

## Reopen

`POST /v1/periods/{id}/reopen` requires the **admin** role and a reason that is non-empty after trimming. Reopen is rejected if any later period is closed; periods are reopened newest-first. A successful reopen sets `status=open` and clears `closed_at` and `closed_by`, and appends a `period.reopen` audit entry with the actor and reason. Close appends `period.close`. The report's close/reopen history is read from `audit_log` for those two actions, ordered by audit sequence.

Validation order: a blank reason is a `400` even when the id is unknown; an unknown period is `404`; a later-closed conflict is `409`.

## Report, API, and CLI

The period-close report shows, per scope, the tie-out outcome, unexplained amount, coverage status, and the blockers that were considered, plus open items and the close/reopen history. It is available as a fixed **25-column CSV** and as **PDF** through the shared reports `ChromePDF` renderer, so PDF needs Chrome (`CHROME_PATH`); CSV does not.

```
recon periods list
recon periods report --id <period-id> --format csv|pdf
```

- `GET /v1/periods` — viewer role; lists periods and status.
- `POST /v1/periods/{id}/close` — admin role. On refusal with blockers the response is `409 period_close_blocked` with `error.blockers`, a list of blocker codes and details (`tie_out_missing`, `tie_out_unexplained`, integrity and proposal blockers). Two refusals are distinct codes without a blockers list: `409 period_not_ended` for a period that has not ended and `409 period_not_open` for one already closed. An unknown id is `404 period_not_found`.
- `POST /v1/periods/{id}/reopen` — admin role, reason required.

## Database grant

`recon_app` gets a column-scoped `UPDATE(status, closed_at, closed_by)` on `periods`; it cannot rewrite dates or identity. The audit path adds an index to support the close/reopen history read. No new table is introduced for periods or their history.

## Known limitations

- **`MinInt64` overflow** — coverage computes `needed = absoluteMinor(U)`, and negating `MinInt64` wraps back to itself, so a zero-coverage scope can be judged `covered`. QA reproduced an end-to-end false close with a statement closing `MaxInt64` (about $92 quadrillion); unrealistic input, but a guard treating `U == MinInt64` as uncovered is owed.
- **Missing statement in the report** — the report currently prints `coverage_status` as `tied_out` for a missing-statement scope rather than `uncovered`, because the row is synthesized. Close still blocks such a scope with `tie_out_missing`.
- **Final proposal recheck race** — the last proposal check runs close to commit, leaving a narrow window in which a new targeting proposal can appear. The transaction boundary narrows but does not eliminate it.
- **`auto_approved` proposals** are excluded from the targeting check per spec §4.5, even though they are approved.
- **Reopen validation order** — a request that is both blank-reason and unknown returns `400`, not `404`; a blank reason on an otherwise valid but later-closed period returns `400`, not `409`.

## Related

[`docs/tieout.md`](tieout.md) · [`docs/integrity.md`](integrity.md) · [`docs/reports.md`](reports.md) · [`docs/audit-and-trace.md`](audit-and-trace.md)
