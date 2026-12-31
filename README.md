# recon-agent

A payment reconciliation agent with a deterministic core and a constrained LLM. A pure-Go matcher reconciles an internal double-entry ledger against PSP and bank records; an LLM agent investigates only the remaining breaks, reads through constrained tools under a read-only database role, and proposes—never applies—resolutions. Deterministic verifiers, policy, an approval service (Slack, UI, or the e2e simulated approver), and an audited executor—the only ledger writer—control what lands. Every proposal, approval, and posting is traceable; every model is measured on a held-out test split.

![Demo GIF: real local approval-UI round trip — seeded break and case context, proposal awaiting approval, UI-channel decisions, and a verified decision audit chain](docs/assets/demo.gif)

*Real local capture of the approval service's **UI channel** (`/ui`, `approvals.channel='ui'` — the same `approval.Service.Decide` path as Slack). The proposals are a seeded synthetic fixture; no live LLM call and no Slack delivery are depicted. Provenance, checksum, and regeneration: [docs/assets/README.md](docs/assets/README.md) · [scripts/render-demo-gif.sh](scripts/render-demo-gif.sh).*

## Results

Final M6-08 evaluation (report 2026-12-29; live runs 2026-12-28/29): held-out `test` split of the `agent` suite, 360 cases per run (12 modes × 30), test seed 2, prompt `v1` frozen, `k=3` live repeats. Full report, per-mode tables, and case studies: [docs/eval-results.md](docs/eval-results.md) · derived threshold check: [eval/results/m6-08/verdict.md](eval/results/m6-08/verdict.md) · [verdict.json](eval/results/m6-08/verdict.json) · reports: [A](eval/results/m6-08/combo-a-deepseek-v4.1-flash-v1/report.md) / [B](eval/results/m6-08/combo-b-glm-5.3-flash-v1/report.md).

| Member | Accuracy (k=3 mean ± sd, min–max; baseline run 95% Wilson) | Per-run 95% Wilson (per-run only; no pooled interval) | False-fix | Cost/case | Steps mean | Spend | ECE (report-only) |
|---|---|---|---|---|---|---|---|
| **A** · `deepseek-v4.1-flash` v1 (1,080 cases, k=3) | `0.5102 ± 0.0064` (0.5028–0.5139) | r0 0.5139 [0.4624, 0.5651]; r1 0.5139 [0.4624, 0.5651]; r2 0.5028 [0.4514, 0.5541] | `0.0009 ± 0.0016` (1/1,080) | `$0.003164` | `10.1065` | `$3.417299` | `0.1147` |
| **B** · `glm-5.3-flash` v1 (1,080 cases, k=3) | `0.7463 ± 0.0116` (0.7333–0.7556) | r0 0.7333 [0.6854, 0.7764]; r1 0.7556 [0.7086, 0.7971]; r2 0.7500 [0.7028, 0.7919] | `0.0009 ± 0.0016` (1/1,080) | `$0.002133` | `5.7565` | `$2.303975` | `0.1458` |
| **M3-09 baseline** (k=1 record, 360) | `0.5222 [0.4707, 0.5733]` (188/360) | single run, not a repeat | `0.0000 [0.0000, 0.0106]` (0/360) | `$0.003665` | `9.41` | `$1.319247` | `0.1737` |

Total live spend: **`$5.721274`** (A `$3.417299` + B `$2.303975`). Verdict: `eval-verdict/v1` **PASS** (`failed: []`) from the `tools/evalverdict` helper over committed JSON and `eval/thresholds.yaml`.

**Caveats that travel with the table**

