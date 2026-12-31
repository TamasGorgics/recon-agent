# 0009 — Outbox over direct calls

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

Side effects such as Slack messages, reports, and alerts must not run inside a
database transaction: FIN-22 and spec §19 forbid network I/O in a DB
transaction, and a direct call can lose an effect after commit or roll back a
state change when the remote call fails. Delivery must be durable, retryable,
and safe to repeat.

## Decision

- **Enqueue in the state transaction.** `internal/outbox/enqueue.go` inserts an
  event in the caller's transaction, so the event commits or rolls back with
  the state change. Idempotency keys are unique (`ON CONFLICT ... DO NOTHING`).
- **Worker delivery.** `internal/outbox/worker.go` claims due rows with
  `FOR UPDATE SKIP LOCKED`, moves `next_attempt_at` forward by a lease, and
  delivers at least once with bounded exponential backoff and dead-lettering
  after `MaxAttempts`. A panic is a failed attempt. The default claim lease and
  handler timeout are both 30s; handlers run outside any transaction, an
  unregistered topic dead-letters immediately, there is no last-error column
  (Q-91), and `recon_app` holds table-level `UPDATE` on `outbox` (Q-72).
- **Schema.** `migrations/20261110120000_m4_01_approval_executor_outbox.sql`
  defines the outbox with a unique idempotency key, partial due index, and dead
  flag.
- **Topics and producers.** Topics are `approval.request`
  (`internal/approval/request.go`), `approval.update`
  (`internal/approval/decide.go`), `approval.cancel`
  (`internal/cases/lifecycle/supersede.go`), `report.daily`
  (`internal/reports/schedule.go`, key `report.daily:<date>`),
  `integrity.failed` (`internal/integrity/run.go`, key
  `integrity.failed:<runID>`), and `proposal.applied`
  (`internal/executor/apply.go`, key `proposal.applied:<proposalID>`).
- **Registered consumers.** The Slack worker (`cmd/outbox/main.go`,
  `internal/approval/slack/handlers.go`) registers five topics:
  `approval.request`, `approval.update`, `approval.cancel`, `integrity.failed`,
  and `report.daily`. `scripts/demo.sh` refuses a non-empty outbox at setup.
- **Known gap.** The executor enqueues `proposal.applied`, but no worker handler
  is registered for it. Unknown topics dead-letter immediately, and
  `internal/invariants/invariants.go` requires every applied proposal to have a
  non-dead `proposal.applied` row (`proposal_applied_outbox_missing`,
  `proposal_applied_outbox_dead`). No code fix is made here (Q-133,
  [open questions](../open-questions.md)). Ticket creation (M6-01) is not
  implemented.

## Consequences

- State changes and side effects are transactionally consistent without
  two-phase commit.
- Delivery is at-least-once, so handlers must be idempotent on the idempotency
  key; a handler outliving its lease can be redelivered.
- Dead-lettered rows need operational attention, and the missing last-error
  column makes diagnosis harder.
- The `proposal.applied` gap is a known latent invariant failure until a
  consumer is registered.
