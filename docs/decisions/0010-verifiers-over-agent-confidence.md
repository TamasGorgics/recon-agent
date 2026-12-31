# 0010 — Verifiers over agent confidence

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

An agent's self-reported confidence is untrusted narrative, not evidence that a
proposed resolution is correct. Auto-approving T0 proposals requires a
deterministic check that the claimed pattern actually holds. Spec §7.1 makes
this the core of routing: verifiers own pattern truth, confidence is only a
caution signal, and policy enforces the tier boundary.

## Decision

- **Pure deterministic verifiers.** `internal/policy/verify` evaluates the four
  supported proposal patterns with no database, clock, network, randomness, or
  shared mutable state; malformed input fails closed with a machine reason code
  (`internal/policy/verify/doc.go`).
- **Minimal persistence.** The verification service persists only
  `proposals.verification` and `proposals.pattern_verified` in the caller's
  transaction. A passing verification sets `pattern_verified`; every evaluator
  failure is persisted with `pattern_verified` NULL; a non-unique break returns
  `break_unresolved` and writes nothing.
- **Policy owns T0.** `internal/policy/engine.go` requires an allowed type, an
  allowed verified pattern, a passing matching verifier, valid evidence, a
  known in-cap value, and enabled auto-apply, in that fixed gate order. T2
  predicates dominate; a failed gate routes to T1 with machine reasons.
- **Confidence only tightens.** Confidence below `downgrade_below` moves a
  result down exactly one tier and can never loosen a failed verifier.
- **Verify before policy.** `internal/approval/request.go` runs the verifier
  before policy evaluation and reloads the persisted `pattern_verified` so the
  engine sees the verifier's result.
- Tests: `TestEvaluateT0Gates`, `TestEvaluateT0Reachable`,
  `TestEvaluateConfidence`, `TestRedTeamMemoClaimsDoNotVerifyPattern`, and
  `TestRedTeamT0UnreachableWithoutVerifiedPattern`.
- Known gaps: the verifier scorecard is `applicable:false` in eval reports
  ([eval results](../eval-results.md) §8.2), tracked by Q-65/Q-89/Q-127, and
  `fx_rounding` fails closed without seeded `fx_rates` (Q-89).

## Consequences

- Gating is deterministic, testable, and auditable: every tier decision carries
  machine reasons and a policy config hash.
- Low confidence cannot grant automation, and verifier failure always blocks
  T0 regardless of model certainty.
- Fail-closed verifiers trade availability for safety; missing inputs such as
  `fx_rates` block auto-apply until data is seeded.
- Verifier coverage gaps remain visible and are tracked rather than hidden.
