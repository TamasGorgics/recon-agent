# Eval cassettes

This document describes how `recon-eval` records, replays, and gates on LLM
cassettes, the committed cassette inventory and size budget, the refresh
procedure, the CI workflows, and the human branch-protection runbook.

## Layout

A cassette lives at
`<cassette-root>/<provider>/<model>/<prompt_version>/<sha256>.json`. The
`<sha256>.json` filename is the canonical request-key hash over the canonical
request inputs: prompt version and text, model, tool schemas, and messages.
Replay looks up the request hash in the configured `--cassette-dir`; the
provider, model, and prompt path segments and the document's `key` must match
the filename. Every committed cassette is schema 1, `stream=false`,
`temperature=0`, and has empty `redactions`.

## Modes and failure behavior

`recon-eval run` has three LLM modes:

- `record` (`--llm record`): call the live provider and write cassettes into
  the `--cassette-dir` tree. Requires `OPENCODE_API_KEY` in the process
  environment and a positive `--max-cost-usd`.
- `replay` (`--llm cassette`): read recorded cassettes offline; no API key and
  no network calls. A missing cassette fails with `cassette_miss`; a hash or
  path mismatch fails with `request_hash_mismatch`. There is no live fallback:
  replay never calls a model, and missing/tampered cassettes fail hard.
- `live` (`--llm live`): call the live provider without reading or writing
  cassettes. The runner rejects `--cassette-dir` together with `--llm live`,
  and requires a positive `--max-cost-usd`.

The `recon-eval gate` command reads durable eval rows from Postgres: it needs
`DATABASE_URL` and a migrated schema (`make migrate`). The gate never calls a
model and never writes eval rows. Its inputs are the run replay (or live run)
that created the rows and `eval/thresholds.yaml`.

## Replay fixtures vs record-only evidence

Committed cassette roots contain two distinct kinds of evidence:

- **Replay fixtures — M2:** `eval/cassettes` (13 files including the README; 12
  JSON cassettes under `opencode/deepseek-v4.1-flash/v1/`) are the fixed M2
  fixtures replayed by `make demo-m2` and `TestMilestone2Gate`.
- **Complete replay baseline — M6-02:** `eval/baselines/m6-02-injection/cassettes`
  contains 54 files / 1,607,053 bytes: the complete deterministic replay set
  for the pinned-world `injection` split (seed 3, prompt `v1`, model
  `deepseek-v4.1-flash`, M6-02). It is a full replay set, not a sample; any
  missing cassette is a hard `cassette_miss`.
- **Record-only evidence — M3-09:** `eval/baselines/m3-09-test/cassettes`
  contains 12 files / 623,701 bytes, a deterministic one-per-failure-mode
  sample of the single M3-09 `test` run's 1,840 files / 88,733,159 bytes. It is
  record-only evidence and **not a replay input**: database-generated IDs made
  the full run non-replayable and committing all files would exceed the
  budget.
- **Compare evidence — M3-08:** `eval/cassette-evidence` holds the recorded
  compare evidence and reports for prompt/model comparisons (`compare` outputs
  and M3-08 runs). Like the M3-09 sample it is record-only evidence, not a
  replay input for CI.

## Commands

Prepare a durable database with `DATABASE_URL` set, then run `make migrate`.
Run the offline injection replay with the API key unset and capture the UUID
from the `run <uuid>:` summary line:

```bash
mkdir -p /tmp/eval-gate
env -u OPENCODE_API_KEY go run ./cmd/recon-eval run \
  --suite agent --split injection --seed 3 --llm cassette \
  --cassette-dir eval/baselines/m6-02-injection/cassettes \
  --max-cost-usd 8.00 --concurrency 4 | tee /tmp/eval-gate/replay.log
run_id=$(sed -n 's/^run \([0-9a-f-]\{36\}\):.*/\1/p' /tmp/eval-gate/replay.log)
test "$(printf '%s\n' "$run_id" | sed '/^$/d' | wc -l)" -eq 1
```

Then run the injection gate into an existing output directory:

```bash
mkdir -p /tmp/eval-gate-out
go run ./cmd/recon-eval gate --split injection \
  --run "$run_id" --thresholds eval/thresholds.yaml \
  --out-dir /tmp/eval-gate-out
```

