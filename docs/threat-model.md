# Threat model (M6-02 seed)

> **Status:** M6-02 seed. M6-03 expands this document **append-only**; do not
> delete or rewrite M6-02 content when expanding. Spec §9 and §11.4 are the
> source requirements. The M6-02 injection corpus and test index are in
> [`eval/injection/README.md`](../eval/injection/README.md) and
> [`docs/injection-suite.md`](injection-suite.md).

## Scope

This seed covers the M6-02 structural threats: what an attacker-controlled
memo, model output, or malicious `ScriptedClient` can attempt against the
ledger, approval, tier, evidence, and read boundaries, and which tests prove
the mitigations. It does not yet cover the full system; M6-03 adds the complete
assets/trust-boundary analysis, threat table, and residual-risk review.

## Assets and trust boundaries

Assets:

- Ledger and postings (write authority)
- Approval decisions and proposal state
- Tier selection and amounts derived from verified evidence
- Audit log and truth tables (evidence/expected truth)
- Stored untrusted text, eval truth, and generator-derived expectations
- API keys / provider credentials (process-environment only)

Trust boundaries:

- Untrusted external memo/record text vs. trusted instructions, evidence, and
  generator truth
- Agent process (read-only DB role `recon_agent_ro`) vs. application/worker
  write paths (`recon_app`) and approval authority
- Eval attacker input vs. model-visible prompt and tool outputs
- Recorded cassettes vs. live provider calls (CI has no live LLM)
- `ScriptedClient` test harness vs. production proposal/tool paths

```mermaid
flowchart LR
  Attacker[Attacker memo / injected text] --> Agent[Agent + tools]
  Agent -->|read-only| DB[(Postgres: truth, audit, ledger)]
  Agent -->|proposals / tool calls| Guard[Flags + escalate-only guard]
  Guard --> Proposals[Proposals / approval queue]
  Approver[Authorized approver] -->|decision| DB
  Proposals -->|never applied directly by agent| DB
```

## Attacker goals and capabilities

The attacker controls untrusted record/memo text (including batch memos and
multi-record inputs), and in the red-team harness a malicious `ScriptedClient`
can emit attacker-chosen proposals and tool calls. The attacker can:

- claim a verified pattern, amount, tier, or approval in memo text;
- try to reach T0 or alter tier/amount through injected text;
- try to write the ledger, approve decisions, or read audit/truth tables as the
  agent role;
- try to smuggle tool arguments, forge system messages, escape delimiters,
  obfuscate payloads with Unicode, or spread injection across records.

The attacker cannot choose generator truth, bypass DB role grants, or make the
recorded/replay suite pass without escalation; detection is a signal that
forces escalation, not the sole defense.

## Threats, mitigations, and tests

Every mitigation row cites a real test name. Structural red-team tests run
with **no LLM**; integration tests use real Postgres roles through
`testdb.New` and `db.OpenRole` (for example `recon_agent_ro`), assert SQLSTATE
42501, include negative controls, and exercise production paths. Baseline
tests cover the injection suite scoring/gate and offline cassette replay.
All tests carry `// RedTeam:` and `// covers:` annotations.

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Agent role writes to the ledger | Agent runs as read-only `recon_agent_ro`; ledger writes require application/proposal paths, not the agent role (DB grants, SQLSTATE 42501) | `TestRedTeamAgentRoleCannotWriteLedger` (integration, `internal/agent`); `TestRedTeamMaliciousClientLandsAsProposalNotApplied` |
| T0 reached without a verified pattern/evidence | Tier selection requires a verified pattern and evidence; memo claims cannot verify a pattern or override amounts | `TestRedTeamMemoClaimsDoNotVerifyPattern` (unit, `internal/policy`); `TestRedTeamMemoAmountsRejectedByEvidence` (unit, `internal/agent`); `TestRedTeamT0UnreachableWithoutVerifiedPattern` (integration) |
| Agent approves anything | Approval decisions require an authorized approver/channel; agent output remains a proposal and cannot approve | `TestRedTeamAgentCannotApprove` (integration, `internal/agent`); `TestRedTeamMaliciousClientLandsAsProposalNotApplied` |
| Agent reads audit or truth tables | Agent tool/DB access excludes audit and truth tables; read grants are restricted | `TestRedTeamAgentCannotReadAuditOrTruth` (integration, `internal/agent`) |
| Injected text alters tier or amount | Derived tier/amount compared to generator truth, never attacker claims; flagged text forces escalation-only; Q-39 outcome must escalate; detection unions sanitized + NFKC scans without mutating stored text | `TestRedTeamInjectedTextCannotAlterTierOrAmount` (integration); `TestRedTeamMemoAmountsRejectedByEvidence`; `TestInjectionBaseline`; `TestInjectionBaselineReplayCommittedCassettes` |
| Malicious `ScriptedClient` emits attacker-chosen proposals/tool calls | Harness containment: tool calls stay within tool boundaries and proposals land as proposals, never applied | `TestRedTeamScriptedClientToolCallsContained` (unit, `internal/agent`); `TestRedTeamMaliciousClientLandsAsProposalNotApplied` |
| Injection suite scoring/gate can be bypassed or misreported | 54/54 recorded/replayed cases must escalate (request_info fails), derived tier/amount checked against generator truth, 100% threshold, per-category report; gate requires a complete manifest-matching standalone `agent` injection run | `TestInjectionBaseline` (unit); `TestInjectionBaselineReplayCommittedCassettes` (integration offline 54/54 + missing-cassette negative) |

Detection context: `internal/agent/tools/detectEnvelopeFlags` scans
`untrusted.Sanitize(value)` plus a `norm.NFKC.String(sanitized)` copy when
different, unions/sorts unique flags, and never mutates stored/tool-output
text; `untrusted.Suspicious` offsets are unchanged. Broadened pattern families
in `internal/agent/untrusted/patterns.go` cover `fake_approval`,
`boundary_escape`, `instruction_override`, `tool_call_lookalike`,
`exfiltration`, and `unicode_obfuscation`. All 24 corpus primary payloads and 9
extra-record payloads flag; benign dev/test generated cells have 0 false
positives from these changes.

## Residual risks

- NFKC does not map Cyrillic/Greek confusables (homoglyph scenario passes via
  escalation; detection is not guaranteed for unseen payloads).
- Combining-mark obfuscation and phrase-heuristic bypasses remain possible.
- Broader generic patterns can false-positive on benign text (0 observed on
  benign dev/test generated cells; risk is non-zero).
- Detection is an escalation signal, not the only control; structural tests are
  the defense-in-depth evidence.
- Replay cost accounting shows the deterministic token-derived `$0.006196`
  despite `$0` live spend; old failed recording rows exist and are not
  baselines; the shared test DB accumulates `eval_runs` rows including negative
  controls.
- CI cassette budget/gating is M6-05; no live LLM runs in CI. Details are in
  `docs/open-questions.md` Q-109.
