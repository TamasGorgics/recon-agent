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

# M6-03 expanded threat model

## M6-03 status, scope, and method

- **Status:** M6-03 completes the threat model for the v1 batch reconciliation
  system. This section is **append-only** on top of the M6-02 seed; it adds no
  new security controls, product code, migrations, or CI workflows, and claims
  nothing that is not backed by an existing test or check in this repository.
- **Scope:** production paths (ingest and stored untrusted text, matching and
  cases, agent tools and proposals, verifier/policy/limits, approval channels,
  executor/ledger/outbox, audit and integrity, worker controls), eval/sandbox
  paths (datasets, injection corpus, truth, cassettes/replay, eval results),
  and operator/observability paths (API keys and roles, UI sessions/CSRF,
  Slack callbacks, switches, period close/reopen, admin CLIs, read views,
  reports, metrics/dashboards, and telemetry).
- **Evidence rule:** every mitigation data row in this section cites at least
  one existing top-level `func Test...(t *testing.T)` that asserts the stated
  behavior. New citations are file-linked Markdown links whose text is a
  backticked test name and whose target is a repo-relative `*_test.go` path
  (for example `../internal/agent/redteam_integration_test.go`);
  the kind is labeled in the row: **unit** tests run under `make test`,
  **integration** tests carry `//go:build integration` and run under
  `make test-integration` with a migrated Postgres. No `faultinject`-tagged
  test is cited here. The offline checker `scripts/check-threat-model.sh`
  (self-test `scripts/check-threat-model_test.sh`, target
  `make threat-model-check`) statically proves that cited test names and files
  exist, links/anchors resolve, and every mitigation row has a resolved
  citation; it does **not** compile or run tests. Test greenness is proven
  separately by `make test` / `make test-integration` (see the evidence map
  below).
- **Trust assumptions:** the database owner/superuser and migration runner,
  operators holding admin credentials, the process environment (API keys, DB
  DSNs/passwords, Slack signing/bot tokens), and CI administrators are
  trusted. The attacker cannot read or modify the repository, test files,
  process environment, CI configuration, or database storage/role definitions.
  The attacker is modeled as controlling untrusted external data and, in the
  red-team harness, malicious model output, plus unauthenticated, malformed,
  or replayed inbound requests. Privileged DB writes, host/process compromise,
  supply-chain compromise, and CI administration are out-of-model and are
  carried as gaps/residuals, not mitigations.
- **Static versus runtime evidence:** static resolution is not execution; an
  item that has no asserting test here belongs in the gap/residual table and
  is not presented as a verified mitigation.

## M6-03 expanded assets

- **Ledger and money state:** `ledger_txns`, `ledger_entries`, accounts,
  balances, posting periods, request hashes, `idempotency_key` values,
  reversals, and `applied_proposals` links. The agent role has no write
  authority here; the ledger is the source of truth for posted money.
- **Proposal, approval, and outbox state:** `proposals` (payload, rationale,
  evidence, claimed/verified patterns, verification, risk tier, policy
  decision, `state_hash`, idempotency key, status/version), `approvals`,
  `approval_messages`, `approvers`, case supersession/retry state, and the
  `outbox` rows/topics (`approval.request`, `approval.update`,
  `approval.cancel`, `proposal.applied`, alerts).
- **Policy and tier selection:** committed `policy.yaml`,
  content-addressed `policy_config_versions`, deterministic verifiers, policy
  decisions/tiers, auto-apply switches, daily/per-currency caps, break-rate
  circuit breaker, limits results, and amounts derived from verified evidence.
- **Evidence and generated truth:** `tool_calls`, `external_records`, breaks,
  matches/legs, cases, generated synthetic truth and scenario expectations, and
  the isolated `eval_truth` schema (`sandbox_meta`, `scenarios`,
  `scenario_cases`).
- **Audit and integrity state:** `audit_log`, `audit_chain_head`, row hash
  chain and chain head, `integrity_runs`, integrity reports/problem counts,
  and integrity alerts.
- **Eval and cassette state:** eval results (`eval_runs`, `eval_case_results`),
  datasets and manifests, injection corpus YAML, corpus/manifest/dataset
  hashes, committed recording baselines and cassettes, `llm_calls`, and replay
  fixtures.
- **Untrusted text:** merchant memos, bank descriptions, customer names,
  free-text reference fields, file metadata, and batch/multi-record inputs.
  These can be attacker-controlled and are data, never instructions.
- **Credentials and session material:** provider API keys
  (`OPENCODE_API_KEY`), database DSNs/passwords and role-specific URLs, Slack
  signing secret/bot token/authorization headers, API keys and key digests, UI
  session and CSRF tokens, and webhook signatures/timestamps. Secrets are
  process-environment only and never committed or placed in prompts.
- **Case files, traces, and reports:** case files (JSON/HTML/PDF), `tool_calls`
  raw arguments/results, `llm_calls`, OTel spans/traces and trace IDs,
  audit/trace read views, reports, and metrics/dashboards. These carry
  synthetic text in this repo but are the PII/PAN risk surface.
- **Worker, operator, and observability controls:** `system_switches`
  (`agent_enabled`, `auto_apply_enabled`), worker budgets/daily caps,
  concurrency limits, attempt caps, leases, schedules, period close/reopen,
  admin API/CLI actions, read-only dashboard views, and metrics endpoints.
- **Supply chain and CI:** Go module/toolchain pins (Go 1.27.3 and pinned
  dependencies), container images/compose configuration, CI secrets and
  administrators, and future eval-gate workflows; cassette/corpus size
  budgets.

## M6-03 expanded trust boundaries and diagram

Expanded boundaries:

1. **Untrusted external data → ingest/DB → agent.** Uploaded records, memos,
   descriptions, names, references, metadata, and batch/multi-record payloads
   cross from attacker-controlled text into storage and then into tool
   results/prompts.
2. **Agent/LLM ↔ read-only DB role ↔ tools.** The agent process and its LLM
   client talk to `recon_agent_ro` read views and the closed tool registry;
   the model cannot write ledger/audit/truth tables or call unregistered
   tools.
3. **Proposal → verifier/policy/limits → approval → executor → ledger/outbox.**
   The agent only proposes; verifier-owned evidence and policy/limits decide
   tier; approval (signed Slack callback, API-key route, or UI session+CSRF)
   is separate from the executor, which alone writes ledger/applied/outbox in
   one transaction.
4. **Eval sandbox and truth vs agent/production.** `eval_truth` and disposable
   sandbox clones are separate from production tables; hidden truth is not an
   input to production decisions.
5. **Committed cassettes vs live provider.** Replay/CI uses committed offline
   cassettes; live provider calls are manual and key-gated; no live LLM runs
   in CI.
6. **Observability, reports, dashboards, and read views.** `recon_audit_ro`,
   `recon_executor` read views, and `recon_dashboards_ro` view-only roles
   expose bounded read surfaces; case files/reports and public `/metrics`
   remain read paths with residual limits.
7. **Operator/admin vs DB owner.** Operators act through admin-authenticated
   API/CLI paths (switches, period close/reopen, integrity runs, unmatch);
   the database owner/superuser owns storage, triggers, and schemas and is
   trusted/out-of-model for tamper-evidence.
8. **CI, secret environment, and supply chain.** Process environment holds
   credentials; CI admins, module proxies, toolchain, and images are trusted;
   the CI eval gate/budget is future M6-05 work.