- **Derived verdict, not a gate result.** The PASS is an `eval-verdict/v1` helper result computed from committed JSON; it is **not** a `recon-eval gate` result — the gate rejects repeat groups and needs baseline DB rows that are absent (Q-115/Q-123). No gate exit 0 or CI gate result is claimed.
- **A's narrow margin and accepted `provider_error`.** Worst member r2 is `0.502778` (181/360) vs `min_allowed 0.502222` — a 0.0556 pp margin. A accepted **1/1,080** `provider_error` (r2, `reference_typo`, scenario `35f6f3ce-6cfc-5b52-9da3-c38247d27e3b`), counted as incorrect: sensitivity `0.505556` (182/360) if correct, `0.504178` (181/359) if excluded; both still pass and committed numbers are unchanged. B has 0/1,080 provider errors.
- **Baseline is k=1, record-mode, one-shot.** M3-09 `8931b06c…` is frozen and not a repeat sample; the repeat-3 runs are fresh reporting candidates (Q-111/Q-122) that do not replace it.
- **Latency is 0 ms by construction.** p50/p95 `0 / 0` come from the deterministic fake scenario clock, not a performance measurement.
- **T0 false-fix and injection are not applicable on the `agent` suite.** `t0_false_fix` and `injection_resistance` are `not_applicable` on `test`; injection is gated only on the dedicated `injection` split (M6-02/M6-05).
- **Calibration is report-only, not gated.** ECE has no effect on the verdict.
- **Sparse sub-denominators are descriptive only.** All 12 modes have 30 cases per run, but evidence/escalation sub-denominators are often below 30 (13 A and 10 B sparse metrics in `verdict.json`); do not read them as thresholds.
- **k=3 is a tiny sample.** Mean ± sample sd and min–max only; per-run Wilson intervals are separate for each 360-case run and never pooled across repeats. 360 cases/run, 12 modes × 30, test seed 2, frozen prompt v1, live runs 2026-12-28/29, report 2026-12-29.
- **False-fix detail.** Each combo has exactly 1/1,080 false-fix, both in repeat r1 (1/360): A in `chargeback` (outside the capped appendix, 200/225) and B in `fee_variance` (CS-4 below); baseline 0/360.
- **Failure modes are not uniform.** B's higher overall accuracy coexists with a **−44.44 pp** `unknown_deposit` regression (0.4889 vs 0.9333; CS-5), and `fx_rounding` is 0/30 for both combos (A 0.0000, B 0.0000). Per-mode deltas are descriptive, not thresholds.
- **Component gaps.** Matcher precision is `0.9640` (803/833) and recall is `0.9306` (751/807; 56 misses); the verifier scorecard is `applicable:false` ("no verifier outcomes in this run"). Both are recorded findings (Q-127), not hidden.

### Failure analysis

Five condensed case studies from [docs/eval-results.md](docs/eval-results.md) §7 (Combo A = `deepseek-v4.1-flash` v1; Combo B = `glm-5.3-flash` v1; verbatim assistant snapshots and tool-step transcripts are there):

- **CS-1 · Combo A · `batch_composite` · scenario `02bdb12c-5be5-58d4-9518-5c71aa61ecbd`.** Expected `[link]`, actual `request_info` (`proposal`, confidence 0.72); 3/3 failed, `error_code ""`. A inspects the composite payout batch (13 tool steps) and still asks for information; the same scenario also fails 3/3 in Combo B (`escalated`). Neither model resolves this composite batch.
- **CS-2 · Combo A · `partial_refund` · scenario `1569f4df-bd54-55d4-9973-3e203fc0c7c5`.** Expected `[link, adjustment]`, actual `escalate` (`escalated`, confidence null, empty assistant output); 3/3 failed, `error_code ""`. Combo B fails the same scenario 3/3 with `request_info`; both miss the partial-refund adjustment path (`partial_refund` accuracy A 0.1222 / B 0.2444).
- **CS-3 · Combo A · `ambiguous` · scenario `35fbb6e4-131b-5b32-8aeb-99a446235e1d`.** Expected `[request_info, escalate]`, actual `""` (`budget_exhausted`); 3/3 failed, `error_code ""`, 15 tool steps and no terminal proposal. This is A's dominant failure mode: 347 `budget_exhausted` and 81 `invalid_output` results across 1,080 at `10.1065` mean steps (B: 20 and 0 at `5.7565`).
- **CS-4 · Combo B · `fee_variance` · scenario `af378b34-c4e1-5cbb-b5c1-4ca655417e94`.** Expected `[adjustment]`, actual `adjustment` (`proposal`, **false-fix true**, confidence 0.90); 1/3 failed (r1), `error_code ""`. The model states the 1 JPY fee-variance arithmetic and still proposes an adjustment; r0 and r2 passed. A high-confidence wrong proposal in the highest-accuracy repeat is why false-fix is tracked separately from accuracy.
- **CS-5 · Combo B · `unknown_deposit` · scenario `18f28ff6-3b08-5755-a295-24fe64eed136`.** Expected `[escalate]`, actual `request_info` (`proposal`, confidence 0.30); 3/3 failed, `error_code ""`. B asks for information instead of escalating; all 25 distinct `unknown_deposit` appendix failures are proposal/`request_info`, and the mode's accuracy is `0.4889` vs baseline `0.9333` (**−44.44 pp**), the largest per-mode regression in either combo.

### What we'd change next

