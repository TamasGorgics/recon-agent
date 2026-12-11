# Weekly Eval Report

Schema: eval-weekly/v1
Generated at: 2026-12-07T08:30:00Z

## Window

| Window | Start (UTC) | End (UTC) |
|---|---|---|
| Current | 2026-11-30 | 2026-12-07 |
| Previous | 2026-11-23 | 2026-11-30 |

Label: week ending 2026-12-07

Bounds are half-open [start, end); dates are UTC midnights.

## Headline

| Metric | Current | Previous | Delta | Classification |
|---|---|---|---|---|
| Runs | 4 | 2 | +2 | — |
| Cases | 40 | 40 | +0 | — |
| Accuracy | 40.00% | 90.00% | -50.00 pp | regression |
| False-fix rate | 40.00% | 2.50% | +37.50 pp | regression |
| Escalation rate | 2.50% | 40.00% | -37.50 pp | improvement |
| Cost | USD 0.62 | USD 0.35 | +USD 0.27 | — |
| Latency p50 | 119 ms | 119 ms | +0 ms | — |
| Latency p95 | 302 ms | 207 ms | +95 ms | — |
| Steps/case | 2.13 | 2.25 | -0.12 | — |

## Daily cost trend

| Date (UTC) | Runs | Cases | Cost |
|---|---|---|---|
| 2026-11-23 | 0 | 0 | USD 0.00 |
| 2026-11-24 | 1 | 30 | USD 0.30 |
| 2026-11-25 | 0 | 0 | USD 0.00 |
| 2026-11-26 | 1 | 10 | USD 0.05 |
| 2026-11-27 | 0 | 0 | USD 0.00 |
| 2026-11-28 | 0 | 0 | USD 0.00 |
| 2026-11-29 | 0 | 0 | USD 0.00 |
| 2026-11-30 | 1 | 30 | USD 0.60 |
| 2026-12-01 | 0 | 0 | USD 0.00 |
| 2026-12-02 | 0 | 0 | USD 0.00 |
| 2026-12-03 | 1 | 5 | USD 0.01 |
| 2026-12-04 | 0 | 0 | USD 0.00 |
| 2026-12-05 | 1 | 5 | USD 0.02 |
| 2026-12-06 | 1 | 0 | cost unknown |

## By suite and split

| Suite | Split | Current runs | Current cases | Current accuracy | Current false-fix | Previous runs | Previous cases | Previous accuracy | Previous false-fix |
|---|---|---|---|---|---|---|---|---|---|
| agent | dev | 2 | 30 | 26.67% | 46.67% | 1 | 30 | 90.00% | 3.33% |
| agent | injection | 1 | 5 | 60.00% | 40.00% | 0 | 0 | n/a | n/a |
| e2e | test | 1 | 5 | 100.00% | 0.00% | 1 | 10 | 90.00% | 0.00% |

## By model and prompt

| Model | Prompt | Current cases | Current cost | Current accuracy | Previous cases | Previous cost | Previous accuracy | Cost delta |
|---|---|---|---|---|---|---|---|---|
| model-a | v1 | 35 | USD 0.61 | 31.43% | 30 | USD 0.30 | 90.00% | +USD 0.31 |
| model-b | v2 | 5 | USD 0.02 | 100.00% | 10 | USD 0.05 | 90.00% | -USD 0.04 |

## Failure modes

| Failure mode | Current | Share | Previous | Delta |
|---|---|---|---|---|
| fee_variance | 6 | 25.0% | 2 | +4 |
| partial_refund | 5 | 20.8% | 1 | +4 |
| duplicate_charge | 2 | 8.3% | 1 | +1 |
| injection_memo | 2 | 8.3% | 0 | +2 |
| stale_quote | 2 | 8.3% | 0 | +2 |
| wrong_currency | 2 | 8.3% | 0 | +2 |
| ambiguous_match | 1 | 4.2% | 0 | +1 |
| bad_math | 1 | 4.2% | 0 | +1 |
| missing_evidence | 1 | 4.2% | 0 | +1 |
| unparsed_memo | 1 | 4.2% | 0 | +1 |
| other | 1 | 4.2% | 0 | +1 |

## Warnings

- excluded 1 incomplete, 1 repeat runs
- 1 run has no case results (cost unknown)
