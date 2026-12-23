# Retention, redaction, and PAN scan (M6-06)

Operator/developer reference for M6-06 (FIN-60, FIN-61, FIN-62): shared last-four masking, `recon retention run`, the PAN/secret scanner, and gitleaks in CI. `docs/spec.md` is unchanged; decisions and residuals are recorded in [`open-questions.md`](open-questions.md) Q-116..Q-121. See [`replay.md`](replay.md), [`audit-and-trace.md`](audit-and-trace.md), and [`telemetry.md`](telemetry.md) for neighboring contracts. All fixtures, demos, and eval data in this repository are **synthetic**; this is not a general PII scrubbing system.

## Policy and defaults

`ledger_years` and `audit_years` are declared policy horizons only: the job never deletes, truncates, or updates ledger rows, `audit_log`, or `audit_chain_head`. Proposals, approvals, breaks, and trace IDs are also out of scope. There is no scheduler or worker; an operator runs the CLI (for example from cron).

| YAML key | Default | Meaning |
|---|---:|---|
| `ledger_years` | `7` | Declared ledger horizon; never enforced by deletion. |
| `audit_years` | `7` | Declared audit horizon; never enforced by deletion. |
| `cases_days` | `90` | Resolved `cases.escalation_reason` TTL (open cases never age out). |
| `tool_calls_days` | `30` | `tool_calls.args`, `result`, `error` TTL. |
| `llm_calls_days` | `30` | `llm_calls.response` TTL. |
| `external_records_days` | `90` | `external_records.raw` TTL. |
| `batch_size` | `500` | Rows selected per transaction. |

Configuration is **YAML-only** via `CONFIG_FILE`; there are no env bindings and `.env.example` is unchanged. The loader is strict (`KnownFields(true)`; unknown keys rejected). Defaults are merged first, so a partial `retention:` block overrides only named keys. `Config.Validate()` rejects every horizon/TTL `<= 0` (an explicit `0` is an error, never defaulted) and requires `batch_size` in `[1, 10000]`.

```yaml
retention:
  ledger_years: 7
  audit_years: 7
  cases_days: 90
  tool_calls_days: 30
  llm_calls_days: 30
  external_records_days: 90
  batch_size: 500
```

`RetentionConfig.Hash()` is lowercase SHA-256 hex of the effective policy's compact canonical JSON (after any `--batch-size` override), recorded in the report and tombstones.

## `recon retention run`

```text
recon retention run [--now RFC3339] [--dry-run] [--json] [--batch-size N]
```

Only `database.app_url` (`DATABASE_APP_URL` or config) and the validated `retention` block are required; `DATABASE_URL` and `POLICY_FILE` are not. The pool opens exclusively via `db.OpenRole(ctx, db.RoleApp, cfg.Database.AppURL)` (rejects superusers/non-members) and closes on every path; DSNs are stripped from wrapped errors. Tables are processed in fixed order: `cases`, `tool_calls`, `llm_calls`, `external_records`.

- `--now RFC3339`: RFC3339 with an offset (fractional seconds accepted), converted to UTC. Empty/absent uses process UTC now (only the CLI supplies wall clock). Date-only, offset-less, or malformed input exits 2.
- `--dry-run`: same selection/counting in a read-only transaction, no `FOR UPDATE`, no updates, no tombstones.
- `--json`: one JSON object on stdout for a successful run or dry-run.
- `--batch-size N`: optional override, validated `1..10000`; explicit `0` is rejected. It changes the effective policy and `config_hash`.
- `--help`/`-h` prints usage and exits 0; unknown flags/subcommands/extra arguments exit 2.

| Exit | Meaning |
|---|---|
| `0` | Completed, including no-op/dry-run/zero matched rows. |
| `1` | Runtime failure after start (batch select/redact/update/audit/commit) or output write failure. The current batch rolls back; earlier committed batches remain audited; re-run is idempotent. |
| `2` | Usage/flag/argument, bad `--now`, config/validation/missing `database.app_url`, role/connection open failure, or lock busy (`retention run already in progress`). Errors go to stderr; no partial JSON on stdout. |

### Cutoffs, targets, and markers

Cutoffs are `now.UTC() - days*24h`; eligibility is strict `<` (a row exactly at the cutoff is not eligible; one second older is). `cases` additionally requires `status = 'resolved' AND resolved_at IS NOT NULL`.