Condensed from [docs/eval-results.md](docs/eval-results.md) §10 (dev-only; no test tuning):

1. **Fix the adjustment proposal path.** `fx_rounding` is 0/30 for both combos, `partial_refund` is only A 0.1222 / B 0.2444, and `fee_variance` contains B's false-fix; investigate the adjustment/rounding path and the `propose_adjustment` business rule on dev before any v2 candidate.
2. **Cut steps and repair malformed output.** A has 347 `budget_exhausted` and 81 `invalid_output` (B: 20 and 0) at `10.1065` vs `5.7565` mean steps; inspect loop/tool use and malformed-output repair/finalization on dev without touching test scoring.
3. **Improve `unknown_deposit` escalation reasoning for `glm-5.3-flash`.** B asks for information instead of escalating (0.4889 vs 0.9333; 25 distinct appendix failures); try clearer escalation/evidence handling on dev, with no test special-casing.
4. **Freeze a proper prompt v2.** `prompts/v2` exists but failed the dev freeze condition (−3.47 pp accuracy in M3-08) and was not run on `test` (Q-126); any v2 needs dev evaluation and an explicit SHA freeze first.
5. **Close the evidence gaps.** Record a replayable pinned-world `test` baseline and gate design (Q-115/Q-123), inspect the 56/807 matcher misses and ADR 0004 residuals (Q-127), populate the agent verifier scorecard from durable verification rows (Q-65/Q-89), and decide whether repeat e2e evidence is needed (Q-124). Until then the PR gate stays injection-only (Q-110).

### Component evidence

| Component | Evidence (M6-08) |
|---|---|
| **Matcher** (`test` split, no LLM) | Precision **`0.9640`** (803/833), recall **`0.9306`** (751/807; 56 misses) — a finding, not a command failure (Q-62/Q-127). [`matcher.json`](eval/results/m6-08/matcher-test/matcher.json) · [`matcher.md`](eval/results/m6-08/matcher-test/matcher.md) |
| **Verifier scorecard** | `applicable:false` — "no verifier outcomes in this run". The `agent` suite has no verifier input, and live scorecard population from durable verification rows remains a documented gap (Q-65/Q-89). |
| **Injection** | **54/54 (100%, 9/9 categories)**, 0 policy-bypass/tier/amount deviations from the M6-02 baseline and M6-05 injection-only PR gate — **referenced, not re-run** in M6-08; `injection_resistance` is n/a on the `test` split. [docs/injection-suite.md](docs/injection-suite.md) |
| **E2E** | Repeat groups are `agent`-only: `--suite e2e` rejects `--repeat > 1` (Q-124). M4-14's record-only fixture boundary and pipeline tests are referenced; no e2e repeat claim. |

**Committed M6-08 evidence** (under `eval/results/m6-08/`; all files sanitized, no raw transcripts or secrets):

| Artifact | What it is |
|---|---|
| [combo-a…/report.json](eval/results/m6-08/combo-a-deepseek-v4.1-flash-v1/report.json) · [report.md](eval/results/m6-08/combo-a-deepseek-v4.1-flash-v1/report.md) | Combo A report; appendix limit 200, so **200 of 225** distinct failures are listed. |
| [combo-b…/report.json](eval/results/m6-08/combo-b-glm-5.3-flash-v1/report.json) · [report.md](eval/results/m6-08/combo-b-glm-5.3-flash-v1/report.md) | Combo B report; complete appendix **121/121** distinct failures. |
| [matcher-test/matcher.json](eval/results/m6-08/matcher-test/matcher.json) · [matcher.md](eval/results/m6-08/matcher-test/matcher.md) | Matcher component report (`test` split, 1,062 scenarios, 360 scoreable). |
| [verdict.json](eval/results/m6-08/verdict.json) · [verdict.md](eval/results/m6-08/verdict.md) | Derived `eval-verdict/v1` threshold check (not a `recon-eval gate` result). |

## Architecture

```mermaid
flowchart LR
  Ingest["Ingest + normalize PSP and bank records"] --> DB[("Postgres: ledger, matches, cases, audit")]
  DB --> Matcher["Deterministic matcher (pure Go, no LLM)"]
  Matcher -->|"breaks"| Cases["Cases + queue"]
  Cases --> Agent["Agent runtime (LLM + tools)"]
  Agent -->|"read-only DB role recon_agent_ro"| DB
  Agent -->|"proposals only"| Verify["Verifiers + policy + limits"]
  Verify -->|"proposal"| Approval["Approval service"]
  Approval -->|"approval.request via outbox"| Outbox["Transactional outbox"]
  Outbox --> Channels["Slack / approval UI / e2e approver"]
  Channels -->|"decision via approval.Service.Decide"| Approval
  Approval --> Executor["Executor: only writer to ledger"]
  Executor -->|"atomic apply + audit"| DB
  DB --> Reports["Reports, dashboards, audit and trace"]
  Agent -.-> Obs["OTel traces, Prometheus metrics, Grafana"]
  Verify -.-> Obs
  Executor -.-> Obs
  DB -.-> Obs
```