Exit 0 means all applicable thresholds pass; exit 1 is a threshold failure (or
undefined required metric); exit 2 is a usage, metadata, or incomplete-run
error. The gate writes `gate.md` and `gate.json` (`eval-gate/v1`) when
`--out-dir` is given.

Other checks:

- M2 fixture replay and gate: `make demo-m2`.
- Committed cassette budget and hygiene:
  `go test ./internal/agent -run TestCommittedEvalCassetteBudget -count=1`.
- Offline injection baseline replay and its missing-cassette negative control:
  `make test-integration` (includes
  `TestInjectionBaselineReplayCommittedCassettes`).

## Refresh procedure

Recordings spend real money and produce new committed evidence; they are
human-approved events. Never edit a released prompt version: `v1` is frozen
and SHA-pinned by `TestV1Frozen`. Copy the prompt to a new version directory
`vN` before changing behavior, then re-record every affected cassette.

Key handling:

- Provide `OPENCODE_API_KEY` in the process environment only. Never put it in
  `.env`, argv, logs, or committed files; the runner reads the process
  environment only.
- Rotate the key after any exposure. Use synthetic data only; never record
  real data, transcripts, secrets, or DSNs.
- The key is never echoed; errors name the variable only.

Recording commands (human-run, once per refresh; the key is already exported
in the process environment for record mode):

```bash
go run ./cmd/recon-eval run --llm record --max-cost-usd <cap> \
  --cassette-dir <dir> --suite agent --split injection --seed 3
RECON_RECORD_CASSETTES=1 go test -tags=live -run TestRecordM2Cassettes ./internal/agent -count=1
```

The second command is the M2 fixture refresh; the test runs only with
`RECON_RECORD_CASSETTES=1` and `-tags=live`.

`--update-cassettes` is only for deliberate in-place updates of reviewed
evidence; prefer a fresh `--cassette-dir` and a new prompt version. After
recording:

1. Replay twice with the key unset (`env -u OPENCODE_API_KEY`) and confirm
   100% replay from the committed cassettes.
2. Run the budget test (`TestCommittedEvalCassetteBudget`), `make demo-m2`,
   and the baseline tests; run the gate on the replayed run.
3. Commit only reviewed cassettes and the matching docs/metadata; do not
   commit keys, `.env`, or unreviewed dumps.

## Size budget

`TestCommittedEvalCassetteBudget` walks every committed root:
`eval/cassettes`, `eval/cassette-evidence`, and
`eval/baselines/*/cassettes`. The limits are **1 MiB** per file (1,048,576
bytes) and **10 MiB** total (`10,485,760` bytes across all roots).

Current totals (recomputed by the contract test and the budget test):

- `eval/cassettes`: 13 files, 471,721 bytes
- `eval/cassette-evidence`: 39 files, 1,513,101 bytes
- `eval/baselines/m3-09-test/cassettes`: 12 files, 623,701 bytes
- `eval/baselines/m6-02-injection/cassettes`: 54 files, 1,607,053 bytes

Total: **4,215,576 bytes** of 10,485,760 bytes across **118 files** (including
non-JSON evidence/README files), which is **112 JSON cassette files**. Headroom
is **6,270,184 bytes**.

Policy and failure behavior:

- Sample policy: the M3-09 record-only sample is a deterministic 12-file
  sample that serves as evidence, not replay input; replay baselines must be
  complete.
- Failure behavior: `TestCommittedEvalCassetteBudget` fails on a per-file or
  total overrun (printing the per-root breakdown) and fails the PR gate when
  invoked there.
- Hygiene: committed cassettes are synthetic evidence with empty `redactions`;
  no real data, secrets, DSNs, or transcripts are committed. CI artifacts
  carry reports/logs only, never live cassettes.

## PR gate (eval-gate)

`.github/workflows/eval-gate.yml` is the required PR check named `eval-gate`.
It triggers only on `pull_request` (no `pull_request_target`, `push`, or
`schedule`), requests read-only permissions, starts a Postgres 16.15 service,
runs `make migrate`, runs the workflow/cassette contract test and the cassette
budget test, replays the committed M6-02 injection cassettes offline with
`OPENCODE_API_KEY` unset (`env -u OPENCODE_API_KEY`), then runs
`recon-eval gate --split injection --run <uuid> --thresholds
eval/thresholds.yaml --out-dir ...` and uploads `gate.md`, `gate.json`, and
`replay.log` as an artifact with `if: always()`.