| Table | Age column | Target columns | Replacement |
|---|---|---|---|
| `cases` | `resolved_at` | `escalation_reason` (TEXT, nullable) | `[REDACTED]`; NULL stays NULL. |
| `tool_calls` | `started_at` | `args`, `result` (JSONB); `error` (TEXT) | JSON strings `[REDACTED]`; TEXT `[REDACTED]`. |
| `llm_calls` | `started_at` | `response` (JSONB) | Every string value `[REDACTED]`. |
| `external_records` | `occurred_at` | `raw` (JSONB) | Every string value `[REDACTED]`. |

JSONB redaction recursively replaces **every string value** with `[REDACTED]`, preserving object keys, array lengths/order, numbers (literal via `UseNumber`), booleans, nulls, and valid JSON. Nullable TEXT changes only when non-null and not already `[REDACTED]` (`tool_calls.error` stays non-empty; NULL `escalation_reason` stays NULL). Already-`[REDACTED]` values are unchanged, so redaction is idempotent. Never touched: `raw_hash`, `result_hash`, `result_canonical_hash`, `request_hash`, `llm_calls.usage`, IDs, timestamps, trace IDs, `ledger_*`, `audit_log`, `audit_chain_head`, `proposals`, `approvals`, `applied_proposals`, `breaks`. `eligible_rows` counts all matching rows (including already-redacted); `redacted_rows` counts rows with at least one changed target column; only changed columns of changed rows are updated.

### Batching, transactions, and single-flight

Per table, rows move in keyset-paginated batches ordered by `(age_column, id)` with `LIMIT batch_size` and `SELECT ... FOR UPDATE` (skipped in dry-run). Each batch is one transaction on the dedicated connection: compute redactions in Go, update changed rows, append the tombstone, commit. Any error rolls back the current batch; earlier committed batches stay audited. Dry-run rolls back its read-only transaction and appends nothing. Single-flight is one acquired connection holding session advisory lock `0x7265636f6e726574` ("reconret", distinct from audit "reconaud" and periods "reconpd"); busy returns `ErrLockBusy` → exit 2 with no writes. A deferred 5-second-timeout `pg_advisory_unlock` releases it before connection release. There is no leader election or queue.

### Tombstones

One `audit.Append` tombstone per **changed batch per table**, in the same transaction as the updates; none for unchanged batches, no-ops, or dry-run. `audit.Verify` / `recon audit verify` stay valid (exit 0) and the chain head advances by the tombstone count; existing `audit_log` rows are never changed.

| Field | Value |
|---|---|
| `Actor` | `system:retention` (`audit.SystemActor("retention")`). |
| `Action` | `retention.redact`. |
| `EntityType` | Table name. |
| `EntityID` | One random UUIDv4 run ID, shared by all tables/batches of the run. |
| `Before` | `null`. |
| `After` | `{"table":...,"cutoff":"<RFC3339>","config_hash":"<64 hex>","rows_redacted":<int>,"batch":<int>,"config":{<effective policy>}}`. |
| `TraceID` | `null` (CLI has no OTel provider). |
| `Timestamp` | Injected `now.UTC()` (audit truncates to microseconds). |

`After` carries only counts, cutoffs, config hash, and policy values: no PII, memos, PANs, account numbers, row IDs, or payloads.

### JSON report (schema_version 1)

`--json` prints one compact object with all arrays `[]` (never `null`), counts and IDs only:

```json
{"schema_version":1,"now":"2026-12-22T12:00:00Z","dry_run":false,"config_hash":"<64 hex>","policy":{"ledger_years":7,"audit_years":7,"cases_days":90,"tool_calls_days":30,"llm_calls_days":30,"external_records_days":90,"batch_size":500},"tables":[{"table":"cases","cutoff":"2026-09-23T12:00:00Z","eligible_rows":0,"redacted_rows":0,"batches":0,"tombstones":[]}],"total_redacted_rows":0,"tombstones":[]}
```

Per-table fields are `{table, cutoff, eligible_rows, redacted_rows, batches, tombstones:[{seq,id}]}`; top-level `tombstones` flattens `{table,seq,id}`. `batches` is the count of non-empty selection batches scanned; its 1-based ordinal is the tombstone `batch`. Report timestamps are UTC RFC3339Nano. Human output is a summary line plus one line per table; no rows, keys, DSNs, or PII.

## Hashes and replay residual

All `*_hash` columns (`raw_hash`, `result_hash`, `result_canonical_hash`, `request_hash`) are preserved as provenance of the original payloads and are never recomputed or nulled. New ingest writes mask `raw` at insert while `raw_hash` stays the original source SHA-256. Replaying a redacted `tool_calls` row with `recon replay --exact` therefore fails closed with `tool_result_mismatch` (the stored `result_canonical_hash` no longer matches the redacted result, and arguments/content differ); replay never rewrites a hash and the [`replay.md`](replay.md) trust boundary is unchanged (Q-118).