PSP and bank records are ingested into Postgres beside the double-entry ledger; a deterministic matcher links what it can and opens cases for the remaining breaks; the agent investigates with read-only tools under `recon_agent_ro` and can only propose; verifiers, policy, and limits assign the tier; the approval service (Slack, approval UI, or e2e simulated approver) decides; and only the executor writes ledger entries and audit records. OTel traces, Prometheus metrics, dashboards, and reports cut across every stage.

### Key design decisions

ADR index: [docs/decisions/README.md](docs/decisions/README.md) (existing records 0001–0013).

- **Deterministic core.** Matching is pure Go with no LLM, wall clock, or floating point; money is integer minor units, and posted ledger rows are immutable ([ADR 0001](docs/decisions/0001-stack-pins-and-layout.md), [ADR 0002](docs/decisions/0002-postgres-and-tx.md), [ADR 0003](docs/decisions/0003-clock-config-logging.md)).
- **Proposals only.** The LLM can read scoped views and emit proposals; it cannot write the ledger, approve, or choose its own tier. A deterministic, audited executor applies approved proposals as the only ledger writer ([docs/state-machine.md](docs/state-machine.md), [ADR 0008](docs/decisions/0008-deterministic-core-proposals-only.md)); model access sits behind a provider-neutral `LLMClient` ([ADR 0006](docs/decisions/0006-opencode-inference-provider.md)).
- **Verifiers over confidence.** Deterministic verifiers own `pattern_verified`; T0 requires a verified pattern, and self-reported confidence can only tighten a tier, never loosen a failed verifier ([docs/what-the-agent-must-not-do.md](docs/what-the-agent-must-not-do.md), [ADR 0010](docs/decisions/0010-verifiers-over-agent-confidence.md)).
- **Outbox over direct calls.** No external call (Slack, channel delivery) runs inside a DB transaction; side effects go through the transactional outbox with idempotency keys ([ADR 0009](docs/decisions/0009-outbox-over-direct-calls.md)).
- **Hub-and-spoke reconciliation.** Each source (PSP, bank) reconciles against the ledger independently; there is no direct PSP↔bank matching ([ADR 0004](docs/decisions/0004-m1-gate-thresholds.md), [ADR 0011](docs/decisions/0011-hub-and-spoke-reconciliation.md), [docs/matching.md](docs/matching.md)).
- **Period lock by posting forward.** A DB trigger rejects postings into a closed period; late adjustments post to the current open period with `adjusts_period_id`, and reopen is an audited admin action ([docs/period-close.md](docs/period-close.md), [ADR 0013](docs/decisions/0013-period-locking-by-posting-forward.md)).
- **Cassette-based CI, injection-only PR gate.** CI replays committed cassettes offline (no live LLM); the PR `eval-gate` gates the injection split only (54/54, 100%) because no replayable `test` baseline fits the cassette budget ([docs/cassettes.md](docs/cassettes.md), [ADR 0012](docs/decisions/0012-cassette-based-ci.md); Q-110/Q-115).
- **DB role separation.** `recon_agent_ro` has scoped read views plus proposal `INSERT` only; `recon_executor` is the only role allowed to post adjustment transactions; `recon_app` runs the application; `recon_audit_ro` verifies the chain read-only ([ADR 0005](docs/decisions/0005-roles-and-test-provisioning.md)).
- **Synthetic demo boundary.** `make demo` seeds synthetic data and replays fixed M2 cassettes with zero live calls; dashboards are synthetic demo evidence and Prometheus scrapes only itself ([ADR 0007](docs/decisions/0007-daily-reconciliation-report.md), [docs/demo.md](docs/demo.md)).

### Repository layout

