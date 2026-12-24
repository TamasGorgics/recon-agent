// Package retention implements the M6-06 personal-data retention pass
// (FIN-60, FIN-61, FIN-62).
//
// Run executes one retention pass through a caller-supplied pool that must be
// connected as the application role (recon_app). It takes the injected clock
// and validated retention config, acquires a session-scoped advisory lock
// distinct from the audit chain lock to serialize passes, and processes the
// four target tables in a fixed order:
//
//	cases           resolved rows with resolved_at < now - cases_days*24h
//	                escalation_reason TEXT -> [REDACTED]
//	tool_calls      rows with started_at < now - tool_calls_days*24h
//	                args/result JSONB strings -> [REDACTED], error TEXT -> [REDACTED]
//	llm_calls       rows with started_at < now - llm_calls_days*24h
//	                response JSONB strings -> [REDACTED]
//	external_records rows with occurred_at < now - external_records_days*24h
//	                raw JSONB strings -> [REDACTED]
//
// Cutoffs are strict (<): a row exactly at now - TTL is not eligible. JSONB
// redaction recursively replaces every string value with "[REDACTED]" while
// preserving object keys, array length/order, numbers, booleans, and nulls.
// Nullable text is replaced only when non-null and not already "[REDACTED]".
// Rows with no actual change are never updated, so a second run at the same
// clock selects the same eligible rows but updates 0 rows and writes no
// tombstones.
//
// Each table is processed in keyset-paginated batches ordered by
// (age_column, id): SELECT ... FOR UPDATE in the real run (skipped in
// dry-run), redaction computed in Go, updates for changed rows only, and one
// audit.Append tombstone per changed batch, all in one transaction that
// commits (or rolls back on error). Earlier committed batches remain audited
// if a later batch fails. Dry-run selects and counts with the same logic in a
// read-only transaction, rolls back, and writes no updates or tombstones.
//
// Hashes (*_hash), llm_calls.usage, identity/structural columns, trace IDs,
// ledger rows, proposals, approvals, and the audit log are never modified.
// Hashes remain provenance of the pre-redaction payloads.
//
// The returned Report is the schema_version 1 JSON shape from the spec:
// no PII, counts/cutoffs/config hash, and tombstone seq/id references. A busy
// single-flight lock returns ErrLockBusy (the CLI maps it to exit 2).
package retention