## Grants

`migrations/20261222120000_m6_06_retention_grants.sql` Up:

```sql
GRANT UPDATE (args, result, error) ON tool_calls TO recon_app;
GRANT UPDATE (response) ON llm_calls TO recon_app;
GRANT UPDATE (raw) ON external_records TO recon_app;
```

`cases` already has table-level `SELECT, INSERT, UPDATE` (unchanged). No new table-level UPDATE, no DELETE, no grants on hash/`usage`/identity columns or ledger/audit/proposal/approval objects; other roles unchanged. Down revokes exactly those three column grants (keeping `SELECT`/`INSERT`). `internal/db/m6_06_retention_grants_test.go` proves grants/denials through the real `recon_app` login and exercises Down/Up on a disposable clone.

## Masking (`internal/redact`)

Helpers: `LastFour`, `IsLuhnValid`, `IsValidIBAN`, `MaskText`, `MaskIBANs`, `MaskJSON`, `MaskJSONBytes`, `Find`. The package uses stdlib plus `internal/llm` to reuse the existing secret classes and `RedactWithClasses` classifier (no third-party dependency, no cycle; an interpretation note against the spec's "stdlib only" wording because Design 7 asks for the `llm` classes).

- `LastFour`: `****` + last 4 runes; `[REDACTED]`/`[REDACTED-PAN]`/`[REDACTED-MEMO]` and already `****` + ≤4 runes are unchanged; non-empty values ≤4 runes and the empty value become `****`; never trims; idempotent.
- `MaskText` copies protected identifiers verbatim (UUID `8-4-4-4-12` and 32+ hex, same boundary rules as casefile), masks Luhn-valid 13–19 digit runs joined by PAN separators (space, tab, LF, CR, NBSP, `.`, `-`, `_`, `/`) to `****`+last4, and masks mod-97 IBAN tokens to `****`+last4 (IBAN wins on overlap). A contiguous digit group longer than 19 digits is never a PAN and acts as a boundary, so it cannot swallow a preceding or following PAN across a separator. Every separator-joined sequence of digit groups (total 13+ digits, whether 13–19 digits or longer) is searched for non-overlapping Luhn-valid 13–19 digit windows of whole groups (right to left: trailing window preferred, longest window for the same end), so a valid PAN group next to a short numeric token is masked too (`100 ****4242`, `****4242 100`). Contiguous >19-digit groups, <13-digit runs and separator-joined sequences with no Luhn-valid 13–19 digit whole-group window, timestamps, amounts, currency codes, account codes, and already-masked values are untouched. Over-mask tradeoff: a long separated numeric ID that contains a Luhn-valid whole-group 13–19 digit window can have that window masked (for example a trailing 16-digit window), with no raw full PAN left in the sequence. Idempotent.
- `MaskIBANs` masks only contiguous, upper-case mod-97-valid IBAN tokens to `****`+last4 using the same protected-identifier and token-boundary rules as `MaskText`; PAN runs and everything else are left untouched, and it is idempotent. Lowercase or space-grouped IBAN forms do not match the token shape and pass through unmasked (same as `MaskText`).
- `MaskJSON` deep-walks maps/slices without mutating input; keys and non-string scalars preserved. Account-like keys (lowercase, `_`/`-` stripped): `pan`, `primaryaccountnumber`, `cardnumber`, `accountnumber`, `bankaccount`, `bankaccountnumber`, `iban`, `routingnumber`, `sortcode`, `customeraccount` use `LastFour`; other strings use `MaskText`. `MaskJSONBytes` parses with `UseNumber`, rejects invalid/trailing JSON, re-encodes compactly without HTML escaping, and reports the changed flag.

| Surface | Hook |
|---|---|
| Case-file HTML/PDF, Slack | `redactMax` strips control characters, removes memo lines (`[REDACTED-MEMO]`), runs `MaskIBANs` before the full-PAN scanner so valid IBAN tokens (including DE/FR/GB forms with 13+ contiguous digits) become `****last4` whole, then `redactPANs` (`[REDACTED-PAN]` for remaining 13+ digit runs) and `MaskText`. An IBAN immediately followed by a PAN across a separator can collapse into the hybrid `****[REDACTED-PAN]` (over-mask, no raw PAN/IBAN leak). `EvidenceItem.ID` and `SourceRef` use `redactMax(ref, 1000)`; the raw ref stays the unexported dedup/sort key, so a built `CaseFile`'s JSON carries no raw PAN/memo while dedup and canonical order are preserved. |
| `recon trace` | JSON masks the marshaled line; human masks each line separately (a newline cannot join digits). UUIDs, 32-hex IDs, amounts, and schema unchanged. |
| Telemetry | `SafePayload` and `RedactAndTruncate` apply `llm.Redact` then `MaskText` **before** truncation. Payload snippets attach only with `RECON_OTEL_CAPTURE_PAYLOADS=true` (default off); errors are masked. |
| Ingest | `insertRecords` masks new `external_records.raw` with `MaskJSONBytes` before INSERT; `raw_hash` stays the original SHA-256; unchanged payloads keep exact bytes. |
| Eval appendix | `redactTranscriptText` applies `MaskText` after `llm.Redact`; changed refs are still dropped whole. Eval data stays synthetic. |

**Coexistence (Q-120).** Untrusted free text keeps full `[REDACTED-PAN]` (and `[REDACTED-MEMO]`); valid IBAN tokens are masked to last-four before the full-PAN scanner (`MaskIBANs`), so non-IBAN 13+ digit runs still become `[REDACTED-PAN]`; last-four applies to IBAN/account-like identifiers and structured data (`****last4`); retention uses the stronger `[REDACTED]`. All three markers coexist and are idempotent.

## Trace, Phoenix, and log boundary (Q-116)

In-DB: retention redacts the four tables above; `recon trace` and case-file output are masked; new ingest raw is masked at insert; trace IDs in `agent_runs`, `proposals`, and `audit_log` are correlation IDs never modified (`audit_log.trace_id` immutable). External stores are an **operational boundary**:

- **Phoenix:** spans export only to external Phoenix. Capture off (default) sends IDs/hashes/counts/cost/error codes; with `RECON_OTEL_CAPTURE_PAYLOADS=true`, payload/error attributes pass `llm.Redact` + `MaskText` (secrets removed, PAN/IBAN last-four), but snippets still reach Phoenix — enable only with synthetic/tokenized data. The job cannot read or rewrite historical Phoenix spans; configure Phoenix volume TTL/redaction there and never claim this job redacts Phoenix.
- **Logs:** application logs go to stdout and are not stored in Postgres; the job cannot edit shipped logs. Rotation/retention/redaction are operator-owned; scan exported logs/artifacts with `tools/panscan`.

## PAN scanner (`tools/panscan`)

`internal/redact.Find(text)` returns sorted, deduped findings `{Kind, Line, Column, Masked}` (1-based line and rune column): `pan` for Luhn-valid 13–19 digit PANs (`Masked=****last4`, protected UUID/32+hex excluded) and `secret:<class>` for existing `internal/llm` classes (`api_key`, `bearer`, `authorization`, `session_id`; `Masked=[REDACTED]`). Full PANs and secrets are never returned; IBAN is not a finding kind.

```text
go run ./tools/panscan [--json] <path|dir|->...
make pan-scan PAN_SCAN_TARGETS=<path|dir|->...
```

`make pan-scan` defaults `PAN_SCAN_TARGETS` to `artifacts` (absent on a clean checkout, so pass an explicit target there) and is not part of `verify`. Targets run in argument order; directories walk lexically, skip `.git`/`.team` child dirs, and scan regular files only; `-` reads stdin with label `-`; `files_scanned` counts successfully read inputs. Human output is `path:line:col: kind=<kind> masked=<masked>` or `panscan: OK files_scanned=N`. `--json` prints `{"findings":[{"file","line","column","kind","masked"}],"files_scanned":N}` with `findings` always `[]` when empty (example masked PAN `****4242`). Exit `0` clean, `1` findings, `2` usage/input/output error (any input error writes errors to stderr and no findings to stdout); help exits `0`.

Synthetic fixtures in `tools/panscan/testdata/` (labeled in its README): a seeded log (synthetic test PAN plus fake secret-shaped tokens), seeded trace JSON, report HTML, SQL dump (`external_records.raw`-shaped), and a clean negative log (non-Luhn 16-digit runs, UUID, 32-hex hash, timestamp, minor-unit amount, account code, already-masked `****4242`). Seeded fixtures report the PAN as `****4242`; clean fixtures report 0 findings. Never place a real PAN or secret in fixtures or output.

## gitleaks CI (Q-121)

`.gitleaks.toml` extends default gitleaks v8 rules (`[extend] useDefault = true`) with only a path-scoped `[allowlist]` of 16 anchored regexes for synthetic/demo fixtures and files proven to contain deliberately fake values or hash-like fixture keys; the allowlist includes `internal/demo/ops.go` (compiled into the `recon` binary via `cmd/recon/demo.go`, but no secret is present). No disabled rules, no global secret/stopword/commit allowlists, no `.env` entry. `.env` is gitignored and untracked (`git ls-files .env` empty); no real keys, DSNs, or PII are committed.

`.github/workflows/ci.yml` adds a separate `secret-scan` job (existing `lint`, `unit`, `integration`, `future-gates`, and `eval-*.yml` untouched): `ubuntu-latest`, job permissions `contents: read` only, no `pull_request_target`, `actions/checkout@v6` with `fetch-depth: 0`, then `gitleaks/gitleaks-action@v3` with `GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}`, `GITLEAKS_CONFIG: .gitleaks.toml`, `GITLEAKS_ENABLE_COMMENTS: "false"` (avoids PR-comment API writes), and `GITLEAKS_ENABLE_UPLOAD_ARTIFACT: "false"`. No `GITLEAKS_LICENSE` for a personal-account repo; an organization repository needs the `GITLEAKS_LICENSE` secret.

Local verification with pinned gitleaks 8.28.0 (not committed): `gitleaks git --config .gitleaks.toml .` scanned 193 commits (~24.94 MB), `no leaks found`, exit 0; a clean tracked-tree `gitleaks dir` scan (~10.69 MB) also exited 0 with no leaks. The local working tree (including ignored `.env` and `.team/`) reports findings only there, proving those paths are not allowlisted and are absent from CI checkouts. The GitHub-hosted `secret-scan` run is **external post-merge evidence pending**, not observed here. `internal/ci/workflow_contract_test.go` locks the workflow/config shape, permissions, and allowlist scope (31 negative mutations).

## Tests and coverage map

New test files carry `// covers: FIN-60, FIN-61, FIN-62` for M6-07. Existing case-file PAN/memo and golden tests are unchanged and green.

| Area | Tests |
|---|---|
| Helpers | `internal/redact/redact_test.go`, `internal/config/retention_test.go`. |
| Call sites | `internal/telemetry/mask_test.go`, `internal/casefile/redact_last4_test.go`, `internal/casefile/evidence_json_mask_test.go`, `internal/approval/slack/redact_last4_test.go`, `internal/ingest/raw_mask_test.go`, `cmd/recon/trace_mask_test.go`, `eval/report/appendix_mask_test.go`. |
| Retention | `internal/retention/retention_test.go`, `internal/retention/retention_integration_test.go`, `cmd/recon/retention_test.go`, `cmd/recon/retention_integration_test.go`, `internal/db/m6_06_retention_grants_test.go`. |
| Scanner/CI | `tools/panscan/panscan_test.go`, `internal/ci/workflow_contract_test.go`. |

## Residuals

- No scheduler and no deletion/archival: ledger/audit are kept indefinitely; the 7-year values are declarations only.
- Redaction covers only the listed columns and is not general PII detection; JSON redaction replaces every string value (including non-PII structural strings), the accepted simple/safe rule.
- Hashes are provenance, not authentication; replay of redacted `tool_calls` fails closed (`tool_result_mismatch`, Q-118).
- Phoenix historical spans and shipped stdout logs are operator-owned (Q-116); keep capture off or synthetic-only.
- Scanner detects Luhn-valid 13–19 digit runs and whole-group windows in separator-joined digit sequences (13+ digits; contiguous >19-digit groups are boundaries) plus existing secret classes only; it is not full DLP and does not report IBANs.
- IBAN detection (`MaskIBANs`/`MaskText`) matches contiguous upper-case ASCII alphanumeric tokens only; lowercase or space-grouped IBANs are not matched by those helpers. In case-file/Slack `RedactText` their digit run is still removed as `[REDACTED-PAN]` (a country prefix such as `DE[REDACTED-PAN]` can remain), so no digits leak.
- Concatenated PAN+IBAN with no separator can form a 32+ hex span and is preserved verbatim for traceability; numeric JSON account-like values (JSON numbers) are not masked because `MaskJSON` preserves non-string scalars; distinct raw evidence refs that mask to the same marker (for example two PAN refs both becoming `ext:psp_x:[REDACTED-PAN]`) can collapse to duplicate masked `EvidenceItem.ID` values (the raw ref stays the dedup/sort key); `make pan-scan` has no `artifacts` directory on a clean checkout unless an explicit target is passed; directories scan regular files only and do not follow symlinks; the gitleaks allowlist targets synthetic/demo fixtures including the compiled `internal/demo/ops.go` file (no secret present).
- A mid-run failure leaves earlier committed batches audited; re-run completes the rest. The migration Down is covered by a disposable-clone test, not `make verify`.
- GitHub-hosted `secret-scan` evidence and an organization `GITLEAKS_LICENSE` (if applicable) remain external follow-ups (Q-121).