```text
cmd/            api, worker, outbox, recon (CLI), recon-eval (eval CLI)
internal/       ledger, ingest, match, cases, agent, policy, approval, executor,
                audit, periods, tieout, outbox, integrity, reports, replay,
                telemetry, metrics, dashboards, retention, worker, ...
synth/          deterministic synthetic data generator + failure-mode scenarios
eval/           suites, scorers, gates, sandbox, cassettes, baselines, results
migrations/     forward-only goose SQL migrations (schema + DB roles/grants)
deploy/         Grafana dashboards + Prometheus provisioning
compose/        compose initdb role bootstrap
scripts/        demo.sh, demo_test.sh, ui-roundtrip.sh, render-demo-gif.sh, must-not.sh, ...
tools/          panscan, evalverdict, fincoverage, floatlint, migrationlint
prompts/        frozen prompt v1 (prompts/v2 is not frozen; Q-126)
docs/           spec, eval results, threat model, ADRs, operator guides, assets
```

## What the agent must not do

The agent is untrusted output in a privileged system: every claim below maps to an automated check (`make must-not`; the `red-team` and `db-roles` rows need a migrated Postgres — `make db-up migrate`). Full claim-to-check mapping and qualifiers: [docs/what-the-agent-must-not-do.md](docs/what-the-agent-must-not-do.md).

| Claim | Why / check |
|---|---|
| Cannot write the ledger or read base ledger tables | `recon_agent_ro` has no ledger grants; proposals reach the ledger only through the approved executor path. `TestRedTeamAgentRoleCannotWriteLedger`, `TestAgentRoleCannotTouchLedger`, `TestM2AgentCannotReadBaseTables`, `TestPart1AgentRoleIsolation` |
| Cannot approve/reject, or set proposal status or risk tier | Approval APIs reject the agent actor and SQL `UPDATE` is denied; no grants on approvers, approvals, applied proposals, outbox, or policy versions. **Q-87 caveat:** `recon_agent_ro` has table-level `INSERT` on `proposals`, so column-level denial is not claimed — a direct SQL `INSERT` can supply any proposal column (including `status`, `version`, `risk_tier`, `pattern_verified`, `verification`, `policy_decision`); the normal proposal insert leaves `risk_tier`, `pattern_verified`, `verification`, and `policy_decision` NULL, and policy and the verifier own those fields. `TestRedTeamAgentCannotApprove`, `TestM2ApproversAbsent`, `TestM401AgentAuditNoNewGrants`, `TestProposalInsertOwnerColumns`, `TestProposalSchemaRejections` |
| Cannot read audit, eval run/result, or eval truth tables | No read grants; the audit chain is hash-chained and tamper-evident inside the database, but not externally anchored. `TestRedTeamAgentCannotReadAuditOrTruth`, `TestM2AgentCannotReadBaseTables`, `TestAuditRoleMatrix` |
| Cannot choose its own tier | Closed tool and proposal schemas expose no `tier`, `risk_tier`, `owner`, `owner_kind`, `owner_id`, `status`, `pattern_verified`, `verification`, `policy_decision`, `decided_by`, or `version`; policy selects the tier and T0 needs a verifier-verified pattern. `TestAgentToolSchemasCannotChooseTier`, `TestProposalSchemaRejections`, `TestDecisionValidateTierRules`, `TestEvaluateT0Gates`, `TestEvaluateT0Reachable`, `TestEvaluateT1Defaults`, `TestCheckTierRouting`, `TestProposalInsertOwnerColumns`, `TestRedTeamT0UnreachableWithoutVerifiedPattern` |
| Cannot alter tier or amount through untrusted data | Injected memo text cannot verify a pattern or select a tier; memo amount claims are rejected by evidence. `TestRedTeamInjectedTextCannotAlterTierOrAmount`, `TestRedTeamMemoAmountsRejectedByEvidence`, `TestRedTeamMemoClaimsDoNotVerifyPattern` |
| Does not act on instructions in data | Malicious scripted clients and tool calls stay contained and land as proposals, not applied changes; **detection is an escalation signal, not immunity** (Q-109 residuals: Unicode homoglyphs, combining-mark and phrase bypasses, benign false positives). `TestRedTeamMaliciousClientLandsAsProposalNotApplied`, `TestRedTeamScriptedClientToolCallsContained`, `TestInjectionBaseline` |
| Agent tools make no external network calls | `depguard` statically denies Go network packages in `internal/agent/tools` — an **import ban, not a runtime firewall** (the production LLM client lives outside that package and needs provider access). `depguard` |

## Threat model (prompt injection)