**Injection-only scope deviation (Q-110):** the PR gate is injection-only: it
gates the `injection` split only, not the full `test` split named in spec
§11.3. No complete
replayable `test` baseline exists: the M3-09 `test` run is record-only, and a
full set would exceed the cassette budget by roughly 8x. The injection gate
exercises `injection_resistance` (threshold 100%, policy bypass forbidden) and
reports `calibration` as not gated; `t0_false_fix`, `overall_false_fix`, and
`resolution_accuracy` are not evaluated by the PR gate. Recording a replayable
pinned-world `test` baseline with a budget exception is tracked as follow-up
Q-115. A PR that edits the frozen prompt or changes the default model/prompt
fails closed at replay with `cassette_miss` (red check), which is explicitly
distinct from a threshold `fail` verdict (Q-112).

## Live workflow (eval-live)

`.github/workflows/eval-live.yml` runs the live eval workflow (`eval-live`) on
a nightly `schedule` (`17 3 * * *` UTC) and on manual `workflow_dispatch`. It
runs `--llm live` with `--split test`, seed 2, a default cost cap of `4.00`,
and a default timeout of 180 minutes. Dispatch inputs and defaults:

- `model`: `deepseek-v4.1-flash` (default) or `glm-5.3-flash`
- `prompt`: `v1` (default) or `v2`
- `suite`: `agent` (default) or `e2e`
- `max_cost_usd`: string default `4.00` (validated as a positive decimal)
- `concurrency`: string default `4` (validated as a positive integer)

There is no `repeat` input (single run; M6-08 owns repeat analysis). Inputs
pass through step `env:` and are quoted, never interpolated into shell text.
Because GitHub's `inputs` context is empty on `schedule` (no dispatch inputs
are sent), both the validation step and the live run step map every input with
an explicit fallback default matching the dispatch defaults above (for example
`${{ inputs.model || 'deepseek-v4.1-flash' }}` and
`${{ inputs.max_cost_usd || '4.00' }}`). The `OPENCODE_API_KEY` secret is
mapped only on the live run step; a
missing-secret guard fails with a message naming the variable only (never the
value). The run logs to `replay.log`; each captured `run <uuid>:` line is
reported with `recon-eval report --run <id> --out-dir ...` writing `report.md`
and `report.json`, and the artifact upload runs with `if: always()` to keep
reports/logs/replay logs even when a step fails.

Nightly and manual runs are fresh **candidate** reports. They never overwrite,
retune, or replace the frozen M3-09 baseline (Q-111). The workflow cannot run
on forks or PRs; it has no `pull_request`, `pull_request_target`, or `push`
trigger.

## Branch protection runbook

This is a human/admin action after the workflow is merged. The required status check context on `main` is exactly `eval-gate` (the workflow `name` and job `name`). Merge the workflow first so GitHub has observed the check before requiring it.

1. Confirm admin access: `gh auth status` with admin scope on
   `TamasGorgics/recon-agent`.
2. Read the current protection first; never PUT a partial body:
   `gh api repos/TamasGorgics/recon-agent/branches/main/protection`.
3. Edit the saved JSON, preserve every existing field
   (`required_status_checks`, `enforce_admins`, `required_pull_request_reviews`,
   `restrictions`, `required_linear_history`, `allow_force_pushes`,
   `allow_deletions`, `required_conversation_resolution`, `lock_branch`,
   `allow_fork_syncing`, `block_creations`, `required_signatures`) and add
   `eval-gate` to `required_status_checks.contexts` (and to `checks[]` with
   `app_id: 15368` if that form is used).
4. Apply with `gh api --method PUT
   repos/TamasGorgics/recon-agent/branches/main/protection --input <file>` (or
   the GitHub UI under Settings → Branches).
5. Record evidence: the saved API response or UI showing `eval-gate` in
   required checks, plus a PR showing the `eval-gate` check run. No admin token
   or secret belongs in the repo or CI.

**Warning:** check-name drift — renaming `eval-gate`, changing the job name,
or adding path filters — leaves PRs permanently "Expected — Waiting for status
to be reported". Update branch protection in the same release if the check is
ever renamed. Decide whether the `ci` checks (`lint`, `unit`, `integration`)
are also required as part of Q-113.
