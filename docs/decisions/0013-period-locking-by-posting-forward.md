# 0013 — Period locking by posting forward

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

Accounting periods must be immutable once closed, yet late adjustments and
corrections still need a legal ledger home. Spec §3.2 and FIN-56/FIN-57 require
a DB-enforced lock, a defined posting rule for closed-period value dates, and
an audited reopen path. The boundary must hold below the application so no
caller can post into a closed period.

## Decision

- **Closed periods reject postings.** Triggers in
  `migrations/20261104090000_m1_03_ledger.sql` reject ledger entries into a
  non-open period.
- **Posting-forward selection.** `internal/periods/periods.go` resolves the
  posting period: an open containing period wins; a closed containing period
  redirects to the current open period with `AdjustsPeriodID`; a date in no
  period posts in the current open period. The executor's value date is the
  earliest external break date, else cited ledger evidence date, else the
  clock's UTC date (`internal/executor/value_date.go`).
- **Close gates.** `internal/periods/close.go` requires the period to have
  ended, every scope to be `tied_out` or `covered`, a fresh latest passing
  integrity run, and no targeting pending or approved proposal
  ([period close](../period-close.md)).
- **Reopen.** `internal/periods/reopen.go` requires the admin role, a
  non-empty reason, and no later closed period; the action is audited. Close
  and reopen append `period.close` and `period.reopen` audit entries, and both
  share the advisory lock in `internal/periods/lock.go` with posting.
- **Grant.** `migrations/20261204120000_m5_09_period_close.sql` gives
  `recon_app` column-level `UPDATE(status, closed_at, closed_by)` on `periods`.
- Tests include `TestPostClosedPeriodAdjusts` and
  `TestPostClosedPeriodBoundaries` plus the period close/reopen integration
  tests (`TestCloseClean`, `TestReopenAdminSuccess`). Known limitations
  ([period close](../period-close.md)): `MinInt64` overflow can be judged
  covered; a missing-statement report row says `tied_out` while close still
  blocks `tie_out_missing`; a final proposal recheck race; `auto_approved`
  proposals are excluded from targeting; and reopen validation order returns
  `400` before `404`/`409`.

## Consequences

- No back-dated mutation of a closed period; immutability is enforced in the
  database.
- The closed period's stored totals are unchanged, while reports are live
  views and can reflect later adjustments.
- Adjustments carry `adjusts_period_id` forward into the current open period,
  linking each to the period it economically belongs to.
- Known edge cases remain; reopen is explicit, privileged, and audited.