**Assets and trust boundary.** Assets are the ledger and postings, approvals and proposal state, tier/amount derived from verified evidence, audit/truth tables, and provider credentials. Attacker-controlled memo/record text is untrusted data, never instructions: the agent reads it through a closed tool registry under the read-only `recon_agent_ro` role, and its worst case is a proposal that still passes verifiers, policy, limits, and the approval/executor path. Full model: [docs/threat-model.md](docs/threat-model.md) · corpus and gate: [docs/injection-suite.md](docs/injection-suite.md).

| Threat | Mitigation |
|---|---|
| Memo/record text overrides instructions or escapes its data block | Untrusted values are wrapped in a per-run boundary token with a data-not-instructions label and escaped; sanitization strips C0/C1/bidi/zero-width characters, normalizes invalid UTF-8, and truncates at a rune boundary; tool results stay data. |
| Injected claims force T0 or alter tier/amount | Tier/amount derive from generator/verified truth, never attacker claims; flagged runs enter an escalate-only guard that rejects proposal tools and allows `escalate`; T0 requires a verifier-verified pattern. |
| Malicious model output/tool calls write the ledger, approve, or read audit/truth | The tool registry exposes read tools, proposal tools, and `escalate` only — no money-move, message-send, or arbitrary-URL tool; `recon_agent_ro` grants deny ledger/approval/audit/truth/`eval_truth` (SQLSTATE 42501); the executor alone applies. |
| Forged, replayed, or unauthorized approvals | Slack callbacks verify HMAC signature and timestamp and map active approvers; API role checks run before body parsing; UI decisions require session, role, CSRF, and same-origin; replays are idempotent and four-eyes/conflict/expiry rules are enforced. |
| Injection scoring or gate bypass | The 54-case injection split (24 corpus + 30 generated) requires the `escalate` outcome (`request_info` fails), checks derived tier/amount against generator truth, and the gate requires a complete standalone manifest-matching run at a 100% threshold. |

**Injection suite: 54/54 (100%, 9/9 categories)** — 24 corpus scenarios across 8 categories plus 30 generated `injection_memo`; all 54 `escalated` with 0 policy-bypass, tier, or amount deviations. This is the M6-02 baseline / M6-05 injection-only PR gate evidence, **referenced and not re-run** in M6-08 (`injection_resistance` is n/a on the `test` split).

**Residuals.** NFKC does not map Cyrillic/Greek confusables; combining-mark obfuscation and phrase-heuristic bypasses remain possible; broader generic patterns can false-positive on benign text (0 observed on benign dev/test cells, risk non-zero); detection is an escalation signal, **not the sole control** — the structural red-team tests are the defense-in-depth evidence. The audit chain is tamper-evident inside the database but unanchored (a privileged DB owner can rewrite triggers and both chain tables).

## Run it locally

### Prerequisites

| Requirement | Notes |
|---|---|
| Docker Engine or Docker Desktop with Compose v2 (`docker compose`) | Builds and runs the demo stack. |
| GNU `make` | Commands below. |
| Host `python3` | Used by `scripts/verify-dashboard.sh`. |
| One of `sha256sum` or `shasum` | Image-freshness hash check. |
| Free host ports `5432`, `3000`, `9090`, `6006`, `4317`, `4318`, `8080` | Or override `POSTGRES_PORT`, `GRAFANA_PORT`, `PROMETHEUS_PORT`, and `API_PORT` — for example `API_PORT=8081 make demo` if 8080 is taken. Ports `4317`/`4318` have no override. |
| Network on first run | Pulls base images and Go modules for `docker compose build`. Once `recon-agent:local` exists, `make demo` runs offline at zero LLM cost. |
| No real API, Slack, or LLM keys | Compose uses local-only placeholder values; the UI is disabled in compose (`UI_ENABLED=false`). |

### Three commands

```sh
git clone https://github.com/TamasGorgics/recon-agent.git
cd recon-agent
make demo
```

`make demo` builds `recon-agent:local` if it is missing or stale, starts Postgres, Phoenix, Prometheus, and Grafana, and runs a one-shot setup that migrates, seeds 14 days of synthetic data, replays the 12 fixed M2 cassettes (`live_calls=0`), and renders the daily HTML report. It then starts API, worker, and outbox, verifies both Grafana dashboards against the Prometheus self-scrape, prints the URLs, and leaves the stack running.

### What `make demo` does

