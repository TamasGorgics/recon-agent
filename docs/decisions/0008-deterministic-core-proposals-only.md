# 0008 — Deterministic core with proposals only

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

The LLM is untrusted output in a system that moves money. M6-08's held-out
`test` evaluation shows the gap between agent judgment and correctness: Combo A
scored `0.5102 ± 0.0064` and Combo B `0.7463 ± 0.0116` accuracy, each with
`1/1,080` false-fix; A's accepted `1/1,080` `provider_error` was counted
incorrect ([eval results](../eval-results.md)). Matching and ledger correctness
therefore cannot depend on model output, while the agent still needs to
investigate breaks and propose resolutions.

## Decision

- **Deterministic core.** Matching is pure Go with no LLM, wall clock, or
  floating point (`internal/match/doc.go`); money is integer minor units and
  posted ledger rows are immutable (`migrations/20261104090000_m1_03_ledger.sql`).
- **Proposals only.** The agent reads scoped views and emits proposals through
  closed tool and proposal schemas; it has no ledger write path through tools or
  approval APIs. Closed input tool and proposal schemas expose no `tier`,
  `risk_tier`, `status`, `pattern_verified`, `verification`, or
  `policy_decision` fields.
- **One executor.** The deterministic, audited executor is the only path for
  approved corrections (`internal/executor/doc.go`); policy
  (`internal/policy/engine.go`) selects tiers from verified facts.
- **Role nuance.** `recon_app` inserts ordinary ledger kinds; `recon_executor`
  is the only role allowed to insert `kind='adjustment'` transactions (trigger
  in `migrations/20261104100000_m1_04_roles.sql`); `recon_agent_ro` reads
  scoped views and inserts proposals only.
- **Q-87 caveat.** `recon_agent_ro` has table-level `INSERT` on `proposals`, so
  a direct SQL `INSERT` can supply owner columns such as `risk_tier` or
  `pattern_verified`. The normal proposal insert leaves them NULL, and the
  verifier and policy own them.
- Enforced by `TestRedTeamAgentRoleCannotWriteLedger`,
  `TestAgentRoleCannotTouchLedger`, `TestM2AgentCannotReadBaseTables`,
  `TestAgentToolSchemasCannotChooseTier`,
  `TestRedTeamMaliciousClientLandsAsProposalNotApplied`, and
  `TestRedTeamAgentCannotApprove`; see
  [what the agent must not do](../what-the-agent-must-not-do.md).

## Consequences

- Defense in depth: database grants, triggers, and policy each fail closed.
- Agent-proposed corrections reach the ledger only through approval and executor
  apply, so a bad or manipulated proposal cannot move money by itself; ordinary
  ledger postings still use the normal `recon_app` path (demo seeding inserts
  its charge rows directly).
- The blast radius of prompt injection or model error is capped at a proposal.
- The change path is slower and carries the operational cost of a proposal
  queue and human approvals.
