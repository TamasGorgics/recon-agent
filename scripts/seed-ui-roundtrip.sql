-- M5-10 synthetic data for the approval-queue UI round trip. No PII.
--
-- Run as the migration/owner role (DATABASE_URL, e.g. recon) after `make
-- migrate`. The stable UUIDs make the manual transcript reproducible.
--
-- The seed is one-shot: it inserts two pending_approval proposals, and
-- scripts/ui-roundtrip.sh decides both. A second run on the same database
-- correctly fails the pending precondition; reset the demo database before
-- rerunning.
--
-- psql variable:
--   approver_key_id  the API_KEYS entry id mapped to $UI_API_KEY. The UI
--                    resolves the principal through approvers.api_key_id.

\set ON_ERROR_STOP on

BEGIN;

-- One active approver mapped to the configured UI API key. Reusing an existing
-- api_key_id is intentional; the round-trip script reads the row back by id.
INSERT INTO approvers (id, display_name, role, active, api_key_id)
VALUES ('5eed0000-0000-4000-8000-000000000001',
        'UI Roundtrip Approver', 'approver', true, :'approver_key_id')
ON CONFLICT (api_key_id) DO UPDATE
    SET display_name = EXCLUDED.display_name,
        role = 'approver',
        active = true;

-- Two cases, one active proposal each (the M2 one-active-proposal-per-case
-- index permits exactly one pending proposal per case).
INSERT INTO cases (id, priority, value_minor, currency, status, version, attempts, created_at)
VALUES ('5eed0000-0000-4000-8000-0000000000c1', 2, 4200, 'USD',
        'proposal_pending', 0, 0, '2026-12-08T09:00:00Z'),
       ('5eed0000-0000-4000-8000-0000000000c2', 1, 1875, 'USD',
        'proposal_pending', 0, 0, '2026-12-08T09:05:00Z')
ON CONFLICT (id) DO NOTHING;

INSERT INTO agent_runs (id, case_id, model, prompt_version, started_at, ended_at, outcome)
VALUES ('5eed0000-0000-4000-8000-0000000000b1',
        '5eed0000-0000-4000-8000-0000000000c1',
        'synthetic-ui-roundtrip', 'v1',
        '2026-12-08T08:59:00Z', '2026-12-08T09:00:00Z', 'proposal'),
       ('5eed0000-0000-4000-8000-0000000000b2',
        '5eed0000-0000-4000-8000-0000000000c2',
        'synthetic-ui-roundtrip', 'v1',
        '2026-12-08T09:04:00Z', '2026-12-08T09:05:00Z', 'proposal')
ON CONFLICT (id) DO NOTHING;

-- expires_at stays NULL so the fixture cannot age out of the decision path.
INSERT INTO proposals (id, case_id, agent_run_id, type, payload, rationale, evidence,
                       confidence, pattern_claimed, pattern_verified, risk_tier,
                       status, state_hash, idempotency_key, created_at, expires_at)
VALUES ('5eed0000-0000-4000-8000-0000000000d1',
        '5eed0000-0000-4000-8000-0000000000c1',
        '5eed0000-0000-4000-8000-0000000000b1', 'duplicate',
        '{"synthetic":true,"source":"ui-roundtrip"}'::jsonb,
        'Synthetic UI roundtrip: duplicate charge on a demo account',
        '[]'::jsonb, 0.9100, 'rounding', 'rounding', 'T1',
        'pending_approval', 'ui-roundtrip-state-1', 'ui-roundtrip-idem-1',
        '2026-12-08T09:00:00Z', NULL),
       ('5eed0000-0000-4000-8000-0000000000d2',
        '5eed0000-0000-4000-8000-0000000000c2',
        '5eed0000-0000-4000-8000-0000000000b2', 'write_off',
        '{"synthetic":true,"source":"ui-roundtrip"}'::jsonb,
        'Synthetic UI roundtrip: small fee write-off on a demo account',
        '[]'::jsonb, 0.6200, 'other', 'other', 'T2',
        'pending_approval', 'ui-roundtrip-state-2', 'ui-roundtrip-idem-2',
        '2026-12-08T09:05:00Z', NULL)
ON CONFLICT (id) DO NOTHING;

COMMIT;

-- Sanity output for the transcript.
SELECT p.id::text || '|' || p.status || '|' || p.case_id::text AS seeded_proposal
  FROM proposals p
 WHERE p.id IN ('5eed0000-0000-4000-8000-0000000000d1'::uuid,
                '5eed0000-0000-4000-8000-0000000000d2'::uuid)
 ORDER BY p.id;
