# 0012 — Cassette-based CI

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

Live LLM evaluations cost money, need a provider key, and are non-deterministic,
so they cannot gate pull requests. Committed cassettes record exact provider
responses for deterministic offline replay, but they grow the repository and
break when prompts or models change; PR CI needs a reproducible, zero-key path
plus bounded evidence.

## Decision

- **Offline replay.** CI replays committed cassettes deterministically with no
  API key and no network ([cassettes](../cassettes.md),
  `internal/llm/cassette.go`). The canonical key covers cassette schema,
  provider, base URL, model, prompt version, and the canonical request (system,
  messages, tools, tool choice, temperature, max tokens, `stream=false`).
- **No silent fallback.** A missing, oversized, corrupt, schema-mismatched, or
  key-mismatched cassette fails hard with `cassette_miss` (`KindCassetteMiss`,
  wrapping `ErrCassetteMiss`); there is no live fallback
  (`request_hash_mismatch` is a `recon replay` exact-mode divergence code, not
  a cassette-replay error). Malformed tool-call arguments in assistant history
  are sanitized for the canonical hash (M6-08;
  `internal/llm/request_hash_malformed_test.go`), without mutating the live
  request.
- **PR gate.** `.github/workflows/eval-gate.yml` runs on `pull_request`: it
  replays the committed M6-02 injection cassettes with `OPENCODE_API_KEY` unset,
  runs the workflow contract and budget tests, and gates the injection split
  only (M6-02; Q-110).
- **Live workflow.** `.github/workflows/eval-live.yml` runs nightly or on
  dispatch with `--llm live` on `test`, default cost cap `$4.00`, and a
  180-minute timeout.
- **Budget.** `TestCommittedEvalCassetteBudget` enforces 1 MiB per file and
  10 MiB total; current totals are `4,215,576` bytes across 118 files / 112 JSON
  cassettes. `TestWorkflowContracts` checks workflow contracts.
- Tracked scope and follow-ups: Q-110 (injection-only PR gate), Q-112
  (`cassette_miss` versus threshold failure), Q-113 (branch protection
  pending), Q-115 (no replayable `test` baseline), Q-123 (derived verdict is
  not a gate), and Q-53 (DB-generated IDs block pinned-world replay).

## Consequences

- PR CI is free, offline, deterministic, and needs no provider key.
- Prompt or model edits fail closed at replay; refreshing cassettes is a
  human-approved, paid recording step.
- The PR gate does not gate full model quality or the `test` split.
- Cassettes add repository weight, canonical-key fragility, and refresh cost.
