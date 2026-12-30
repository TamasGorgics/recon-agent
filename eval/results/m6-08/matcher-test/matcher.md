# Matcher report — split test

| Field | Value |
|---|---|
| Split | test |
| Dataset version | 247bcf9e80dc5638cbb693da7a0a111f986b011144f2abb30f1383e47161ce04 |
| Scenarios | 1062 |
| Scoreable scenarios | 360 |
| Generated at | 2026-12-29T16:04:21Z |

Warnings:

- recall below 1.0: inspect per-pass misses and ADR 0004 residuals

## Headline

| Metric | Value | n |
|---|---|---|
| Precision | 0.9640 | 803/833 |
| Recall | 0.9306 | 751/807 |

## By pass

Recall uses the global required-link denominator, so per-pass recall sums to overall recall.

| Pass | Matches | Correct | Precision | Required hits | Recall |
|---|---|---|---|---|---|
| exact | 762 | 732 | 0.9606 | 732 | 0.9071 |
| fuzzy | 19 | 19 | 1.0000 | 19 | 0.0235 |
| reference_tolerance | 52 | 52 | 1.0000 | 0 | 0.0000 |

## Exclusions

| Reason | Scenarios |
|---|---|
| ambiguous | 30 |
| escalate | 135 |
| no_external_record | 0 |
| no_ledger_txn | 0 |
| not_expected_link | 90 |

Recall below 1.0: inspect per-pass misses and ADR 0004 residuals.