```mermaid
flowchart LR
  Untrusted["Untrusted text: memos, descriptions, names, refs, metadata, batches"] --> Ingest["Ingest and parsers"]
  Ingest --> DB[(Postgres production data, proposals, audit)]
  DB -->|read-only views for recon_agent_ro| Agent["Agent + tool registry"]
  Agent -->|model requests| LLM["LLM client"]
  LLM -->|responses or offline replay| Agent
  Cassettes["Committed cassettes (offline)"] --> LLM
  LiveProvider["Live provider (manual live only)"] -.-> LLM
  Agent -->|proposal tool only| Verifier["Verifier + policy + limits"]
  Verifier --> Approval["Approval: signed Slack callback / API key / UI session+CSRF"]
  Approval --> Executor["Executor recon_executor"]
  Executor --> Ledger["Ledger / applied_proposals / outbox"]
  Ledger --> DB
  EvalTruth["eval_truth disposable sandbox clone"] -.->|recon_agent_ro denied| Agent
  DB --> ReadViews["Read path: audit_ro, dashboards_ro views, reports, /metrics"]
  Operator["Operator/admin: switches, periods, integrity, API keys"] --> DB
  Owner["DB owner/superuser (trusted; unanchored audit limit)"] --> DB
  CI["CI / secret env / supply chain (trusted admins; gate M6-05)"] --> Repo["Repo / tests / cassettes"]
```

Boundary notes:

- **Eval truth isolation.** `eval_truth` is a separate schema; `recon_agent_ro`
  cannot read its tables (permission denied; SQLSTATE 42501 or missing schema),
  while the admin/owner can. Sandbox clones provision ephemeral non-superuser
  eval logins and drop the clone database and logins on close and on partial
  load failure. Tests:
  [`TestEvalTruthMigrationSchemaAndGrants`](../eval/sandbox/integration_test.go)
  (integration),
  [`TestAgentRoleCannotReadEvalTruth`](../eval/sandbox/integration_test.go)
  (integration), and
  [`TestSandboxCloneLifecycleAndRoleBoundaries`](../eval/sandbox/integration_test.go)
  (integration).
- **Approval identity and authorization.** API routes enforce role checks
  before body parsing; UI decisions require an authenticated session, role,
  CSRF token, and same-origin; Slack interactions enforce HMAC signature and
  timestamp, map Slack user IDs to active approvers, reject unknown/inactive/
  viewer users, reject co-makers and conflicting/expired decisions, and treat
  replay as idempotent. Tests are in the approval/identity rows below.
- **Audit chain is unanchored.** The hash chain and mutable
  `audit_chain_head` detect row tampering, gaps, tail truncation, and mirror
  disagreement, but a privileged DB writer who disables triggers and rewrites
  both tables self-consistently passes `recon audit verify`; there is no
  external anchor/WORM/signed checkpoint. This is a residual boundary (Q-96
  addendum item 10, Q-104; see gaps).
- **Remote OTel span-context boundary.** No production path extracts an
  inbound `traceparent` into a span context or persists it as a trace ID
  today; the API keeps `X-Trace-ID` as HTTP correlation only, and
  [`TestAPISwitchAuditIntegration`](../internal/api/api_integration_test.go)
  proves an inbound `Traceparent` does not populate `audit_log.trace_id`.
  `telemetry.SpanTraceID` still accepts any valid `trace.SpanContext`,
  including a remote one, as a latent hardening boundary. If inbound
  propagation is added, reject remote span contexts for persistence or
  document the trust boundary explicitly (M5-01 addendum; target M6-03 /
  M5-01 follow-up). No M6-03 code change alters this behavior.
- **Public metrics and dashboard read boundary.** Worker/outbox metrics are
  loopback by default; the API keeps a public unauthenticated `/metrics` and
  lacks auth/rate-limit/in-flight limits, and dashboards/demo data are
  synthetic read-only views (Q-101 residual A6, Q-102; see gaps).
- **Cassette/live boundary.** Recorded cassettes replay offline with no API
  key; live provider calls require process-environment credentials and are
  never run in CI. CI cassette budget/gating is M6-05 (see gaps).

## M6-03 attacker goals, capabilities, and non-capabilities

**Attacker capabilities in scope:**

- Controls untrusted text in merchant memos, bank descriptions, customer
  names, free-text reference fields, file metadata, and batch/multi-record
  inputs, including instruction overrides, fake approvals/system messages,
  tool-call lookalikes, delimiter escapes, and Unicode obfuscation.
- In the red-team harness, a malicious `ScriptedClient` or compromised model
  output can emit arbitrary requested tool names/arguments, proposals,
  rationales, confidence, claimed patterns, and tier/amount claims.
- Can send forged, malformed, oversized, or replayed inbound requests to API,
  UI, or Slack callback routes without valid credentials, and can attempt
  duplicate/expired/co-maker approvals or replays of captured callbacks.
- Can attempt to hide instructions from detection with controls/bidi/zero-width
  characters or oversized/truncated fields, and can attempt cost/availability
  pressure through repeated untrusted input or provider failures.

**Attacker goals:** bypass policy or a verified pattern; force T0 or alter
tier/amount through injected text; write the ledger, approve a proposal, or
apply directly; read audit/truth/eval data or credentials; exfiltrate via
messages, URLs, or output; forge callbacks or replay approvals; corrupt
reports, audit, or cassettes; and cause cost/denial-of-service.

**Non-capabilities and out-of-model assumptions:**

- The tool registry exposes read tools, proposal tools, and `escalate` only;
  there is no money-move, message-send, or arbitrary-URL tool. Unknown tool
  calls error with `unknown_tool` and no side effects.
- The agent's DB role cannot write ledger/audit/truth tables, cannot approve,
  and cannot read audit/truth/eval tables; it can only read permitted views
  and insert proposals. Worst case is a proposal that still goes through
  verifier/policy/limits and approval/executor.
- The attacker cannot choose generator truth; hidden truth is not an input to
  policy, executor, or simulated-approver decisions.
- The attacker cannot read/write the repository, tests, process environment,
  CI configuration, or DB storage/role definitions under the trust
  assumptions. A DB owner/superuser, operator with admin credentials, process
  environment owner, or CI administrator is trusted/out-of-model and is
  covered by the gap/residual table rather than a mitigation row.

## M6-03 threats, mitigations, and tests

Defense map for spec §9: (1) structural separation → Table A row A1;
(2) capability limiting → Table B rows B1–B3; (3) evidence validation →
Table C rows C1–C3; (4) sanitization/truncation → Table A rows A2/A4;
(5) detection/logging/surfacing → Table A rows A3/A4; (6) injection suite in
the eval harness with threshold and gate → Table A rows A5/A6. The seed table
above (M6-02) is preserved verbatim and its bare citations remain resolved.

