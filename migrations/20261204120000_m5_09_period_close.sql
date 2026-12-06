-- +goose Up
-- M5-09: period close and reopen (FIN-56, FIN-57).
--
-- Close and reopen update only the period lifecycle columns. recon_app
-- already has SELECT on periods (M1-04); this adds the narrow column-level
-- UPDATE it needs so ledger immutability and every other period column remain
-- untouched by the application role. The ledger trigger still owns the
-- "no posting into a closed period" invariant.
GRANT UPDATE (status, closed_at, closed_by) ON periods TO recon_app;

-- Period history is read from audit_log by entity. The existing audit indexes
-- cover chain verification; this one keeps the period report's history query
-- (entity_type, entity_id ordered by seq) bounded.
CREATE INDEX audit_log_entity_seq_idx
    ON audit_log (entity_type, entity_id, seq);

-- +goose Down
REVOKE UPDATE (status, closed_at, closed_by) ON periods FROM recon_app;
DROP INDEX IF EXISTS audit_log_entity_seq_idx;