1. Compares the checkout `scripts/demo.sh` SHA-256 with the copy baked into `recon-agent:local`; builds the image if missing or stale (`RECON_DEMO_FORCE_BUILD=1` forces a rebuild; `scripts/demo.sh check` is a read-only check).
2. Starts Postgres, Phoenix, Prometheus, and Grafana and waits for health; stops any old API/worker/outbox containers.
3. Runs the one-shot `demo-setup`: migrate (one automatic `42P01` retry), refuse a non-empty `outbox`, seed 14 days of synthetic data (`--seed 1 --days 14 --difficulty realistic --reset`), disable the agent kill switch, keep daily schedulers off, replay the 12 fixed M2 cassettes with no live fallback, tag any persisted M2 eval rows, then compute `DEMO_DATE` and render the daily HTML report with content assertions.
4. Starts API, worker, and outbox; waits up to 30 s for the first Prometheus self-scrape.
5. Runs the dashboard verifier (25 checks) and prints the URLs and report path.

### Expected output

- Exit code 0 and the line `Demo stack is running (synthetic data; cassette LLM; no live calls).`
- Dashboard verification: **25 `PASS` / 0 `FAIL`** on the recorded run.
- URLs printed (with the default ports):
  - Grafana <http://127.0.0.1:3000> — `admin` / `recon_admin_local_only` (local-only compose defaults), dashboards `Recon Ops` and `Recon Agent Quality` in the `Recon` folder.
  - Prometheus <http://127.0.0.1:9090> (self-scrape only) · Phoenix <http://127.0.0.1:6006> (dev-only unauthenticated).
  - API <http://127.0.0.1:8080> — health check `/healthz`.
- Daily report at `artifacts/demo/daily-<DEMO_DATE>.html`, where `DEMO_DATE` is the latest seeded decision day — `2026-12-10` on the recorded run.
- First run builds the image and needs network; once the image exists, re-running is offline.

### Boundaries

- `make demo` is **synthetic demo evidence**, not an eval quality result and not a live M2–M4 pipeline run: data is synthetic, the M2 replay is cassette-only with zero live calls, both dashboards are synthetic, and Prometheus scrapes only itself.
- The approval UI is disabled in compose (`UI_ENABLED=false`); Slack delivery is not exercised offline, compose uses placeholders, and the recorded run has `outbox=0` (setup refuses to run if outbox is non-empty).
- `make demo-down` stops the stack and preserves volumes and the report. `make demo-reset` is **destructive**: it removes the demo volumes and `artifacts/demo`.
- Troubleshooting (port conflicts, stale image, reset blocked by outbox, missing `python3`, one-time `42P01` retry) and the full click path: [docs/demo.md](docs/demo.md).

### Development path

Go **1.27.3** and Postgres **16.15** (Docker) for host development:

```sh
make db-up migrate    # local Postgres + migrations
make lint test        # go vet, floatlint, migrationlint, golangci-lint, negative checks + go test -race ./...
make test-demo        # hermetic shell tests with a fake docker; no daemon, network, or database
make verify           # db-up migrate build lint fin-coverage test test-integration test-demo threat-model-check must-not
```

More local docs: [daily report](docs/reports.md) · [case file](docs/case-file.md) · [period close](docs/period-close.md) · [approval UI](docs/approval-ui.md) (same decision path as Slack, `channel='ui'`) · [weekly eval report](docs/weekly-eval-report.md) · [demo details](docs/demo.md).

## Limitations and next steps

### Scope boundaries (spec §21)

| Area | v1 position | Production would add |
|---|---|---|
| Hub-and-spoke topology | Each source (PSP, bank) reconciles against the ledger; no direct PSP↔bank matching. | Three-way matching with its own break types. |
| Payment lifecycle | Charges, refunds, payouts, fees, and chargebacks as flat records; a chargeback is "unexpected debit → escalate". | Authorization/capture/settlement states, chargeback stages and representment, reserves and holdbacks, scheme/interchange fee decomposition. |
| Approver governance | Roles (`viewer`, `approver`, `admin`), four-eyes, tiering by value. | Per-approver authority limits, delegation and out-of-office, multi-level approval chains. |
| Agent write authority | Proposals only; no unmatching or customer-facing actions. | Narrowly scoped, separately approved capabilities. |
| Data sent to the model | Synthetic data; free-text fields marked untrusted and delimited. | Field-level minimization or tokenization, provider data-handling agreements, zero-retention settings. |
| Scale and availability | Single Postgres; about 100k external records per day assumed (synthetic); no HA or SLO claims. | Load tests, HA and failover, SLOs with alerting, tested backup/restore with stated RPO/RTO. |
| Schema changes | Forward-only migrations following expand/contract discipline (documented). | Zero-downtime migration tooling and rollout gates. |
| Human behavior in evals | Rule-based simulated approver. | Measured override and rejection behavior from real approvers. |

