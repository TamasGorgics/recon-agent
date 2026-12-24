-- +goose Up
-- M6-06: retention column grants (FIN-60, FIN-61, FIN-62).
--
-- recon_app already has SELECT/INSERT on the trace and ingest tables and
-- table-level UPDATE on cases. Retention rewrites only the personal-data
-- columns in place, so it receives column-scoped UPDATE on those five
-- columns: no table-level UPDATE, no DELETE, and no privileges on hash,
-- usage, identity, ledger, proposal, approval, or audit objects.
GRANT UPDATE (args, result, error) ON tool_calls TO recon_app;
GRANT UPDATE (response) ON llm_calls TO recon_app;
GRANT UPDATE (raw) ON external_records TO recon_app;

-- +goose Down
REVOKE UPDATE (args, result, error) ON tool_calls FROM recon_app;
REVOKE UPDATE (response) ON llm_calls FROM recon_app;
REVOKE UPDATE (raw) ON external_records FROM recon_app;
