-- Synthetic database-dump fixture; no real cardholder, case, or ledger data.
INSERT INTO external_records (id, source, source_record_id, raw, raw_hash, occurred_at, value_date, created_at)
VALUES (
  '55555555-5555-4555-8555-555555555555',
  'psp_a',
  'synthetic-rec-0001',
  '{"reference":"synth-ref-0001","memo":"synthetic card 4242 4242 4242 4242","amount_minor":1299}'::jsonb,
  '0123456789abcdef0123456789abcdef',
  '2026-12-22T10:15:30Z',
  '2026-12-22',
  '2026-12-22T10:15:31Z'
);
INSERT INTO ledger_txns (id, seq, kind, value_date, amount_minor, currency, created_at)
VALUES (
  '88888888-8888-4888-8888-888888888888',
  42,
  'payment',
  '2026-12-22',
  1299,
  'USD',
  '2026-12-22T10:16:00Z'
);