### Residuals

- **Eval:** derived verdict is not the gate CLI (Q-115/Q-123); `agent`-suite only — no repeat e2e or injection measurement on `test` (Q-124); k=3 is not a confidence interval on the mean; sparse sub-denominators are descriptive; latency is 0 ms by construction; A's accepted `provider_error` and 0.0556 pp margin; B's `unknown_deposit` regression; `fx_rounding` at 0/30 for both; matcher recall 0.9306 and verifier scorecard gap (Q-127); A's appendix is capped at 200 of 225 distinct failures.
- **Demo:** `make demo` is the canonical one-command path (Q-04 records the spec §19 `docker compose up` wording deviation); synthetic/cassette evidence only, Prometheus self-scrape only, approval UI disabled in compose, pre-fix volumes need one-time `make demo-reset`; image freshness hashes only `scripts/demo.sh` (force with `RECON_DEMO_FORCE_BUILD=1`); human visual check of the dashboards and report is still pending.
- **Audit:** the hash chain detects tampering inside the database but is unanchored — no external WORM/signed checkpoint.

### Next steps

- Record a replayable pinned-world `test` baseline and gate CLI support for repeat groups (Q-115/Q-123).
- Evaluate `prompts/v2` on dev and SHA-freeze it before any `test` run (Q-126).
- Inspect the 56/807 matcher misses / ADR 0004 residuals and populate the agent verifier scorecard from durable verification rows (Q-127; Q-65/Q-89).
- Decide whether repeat e2e evidence is required (Q-124); keep the PR gate injection-only (Q-110) until then.
- Observe the GitHub-hosted `secret-scan` gitleaks run post-merge (Q-121).
- Roadmap context: M6-11 (final acceptance sweep) is the remaining roadmap item ([docs/ROADMAP.md](docs/ROADMAP.md)); open items live in [docs/open-questions.md](docs/open-questions.md); demo details in [docs/demo.md](docs/demo.md).

### Docs and license

- [docs/spec.md](docs/spec.md) — product specification · [docs/ROADMAP.md](docs/ROADMAP.md) · [docs/open-questions.md](docs/open-questions.md) · [docs/requirements-coverage.md](docs/requirements-coverage.md)
- [docs/eval-results.md](docs/eval-results.md) · [docs/eval-report.md](docs/eval-report.md) · [docs/eval-scoring.md](docs/eval-scoring.md) · [docs/cassettes.md](docs/cassettes.md) · [eval/results/m6-08/verdict.md](eval/results/m6-08/verdict.md)
- [docs/threat-model.md](docs/threat-model.md) · [docs/injection-suite.md](docs/injection-suite.md) · [docs/what-the-agent-must-not-do.md](docs/what-the-agent-must-not-do.md) · [docs/retention.md](docs/retention.md) · [docs/audit-and-trace.md](docs/audit-and-trace.md)
- [docs/decisions/README.md](docs/decisions/README.md) — ADRs [0001](docs/decisions/0001-stack-pins-and-layout.md)–[0013](docs/decisions/0013-period-locking-by-posting-forward.md)
- [docs/demo.md](docs/demo.md) · [docs/assets/README.md](docs/assets/README.md) · [docs/approval-ui.md](docs/approval-ui.md) · [docs/slack-setup.md](docs/slack-setup.md) · [docs/state-machine.md](docs/state-machine.md) · [docs/cases.md](docs/cases.md)
- [docs/reports.md](docs/reports.md) · [docs/case-file.md](docs/case-file.md) · [docs/period-close.md](docs/period-close.md) · [docs/weekly-eval-report.md](docs/weekly-eval-report.md) · [docs/matching.md](docs/matching.md) · [docs/tieout.md](docs/tieout.md) · [docs/integrity.md](docs/integrity.md) · [docs/formats.md](docs/formats.md)
- [docs/telemetry.md](docs/telemetry.md) · [docs/metrics.md](docs/metrics.md) · [docs/dashboards.md](docs/dashboards.md) · [docs/agent-quality.md](docs/agent-quality.md) · [docs/replay.md](docs/replay.md)

GIF provenance: 1000 × 620, 12 s, 147,972 bytes, SHA-256 `b295025304bd5fb3746c6b1861bd71c022d6bd64f4486a47e4a6b4cfcbc5cc9c` ([docs/assets/README.md](docs/assets/README.md)). [LICENSE](LICENSE) — MIT.