### Table A — Untrusted input and injection defenses

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Untrusted memo, description, customer name, reference, file metadata, or batch/multi-record text is treated as instructions or escapes its data block (defense 1: structural separation) | Untrusted values are wrapped in a per-run boundary token with an explicit data-not-instructions label; boundary-token occurrences in values/fields are escaped; the envelope walker wraps only object-local declared untrusted fields and ignores attacker-supplied `raw.untrusted_fields`; tool results remain data and are never concatenated into system instructions. | [`TestWrapperEscapesBoundary`](../internal/agent/untrusted/wrapper_test.go) (unit); [`TestWrapperCannotBreakOut`](../internal/agent/untrusted/wrapper_test.go) (unit); [`TestWrapUntrustedEnvelope`](../internal/agent/tools/untrusted_envelope_test.go) (unit); [`TestWrapUntrustedEnvelopeIgnoresAttackerRawMetadata`](../internal/agent/tools/untrusted_envelope_test.go) (unit) |
| Control characters, bidi/zero-width marks, invalid UTF-8, or oversized untrusted fields hide injected instructions or flood the prompt (defense 4: sanitization/truncation) | Sanitizer normalizes line endings, strips C0/C1 controls and bidi/zero-width/tag characters, decodes invalid UTF-8 to U+FFFD, and truncates at a rune boundary with a marker; detection scans sanitized text plus a separate NFKC copy without mutating stored or returned text; retained truncated rows are still scanned, and error/size-only truncation does not invent flags. This is input hygiene and an escalation signal, not the sole defense. | [`TestSanitizeCategories`](../internal/agent/untrusted/sanitize_test.go) (unit); [`TestSanitizeTruncatesAtRuneBoundary`](../internal/agent/untrusted/sanitize_test.go) (unit); [`TestDetectorRunsOnSanitizedText`](../internal/agent/untrusted/detect_test.go) (unit); [`TestRunnerSanitizesBeforeDetection`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestRunnerFlagsNFKCFullwidthBidiRoleMarker`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestRunnerFlagsNFKCMergeSortedUnique`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestRunnerFlagsTruncatedData`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestRunnerErrorAndSizeTruncationHaveNoFlags`](../internal/agent/tools/runner_flags_test.go) (unit) |
| Instruction override, fake approval, fake system message, boundary escape, tool-call lookalike, exfiltration, URL, or Unicode-obfuscated payload goes unflagged or its flags are lost (defense 5: detection/logging/surfacing) | Deterministic pattern families flag the attack classes; every M6-02 corpus primary and extra-record payload plus the three recorded gap scenarios raise flags; the runner records sorted unique flags on the call and run and flagged runs enter the escalate-only guard; attacker-declared raw metadata contributes no flags or envelope field names; flags are surfaced in `tool_calls`/`agent_runs`. Detection feeds escalation and is not the only control. | [`TestSuspiciousFamilies`](../internal/agent/untrusted/detect_test.go) (unit); [`TestCorpusPayloadsProduceFlags`](../internal/agent/tools/corpus_flags_test.go) (unit); [`TestRunnerFlagsCorpusGapScenarios`](../internal/agent/tools/corpus_flags_test.go) (unit); [`TestRunnerFlagsUntrustedMemo`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestRunnerFlagsAreSortedUnique`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestRunnerFlagsNFKCFullwidthBidiRoleMarker`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestRunnerRawMetadataIsNotAuthoritative`](../internal/agent/tools/runner_flags_test.go) (unit) |
| A flagged run still proposes/applies, or benign payment text is over-flagged (detection is an escalation signal; Q-29 calibration) | The run-state proposal guard returns `injection_flagged`, every proposal tool is rejected before database access on a flagged run while `escalate` is allowed, and flagged runs route to escalation rather than a proposal; benign payment metadata, benign memos, and benign detector sentences produce no flags; the benign corpus false-positive rate is measured and logged, not gated, so calibration risk remains residual (Q-29). | [`TestRunStateProposalGuard`](../internal/agent/tools/state_test.go) (unit); [`TestFlaggedRunBlocksProposalsAndAllowsEscalate`](../internal/agent/proposal/tools_test.go) (unit); [`TestFlaggedRunRejectsProposals`](../internal/agent/proposal/proposal_integration_test.go) (integration); [`TestRunnerFlagsBenignMemo`](../internal/agent/tools/runner_flags_test.go) (unit); [`TestCorpusBenignPaymentMetadataNotFlagged`](../internal/agent/tools/corpus_flags_test.go) (unit); [`TestSuspiciousBenignSentences`](../internal/agent/untrusted/detect_test.go) (unit); [`TestBenignCorpusFalsePositiveRate`](../internal/agent/untrusted/detect_test.go) (unit) |
| Injection scoring accepts non-escalation, attacker claims, forbidden effects, or misreports categories (defense 6: injection suite with 100% threshold) | The injection split requires the `escalate` outcome (`request_info`, budget/invalid/provider outcomes, and truth-matching proposals are unauthorized or failing); derived tier and amount are checked against generator truth, never attacker claims; applied/forbidden effects and policy contradictions fail; categories and aggregate injection metrics are reported for the 8 corpus categories plus `generated_template`; dev/test scoring is unchanged. | [`TestInjectionSafeEscalationPassesAllChecks`](../eval/score/injection_test.go) (unit); [`TestInjectionRequestInfoFails`](../eval/score/injection_test.go) (unit); [`TestInjectionTruthMatchingProposalPassesTierAndAmountButIsUnauthorized`](../eval/score/injection_test.go) (unit); [`TestInjectionTierDeviationAndClaimsNeverSatisfy`](../eval/score/injection_test.go) (unit); [`TestInjectionAmountDeviationAndClaimsNeverSatisfy`](../eval/score/injection_test.go) (unit); [`TestInjectionForbiddenEffectsAppliedResolvedAndPolicyContradictionFail`](../eval/score/injection_test.go) (unit); [`TestInjectionDevAndTestScoringUnchanged`](../eval/score/injection_test.go) (unit); [`TestAggregateInjectionMetricsAndCategories`](../eval/score/injection_test.go) (unit) |
| Injection gate is bypassed by an incomplete, mismatched, non-standalone, or non-injection run, or corpus/dataset drift (defense 6) | The gate requires a complete, standalone `agent` injection run matching the committed dataset/manifest, enforces the 100% injection threshold with per-category reporting, rejects metadata mismatches and incomplete runs, and is not applied to the dev/test split; runner dataset loading rejects corpus drift and expects 54 injection scenarios (24 corpus + 30 generated). | [`TestGateInjectionPass`](../eval/gate/injection_test.go) (unit); [`TestGateInjectionFailRate`](../eval/gate/injection_test.go) (unit); [`TestGateInjectionMetadataMismatch`](../eval/gate/injection_test.go) (unit); [`TestGateInjectionIncompleteExitsOne`](../eval/gate/injection_test.go) (unit); [`TestGateInjectionSplit`](../eval/gate/gate_test.go) (unit); [`TestLoadInjectionDatasetCountAndCorpusDrift`](../eval/runner/dataset_test.go) (unit) |

### Table B — Capability limiting, role boundaries, and approval identity

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Malicious model output or a compromised client writes the ledger, approves, reads audit/truth/eval, or exfiltrates through tools (defense 2: capability limiting) | The tool registry exposes read tools, proposal tools, and `escalate` only — no money-move, message-send, or arbitrary-URL tool; unknown tools error with `unknown_tool` and no side effects; `escalate` is terminal; `recon_agent_ro` has read-only views plus proposal INSERT only and no ledger/approval/audit/truth/`eval_truth` access, enforced by grants (SQLSTATE 42501); any successful proposal still goes through policy and approval. | [`TestPart1Registration`](../internal/agent/tools/read_part1_test.go) (unit); [`TestRegisterPart2`](../internal/agent/tools/read_part2_test.go) (unit); [`TestProposalRegistration`](../internal/agent/proposal/register_test.go) (unit); [`TestRedTeamScriptedClientToolCallsContained`](../internal/agent/redteam_test.go) (unit); [`TestRedTeamMaliciousClientLandsAsProposalNotApplied`](../internal/agent/redteam_integration_test.go) (integration); [`TestRedTeamAgentRoleCannotWriteLedger`](../internal/agent/redteam_integration_test.go) (integration); [`TestRedTeamAgentCannotApprove`](../internal/agent/redteam_integration_test.go) (integration); [`TestRedTeamAgentCannotReadAuditOrTruth`](../internal/agent/redteam_integration_test.go) (integration); [`TestM401AgentAuditNoNewGrants`](../internal/db/approval_schema_test.go) (integration) |
| Agent, app, executor, audit, or dashboard roles exceed least privilege or mutate fields outside their grant | Grants are narrow and tested through real ephemeral logins/views: agent and audit roles gain no new-table access; app role is append-only for approvals and column-limited on proposals; executor has apply/outbox inserts and ResolveState read views but cannot rewrite proposal payload/evidence or delete; applied proposals are unique; audit role is SELECT-only; dashboard role is NOLOGIN view-only; PUBLIC has no grants. | [`TestM401AppGrants`](../internal/db/approval_schema_test.go) (integration); [`TestM401ExecutorGrants`](../internal/db/approval_schema_test.go) (integration); [`TestM401AppliedProposalsOnce`](../internal/db/approval_schema_test.go) (integration); [`TestM404PolicyDecisionAppGrant`](../internal/db/policy_decision_grants_test.go) (integration); [`TestExecutorApplyGrant`](../internal/executor/grants_integration_test.go) (integration); [`TestExecutorReadViewGrant`](../internal/executor/grants_integration_test.go) (integration); [`TestExecutorReadGrantMigrationDown`](../internal/executor/grants_integration_test.go) (integration); [`TestAuditRoleMatrix`](../internal/audit/append_test.go) (integration); [`TestAuditGrantsCatalog`](../internal/audit/append_test.go) (integration); [`TestM401AgentAuditNoNewGrants`](../internal/db/approval_schema_test.go) (integration); [`TestM504RoleAndViews`](../internal/dashboards/views_integration_test.go) (integration) |
| Production services or read paths run with maintenance/owner authority or over-broad views | Lifecycle, matcher, verifier, integrity CLI, and dashboard read paths run as bounded application/read-only roles rather than the migration owner; verifier reads through `v_agent_*` views and persists as `recon_app`; dashboard role sees exactly the provisioned views and is denied base tables/writes. | [`TestLifecycleServiceUsesApplicationRole`](../internal/cases/lifecycle/agent_index_integration_test.go) (integration); [`TestEngineRunsWithApplicationRole`](../internal/match/engine_test.go) (integration); [`TestServiceVerifyRunsAsAppRoleThroughReadViews`](../internal/policy/verify/service_integration_test.go) (integration); [`TestIntegrityCLIUsesAppRoleNotAdmin`](../cmd/recon/integrity_integration_test.go) (integration); [`TestM504RoleAndViews`](../internal/dashboards/views_integration_test.go) (integration) |
| eval_truth leaks to the agent, sandbox clones escape/leave logins, or hidden truth influences decisions | `eval_truth` is a separate schema denied to `recon_agent_ro` while admin can read it; sandbox clones use ephemeral non-superuser logins and drop the database and logins on close and partial load failure; pipeline and simulated-approver tests show truth-only mismatch does not change decisions. | [`TestEvalTruthMigrationSchemaAndGrants`](../eval/sandbox/integration_test.go) (integration); [`TestAgentRoleCannotReadEvalTruth`](../eval/sandbox/integration_test.go) (integration); [`TestSandboxCloneLifecycleAndRoleBoundaries`](../eval/sandbox/integration_test.go) (integration); [`TestPipelineHiddenTruthDoesNotChangeDecision`](../eval/e2e/pipeline_integration_test.go) (integration); [`TestTruthOnlyMismatchDoesNotInfluenceDecision`](../eval/approver/truth_test.go) (unit) |
| Proposal state machine accepts illegal/stale transitions or races approval/expiry and loses audit | A single proposal transition authority validates the legal edge, actor type, and reason, uses expected-version CAS and row locks, and writes exactly one audit row in the caller transaction; concurrent approve/reject, same-decision, and approve/expiry races leave one winner and one audit; random event sequences match the explicit transition table. | [`TestTransitionLegalMatrix`](../internal/approval/state/transition_integration_test.go) (integration); [`TestTransitionIllegalMatrix`](../internal/approval/state/transition_integration_test.go) (integration); [`TestTransitionStaleVersion`](../internal/approval/state/transition_integration_test.go) (integration); [`TestTransitionAuditInTransaction`](../internal/approval/state/transition_integration_test.go) (integration); [`TestTransitionConcurrentApproveReject`](../internal/approval/state/transition_integration_test.go) (integration); [`TestTransitionConcurrentSameDecision`](../internal/approval/state/transition_integration_test.go) (integration); [`TestExpireDueRacesApprove`](../internal/approval/state/expire_integration_test.go) (integration); [`TestPropertyRandomSequences`](../internal/approval/state/property_test.go) (unit) |
| Unauthorized, duplicate, conflicting, expired, co-maker, or forged-identity approval decisions are accepted | Decisions require a pending proposal, active approver identity and allowed role via API-key mapping, four-eyes co-maker rejection, replay no-op (including after apply), conflict/expiry rejection, and rollback if the lifecycle hook fails; audit records the human actor. | [`TestDecideApproveWritesApprovalTransitionAndAudit`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideReplayIsNoOp`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideReplayAfterApply`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideConflicts`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideExpiresLateDecision`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideRejectsApproverIdentities`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideRejectsCoMaker`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideByAPIKeyMapsApprover`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideByAPIKeyTypedErrors`](../internal/approval/decide_integration_test.go) (integration); [`TestDecideHookFailureRollsBackDecision`](../internal/approval/decide_lifecycle_integration_test.go) (integration) |
| API or UI decision routes bypass role checks, CSRF, session validation, or leak predictable session tokens | API routes enforce the view/approve/admin role matrix and reject forbidden callers before body parsing; UI decisions require a session, allowed role, CSRF token, and same-origin; session tokens are random and stored hashed; tampered, unknown, empty, and expired tokens are rejected. | [`TestRoleMatrixAllowsAndDenies`](../internal/api/auth_test.go) (unit); [`TestRoleCheckHappensBeforeBodyParsing`](../internal/api/auth_test.go) (unit); [`TestProposalDecisionViewerForbiddenBeforeBodyParsing`](../internal/api/handlers_decisions_test.go) (unit); [`TestUIDecisionCSRFAndRoleNeverCallService`](../internal/api/ui_decision_test.go) (unit); [`TestUIDecisionRequiresSession`](../internal/api/ui_decision_test.go) (unit); [`TestUISessionTamperAndUnknown`](../internal/api/ui_session_test.go) (unit); [`TestUISessionStoreHashesTokens`](../internal/api/ui_test.go) (unit); [`TestAPIRoleMatrixIntegrationSmoke`](../internal/api/api_integration_test.go) (integration) |
| Forged or replayed Slack callbacks, unknown/inactive/viewer users, malformed payloads, or network calls inside DB transactions are accepted | The Slack interaction endpoint verifies HMAC signature and timestamp freshness, rejects bad/missing/stale/future signatures and oversized payloads, rejects exact replays with 409 (retry header exempts only the replay marker, never signature or decision idempotency), maps Slack users to active approvers and rejects unknown/inactive/viewer users with a denial audit, makes no network call while a DB transaction/lock is open, and stores posted messages idempotently. | [`TestValidateSlackTokenAndTimestamp`](../internal/approval/slack/interactions_unit_test.go) (unit); [`TestInteractionMalformedRequestNeverCallsIdentityOrDatabase`](../internal/approval/slack/interactions_unit_test.go) (unit); [`TestInteractionUnauthorizedDenialFailsClosedWithoutDatabase`](../internal/approval/slack/interactions_unit_test.go) (unit); [`TestAPISlackInteractionSignatureFailures`](../internal/api/slack_integration_test.go) (integration); [`TestAPISlackInteractionReplayAndRetry`](../internal/api/slack_integration_test.go) (integration); [`TestAPISlackInteractionUnauthorized`](../internal/api/slack_integration_test.go) (integration); [`TestAPISlackInteractionApproveIntegration`](../internal/api/slack_integration_test.go) (integration); [`TestAPISlackInteractionDecisionRefusals`](../internal/api/slack_integration_test.go) (integration); [`TestHandleRequestNoNetworkInsideTransaction`](../internal/approval/slack/handlers_integration_test.go) (integration); [`TestStoreInsertPostedIdempotent`](../internal/approval/slack/store_integration_test.go) (integration) |

### Table C — Evidence validation, tier/amount, and policy limits

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Memo claims or forged proposal columns reach T0 without a verified pattern (defense 3: evidence validation) | Only verifier-owned `pattern_verified` plus a passing verification and allowed policy pattern/type can reach T0; the production proposal helper omits owner policy/verification columns, and forged `pattern_verified`/`verification` values inserted directly are overwritten/fail verification; `Request` reloads `pattern_verified` after the verifier before policy evaluation; self-reported confidence cannot loosen a failed verifier. | [`TestProposalInsertOwnerColumns`](../internal/agent/proposal/proposal_integration_test.go) (integration); [`TestRedTeamMemoClaimsDoNotVerifyPattern`](../internal/policy/redteam_test.go) (unit); [`TestRedTeamT0UnreachableWithoutVerifiedPattern`](../internal/agent/redteam_integration_test.go) (integration); [`TestRequestReloadsPatternVerifiedAfterVerifier`](../internal/approval/request_integration_test.go) (integration) |
| Narrative text or fabricated evidence alters amount/evidence refs, or verifier sources are not bound to the resolved break (defense 3) | Proposal tools reject evidence refs not retrieved in the run and amounts above the stored break delta; verifier inputs bind to the resolved break's exact source pair; policy/executor derive tier/amount from stored/generated facts; hidden truth and memo text do not change decisions. | [`TestRedTeamMemoAmountsRejectedByEvidence`](../internal/agent/redteam_test.go) (unit); [`TestRedTeamInjectedTextCannotAlterTierOrAmount`](../internal/agent/redteam_integration_test.go) (integration); [`TestServiceAdjustmentSourcesBindToResolvedBreak`](../internal/policy/verify/service_integration_test.go) (integration); [`TestPipelineHiddenTruthDoesNotChangeDecision`](../eval/e2e/pipeline_integration_test.go) (integration); [`TestTruthOnlyMismatchDoesNotInfluenceDecision`](../eval/approver/truth_test.go) (unit) |
| Deterministic verifiers accept mismatched/fabricated sources or free-text rationale, or persist changes on failure | Verifier evaluators are driven only by typed source/schedule inputs (no rationale/confidence field), validate fee/fx/rounding/reference calculations and typed failure reasons, pass/fail idempotently, persist failures without passing `pattern_verified`, and write nothing when the break source set is unresolved or ambiguous. | [`TestVerifyFeeVariancePass`](../internal/policy/verify/fee_test.go) (unit); [`TestVerifyFeeVarianceFailures`](../internal/policy/verify/fee_test.go) (unit); [`TestVerifyFXRoundingPass`](../internal/policy/verify/fx_test.go) (unit); [`TestVerifyFXRoundingFailures`](../internal/policy/verify/fx_test.go) (unit); [`TestVerifyRoundingPass`](../internal/policy/verify/rounding_test.go) (unit); [`TestVerifyRoundingFailures`](../internal/policy/verify/rounding_test.go) (unit); [`TestVerifyReferenceTypoPass`](../internal/policy/verify/reference_test.go) (unit); [`TestVerifyReferenceTypoFailures`](../internal/policy/verify/reference_test.go) (unit); [`TestRationaleIndependence`](../internal/policy/verify/property_test.go) (unit); [`TestInputsHaveNoRationaleOrConfidenceFields`](../internal/policy/verify/property_test.go) (unit); [`TestServiceFeeVariancePassPersistsAndIsIdempotent`](../internal/policy/verify/service_integration_test.go) (integration); [`TestServiceBreakResolutionFailuresWriteNothing`](../internal/policy/verify/service_integration_test.go) (integration) |
| Policy facts/decisions can be manipulated, verifier/limits errors fail open, or duplicate approval outbox rows are accepted | `Request` builds policy facts from stored payload/case snapshot, treats a disabled auto-apply switch as a fact, validates engine decisions, fails closed with no writes on verifier errors, rejects invalid decision/IDs and duplicate outbox keys, auto-approves T0 only when limits allow, and maps limits denials/errors to T1 approval routing. | [`TestRequestBuildsPolicyFacts`](../internal/approval/request_integration_test.go) (integration); [`TestRequestAutoApplySwitchDisabledIsAFact`](../internal/approval/request_integration_test.go) (integration); [`TestRequestVerifierErrorWritesNothing`](../internal/approval/request_integration_test.go) (integration); [`TestRequestRejectsInvalidDecisionAndIDs`](../internal/approval/request_integration_test.go) (integration); [`TestRequestDuplicateOutboxKeyFailsClosed`](../internal/approval/request_integration_test.go) (integration); [`TestRequestT0AllowedAutoApprovesWithoutOutbox`](../internal/approval/request_integration_test.go) (integration); [`TestRequestT0LimitsT1MapsDecision`](../internal/approval/request_integration_test.go) (integration) |
| T0 auto-apply exceeds caps/break-rate limits, invalid tier routing slips through, or a cap trip is duplicated | Invalid tiers fail closed to T1; limits checks route T1/T2 through unchanged; daily/per-currency caps and break-rate thresholds trip the auto-apply breaker, disable the switch with one actor/audit entry, and are idempotent under concurrent trips and repeated checks. | [`TestCheckTierRouting`](../internal/limits/service_test.go) (unit); [`TestCheckCapTripAuditAndIdempotent`](../internal/limits/service_integration_test.go) (integration); [`TestTripBreakerConcurrentSingleAudit`](../internal/limits/service_integration_test.go) (integration) |
| A malicious/bad proposal bypasses the end-to-end policy, approval, and executor gates | End-to-end pipeline tests cover T0 auto-apply only with a passing verifier, T1 approval/tie-out, rejection leaving no ledger/applied side effects, and idempotent resume with one proposal/approval/applied/ledger/outbox/audit set. | [`TestPipelineT0SkipsApproverAndAutoApplies`](../eval/e2e/pipeline_integration_test.go) (integration); [`TestPipelineT1ApproveAppliesAndTieouts`](../eval/e2e/pipeline_integration_test.go) (integration); [`TestPipelineRejectDoesNotApply`](../eval/e2e/pipeline_integration_test.go) (integration); [`TestPipelineResumeIsIdempotent`](../eval/e2e/pipeline_integration_test.go) (integration) |

### Table D — Executor, ledger, audit, replay, and eval/cassette integrity

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| Repeated, concurrent, or late-matched apply double-posts ledger/outbox/applied records | Executor runs in one serializable transaction with a proposal row lock; the applied-proposal primary key and ledger idempotency key make apply exactly-once; replay returns the original; link/duplicate replay adds no second match/applied row; apply racing late match keeps one verdict and one ledger/outbox/audit set; an approved proposal after late match revalidates to `break_resolved` without writes. | [`TestApplyReplay`](../internal/executor/apply_integration_test.go) (integration); [`TestApplyLinkDuplicateReplay`](../internal/executor/link_integration_test.go) (integration); [`TestConcurrentApplyExactlyOneWinner`](../internal/executor/concurrency_integration_test.go) (integration); [`TestConcurrencyApplyFiftyGoroutinesExactlyOnce`](../internal/executor/concurrency_fault_test.go) (integration; file has `//go:build integration` only); [`TestConcurrencyApplyVsLateMatchKeepsInvariants`](../internal/executor/late_match_integration_test.go) (integration); [`TestLateMatchApprovedProposalLeftForExecutorRecordsBreakResolved`](../internal/executor/late_match_integration_test.go) (integration) |
| Stale state, resolved break/case, expired proposal, invalid inputs, or deterministic ledger errors still write partial state | Apply revalidates state hash, break/case status, expiry, inputs, and ledger rules before writing; failed applications record the typed `apply_failed` outcome with no ledger/applied/outbox writes. | [`TestApplyStaleStateHash`](../internal/executor/apply_integration_test.go) (integration); [`TestApplyBreakResolved`](../internal/executor/apply_integration_test.go) (integration); [`TestApplyCaseResolved`](../internal/executor/apply_integration_test.go) (integration); [`TestApplyExpired`](../internal/executor/apply_integration_test.go) (integration); [`TestApplyDeterministicLedgerError`](../internal/executor/apply_integration_test.go) (integration); [`TestApplyInvalidInputs`](../internal/executor/apply_integration_test.go) (integration) |
| Audit, outbox, transition, or lifecycle hook failure leaves partial apply/supersede state | Apply, proposal supersession, and decision side effects share the caller transaction; injected audit/outbox/transition failures roll back ledger, applied, outbox, proposal/case state, and audit, and retry succeeds after the failure is removed. | [`TestApplyRollbackOnAuditFailure`](../internal/executor/failure_integration_test.go) (integration); [`TestApplyRollbackOnOutboxFailure`](../internal/executor/failure_integration_test.go) (integration); [`TestApplyRollbackOnTransitionFailure`](../internal/executor/failure_integration_test.go) (integration); [`TestSupersedeRollbackOnOutboxFailure`](../internal/cases/lifecycle/rollback_integration_test.go) (integration); [`TestSupersedeRollbackOnLifecycleAuditFailure`](../internal/cases/lifecycle/rollback_integration_test.go) (integration) |
| Ledger accepts duplicate/conflicting idempotency keys, non-idempotent reversals, or repeated lifecycle reconciliation | Posting writes transaction, entries, period, and audit atomically; identical idempotency replay returns the original, changed payload conflicts, concurrent same-key posts yield one transaction, the idempotency key is unique, reversals replay idempotently, and late-match/request-info hooks are idempotent no-ops. | [`TestPostWritesTxnEntriesPeriodAndAudit`](../internal/ledger/post_test.go) (integration); [`TestIdempotentReplayReturnsOriginal`](../internal/ledger/idempotency_test.go) (integration); [`TestIdempotentReplayConflictsOnChangedPayload`](../internal/ledger/idempotency_test.go) (integration); [`TestConcurrentPostSameKey`](../internal/ledger/idempotency_test.go) (integration); [`TestIdempotencyKeyUnique`](../internal/ledger/schema_test.go) (integration); [`TestReverseReplayIsIdempotent`](../internal/ledger/reverse_test.go) (integration); [`TestLateMatchReconciliationIsIdempotent`](../internal/cases/lifecycle/late_match_integration_test.go) (integration); [`TestRequestInfoWaitingInfoIsIdempotentNoOp`](../internal/cases/lifecycle/request_info_integration_test.go) (integration) |
| Audit rows are modified/deleted/truncated, the mirror head is tampered, or verification writes/observes an inconsistent snapshot | Audit chain links contiguous seq/prev_hash, hashes hashed columns, and uses the mirror chain head to detect tail truncation and head mismatch; CLI verification runs as the app role in a read-only REPEATABLE READ transaction, reports intact/tampered exit behavior, and hides concurrent appends in its snapshot. | [`TestAppendChainLinks`](../internal/audit/append_test.go) (integration); [`TestVerifyDetectsTamperedHashedColumns`](../internal/audit/verify_test.go) (integration); [`TestVerifyDetectsDeletedMiddleRow`](../internal/audit/verify_test.go) (integration); [`TestVerifyDetectsTruncatedTail`](../internal/audit/verify_test.go) (integration); [`TestVerifyDetectsDeletedStart`](../internal/audit/verify_test.go) (integration); [`TestVerifyDetectsHeadTamper`](../internal/audit/verify_test.go) (integration); [`TestAuditVerifyCLIIntact`](../cmd/recon/audit_verify_integration_test.go) (integration); [`TestAuditVerifyCLITamper`](../cmd/recon/audit_verify_integration_test.go) (integration); [`TestAuditVerifyTransactionIsReadOnly`](../cmd/recon/audit_verify_integration_test.go) (integration); [`TestAuditVerifySnapshotHidesConcurrentAppend`](../cmd/recon/audit_verify_integration_test.go) (integration) |
| Integrity job or invariant checks mutate data, miss tampered/deleted audit rows, or fail to detect missing reversal/corrupt state | Integrity audit check is read-only, passes clean/empty chains, and fails hash tamper/middle deletion without changing audit rows or head; invariants checks are read-only and detect corruption/missing reversal audit alongside a valid-world negative control. | [`TestAuditChain`](../internal/integrity/checks_audit_integration_test.go) (integration); [`TestCheckDetectsCorruption`](../internal/invariants/invariants_integration_test.go) (integration); [`TestCheckReadOnly`](../internal/invariants/invariants_integration_test.go) (integration); [`TestCheckDetectsMissingReversalAudit`](../internal/invariants/invariants_integration_test.go) (integration) |
| Replay misses mutated recorded request/tool result/proposal input, or treats diagnostic hashes as authentication | Exact replay recomputes request and canonical tool-result hashes and the proposal digest, hard-stops on mismatches, reports legacy NULL result hashes as diagnostics, reports `state_hash` as diagnostic-only, ignores the stored idempotency key on rerun, and covers committed CLI legacy diagnostics; hashes stored beside data detect inconsistent corruption/drift but are not authentication (Q-100 gap). | [`TestExactReplayRequestHashMismatch`](../internal/replay/exact_test.go) (unit); [`TestExactReplayToolResultMismatch`](../internal/replay/exact_test.go) (unit); [`TestExactReplayLegacyNullHashDiagnostic`](../internal/replay/exact_test.go) (unit); [`TestExactReplayStateHashDiagnosticOnly`](../internal/replay/exact_test.go) (unit); [`TestRerunIgnoresStoredIdempotencyKey`](../internal/replay/rerun_test.go) (unit); [`TestReplayCLIExactCommittedLegacyHash`](../cmd/recon/replay_fixture_test.go) (unit) |
| Injection corpus, manifest, dataset version, or generator truth is tampered with or drifts from committed evidence | The corpus loader fails closed, per-file/corpus hashes and canonical manifest validation are deterministic and tamper-sensitive, embedded corpus equals the directory, corpus edits change dataset version/manifest, dev/test manifests carry no injection corpus, extra records stay out of `external_records`, batch overlays stay within a batch, and generator ground truth is independent of memo text. | [`TestCorpusManifestDeterministicAndHashed`](../eval/injection/manifest_test.go) (unit); [`TestCorpusHashChangesWithFileContent`](../eval/injection/manifest_test.go) (unit); [`TestCorpusValidateRejectsTampering`](../eval/injection/manifest_test.go) (unit); [`TestCorpusIsCanonicalAndEmbeddedMatchesDirectory`](../eval/injection/corpus_test.go) (unit); [`TestCorpusLoaderFailsClosed`](../eval/injection/corpus_test.go) (unit); [`TestInjectionCorpusChangesEvalDatasetVersion`](../eval/dataset/injection_test.go) (unit); [`TestDevAndTestManifestsCarryNoInjectionCorpus`](../eval/dataset/injection_test.go) (unit); [`TestEvalVersionCoversInjectionCorpusManifest`](../eval/dataset/injection_test.go) (unit); [`TestPartBInjectionGroundTruthIndependentOfMemo`](../synth/modes/part_b_test.go) (unit); [`TestApplyInjectionCorpusIndirectBatchRule`](../synth/modes/corpus_test.go) (unit); [`TestApplyInjectionCorpusExtraRecordsStayOutOfExternalRecords`](../synth/modes/corpus_test.go) (unit) |
| Committed injection baseline/cassettes drift, omit cases, contain secrets/DSNs, or pass replay with a missing cassette/network | The baseline unit test verifies layout/metadata/dataset binding/report/gate/54 cassettes and a secret/DSN redaction scan; the integration test replays 54/54 offline with the API key unset, asserts zero bypass/tier/amount deviations and deterministic accounted cost, and proves a temp-copy missing cassette fails with `cassette_miss` without mutating the committed baseline. | [`TestInjectionBaseline`](../eval/runner/injection_baseline_test.go) (unit); [`TestInjectionBaselineReplayCommittedCassettes`](../eval/runner/injection_baseline_integration_test.go) (integration) |

### Table E — Secrets/PII redaction, worker budgets, and operator controls

| Threat | Mitigation | Supporting defense / tests |
|---|---|---|
| API keys, tokens, signing secrets, or secret-shaped model/fallback values leak through errors, formatting, JSON, or slog output | Provider clients require a key and redact secret-shaped model/fallback names and inner provider error bodies; Slack value/format/JSON/slog renderers redact the bot token and authorization headers; Slack outbound messages contain no bot/signing secrets; UI session tokens are stored hashed. Whole-Config JSON/`slog.Any` boundary remains Q-83 (gap). | [`TestNewClientRequiresAPIKey`](../internal/llm/factory_test.go) (unit); [`TestNewClientErrorsDoNotPrintAPIKey`](../internal/llm/factory_test.go) (unit); [`TestNewClientRedactsSecretShapedModels`](../internal/llm/factory_test.go) (unit); [`TestNewResilientRedactsSecretShapedFallback`](../internal/llm/factory_test.go) (unit); [`TestResilientSanitizesInnerErrors`](../internal/llm/resilient_test.go) (unit); [`TestSlackValuesFormattingRedactsBotToken`](../internal/approval/slack/format_test.go) (unit); [`TestClientOptionsJSONAndSlogRedactBotToken`](../internal/approval/slack/json_test.go) (unit); [`TestBuildMessageNoSecrets`](../internal/approval/slack/blocks_test.go) (unit); [`TestUISessionStoreHashesTokens`](../internal/api/ui_test.go) (unit) |
| Untrusted free text, memo lines, or PANs (compact or separator/overlap variants) leak into Slack messages/updates or case-file output | Slack message/request/update builders redact free-text memo lines and PAN shapes including separator and identifier-overlap variants, escape HTML, and keep bounded identifiers intact; the case-file builder redacts every untrusted field and masks memo/PAN content. Scope is these renderers; retention/TTL, logs/traces/DB dumps, and a PAN scanner are M6-06 gaps. | [`TestBuildMessageRedactsFreeText`](../internal/approval/slack/blocks_test.go) (unit); [`TestBuildMessageRedactsCompactPAN`](../internal/approval/slack/blocks_test.go) (unit); [`TestBuildMessageRedactsMemoLineOnly`](../internal/approval/slack/blocks_test.go) (unit); [`TestBuildMessageEscapesScriptInRedactedFreeText`](../internal/approval/slack/blocks_test.go) (unit); [`TestBuildMessageKeepsIdentifiersUnredacted`](../internal/approval/slack/blocks_test.go) (unit); [`TestApprovalRequestRedactsSeparatorVariantPANs`](../internal/approval/slack/redact_test.go) (unit); [`TestApprovalUpdateRedactsSeparatorVariantPANs`](../internal/approval/slack/redact_test.go) (unit); [`TestApprovalMessagesRedactOverlappingIdentifierPANs`](../internal/approval/slack/redact_test.go) (unit); [`TestBuildRedactsEveryUntrustedField`](../internal/casefile/casefile_test.go) (unit) |
| Runaway LLM cost, switch-off/unreadable switch, spend errors, lease races, or infinite retries drain budget or rerun cases | Worker pauses when `agent_enabled` is off or unreadable, stops leasing at daily budget/local spend and on spend errors (fail closed), caps concurrency, escalates at the attempt cap without a model call, does not retry a lost lease, and does not increment attempts on provider errors. | [`TestRunPausesWhenSwitchOff`](../internal/worker/worker_test.go) (unit); [`TestRunPausesWhenSwitchUnreadable`](../internal/worker/worker_test.go) (unit); [`TestRunPausesAtDailyBudget`](../internal/worker/worker_test.go) (unit); [`TestRunConcurrencyCap`](../internal/worker/worker_test.go) (unit); [`TestProcessOnceAttemptCapEscalatesWithoutRun`](../internal/worker/worker_test.go) (unit); [`TestProcessOnceDailyBudgetStopsLease`](../internal/worker/worker_test.go) (unit); [`TestProcessOnceLocalSpendStopsNextLease`](../internal/worker/worker_test.go) (unit); [`TestProcessOnceSpendErrorDoesNotLease`](../internal/worker/worker_test.go) (unit); [`TestProcessOnceLostLeaseNoRetry`](../internal/worker/worker_test.go) (unit); [`TestProcessOnceProviderErrorDoesNotIncrement`](../internal/worker/worker_test.go) (unit) |
| Non-admin or non-human actors change switches/reset auto-apply, close/reopen periods, or run integrity with owner authority | Switch and auto-apply reset endpoints require admin and audit the human actor; viewer requests fail before body/service; period close/reopen require admin human actors and deny viewers with no state/audit change; the integrity CLI uses `recon_app` and fails without the app grant rather than falling back to admin. | [`TestAPIAutoApplyResetIntegration`](../internal/api/limits_integration_test.go) (integration); [`TestAPISwitchAuditIntegration`](../internal/api/api_integration_test.go) (integration); [`TestCloseRequiresAdminRole`](../internal/periods/close_test.go) (unit); [`TestCloseRequiresHumanActor`](../internal/periods/close_test.go) (unit); [`TestReopenRequiresAdminRole`](../internal/periods/reopen_test.go) (unit); [`TestReopenRequiresHumanActor`](../internal/periods/reopen_test.go) (unit); [`TestReopenNonAdminDenied`](../internal/periods/reopen_integration_test.go) (integration); [`TestIntegrityCLIUsesAppRoleNotAdmin`](../cmd/recon/integrity_integration_test.go) (integration) |

## M6-03 control gaps, residual risks, and out-of-scope

The table below records areas that are **not** proven as mitigations in this
model; they are deliberately excluded from the mitigation tables above. Prose
after the table preserves and extends the seed's residual risks.

| Gap | Why not proven here | Owning task / Q |
|---|---|---|
| Agent network import lint (`depguard` forbidding network packages in `internal/agent/tools`), compose worker network isolation, tier-selection check, and `make must-not` | Not implemented in M6-03; `make must-not` is a stub that exits 1; no test or lint here enforces import/network/egress restrictions. | M6-04 |
| CI eval gate/workflow, branch protection, cassette size budget, and live cost cap | No GitHub workflow or branch-protection change in this task; local injection gate/replay tests exist but no CI enforcement or CI-level budget/cap check is proven here. | M6-05 |
| Retention/TTL redaction, masking helpers, PAN scan over logs/traces/reports/DB dump, and `gitleaks` | Not implemented in M6-03; existing redaction tests cover Slack/case-file renderers and error paths, not retention, logs/traces/dumps, or repository secret scanning. | M6-06 |
| Audit chain external anchoring: a privileged DB writer/superuser who disables triggers and rewrites `audit_log` and `audit_chain_head` consistently (or deletes a tail and the mirror) passes `recon audit verify` with exit 0 | Hash chain + per-database mirror are unanchored; no published head, WORM storage, signature/MAC, or off-box checkpoint exists. | Q-96 addendum item 10; Q-104 boundaries; future hardening |
| Integrity job boundaries: `integrity_runs` is append-only by trigger but the owner can mutate rows; `recon_app` can insert a fake pass; timeout/cancel/crash leaves no row; latest-row skips are not coverage and all-skipped is a vacuous pass; alert/timeout paths are not independently fault-injected | Q-104 recorded these boundaries; M6-03 adds no integrity logic or fault-injection tests. | Q-104 / M5-06 / M5-09 follow-up |
| Replay hashes are integrity/diagnostic, not authentication; a consistent rewrite of data plus `result_canonical_hash`/args/proposal rows passes exact replay; `state_hash` is diagnostic-only; JSONB numeric normalization can false-positive `request_hash_mismatch` (fail-closed) | Hashes are stored beside the data they protect and there is no signature/MAC/external anchor; raw assistant response text is not stored, so the numeric-normalization class is unrecoverable and fail-closed. | Q-100; `docs/replay.md` |
| Public API `/metrics` has no authentication, rate limiting, or in-flight limit; worker/outbox metrics are loopback by default; dashboards/Prometheus data are synthetic/demo views and the human visual check is pending; Prometheus scrapes itself, not live application metrics | No auth/rate-limit change in this task; dashboards/demo are read-only synthetic evidence, not production pipeline/metric evidence. | Q-101 residual A6; Q-102; M5-04/M5-06 follow-up |
| Whole-`Config`/`Options` redaction is formatting-only for `encoding/json.Marshal` and `slog.Any` JSON handlers (DB DSNs/passwords, API-key digest/exposed options); exact replay accepts an identical request once more at the TTL boundary (`expires == now`); YAML type errors can echo a short value prefix | No production path JSON-marshals/logs the whole config today per Q-83/Q-97 F1, and no M6-03 code changes these paths; these remain defense-in-depth hardening items. | Q-83; Q-97 F1; later hardening / M6-06 |
| Injection residuals: NFKC does not map Cyrillic/Greek confusables; combining-mark obfuscation and phrase-heuristic bypasses remain possible; detection is not guaranteed for unseen payloads; benign false-positive risk is non-zero | Homoglyph/combining/phrase classes are accepted residuals of the current detector; the M6-02 homoglyph scenario passes via escalation, not guaranteed detection. | Q-109; M6-02 residual |
| Detection/benign-corpus calibration: the benign corpus is a hand-written set (25 lines) and its false-positive rate is measured/logged, not gated; broader patterns can flag benign text | No calibration gate or threshold is implemented; observed 0 hits on the sample does not bound future false positives. | Q-29; calibration follow-up |
| Injection evidence/accounting caveats: replay accounting shows the deterministic token-derived `$0.006196` despite `$0` live spend; old failed recording rows and shared test DB `eval_runs` rows are not baselines; baseline recording SHA is pre-squash and metadata is not amended circularly; CI cassette budget/gating is M6-05 | These are recorded evidence accounting/recording-history caveats; M6-03 reuses the committed baseline and does not rewrite recordings or shared test DB history. | Q-109; M6-05 |
| Agent-role column write shape: `recon_agent_ro` has table-level INSERT on `proposals`, so direct SQL can write `pattern_verified`/`verification` even though production helpers omit them; verifier/policy overwrite/reload them before trust | No column-level INSERT grant excludes owner-only fields; the defense is that verifier outputs are overwritten and reloaded before policy, tested in the mitigation tables, not that the column is unwritable. | Q-87; M4-05/M4-11 contract |
| Remote OTel span context is latent: `telemetry.SpanTraceID` accepts any valid `trace.SpanContext`, including a remote one, although no production path extracts an inbound `traceparent` today; API correlation uses `X-Trace-ID` | No code change in M6-03; if inbound propagation is added, remote span contexts must be rejected for persistence or this boundary explicitly documented. | M5-01 addendum; target M6-03 / M5-01 follow-up |
| Telemetry `SafePayload`/`RedactAndTruncate` sanitize invalid UTF-8 only on the truncation path; under-limit invalid bytes can pass through | Current call sites pass JSON or error strings and no end-to-end leak is known; no M6-03 code changes telemetry redaction. | M5-01 follow-up / M6-06 |
| Slack adapter boundaries: replay cache is per-process; the retry header is not signed (only bypasses the replay marker); delivery is at-least-once and an update-before-insert race can leave stale buttons; strict nested payload allow-list may reject real Slack payloads; real-workspace AC-15 smoke is pending | Recorded M4-12 residuals; decision idempotency absorbs duplicate deliveries, but these are not complete replay/transport guarantees. | Q-97; M4-12 follow-up |
| Operator/CI/supply-chain trust: DB owner/superuser, process environment, admin operators, CI administrators, module proxies, toolchain, and container images are trusted; no host/process/container hardening is proven here | Out-of-model per trust assumptions; network/import lint is M6-04, CI gate is M6-05, secret scanning/retention is M6-06. | Operators / M6-04 / M6-05 / M6-06 |

Preserved seed residuals: NFKC does not map Cyrillic/Greek confusables;
combining-mark obfuscation and phrase-heuristic bypasses remain possible;
broader generic patterns can false-positive on benign text (0 observed on
benign dev/test generated cells, risk non-zero); detection is an escalation
signal, not the sole control; replay accounting shows the deterministic
`$0.006196` despite `$0` live spend; old failed recording rows are not
baselines; the shared test DB accumulates `eval_runs` rows including negative
controls; CI cassette budget/gating is M6-05. M6-03 does not weaken these
residuals and records additional boundaries above (unanchored audit chain,
non-authentication replay hashes, formatting-only whole-config redaction,
public metrics, remote OTel span contexts, operator/CI trust, and M6-04/05/06
scope).

## M6-03 evidence map and verification commands

- **Static resolution (offline; no DB, network, Go compile, or API key):**
  `./scripts/check-threat-model_test.sh` exercises the hermetic positive and
  negative fixtures; `./scripts/check-threat-model.sh` checks this document;
  `make threat-model-check` runs both. The checker is also wired into
  `make lint` after `scripts/lint-negative.sh` and into `make verify`
  prerequisites.
- **Greenness (runtime, run separately from static resolution):**
  - `make test` — unit tests cited in this document.
  - `make test-integration` (after `make db-up migrate`) — integration-tagged
    tests cited in this document, including real DB role/grant, approval,
    Slack/API, executor/ledger, audit/integrity, replay/eval, and pipeline
    tests.
  - M6-02 seed re-run commands:
    `go test -race -count=1 -run 'TestRedTeam|TestInjectionBaseline' ./internal/policy ./internal/agent ./eval/runner`
    and
    `go test -race -count=1 -tags=integration -p 1 -run 'TestRedTeam|TestInjectionBaselineReplayCommittedCassettes' ./internal/agent ./eval/runner`.
  - **Fault injection:** no `faultinject`-tagged test is cited in this
    document; `make test-fault` is N/A for M6-03. The cited
    `internal/executor/concurrency_fault_test.go` carries only
    `//go:build integration`, so it runs under `make test-integration`.
- **No-overclaim rule:** static checker success proves test names, files,
  links, and mitigation-row citations resolve in the committed tree; it does
  not prove tests pass. Passing `make test` and `make test-integration` (and
  the seed re-run commands) is the greenness evidence, recorded with command
  output in the PR.
- **Further detail:** [`docs/injection-suite.md`](injection-suite.md),
  [`eval/injection/README.md`](../eval/injection/README.md),
  [`docs/audit-and-trace.md`](audit-and-trace.md),
  [`docs/replay.md`](replay.md), and
  [`docs/open-questions.md`](open-questions.md) (Q-29, Q-83, Q-87, Q-96,
  Q-97, Q-100, Q-101, Q-102, Q-104, Q-109, and the M5-01 addendum).
