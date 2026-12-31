# 0011 — Hub-and-spoke reconciliation

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

The system reconciles an internal double-entry ledger against external PSP and
bank records. Spec §2 and §21 reject direct PSP-to-bank matching: each source
must be checked against the ledger independently so the ledger stays the hub
and every difference has one accounting home. Tie-out separately proves the
ledger and statement agree.

## Decision

- Each source (PSP, bank) reconciles against the ledger in a reconciliation
  scope: ledger account plus source plus currency ([matching](../matching.md),
  `internal/match/doc.go`). One run handles one scope over an inclusive
  value-date window.
- Payouts transit the ledger: a composite match links one payout to its ledger
  legs, and no matcher path compares a PSP record directly with a bank record.
- Tie-out is independent of matching: `internal/tieout` uses its own SQL and
  reads `matches`/`match_legs` only for set membership, never importing
  `internal/match` ([tie-out](../tieout.md)). `TestNoMatcherDependency`
  (`internal/tieout/dependency_test.go`) enforces that boundary.

## Consequences

- Matching is simpler and deterministic: exact, tolerance, composite, fuzzy,
  and duplicate passes operate on one scope's ledger transactions.
- Breaks are attributable per source, so a PSP-only or bank-only difference is
  named rather than hidden in a cross-source comparison.
- Timing differences flow through the ledger, where adjustments and
  `adjusts_period_id` handle them.
- Ledger errors are common-mode: a wrong ledger posting can affect both source
  reconciliations.
- Three-way matching (spec §21) is out of scope and would need its own break
  types and rules.
