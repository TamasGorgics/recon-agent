# PAN scanner fixtures (synthetic only)

Everything in this directory is synthetic test data for `tools/panscan`.
None of it is real cardholder, customer, case, ledger, or credential data, and
it must never be replaced with production data.

The seeded fixtures contain the synthetic Luhn-valid test PAN
`4242 4242 4242 4242` (masked last four `4242`) and `seeded.log` also contains
fake secret-looking values: an `oc_sk_`-style API key, an `Authorization:
Bearer` token, and an `x-opencode-session` `ses_` session id. All of these are
deliberately invalid synthetic tokens.

| File | Shape | Expected scanner result |
| --- | --- | --- |
| `seeded.log` | application log with synthetic PAN and fake secrets | findings (PAN `****4242`, secrets `[REDACTED]`) |
| `seeded_trace.json` | `recon trace --json`-shaped trace containing the synthetic PAN | one finding (`****4242`) |
| `seeded_report.html` | case-file-report-shaped HTML containing the synthetic PAN | one finding (`****4242`) |
| `seeded_dump.sql` | database-dump-shaped SQL with the synthetic PAN in an `external_records.raw`-like JSON value | one finding (`****4242`) |
| `clean.log` | non-Luhn 16-digit runs, UUID, 32-hex hash, timestamp, minor-unit amount, account code, already-masked `****4242` | no findings |

The scanner must only ever report masked values (`****4242`, `[REDACTED]`) and
must never print the full synthetic PAN or fake secrets.
