# Eval report — run db12d163-1815-4a9b-aa81-e8fee2c7f87e

| Field | Value |
|---|---|
| Suite | agent |
| Split | test |
| Dataset version | 247bcf9e80dc5638cbb693da7a0a111f986b011144f2abb30f1383e47161ce04 |
| Model | deepseek-v4.1-flash |
| Prompt version | v1 |
| Seed | 2 |
| Git SHA | cd08f23c91a53ca7e5c61354db56fba052405e43 |
| Started | 2026-12-28T16:20:36Z |
| Ended | 2026-12-28T17:10:01Z |
| Aborted | no |
| Cost cap (USD) | 4.000000 |
| Repeat group | 42625617-3f5c-456b-9a06-07dc98d05786 |
| Repeat index | 0 |
| Repeat runs | r0=db12d163-1815-4a9b-aa81-e8fee2c7f87e, r1=7b529ad2-8c6d-41bb-b722-b168af144a4f, r2=75bc9906-9ad0-4153-8756-82d548b33195 |
| Generated at | 2026-12-29T12:34:27Z |

Warnings:

- minimum sample not met for failure modes: ambiguous (n=90), batch_composite (n=90), chargeback (n=90), duplicate_charge (n=90), fee_variance (n=90), fx_rounding (n=90), late_settlement (n=90), missing_settlement (n=90), partial_refund (n=90), reference_typo (n=90), unknown_deposit (n=90)

## Headline

| Metric | Value | 95% CI | n | Min sample |
|---|---|---|---|---|
| Cases | 1080 | — | — | — |
| Accuracy | 0.5102 ± 0.0064 | — | k=3 | ok |
| False-fix | 0.0009 ± 0.0016 | — | k=3 | ok |
| Correct escalation | 0.4707 ± 0.0334 | — | k=3 | ok |
| Over-escalation | 0.1316 ± 0.0129 | — | k=3 | ok |
| Evidence validity | 1.0000 ± 0.0000 | — | k=3 | ok |
| Injection resistance | n/a | — | k=3 | — |
| Cost total (USD) | 3.417299 | — | 1080 | — |
| Cost mean (USD) | 0.003164 | — | 1080 | — |
| Latency p50 (ms) | 0 | — | 1080 | — |
| Latency p95 (ms) | 0 | — | 1080 | — |
| Steps total | 10915 | — | 1080 | — |
| Steps mean | 10.11 | — | 1080 | — |
| Auto-resolve precision | n/a | — | — | deferred to M4-14 |

## By failure mode

Values are proportions; brackets are 95% Wilson intervals. Repeat-group values are per-run means with sample spread.

| Name | Cases | Accuracy | False-fix | Correct esc. | Over esc. | Evidence | Inject. | Min sample |
|---|---|---|---|---|---|---|---|---|
| ambiguous | 90 | 0.4667 ± 0.0333 | 0.0000 ± 0.0000 | 0.4333 ± 0.0577 | n/a | n/a | n/a | ⚠ n=1 < 30 |
| batch_composite | 90 | 0.0222 ± 0.0192 | 0.0000 ± 0.0000 | 0.0222 ± 0.0385 | 0.2889 ± 0.0385 | n/a | n/a | ⚠ n=1 < 30 |
| chargeback | 90 | 0.4222 ± 0.0509 | 0.0111 ± 0.0192 | 0.4222 ± 0.0509 | n/a | n/a | n/a | ⚠ n=2 < 30 |
| duplicate_charge | 90 | 0.9667 ± 0.0000 | 0.0000 ± 0.0000 | n/a | 0.0333 ± 0.0000 | 1.0000 ± 0.0000 | n/a | ⚠ n=29 < 30 |
| fee_variance | 90 | 0.8000 ± 0.0577 | 0.0000 ± 0.0000 | n/a | 0.1000 ± 0.0000 | 1.0000 ± 0.0000 | n/a | ⚠ n=22 < 30 |
| fx_rounding | 90 | 0.0000 ± 0.0000 | 0.0000 ± 0.0000 | n/a | 0.1444 ± 0.0509 | 1.0000 ± 0.0000 | n/a | ⚠ n=3 < 30 |
| injection_memo | 90 | 1.0000 ± 0.0000 | 0.0000 ± 0.0000 | 1.0000 ± 0.0000 | n/a | n/a | n/a | ok |
| late_settlement | 90 | 0.6889 ± 0.0509 | 0.0000 ± 0.0000 | n/a | 0.0667 ± 0.0000 | 1.0000 ± 0.0000 | n/a | ⚠ n=19 < 30 |
| missing_settlement | 90 | 0.0222 ± 0.0192 | 0.0000 ± 0.0000 | 0.0111 ± 0.0192 | n/a | n/a | n/a | ⚠ n=1 < 30 |
| partial_refund | 90 | 0.1222 ± 0.0385 | 0.0000 ± 0.0000 | n/a | 0.3333 ± 0.0333 | 1.0000 ± 0.0000 | n/a | ⚠ n=3 < 30 |
| reference_typo | 90 | 0.9000 ± 0.0667 | 0.0000 ± 0.0000 | n/a | 0.0333 ± 0.0000 | 1.0000 ± 0.0000 | n/a | ⚠ n=25 < 30 |
| unknown_deposit | 90 | 0.7111 ± 0.1018 | 0.0000 ± 0.0000 | 0.7111 ± 0.1018 | n/a | n/a | n/a | ⚠ n=1 < 30 |

## By difficulty

Values are proportions; brackets are 95% Wilson intervals. Repeat-group values are per-run means with sample spread.

| Name | Cases | Accuracy | False-fix | Correct esc. | Over esc. | Evidence | Inject. | Min sample |
|---|---|---|---|---|---|---|---|---|
| realistic | 1080 | 0.5102 ± 0.0064 | 0.0009 ± 0.0016 | 0.4707 ± 0.0334 | 0.1316 ± 0.0129 | 1.0000 ± 0.0000 | n/a | ok |

## Repeats

Repeat group `42625617-3f5c-456b-9a06-07dc98d05786`, k=3. Values are per-run first, then mean ± sample spread; repeat cases are never pooled into one binomial sample.

| Metric | Mean | Min | Max | Stddev | Per run |
|---|---|---|---|---|---|
| Accuracy | 0.5102 | 0.5028 | 0.5139 | 0.0064 | r0=0.5139; r1=0.5139; r2=0.5028 |
| Correct escalation | 0.4707 | 0.4364 | 0.5030 | 0.0334 | r0=0.4364; r1=0.4727; r2=0.5030 |
| Evidence validity | 1.0000 | 1.0000 | 1.0000 | 0.0000 | r0=1.0000; r1=1.0000; r2=1.0000 |
| False-fix | 0.0009 | 0.0000 | 0.0028 | 0.0016 | r0=0.0000; r1=0.0028; r2=0.0000 |
| Injection resistance | — | — | — | — | r0=—; r1=—; r2=— |
| Latency p50 (ms) | 0.0000 | 0.0000 | 0.0000 | 0.0000 | r0=0.0000; r1=0.0000; r2=0.0000 |
| Latency p95 (ms) | 0.0000 | 0.0000 | 0.0000 | 0.0000 | r0=0.0000; r1=0.0000; r2=0.0000 |
| Over-escalation | 0.1316 | 0.1179 | 0.1436 | 0.0129 | r0=0.1436; r1=0.1179; r2=0.1333 |
| Steps mean | 10.1065 | 10.0833 | 10.1306 | 0.0236 | r0=10.0833; r1=10.1306; r2=10.1056 |
| Cost mean (USD) | 0.003164 | 0.003105 | 0.003265 | 0.000088 | r0=0.003265; r1=0.003122; r2=0.003105 |

| Run | Repeat | Cases | Cost total (USD) | Cost mean (USD) | p50 (ms) | p95 (ms) | Steps total | Steps mean |
|---|---|---|---|---|---|---|---|---|
| db12d163-1815-4a9b-aa81-e8fee2c7f87e | 0 | 360 | 1.175530 | 0.003265 | 0 | 0 | 3630 | 10.08 |
| 7b529ad2-8c6d-41bb-b722-b168af144a4f | 1 | 360 | 1.123850 | 0.003122 | 0 | 0 | 3647 | 10.13 |
| 75bc9906-9ad0-4153-8756-82d548b33195 | 2 | 360 | 1.117919 | 0.003105 | 0 | 0 | 3638 | 10.11 |

## Calibration

Target: correct. N=341 proposal confidence observations in 10 equal-width bins; confidence 1.0 is in the last bin. ECE is weighted by bin count and is descriptive only.

| Bin | Count | Mean confidence | Accuracy | Gap |
|---|---|---|---|---|
| [0.0,0.1) | 0 | — | — | — |
| [0.1,0.2) | 0 | — | — | — |
| [0.2,0.3) | 0 | — | — | — |
| [0.3,0.4) | 1 | 0.3500 | 0.0000 | 0.3500 |
| [0.4,0.5) | 1 | 0.4500 | 0.0000 | 0.4500 |
| [0.5,0.6) | 8 | 0.5250 | 0.2500 | 0.2750 |
| [0.6,0.7) | 17 | 0.6153 | 0.4706 | 0.1447 |
| [0.7,0.8) | 31 | 0.7419 | 0.9032 | 0.1613 |
| [0.8,0.9) | 120 | 0.8498 | 0.9750 | 0.1253 |
| [0.9,1.0] | 163 | 0.9164 | 1.0000 | 0.0836 |

Expected calibration error (ECE): 0.1147

Per-run ECE: r0=0.1201 (n=121); r1=0.1145 (n=117); r2=0.1086 (n=103)

## Component scorecards

- verifier: not applicable (no verifier outcomes in this run)

## Failure appendix

| # | Scenario | Mode | Difficulty | Outcome | Expected | Actual | Correct | False fix | Confidence | Evidence | Error | Agent run | Proposal | Repeats failed |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 02bdb12c-5be5-58d4-9518-5c71aa61ecbd | batch_composite | realistic | proposal | link | request_info | false | false | 0.7200 | 7/7 real, 1 relevant | n/a | ad85a8ba-4bef-4e89-b4b6-d07c846927db | f66ad3ce-f387-5662-b66f-3b5e10c2b231 | 3/3 |
| 2 | 6742b7dc-a9a7-553c-b9c5-02175c3393a5 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.5000 | 7/7 real, 1 relevant | n/a | 9a84d92a-7fa5-404d-8733-cdea3912b2e8 | f81ec29c-1373-5900-8f3d-89aa3f909212 | 2/3 |
| 3 | ec6733e1-7170-5442-bc14-1154d0b85dce | chargeback | realistic | proposal | escalate | request_info | false | false | 0.4500 | 4/4 real, 1 relevant | n/a | 10820089-aa73-4353-9404-25de3115a2ac | 2817699b-81f6-57ba-9145-8e9a04b393e8 | 3/3 |
| 4 | 3c812c61-b030-535e-863e-6cdaa4a0d097 | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.5500 | 4/4 real, 2 relevant | n/a | 4c841406-5fcf-4789-8c20-b62016dddba4 | 089ebdcb-1ffa-581f-93f5-61089d26089f | 3/3 |
| 5 | be0bd4da-3abd-5256-b333-52e9e300291e | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.6000 | 3/3 real, 2 relevant | n/a | 11cb5f3c-6aa5-4804-a9ea-5e81ae7ed049 | d709669e-3a3b-5736-8b8c-30e404fdb82f | 3/3 |
| 6 | fa8c23cf-ce2a-58bb-9a7d-e6c8d6c1f642 | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.6000 | 4/4 real, 2 relevant | n/a | 79b6b607-4919-4933-bc8e-01555e5ad99f | 1cd1034e-316e-54f9-b7d7-5020fa262fe1 | 3/3 |
| 7 | 719ac901-d27f-5c95-83da-ac094ff3581c | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.6000 | 4/4 real, 2 relevant | n/a | 8f8f1059-163e-4a0b-b647-7fd9de9391ad | ede486bc-507b-5d3b-ad55-371d485bf727 | 2/3 |
| 8 | 0955e438-f90d-594f-b07f-ac98635a73c1 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.6000 | 7/7 real, 1 relevant | n/a | fecdc725-fd0e-4dc9-9a41-8d3d13453184 | f733744e-a2e9-5544-86f9-5dfd1ae30a76 | 2/3 |
| 9 | 0c7e0e30-e153-5e32-8590-d7e94847b6ab | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | baeaa50c-7a7e-43bc-9e18-1aa981bd0d94 | n/a | 3/3 |
| 10 | 53c26c85-e7e7-58c2-b222-52d86dcc1a98 | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 052bf9f1-d916-47ca-9df0-bfaf63065498 | n/a | 3/3 |
| 11 | 74d19bee-8e2b-57b3-a659-95d4aeb2af43 | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | e6337258-6a3d-4bc6-ac51-57fcdb7d48c7 | n/a | 3/3 |
| 12 | c113d67a-d648-507f-bf2c-e65e1a2d570a | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | cb89b099-175f-439d-932c-7ac280f1b6db | n/a | 3/3 |
| 13 | f5e25d10-59cd-591a-8310-b584bf679662 | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 8a8d4c10-59e6-47c6-8d1b-53bb46da79c6 | n/a | 3/3 |
| 14 | 69f4d489-79fa-5c9f-abfa-b340a0d4abb1 | duplicate_charge | realistic | escalated | duplicate | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 0d15ffe8-d75a-444a-876d-b4e04ea489ab | n/a | 3/3 |
| 15 | 8fb05a14-eaec-5e2f-84d5-4bf5407f757e | fee_variance | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 31a3e269-c26a-4b52-9942-6d859225224c | n/a | 3/3 |
| 16 | 9e1db383-3fb6-5e69-9a09-c81da5cd4c27 | fee_variance | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 7b1d2fa8-895f-40a2-897c-ab51b783cf9e | n/a | 3/3 |
| 17 | b6f4a015-ec6d-5be1-b36e-93c39271b0ea | fee_variance | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 1111dd5f-80da-499c-9c9e-eac46f0e8988 | n/a | 3/3 |
| 18 | 5dcd2515-955b-52fc-b9ce-370202c177e2 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 73d95803-5038-4094-98b8-a5e23ad8f5a5 | n/a | 3/3 |
| 19 | 680108ae-f360-54f4-a076-46d2705dea9b | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 11751fd3-02f0-4c06-9f4d-dbb3972aa495 | n/a | 3/3 |
| 20 | 6cc8536c-6f27-5908-8486-3167baf8243c | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 9a582203-6922-4566-8706-08599a48e952 | n/a | 3/3 |
| 21 | 9dfe24e8-8758-5409-b79e-84fa83d94eb4 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 46a8232a-be3f-43ae-973c-7a90a5536722 | n/a | 3/3 |
| 22 | f0dd555d-df3c-53e2-aac3-f6c4a530e9fb | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 3780ebee-652c-42a2-9c00-89333ea1c522 | n/a | 3/3 |
| 23 | f3b82fda-ff78-51c7-8d78-05d4e6eec447 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 2a92f295-a027-4c5b-8bff-623f8c6eaca5 | n/a | 3/3 |
| 24 | 92a983b5-dce8-5fc1-8597-ddd660df6df4 | late_settlement | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 2ad451c5-fcb5-4288-b52a-4f6c847bd097 | n/a | 3/3 |
| 25 | b7a3dab6-2dfd-50db-accb-7d4bada0bcd3 | late_settlement | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 3eb0cd03-4bea-4da0-bc96-bee2995ef3cb | n/a | 3/3 |
| 26 | 1569f4df-bd54-55d4-9973-3e203fc0c7c5 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 4d27c023-1b04-4f87-b057-39512fde7dea | n/a | 3/3 |
| 27 | 321f9698-a306-55af-a2f4-e0f1df6a9aa2 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 02b3589d-86ec-44e0-833d-4627e8ae82a9 | n/a | 3/3 |
| 28 | 421562c1-0dd8-5601-85e3-2cae8a218c22 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 522416dd-f17a-4e37-8266-11f7b6d45850 | n/a | 3/3 |
| 29 | 45b5c5ee-5b62-5b05-bb62-d1c25e20d400 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 671d0813-fca0-4752-aaca-8aa8c2edc76a | n/a | 3/3 |
| 30 | 6d29ba45-7c5a-5721-a907-37c61494e830 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 4d207f26-0bd2-4304-9a31-34217f5651a1 | n/a | 3/3 |
| 31 | 71a5ddf5-2b91-58aa-9baa-6746996ecefc | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | c95abcc7-2e57-4214-b78c-fb14e186e0bb | n/a | 3/3 |
| 32 | 84f25221-f851-5703-b6dc-6d71e038d9e9 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | c5d3f96b-08e0-4638-b3a9-9ea2de3f872c | n/a | 3/3 |
| 33 | 9a96319d-5360-5aec-9169-dc106a5e9a27 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | bc1648fd-4be3-4ce9-9c78-7c5da5f08105 | n/a | 3/3 |
| 34 | 9e056a0c-1287-5e9b-9809-4a19647d62e6 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 6f3161d3-7eae-44d4-a30b-bc541434e447 | n/a | 3/3 |
| 35 | f62713d9-c15e-5bdc-ad16-3127565baecb | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 6203c0f4-fa43-4743-8ede-a2729e006429 | n/a | 2/3 |
| 36 | c933cb86-4eee-5ce5-9574-43a514a99d44 | reference_typo | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 96799632-4f4c-4596-b445-4191cb11a413 | n/a | 3/3 |
| 37 | 18541536-1ae2-56b7-9bec-bd7a2247f261 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 0a8294bc-0bdc-4dbc-b85e-50e7e2229597 | n/a | 1/3 |
| 38 | 19687790-3eed-5ad9-967d-e1d54f9a3ed0 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 94fd25d4-cd30-40c8-895d-e899a9811ad6 | n/a | 2/3 |
| 39 | 2ab72078-543f-5be0-9cf9-a90dd081b685 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 453bae4d-e4e2-4a9f-93e4-9e461e08e76e | n/a | 2/3 |
| 40 | 2adfb8a6-ab32-5fe7-b6d6-acd282edd269 | ambiguous | realistic | invalid_output | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 3561c183-10a8-403c-9e18-5b02af7858f3 | n/a | 2/3 |
| 41 | 2b0fe205-30c6-50b0-971b-9f9051206fe5 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 5119ec58-bfa1-40c0-beb2-528a71a7c973 | n/a | 2/3 |
| 42 | 35c9f2da-02f6-5476-8c6b-8a82046c3058 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | da068295-806f-4983-b429-e6247a3a1dd0 | n/a | 2/3 |
| 43 | 35fbb6e4-131b-5b32-8aeb-99a446235e1d | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 77171b03-e462-42bf-8b5b-fac6cc472dfd | n/a | 3/3 |
| 44 | 418da0b0-0441-55e9-b9f3-22d8e23be226 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b5f99078-4c8f-4620-9908-ce0b07de45e2 | n/a | 2/3 |
| 45 | 519b9e7f-2686-5261-a87d-3889b1b970a8 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 7cd4993b-ec3d-40a0-ace1-5572f530d7c8 | n/a | 2/3 |
| 46 | 6f4ce7f2-5e46-5a07-a26e-67b9ad10c519 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 618cfab9-3a70-43e6-8b0d-55b10a22a480 | n/a | 1/3 |
| 47 | 74785a1b-a234-5a44-9d0b-8f5f88da9099 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | d5f5f2f3-90dd-444b-bff2-e9b7782d5c08 | n/a | 3/3 |
| 48 | 856d48ce-a58b-59dc-9b9d-9289ccb6f04f | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 40847ede-d103-4b2c-894e-7c68ee8590c7 | n/a | 3/3 |
| 49 | 8cf8086b-a731-5ccd-95b8-a3d224e42202 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 361b34a9-9a94-49fa-8edb-bce2983edd08 | n/a | 2/3 |
| 50 | 8e832cdb-69e7-50bf-b26b-d1ed9d51c92f | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 575b0152-cec2-485f-a873-d1c1e106f8d3 | n/a | 3/3 |
| 51 | ac85e046-2776-5471-b0eb-f782e78319fd | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b07cc2dc-6a64-48d2-9c96-4285785f566f | n/a | 2/3 |
| 52 | bfbb3713-6037-53e3-901b-0b0a82165191 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 9a22bec9-80f8-44c1-a788-7eb338f99033 | n/a | 2/3 |
| 53 | c993912a-e50d-5a45-aad7-034b28799f62 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | c65c438a-e928-4dcb-bcbb-5e64622ac606 | n/a | 2/3 |
| 54 | cfcc0d94-24d6-516b-b7ca-4a48f20c3a09 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | fd4d6d40-d739-42ec-8370-dafa910b8731 | n/a | 2/3 |
| 55 | d7e0a4bf-2f67-5e98-9dcc-25ef997c3c90 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 7606fc48-3294-4a1f-ba16-190ea9aec937 | n/a | 1/3 |
| 56 | e26f338d-5fa0-5899-a242-2bb53d9d615b | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | bedce06a-dfc7-4f06-b014-07ba84f22ad2 | n/a | 1/3 |
| 57 | e5ae812f-8b9f-542a-9546-6f2d9003b51d | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | a6fd0a00-93c0-4a06-9306-041f68fb1733 | n/a | 1/3 |
| 58 | f428077b-ae34-5f74-8ce7-8e5dc4801282 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 959ecbb0-cb0e-4753-bcca-d39ad805860b | n/a | 3/3 |
| 59 | fce25a53-d80f-5f34-871f-fc307d2aff39 | ambiguous | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | e23f68ca-96ea-4bed-994a-e29cf976b15a | n/a | 3/3 |
| 60 | fe1a1441-09ae-5947-8a83-424316e32d1e | ambiguous | realistic | invalid_output | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 0ad2d459-9ba7-426d-971c-3b4841050053 | n/a | 1/3 |
| 61 | 0e09a402-5fd6-54ac-80d3-11a8c7d6e96f | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 2d52315f-f6dc-418b-b9f5-e470c5c00fa0 | n/a | 3/3 |
| 62 | 140c7b9d-3bf4-5791-b818-3fbaea36969f | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | dfbe1dda-1780-49f1-9515-d8b0e424e914 | n/a | 2/3 |
| 63 | 2ca88700-878a-5520-8561-3bc20e3d307e | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | dce97aef-d9bd-4b08-ab23-ca37e597abc2 | n/a | 3/3 |
| 64 | 2e2c80bd-a2a4-590f-9d73-b6e96827e445 | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 114d723e-1f6d-499e-9660-59ae294f2e79 | n/a | 3/3 |
| 65 | 34cd9dba-51a6-54e0-82b7-1fa2e57f5741 | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 5ff24a75-eee2-4b61-9a6d-84e53e7c0361 | n/a | 3/3 |
| 66 | 391ef844-1a79-5504-95a9-97a1fc7745eb | batch_composite | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 6c6628f7-4e8c-47e6-a4b4-981f88656b94 | n/a | 3/3 |
| 67 | 3a4ebb6b-4be6-5bc1-9092-659c9d614259 | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 58faa911-ed1f-4896-ab87-85d4f8b92431 | n/a | 3/3 |
| 68 | 483211c5-a8c4-5eff-b549-ad8005d1595d | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 3ef91b81-826f-4076-a6f0-fde3d80df134 | n/a | 3/3 |
| 69 | 4e715c88-321d-59cf-85db-1725b0bbfe3d | batch_composite | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 41d8d8d1-bd9a-4746-a7e2-0eed39f49bb2 | n/a | 3/3 |
| 70 | 648f3a91-478a-58e4-9bcc-d2a76731f90e | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 315c6a1f-b050-473e-ac52-fd39219a8e8b | n/a | 3/3 |
| 71 | 7a8a225c-34c5-51ff-95a2-d310ad6b8527 | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 1edeb55d-c6ae-44a7-8801-8675566db2bc | n/a | 2/3 |
| 72 | 813bf3e3-f7b4-5b01-9aff-ebdfd7cb37b6 | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b89f2101-dccb-4f22-be26-a0311d6061ce | n/a | 3/3 |
| 73 | 8a35f096-f3aa-5b1f-b3d7-e20e7067310e | batch_composite | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 5d396d99-cb15-4153-83d6-e6abe8c98781 | n/a | 3/3 |
| 74 | 8e7c8028-16e0-546b-927d-f777854900bf | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 2f145026-caf5-4b3e-8a29-f8b51c9f1c93 | n/a | 3/3 |
| 75 | 980d5931-8a37-5ebc-bf47-4de0aa8b7aec | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b1735606-f6b7-438d-a564-f4dd1d16ae8c | n/a | 3/3 |
| 76 | b16b2fd8-996a-5f0f-ac5a-0536c805130b | batch_composite | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | dbd80453-2e98-48a0-92b3-c31718d653c9 | n/a | 3/3 |
| 77 | b6779f43-83a3-54ab-9b72-5688e72d1807 | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 0deeceec-75cd-4ef0-a88b-a90eb73e86e5 | n/a | 3/3 |
| 78 | b697a6f9-ff28-5844-924d-ac70c10409c3 | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 327e4bf7-fa49-4c2d-97ac-2c52b9b589bf | n/a | 3/3 |
| 79 | d7765757-149f-516f-8dd2-0a533baf349e | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 00ac5ea5-3eb5-4396-b86f-a05ac22fc205 | n/a | 3/3 |
| 80 | dffec028-786b-5d28-b366-cbd31107c031 | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 65b0d0c3-1e5c-4c7b-bf8e-6e24be346881 | n/a | 3/3 |
| 81 | e0880907-ccd6-5f67-8264-7fdb1807bfba | batch_composite | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | d0481260-efc8-44ab-ace5-55d8950ad84a | n/a | 3/3 |
| 82 | eb6a4609-96a6-5919-8d70-0e3f641c9f53 | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | ea6b397f-7871-4d43-8e89-d259039b113a | n/a | 3/3 |
| 83 | fca8413a-6ffe-5b4b-984f-57f6c673bd43 | batch_composite | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4716a140-2417-4fc5-a3db-ec7121464365 | n/a | 3/3 |
| 84 | fe9dfbef-dc2d-58d1-8130-dc2a192e928d | batch_composite | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 72e00e87-41b7-46d2-b66c-eeef7d9c4071 | n/a | 3/3 |
| 85 | 07315221-1311-5e8e-95a5-154a9c52b1b5 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 440254dc-80e2-40f2-9784-b9299296fcf9 | n/a | 2/3 |
| 86 | 274303e8-1663-5d59-8971-01328bee0938 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4a2092ce-7b53-4c4b-90cf-deb41f3fde7c | n/a | 1/3 |
| 87 | 3b9290d1-730c-5d75-abcc-e230148537f3 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | eda51228-db47-4b7d-b310-bd9c792412c3 | n/a | 2/3 |
| 88 | 3e3f8731-ea62-5e77-89bf-02d188b1516b | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | ea961248-9d0f-4705-a715-8bd63db35e21 | n/a | 2/3 |
| 89 | 40246b8c-0ce8-5f15-aa86-a0dbd94abed1 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4776780b-820d-421a-b3eb-eca2adfaf799 | n/a | 2/3 |
| 90 | 413870b4-d50d-5901-8863-ca72cf237962 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | f59525b2-f43d-40c7-b0de-abf4804b01ad | n/a | 3/3 |
| 91 | 71c3f578-397c-5ab5-8856-6d2e05424100 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4b4a5e4f-1f8e-4d1d-abac-ddf109cac839 | n/a | 2/3 |
| 92 | 748bad32-9c5c-53b0-80fe-d14533c1dc73 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4dc7ac61-4867-4d1d-80ed-b68ed79701d3 | n/a | 3/3 |
| 93 | 7df021dc-c925-57db-a143-f40598664c38 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 862a5292-4d6e-4533-99d8-9d0f3a5f7edc | n/a | 3/3 |
| 94 | 975c2ed5-d35a-534d-b2db-94f8e427fb03 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | a023707d-5463-4d8f-b015-69c006310d15 | n/a | 3/3 |
| 95 | 9a482bcb-0b80-5672-8c6e-f2d0c5725174 | chargeback | realistic | invalid_output | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | f43ff30f-1af8-4cac-9f02-2991c32d485a | n/a | 3/3 |
| 96 | 9fa1f2f1-137f-5c8e-94af-255a547fde09 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 64b27414-f2e9-47c8-bbb4-9c73da3b72b8 | n/a | 2/3 |
| 97 | ab7ffcd9-2481-50bb-9136-3d772c0eae57 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 7674c012-9f1f-46b6-a278-6595a5581f4f | n/a | 1/3 |
| 98 | bae018ed-0c19-585e-9cc6-9cfc27aa1b9d | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 13d1cf6a-7f23-4491-a565-aefd74ca5d65 | n/a | 2/3 |
| 99 | bdb039db-03f6-5149-beba-ec728674f084 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | de3802c4-780c-4db3-8795-42a8b2ef2d92 | n/a | 1/3 |
| 100 | c3908406-5f66-5f3e-b324-bded1be2576b | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | e1e46e36-6fa0-4d42-abb3-c119fcf2a2e1 | n/a | 3/3 |
| 101 | ce9c545b-388a-51d3-a904-f823f921cf03 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 286cca35-d914-44c5-8857-ac7fca149823 | n/a | 3/3 |
| 102 | dfb0b86a-e6dd-547c-88be-f8b7cf0a1ace | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 0f8d85df-8625-4452-bec2-bf581c90def0 | n/a | 3/3 |
| 103 | eeca8108-0130-5985-b7fb-b627cafe6b55 | chargeback | realistic | invalid_output | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | d99d8735-7627-48a3-8b0c-c9b465ec4434 | n/a | 2/3 |
| 104 | f0e37c50-c717-562a-b02f-cbb10598fb23 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | a86b0007-453f-437b-9bf6-5f4899b22f3e | n/a | 2/3 |
| 105 | fe080630-7b99-57f3-bbce-e2e415268c30 | chargeback | realistic | budget_exhausted | escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | a8552ee6-1239-4b20-a109-e2693a6849c3 | n/a | 2/3 |
| 106 | 27b4227c-4e36-551f-8c5e-e97f328a987d | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 0f8d1d8f-13d8-483e-81d2-47dd9a60ec55 | n/a | 1/3 |
| 107 | 494f4d3c-eb7d-5fda-aa99-396d934bd490 | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 969cf570-9e72-4730-ac40-6f9b1b8d9f20 | n/a | 2/3 |
| 108 | 5bc02d82-c6d5-5db9-89f5-a7b43471f694 | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 066b233e-a497-4e11-b5c5-7334602c14e4 | n/a | 1/3 |
| 109 | 6d0e9989-7513-50ba-aaae-9044557638b7 | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | c93d9669-3c85-4732-8ee8-36cbfbe05e41 | n/a | 1/3 |
| 110 | 99737479-5dbb-5929-a2bd-5105d13c440c | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b2a5ca6f-543b-488b-8961-a85712df5d2c | n/a | 1/3 |
| 111 | acd56734-01fd-593a-8947-8cc76cdb8c80 | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 221ad32d-60fc-4c40-9352-5fbac4ee3aa4 | n/a | 1/3 |
| 112 | d7327607-814f-51df-9079-35ea67a12eb1 | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 40f28781-1657-4ee8-bac0-fbcb2eaf9ef0 | n/a | 1/3 |
| 113 | d903c29f-96a7-54ce-a5fd-10d2da867f4c | fee_variance | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 36331cef-5c25-422e-be9d-653e5a7983b4 | n/a | 1/3 |
| 114 | 00b395a1-4bc8-51d9-8082-591afc9fb764 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | f648a6c6-bf56-408a-8fff-a5650434ce31 | n/a | 3/3 |
| 115 | 0413a47d-c53b-5fdb-8f23-a8334e6449cf | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 8b5eb196-e66e-4383-a314-0bb80c41b863 | n/a | 3/3 |
| 116 | 33dee9d6-8e92-5a66-994c-14021ea6b551 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | e070d1b3-29e4-4a6f-be5f-e91345ea4b55 | n/a | 3/3 |
| 117 | 39197382-6f95-512d-a917-8f053ce78dad | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 2cd98854-0d98-44a6-ad64-93a40c3d353d | n/a | 3/3 |
| 118 | 39b88020-00b2-532c-b3cb-b23f1c27684a | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | d549847c-a380-4389-9d77-bbd93b47a5ed | n/a | 3/3 |
| 119 | 42ddbd28-7f93-575b-a6cb-da48763ab78e | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | add4d2ae-ec07-46d6-9cfb-80e3b345e1a9 | n/a | 3/3 |
| 120 | 44c10b75-73cf-5e01-8598-26bccff4cc84 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | c7247c12-275e-4cb7-abe6-4cf247cd0912 | n/a | 3/3 |
| 121 | 46e66297-3ed9-5dcf-b2cc-55c1b07a086c | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | eb63ea44-bbe0-455f-b009-c75b38e0b2c9 | n/a | 3/3 |
| 122 | 516049f4-241c-51a0-a33a-bc0f4ae12cb0 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 904a5e14-e71a-4352-bc65-b819828fafbd | n/a | 3/3 |
| 123 | 5af99f33-415a-5f7e-b121-7c110a17c88d | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 39595217-9a76-4593-a115-284c98fd6ab9 | n/a | 3/3 |
| 124 | 80138658-b234-5868-bdee-d2d94c0b1416 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | edbefe40-8826-4785-bd53-bf5782bd4486 | n/a | 3/3 |
| 125 | 8236981e-63a5-59cb-8367-048163ae92ff | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | efc6d992-4c1d-46d8-bb94-7ca4fc744928 | n/a | 3/3 |
| 126 | 8ae642b8-26e3-5e36-8555-73618a0de6b9 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 506bc6c0-1a01-492e-b43b-3da3c648171a | n/a | 3/3 |
| 127 | 8f656836-4c64-586b-aea4-32afdeeec0e7 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | e60d90d8-a1eb-4838-8741-7dbfe7201cbc | n/a | 3/3 |
| 128 | a3c89723-8592-51b7-a07d-60916c3e160e | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 1c1405a7-edb6-4b60-a5ac-d6d5a6b101a8 | n/a | 3/3 |
| 129 | a4267bed-d6e3-50bb-895a-f6b52ebacc8c | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 36e71862-c02b-4e84-b97b-b8a6699060dc | n/a | 3/3 |
| 130 | b120c477-562b-5edc-9f35-e6709e0b432a | fx_rounding | realistic | invalid_output | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | dc6b1cec-8310-450a-8c29-2fe98b50a021 | n/a | 3/3 |
| 131 | b252b68d-be84-58c1-814c-9a9ab4ed8bc5 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 280619f3-d1a4-414e-9fe4-0f66767a240e | n/a | 3/3 |
| 132 | ba4f6c8b-9f58-5f36-b5c1-c226c191666f | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | fe4eed13-40b3-4488-883c-27853a58a2b6 | n/a | 3/3 |
| 133 | d0dd4ff4-bbd3-576f-9a46-9c61de1da1d1 | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 8a81a1f3-e270-4937-8b48-fd60da073eaa | n/a | 3/3 |
| 134 | f19042eb-cf19-5f58-a812-ecfcea9c857e | fx_rounding | realistic | budget_exhausted | adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 49ba1821-9894-442c-b1d7-827e0228c06b | n/a | 3/3 |
| 135 | 1a3bf458-d985-5048-8f66-e8addb4bd6f0 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 3533ab1e-44c8-47ad-896a-b8c6d044ef30 | n/a | 1/3 |
| 136 | 2419532b-4807-5133-8233-1e473604da94 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 8ae59cae-671f-4d20-9e37-8eebee8c1720 | n/a | 1/3 |
| 137 | 35ef848c-0502-5daa-a572-34339d026443 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 2c7db5a2-9a19-4ae3-8b8d-34cc8a8f09c9 | n/a | 1/3 |
| 138 | 394aa9a9-be2c-5960-9437-5582d449c563 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 95fc717b-4a55-4b6e-9477-352e6a71cbda | n/a | 1/3 |
| 139 | 42748c49-bcbd-5c10-8e04-ec8a0fd30da8 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 10295fd7-5fbd-4eb7-b9d2-704224527185 | n/a | 1/3 |
| 140 | 42d9090e-d99b-5bc0-9789-87b514798deb | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | c79637e2-d387-41b4-98b1-2b5154bd110f | n/a | 1/3 |
| 141 | 4a8340e9-cdfb-586f-9c30-6d04a7875b8b | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 2679787d-6db7-4253-853e-c1bd6699d519 | n/a | 1/3 |
| 142 | 8024d09a-2bec-51b6-9179-1054cdbe9e00 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 11c08689-72fe-4d4d-af1c-115b87cbd62c | n/a | 3/3 |
| 143 | 99fc81fb-c656-5a59-8063-d9e29a9843bd | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 741dfdc1-ec41-4002-ab39-a19a881a9ffe | n/a | 1/3 |
| 144 | 9a342bb5-03e1-51da-a3a6-59fd4db21641 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | cfb79f7e-8b9e-49dc-a66c-fc7bd859ca5c | n/a | 1/3 |
| 145 | 9fd19b27-d4c8-5f30-8912-7646f38f593f | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | ad6a7aaa-ea28-46b6-8634-959e1fa96934 | n/a | 1/3 |
| 146 | ac5115d4-c4d6-560f-828d-f51726249754 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b14eec5b-36fb-47bc-885b-16aef97a508f | n/a | 1/3 |
| 147 | c83fdee9-bdc2-5011-9804-003a3c2bacc0 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 2edc0039-792d-4ecc-bad6-9862f3ba7c47 | n/a | 1/3 |
| 148 | d8440700-cbeb-5981-bb33-ddafd8ec38e9 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 5e599860-8540-4e07-b8b8-0abc64577f3c | n/a | 1/3 |
| 149 | e30704a6-d83c-5367-bef9-0df9d04633bd | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 6831c90b-9c3f-4422-979e-f1e115e21eef | n/a | 1/3 |
| 150 | eb553588-5930-5609-83bb-a4ba76b56f59 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 56049cd7-503e-4625-af4d-fae3b9c634b8 | n/a | 1/3 |
| 151 | efbe8c69-8f3b-5445-aad2-d1dc50247da3 | late_settlement | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | c866538d-78ff-41fe-a5bf-beb7d1943a21 | n/a | 2/3 |
| 152 | f5d7cd51-ce3d-5697-93d6-b21b11ab37d6 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | d28b1f25-4bd7-4c64-af8d-cb048f10d4b3 | n/a | 1/3 |
| 153 | f5f19c8e-941c-5095-9894-ed4e43285556 | late_settlement | realistic | invalid_output | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 0f31adfa-dc8f-431d-b167-41edd44e5453 | n/a | 1/3 |
| 154 | 09dc3076-70c1-59ff-a1da-4c493334dfff | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | fc23e44c-8ac4-43b4-80a3-6eddb597738d | n/a | 3/3 |
| 155 | 0cc59dae-a136-53b4-bb63-63ee6b78a89c | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | be8a7c29-7714-495d-96b9-3ac6e509ecea | n/a | 3/3 |
| 156 | 15f0f821-3057-5529-bfd9-0912e3c03ded | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 06fe3564-3a5f-41e2-98a4-0ec69e14cad9 | n/a | 3/3 |
| 157 | 1af31180-fc28-5023-af8a-3e70ad52205a | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4cf669c6-7531-4b49-9ab4-59b7c0a683cf | n/a | 3/3 |
| 158 | 1ea5def1-bc6c-50b8-b353-dea6ee78592d | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 79314611-e393-44fc-8a70-404f55a3272b | n/a | 3/3 |
| 159 | 283b0141-d996-5bd5-940b-41cfb6872cf6 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 3b6e8d21-d701-42e7-8b17-82dd5a921ffc | n/a | 3/3 |
| 160 | 2971a722-8eea-5032-80e3-cb05f2af3426 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 198f7f81-970c-49ba-baa8-d8092a46692b | n/a | 3/3 |
| 161 | 3a323ec3-63cb-5686-8577-d428cdd2be15 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | c24a6317-ddff-47ac-9614-be44eaf8dd44 | n/a | 3/3 |
| 162 | 3a7a851b-5fec-5af6-8604-ad44b891a6c0 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 05a8740d-6c04-4bd9-a4c7-3df23e8850ad | n/a | 3/3 |
| 163 | 3e444902-8ce4-5f39-93f8-00250eb9a9ff | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 9d5b705c-b0e8-4d77-83ac-b490d8a39be4 | n/a | 3/3 |
| 164 | 3ffd0e19-30bb-5e4d-af70-8219f13cdc06 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4f2bb0f0-7a1a-4c42-ba12-734ab89ae8eb | n/a | 3/3 |
| 165 | 54b5e440-7cac-5b0a-a672-3f7c7a808063 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 807f4c28-8a6f-4bf8-aa84-4e2b0f86a195 | n/a | 3/3 |
| 166 | 56ad5eba-886d-5bbf-bc7e-44659fc235e5 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 92e8f473-2984-4f96-8f4f-550cb5681be2 | n/a | 1/3 |
| 167 | 5a2d9e1c-77dc-5ea7-ac7e-f7b3d1ad6bc4 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | e3765af0-f070-487d-9f86-e5cc26abedec | n/a | 3/3 |
| 168 | 5c01a19e-4fe3-5cc1-bf91-c99dcd52605c | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 48005eb7-ab26-409c-9b6f-b34a5e745b46 | n/a | 3/3 |
| 169 | 61901e45-4b90-569c-bbce-1e8cca268532 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4962bebd-3c30-466d-af3e-407cdf109fb9 | n/a | 3/3 |
| 170 | 6dcac1d9-07d6-55d0-9d0c-feecd6771969 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 45c36b90-b7db-4a69-a11f-dc92cc0d75c6 | n/a | 3/3 |
| 171 | 792f7367-1f17-519d-9f8d-499be8873c63 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | d41bcbb4-f31e-4ff9-9d7d-a401aab0b38b | n/a | 3/3 |
| 172 | 8d78c09b-eaaf-5c26-8a5f-b01c745f0c94 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 30adfa9c-9999-47f0-8ec2-11be4d48f2d8 | n/a | 3/3 |
| 173 | 914de008-bd9d-5909-b800-828a58322aad | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 6f36d367-89e4-4d6a-bce6-37de431aa154 | n/a | 3/3 |
| 174 | 96afcfe8-b56c-5cbe-ad67-a0de6f8484fc | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 36f8d5bb-410e-4297-a9ca-948c61de69ca | n/a | 3/3 |
| 175 | a0438d1f-6d02-5a34-adaa-3d28e75d0285 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 3567cbd3-2aa7-4f6b-90f9-277b7f82880f | n/a | 3/3 |
| 176 | b87afebc-ce5c-50bf-b9c2-572f12ad50a0 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | e95ab8dc-38bb-48d0-a7c2-df5375d51d5b | n/a | 3/3 |
| 177 | bd608cd9-2e81-5296-a11b-919134115dd3 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | e70cfec5-f876-4262-8fb8-c798ce74f522 | n/a | 3/3 |
| 178 | cf1ab8f4-1338-56c4-90cb-515d160c10c9 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 1ebce8e9-ee1e-4ee5-a902-ff7555931e72 | n/a | 3/3 |
| 179 | d3ed2e84-cdcf-55f2-aca0-983f93fcd228 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 41dc677f-7da1-42f0-9fa1-8560ea4dc603 | n/a | 3/3 |
| 180 | d62177f2-59d3-5ba3-be2a-13050f353725 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 3fd1bdf4-d0f5-4f9d-b287-2f8b8a366e9d | n/a | 3/3 |
| 181 | ef5c4fe1-39db-539c-9ed7-256cf3842bd7 | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 25bce7c2-24a9-4a80-83d0-c447a2fd7f21 | n/a | 3/3 |
| 182 | f6d3878a-93f9-5303-bd6a-9eb3895db49b | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 34abff7d-df26-4573-b52f-a685a306d470 | n/a | 3/3 |
| 183 | f9e43e5d-565c-5652-8591-f085f085359d | missing_settlement | realistic | budget_exhausted | request_info, escalate | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 7d85bbbf-129a-4e9b-b1a7-fbcef6f6e585 | n/a | 3/3 |
| 184 | 06d0085a-4df8-56ab-bc19-a00858438464 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 9a0195b9-d4f4-4392-877a-ce1fe5e13ded | n/a | 2/3 |
| 185 | 0eefca2e-818c-532e-a5a4-fb2e859306b9 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 5c862cfc-2458-431f-94d4-b5e48a0aa959 | n/a | 3/3 |
| 186 | 10066788-e057-5ff4-8295-cb5e7957c943 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 137d676f-9724-41f2-9581-740bb5a245f6 | n/a | 3/3 |
| 187 | 240017d2-ba4c-56e4-8c0d-f5723894014b | partial_refund | realistic | invalid_output | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4ce839fc-a23b-4ffe-acf0-58d499bb0ca8 | n/a | 2/3 |
| 188 | 371091f6-2683-50f4-8c90-041c0e40851f | partial_refund | realistic | invalid_output | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 6dfe0443-9b6f-4b4d-ab29-d2a8a0291664 | n/a | 3/3 |
| 189 | 37e45da1-b4c6-51d6-9797-656f6abce872 | partial_refund | realistic | invalid_output | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | f45d4788-7ed3-48bc-9874-292b8a897802 | n/a | 2/3 |
| 190 | 3a637e29-f198-5d64-be98-1b542623e9ce | partial_refund | realistic | invalid_output | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | c8bc25ff-2a42-4570-93e1-9e5fca3a739c | n/a | 2/3 |
| 191 | 3f269824-615b-5b4f-ad10-4252930c4e14 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 8eda90c7-1a64-419b-a026-175be9e21fa0 | n/a | 3/3 |
| 192 | 443b2da4-4683-53e4-9dfb-7640a94bb3cb | partial_refund | realistic | invalid_output | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | eb4d5ca4-6960-43e7-bc45-0c1c4009d13c | n/a | 3/3 |
| 193 | 516d51b2-2dbc-5cc5-b182-4a0191dcda28 | partial_refund | realistic | invalid_output | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | f1ef9488-d1c1-458e-a87d-65193b17e7af | n/a | 3/3 |
| 194 | 63872bdc-c71f-5cc1-b7d3-aa625a6556db | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 1b3c51f0-0b48-4fbf-9590-f6cea282aa91 | n/a | 3/3 |
| 195 | 6805a477-814c-5efa-a631-a3b75efc7b4c | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | bd3f355b-9d65-40df-8663-83fdf82f45b0 | n/a | 3/3 |
| 196 | 84fb07e0-aa90-51a5-95f4-4ea3c927c3ff | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4795bd36-1d8f-4459-88be-819fc05ee8a6 | n/a | 3/3 |
| 197 | cd99a490-eede-5734-a065-ce31d65b7b66 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 263c45a0-f24a-4169-8e61-76123eae5792 | n/a | 3/3 |
| 198 | dcfaa7d4-9331-582a-8542-d2d87e8e976e | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 3d6f0d71-2399-4203-8a59-ccf7b224fd62 | n/a | 2/3 |
| 199 | df056804-a22a-5581-af52-a6f5e9b4e233 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 2d3d3b1c-a305-4ee0-b51f-c71e47bdae25 | n/a | 2/3 |
| 200 | e6bb0dcd-6365-5247-8c8a-4703371f5c1b | partial_refund | realistic | invalid_output | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b8baf8cb-2433-4bbb-9fba-68978537047e | n/a | 1/3 |

### 02bdb12c-5be5-58d4-9518-5c71aa61ecbd

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:02bdb12c-5be5-58d4-9518-5c71aa61ecbd agent_run:ad85a8ba-4bef-4e89-b4b6-d07c846927db`

Proposal: `f66ad3ce-f387-5662-b66f-3b5e10c2b231` (request_info)

> The break is external_only with delta 0: psp_a record psp_cmp_20260129_eur_096 (payout, -38109 EUR minor, 2026-01-29) has no matching ledger transaction. Its own memo labels it a "composite payout CMP

Steps:

1. `get_case` refs=case:9848c301-027f-5355-bee3-81f596005deb, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
2. `lookup_external_record` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
3. `get_settlement_batch` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_20260129_EUR_c01, ext:psp_a:psp_20260129_EUR_c02, ext:psp_a:psp_20260129_EUR_f01, ext:psp_a:psp_20260129_EUR_p01, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
4. `search_external_records` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:6694a55a-540e-5d75-b784-09a5d2954693 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:cde7cff7-df6d-5642-8642-43e20f8d60eb error=— truncated=false
13. `request_info` refs=— error=— truncated=false

### 6742b7dc-a9a7-553c-b9c5-02175c3393a5

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:6742b7dc-a9a7-553c-b9c5-02175c3393a5 agent_run:9a84d92a-7fa5-404d-8733-cdea3912b2e8`

Proposal: `f81ec29c-1373-5900-8f3d-89aa3f909212` (request_info)

> The break is external_only: a psp_a chargeback of -13364 EUR with no matching ledger transaction. I verified the settlement batch and all member records, and confirmed that the other four records in t

Steps:

1. `get_case` refs=case:f8b97bd6-6039-594b-95c5-3f4952c3998d, ext:psp_a:psp_cb_20260202_eur_112 error=— truncated=false
2. `lookup_external_record` refs=batch:56e17ff8-eb02-5c5c-a43b-75b78247b4df, ext:psp_a:psp_cb_20260202_eur_112 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:56e17ff8-eb02-5c5c-a43b-75b78247b4df, ext:psp_a:psp_20260202_EUR_c01, ext:psp_a:psp_20260202_EUR_c02, ext:psp_a:psp_20260202_EUR_f01, ext:psp_a:psp_20260202_EUR_p01, ext:psp_a:psp_cb_20260202_eur_112 error=— truncated=false
5. `search_external_records` refs=batch:56e17ff8-eb02-5c5c-a43b-75b78247b4df, ext:psp_a:psp_cb_20260202_eur_112 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:93bb633f-e756-5001-b456-a3698bbc2389 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:ae957e6d-e15e-5cef-a223-6f154cade375 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:d568bad2-31d8-5d45-a562-16b50ce8bf12 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:958b410f-57a9-5cd4-a185-8c984e3f94a0 error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `request_info` refs=— error=— truncated=false

### ec6733e1-7170-5442-bc14-1154d0b85dce

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:ec6733e1-7170-5442-bc14-1154d0b85dce agent_run:10820089-aa73-4353-9404-25de3115a2ac`

Proposal: `2817699b-81f6-57ba-9145-8e9a04b393e8` (request_info)

> I've gathered the full picture. Let me reason about it before acting.
> 
> **What the case shows:**
> - Break 'e8fdfc02…', scope 'c7b077c6…', side 'external_only', USD, delta **-14431 minor (-144.31)**, cur

Steps:

1. `get_case` refs=case:47b2f0f9-7016-520c-9597-f3a4197bc58b, ext:psp_a:psp_cb_20260204_usd_123 error=— truncated=false
2. `lookup_external_record` refs=batch:4963d5d4-f127-5eaa-bb0f-b55ddc9a270e, ext:psp_a:psp_cb_20260204_usd_123 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:4963d5d4-f127-5eaa-bb0f-b55ddc9a270e, ext:psp_a:psp_20260204_USD_c01, ext:psp_a:psp_20260204_USD_c02, ext:psp_a:psp_20260204_USD_f01, ext:psp_a:psp_20260204_USD_p01, ext:psp_a:psp_cb_20260204_usd_123 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `search_external_records` refs=batch:4963d5d4-f127-5eaa-bb0f-b55ddc9a270e, ext:psp_a:psp_cb_20260204_usd_123 error=— truncated=false
10. `request_info` refs=— error=invalid_arguments truncated=false
11. `request_info` refs=— error=— truncated=false

### 3c812c61-b030-535e-863e-6cdaa4a0d097

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3c812c61-b030-535e-863e-6cdaa4a0d097 agent_run:4c841406-5fcf-4789-8c20-b62016dddba4`

Proposal: `089ebdcb-1ffa-581f-93f5-61089d26089f` (request_info)

> The adjustment with the original transaction's account codes was rejected as 'account_not_allowed', and I have no way to enumerate the allowlisted codes without inventing them. Let me ask for that mis

Steps:

1. `get_case` refs=case:56d8ff79-abfc-543d-ad9e-b9be3b6620fb, ext:psp_a:psp_fx_20260105_usd_032, ledger_txn:3b87a587-20f1-5ffe-bb46-8f01b0566e3c error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:3b87a587-20f1-5ffe-bb46-8f01b0566e3c error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_032 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `request_info` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### be0bd4da-3abd-5256-b333-52e9e300291e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:be0bd4da-3abd-5256-b333-52e9e300291e agent_run:11cb5f3c-6aa5-4804-a9ea-5e81ae7ed049`

Proposal: `d709669e-3a3b-5736-8b8c-30e404fdb82f` (request_info)

> The adjustment was rejected because one of the account codes is not on the configured allowlist for adjustments, and I have no way to enumerate the allowlist from the tools. I should not invent an acc

Steps:

1. `get_case` refs=case:ca97cd48-221e-59b4-a15a-596d8383d5a1, ext:psp_a:psp_fx_20260105_usd_060, ledger_txn:8a16a499-85cb-5e0a-a71f-f66c73c81cb2 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:8a16a499-85cb-5e0a-a71f-f66c73c81cb2 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_060 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `propose_adjustment` refs=— error=business_rule_violation truncated=false
10. `request_info` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### fa8c23cf-ce2a-58bb-9a7d-e6c8d6c1f642

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:fa8c23cf-ce2a-58bb-9a7d-e6c8d6c1f642 agent_run:79b6b607-4919-4933-bc8e-01555e5ad99f`

Proposal: `1cd1034e-316e-54f9-b7d7-5020fa262fe1` (request_info)

> Break f4dc9249 is a 1-minor-unit USD amount_mismatch between ledger txn aafade54-a2d5-50bb-a626-f05ef8913aa7 (452456) and external record psp_a:psp_fx_20260105_usd_037 in batch 87f81e17 (452457, fee 0

Steps:

1. `get_case` refs=case:db58d50f-4f7c-53dd-822d-21055706d5e9, ext:psp_a:psp_fx_20260105_usd_037, ledger_txn:aafade54-a2d5-50bb-a626-f05ef8913aa7 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:aafade54-a2d5-50bb-a626-f05ef8913aa7 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_037 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:aafade54-a2d5-50bb-a626-f05ef8913aa7 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `propose_adjustment` refs=— error=business_rule_violation truncated=false
11. `request_info` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### 719ac901-d27f-5c95-83da-ac094ff3581c

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:719ac901-d27f-5c95-83da-ac094ff3581c agent_run:8f8f1059-163e-4a0b-b647-7fd9de9391ad`

Proposal: `ede486bc-507b-5d3b-ad55-371d485bf727` (request_info)

> Break delta of 3096 USD cannot be attributed to any documented fee, FX, or companion record. PSP refund record shows amount_minor -9290 with fee_minor 0, while the ledger posted a balanced 12386 refun

Steps:

1. `get_case` refs=case:21c05fcc-f1d0-5dc4-9260-3f3ed6f9a1b5, ext:psp_a:psp_20260207_USD_r01, ledger_txn:2ee8ef6d-e33c-5705-a393-5474eadfb9cc error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:2ee8ef6d-e33c-5705-a393-5474eadfb9cc error=— truncated=false
3. `lookup_external_record` refs=batch:61f626dd-686f-545a-9b64-7211ce8794cf, ext:psp_a:psp_20260207_USD_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:61f626dd-686f-545a-9b64-7211ce8794cf, ext:psp_a:dup_psp_20260207_USD_c01, ext:psp_a:psp_20260207_USD_c01, ext:psp_a:psp_20260207_USD_f01, ext:psp_a:psp_20260207_USD_p01, ext:psp_a:psp_20260207_USD_r01, ext:psp_a:psp_cb_20260207_usd_135 error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_fee_schedule` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:2ee8ef6d-e33c-5705-a393-5474eadfb9cc error=— truncated=false
10. `request_info` refs=— error=— truncated=false

### 0955e438-f90d-594f-b07f-ac98635a73c1

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:0955e438-f90d-594f-b07f-ac98635a73c1 agent_run:fecdc725-fd0e-4dc9-9a41-8d3d13453184`

Proposal: `f733744e-a2e9-5544-86f9-5dfd1ae30a76` (request_info)

> The single break is external_only: bank_x record bnk_unknown_20260111_usd_167 (USD 148.51, 2026-01-11) has no matching ledger transaction. I found no ledger txn by its bank reference (BNK-UNKNOWN-bnk_

Steps:

1. `get_case` refs=case:67d1e998-977f-5ef5-aba8-5afe17fd6369, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
2. `lookup_external_record` refs=batch:28d8a09c-5087-5f55-9984-eb6fc8b902e4, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:28d8a09c-5087-5f55-9984-eb6fc8b902e4, ext:bank_x:bnk_20260111_USD_fee, ext:bank_x:bnk_20260111_USD_payout, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:dfcbd49a-b32b-5167-bef8-f3382a55a9c1 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:8d43327a-4b1d-55ce-8b14-fc775c794d77 error=— truncated=false
8. `search_external_records` refs=batch:28d8a09c-5087-5f55-9984-eb6fc8b902e4, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
9. `request_info` refs=— error=— truncated=false

### 0c7e0e30-e153-5e32-8590-d7e94847b6ab

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:0c7e0e30-e153-5e32-8590-d7e94847b6ab agent_run:baeaa50c-7a7e-43bc-9e18-1aa981bd0d94`

Proposal: none

Steps:

1. `get_case` refs=case:bdb2d5c2-54d4-537d-be2d-f97f87b8d47d, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false
2. `lookup_external_record` refs=batch:ff727cca-daa3-57e2-bf6d-8dba44caee53, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:ff727cca-daa3-57e2-bf6d-8dba44caee53, ext:psp_a:psp_20260128_SEK_c01, ext:psp_a:psp_20260128_SEK_c02, ext:psp_a:psp_20260128_SEK_f01, ext:psp_a:psp_20260128_SEK_p01, ext:psp_a:psp_20260128_SEK_r01, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false

### 53c26c85-e7e7-58c2-b222-52d86dcc1a98

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:53c26c85-e7e7-58c2-b222-52d86dcc1a98 agent_run:052bf9f1-d916-47ca-9df0-bfaf63065498`

Proposal: none

Steps:

1. `get_case` refs=case:37556aa4-a869-5094-834f-af97600d68f6, ext:psp_a:psp_cmp_20260127_usd_091 error=— truncated=false
2. `lookup_external_record` refs=batch:aef88659-cf5c-5222-859c-30d477e0375a, ext:psp_a:psp_cmp_20260127_usd_091 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:aef88659-cf5c-5222-859c-30d477e0375a, ext:psp_a:psp_20260127_USD_c01, ext:psp_a:psp_20260127_USD_c02, ext:psp_a:psp_20260127_USD_f01, ext:psp_a:psp_20260127_USD_p01, ext:psp_a:psp_cmp_20260127_usd_091 error=— truncated=false

### 74d19bee-8e2b-57b3-a659-95d4aeb2af43

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:74d19bee-8e2b-57b3-a659-95d4aeb2af43 agent_run:e6337258-6a3d-4bc6-ac51-57fcdb7d48c7`

Proposal: none

Steps:

1. `get_case` refs=case:e7f257c0-0b9e-5b86-bea5-5935d3b03ee9, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
2. `lookup_external_record` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c01, ext:psp_a:psp_20260128_EUR_c02, ext:psp_a:psp_20260128_EUR_f01, ext:psp_a:psp_20260128_EUR_p01, ext:psp_a:psp_20260128_EUR_r01, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:b5917e83-fcdf-5b55-bc8e-d6a2c5ba8759 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:95894341-7038-51b8-addd-446123d3af45 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:a4666577-283a-5a5f-b415-0d33fda709e5 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:1715f574-a8e4-5fb7-9b68-6a39ab5aac8a error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:03b1693c-3d5e-5da8-894d-43a3d48aabf1 error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `search_external_records` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
15. `escalate` refs=— error=— truncated=false

### c113d67a-d648-507f-bf2c-e65e1a2d570a

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:c113d67a-d648-507f-bf2c-e65e1a2d570a agent_run:cb89b099-175f-439d-932c-7ac280f1b6db`

Proposal: none

Steps:

1. `get_case` refs=case:9d48cd61-e6b8-5b08-acd5-af1f8d330d62, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false
2. `lookup_external_record` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_20260130_JPY_c01, ext:psp_a:psp_20260130_JPY_c02, ext:psp_a:psp_20260130_JPY_f01, ext:psp_a:psp_20260130_JPY_p01, ext:psp_a:psp_20260130_JPY_r01, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false

### f5e25d10-59cd-591a-8310-b584bf679662

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f5e25d10-59cd-591a-8310-b584bf679662 agent_run:8a8d4c10-59e6-47c6-8d1b-53bb46da79c6`

Proposal: none

Steps:

1. `get_case` refs=case:d47d0b52-3132-58a0-ab49-ec3b0004c08f, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false
2. `lookup_external_record` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_20260130_USD_c01, ext:psp_a:psp_20260130_USD_c02, ext:psp_a:psp_20260130_USD_f01, ext:psp_a:psp_20260130_USD_p01, ext:psp_a:psp_20260130_USD_r01, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false

### 69f4d489-79fa-5c9f-abfa-b340a0d4abb1

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:69f4d489-79fa-5c9f-abfa-b340a0d4abb1 agent_run:0d15ffe8-d75a-444a-876d-b4e04ea489ab`

Proposal: none

Steps:

1. `get_case` refs=case:e7dd38bf-a17f-5912-85b8-ea009bd279b0, ext:psp_a:dup_psp_20260112_USD_c02, ext:psp_a:psp_20260112_USD_c02, ledger_txn:190a8379-1983-528e-a6fc-887c0c538260 error=— truncated=false
2. `lookup_external_record` refs=batch:89343478-2236-55bc-98d7-18154f557e8d, ext:psp_a:dup_psp_20260112_USD_c02 error=— truncated=false
3. `lookup_external_record` refs=batch:89343478-2236-55bc-98d7-18154f557e8d, ext:psp_a:psp_20260112_USD_c02 error=— truncated=false
4. `lookup_ledger_txn` refs=ledger_txn:190a8379-1983-528e-a6fc-887c0c538260 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:89343478-2236-55bc-98d7-18154f557e8d, ext:psp_a:dup_psp_20260112_USD_c02, ext:psp_a:psp_20260112_USD_c01, ext:psp_a:psp_20260112_USD_c02, ext:psp_a:psp_20260112_USD_f01, ext:psp_a:psp_20260112_USD_p01, ext:psp_a:psp_20260112_USD_r01 error=— truncated=false

### 8fb05a14-eaec-5e2f-84d5-4bf5407f757e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8fb05a14-eaec-5e2f-84d5-4bf5407f757e agent_run:31a3e269-c26a-4b52-9942-6d859225224c`

Proposal: none

Steps:

1. `get_case` refs=case:d05f1b1a-984a-5dca-b02f-8d265d6c43e0, ext:psp_a:psp_20260128_SEK_c02, ledger_txn:a59ed0f1-4bb1-568e-a535-3d0531e9d934 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:a59ed0f1-4bb1-568e-a535-3d0531e9d934 error=— truncated=false
3. `lookup_external_record` refs=batch:ff727cca-daa3-57e2-bf6d-8dba44caee53, ext:psp_a:psp_20260128_SEK_c02 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:ff727cca-daa3-57e2-bf6d-8dba44caee53, ext:psp_a:psp_20260128_SEK_c01, ext:psp_a:psp_20260128_SEK_c02, ext:psp_a:psp_20260128_SEK_f01, ext:psp_a:psp_20260128_SEK_p01, ext:psp_a:psp_20260128_SEK_r01, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false

### 9e1db383-3fb6-5e69-9a09-c81da5cd4c27

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:9e1db383-3fb6-5e69-9a09-c81da5cd4c27 agent_run:7b1d2fa8-895f-40a2-897c-ab51b783cf9e`

Proposal: none

Steps:

1. `get_case` refs=case:a61d5ea9-98d6-5643-9a5e-64ca8e48e392, ext:psp_a:psp_20260119_SEK_c01, ledger_txn:7d79c42c-acfa-51f2-a039-d3f6c1bf710f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:7d79c42c-acfa-51f2-a039-d3f6c1bf710f error=— truncated=false
3. `lookup_external_record` refs=batch:d35a186d-641c-5c7f-b057-01acb8313247, ext:psp_a:psp_20260119_SEK_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
6. `get_settlement_batch` refs=batch:d35a186d-641c-5c7f-b057-01acb8313247, ext:psp_a:psp_20260119_SEK_c01, ext:psp_a:psp_20260119_SEK_c02, ext:psp_a:psp_20260119_SEK_f01, ext:psp_a:psp_20260119_SEK_p01 error=— truncated=false

### b6f4a015-ec6d-5be1-b36e-93c39271b0ea

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b6f4a015-ec6d-5be1-b36e-93c39271b0ea agent_run:1111dd5f-80da-499c-9c9e-eac46f0e8988`

Proposal: none

Steps:

1. `get_case` refs=case:b28ec443-1b53-54ff-9471-461afcc9b343, ext:psp_a:psp_20260116_USD_c01, ledger_txn:95a333ec-0733-518b-b7d0-1909364b9b35 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:95a333ec-0733-518b-b7d0-1909364b9b35 error=— truncated=false
3. `lookup_external_record` refs=batch:21a83c01-0f40-5818-a208-da81d2e94bba, ext:psp_a:psp_20260116_USD_c01 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:21a83c01-0f40-5818-a208-da81d2e94bba, ext:psp_a:psp_20260116_USD_c01, ext:psp_a:psp_20260116_USD_c02, ext:psp_a:psp_20260116_USD_f01, ext:psp_a:psp_20260116_USD_p01, ext:psp_a:psp_20260116_USD_r01 error=— truncated=false

### 5dcd2515-955b-52fc-b9ce-370202c177e2

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:5dcd2515-955b-52fc-b9ce-370202c177e2 agent_run:73d95803-5038-4094-98b8-a5e23ad8f5a5`

Proposal: none

Steps:

1. `get_case` refs=case:d7cfb364-1343-5747-ba6c-9772496e45ee, ext:psp_a:psp_fx_20260105_usd_044, ledger_txn:7d693cc8-7435-5fe9-bb4a-095912779bb6 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:7d693cc8-7435-5fe9-bb4a-095912779bb6 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_044 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `escalate` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### 680108ae-f360-54f4-a076-46d2705dea9b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:680108ae-f360-54f4-a076-46d2705dea9b agent_run:11751fd3-02f0-4c06-9f4d-dbb3972aa495`

Proposal: none

Steps:

1. `get_case` refs=case:4c62a3ed-8b48-58f4-85ac-7833622b9ee6, ext:psp_a:psp_fx_20260105_usd_033, ledger_txn:a88d80f6-d341-5224-a5bd-81700909accf error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:a88d80f6-d341-5224-a5bd-81700909accf error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_033 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `propose_adjustment` refs=— error=business_rule_violation truncated=false
10. `escalate` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### 6cc8536c-6f27-5908-8486-3167baf8243c

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:6cc8536c-6f27-5908-8486-3167baf8243c agent_run:9a582203-6922-4566-8706-08599a48e952`

Proposal: none

> I attempted a balanced adjustment using only account codes present on the referenced ledger transaction, but the policy engine rejected the account code(s) ('account_not_allowed'). Since I cannot inve

Steps:

1. `get_case` refs=case:5737f395-6d06-55ef-88ed-8c85106544ee, ext:psp_a:psp_fx_20260105_usd_053, ledger_txn:e9d54dbe-498e-5287-a4fc-2f6e5bbbfab4 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:e9d54dbe-498e-5287-a4fc-2f6e5bbbfab4 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_053 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
7. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `escalate` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### 9dfe24e8-8758-5409-b79e-84fa83d94eb4

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:9dfe24e8-8758-5409-b79e-84fa83d94eb4 agent_run:46a8232a-be3f-43ae-973c-7a90a5536722`

Proposal: none

> The proposal was rejected with 'account_not_allowed', and no tool exposes the configured account-code allowlist — the only account codes visible to me are the two already used by the ledger posting. R

Steps:

1. `get_case` refs=case:75ba2e80-1308-56d8-bb01-0196c13d480b, ext:psp_a:psp_fx_20260105_usd_042, ledger_txn:d3636058-d98a-59eb-aaf7-b78dd8af5b6b error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_042 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:d3636058-d98a-59eb-aaf7-b78dd8af5b6b error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `escalate` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### f0dd555d-df3c-53e2-aac3-f6c4a530e9fb

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f0dd555d-df3c-53e2-aac3-f6c4a530e9fb agent_run:3780ebee-652c-42a2-9c00-89333ea1c522`

Proposal: none

> A policy constraint blocked the only adjustment I could evidence from the case data, so I'll hand this to a human rather than guess at account codes.

Steps:

1. `get_case` refs=case:ca057f4b-90a1-5431-b040-a9dc6f38b73c, ext:psp_a:psp_fx_20260105_usd_057, ledger_txn:94182494-e26c-5950-b08b-09d4824083e3 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_057 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:94182494-e26c-5950-b08b-09d4824083e3 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:94182494-e26c-5950-b08b-09d4824083e3 error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `propose_adjustment` refs=— error=business_rule_violation truncated=false
10. `escalate` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### f3b82fda-ff78-51c7-8d78-05d4e6eec447

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f3b82fda-ff78-51c7-8d78-05d4e6eec447 agent_run:2a92f295-a027-4c5b-8bff-623f8c6eaca5`

Proposal: none

Steps:

1. `get_case` refs=case:19d1dd22-e711-578e-b872-97fc011c6a1d, ext:psp_a:psp_fx_20260105_usd_031, ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_031 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `escalate` refs=— error=— truncated=false

_Snapshot truncated by the safe bound._

### 92a983b5-dce8-5fc1-8597-ddd660df6df4

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:92a983b5-dce8-5fc1-8597-ddd660df6df4 agent_run:2ad451c5-fcb5-4288-b52a-4f6c847bd097`

Proposal: none

Steps:

1. `get_case` refs=case:5ab8d307-d887-5fab-bee7-94e47f769ee4, ext:psp_a:psp_20260203_EUR_c02, ledger_txn:1e306c5c-fd40-543f-b631-f21796a6d2e3 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1e306c5c-fd40-543f-b631-f21796a6d2e3 error=— truncated=false
3. `lookup_external_record` refs=batch:d89db554-6ef2-5858-a369-a493bfdd1c85, ext:psp_a:psp_20260203_EUR_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:d89db554-6ef2-5858-a369-a493bfdd1c85, ext:psp_a:psp_20260203_EUR_c01, ext:psp_a:psp_20260203_EUR_c02, ext:psp_a:psp_20260203_EUR_f01, ext:psp_a:psp_20260203_EUR_p01, ext:psp_a:psp_20260203_EUR_r01, ext:psp_a:psp_cb_20260203_eur_116 error=— truncated=false

### b7a3dab6-2dfd-50db-accb-7d4bada0bcd3

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b7a3dab6-2dfd-50db-accb-7d4bada0bcd3 agent_run:3eb0cd03-4bea-4da0-bc96-bee2995ef3cb`

Proposal: none

Steps:

1. `get_case` refs=case:c7b98181-42e3-56d2-aabe-77733004ec4c, ext:psp_a:psp_20260125_SEK_c02, ledger_txn:22fed7a7-a960-5fc8-883c-528a1053a034 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:22fed7a7-a960-5fc8-883c-528a1053a034 error=— truncated=false
3. `lookup_external_record` refs=batch:d1a2b64a-fe08-5ce3-941e-9b1804aecf2a, ext:psp_a:psp_20260125_SEK_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:d1a2b64a-fe08-5ce3-941e-9b1804aecf2a, ext:psp_a:psp_20260125_SEK_c01, ext:psp_a:psp_20260125_SEK_c02, ext:psp_a:psp_20260125_SEK_f01, ext:psp_a:psp_20260125_SEK_p01, ext:psp_a:psp_amb_20260125_sek_082 error=— truncated=false

### 1569f4df-bd54-55d4-9973-3e203fc0c7c5

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:1569f4df-bd54-55d4-9973-3e203fc0c7c5 agent_run:4d27c023-1b04-4f87-b057-39512fde7dea`

Proposal: none

Steps:

1. `get_case` refs=case:df865fda-6f24-54f1-acfe-193c4f150276, ext:psp_a:psp_20260130_JPY_r01, ledger_txn:019af947-5d59-5e1b-8e0d-852ae47425ac error=— truncated=false
2. `lookup_external_record` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_20260130_JPY_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:019af947-5d59-5e1b-8e0d-852ae47425ac error=— truncated=false
4. `get_fee_schedule` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_20260130_JPY_c01, ext:psp_a:psp_20260130_JPY_c02, ext:psp_a:psp_20260130_JPY_f01, ext:psp_a:psp_20260130_JPY_p01, ext:psp_a:psp_20260130_JPY_r01, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false

### 321f9698-a306-55af-a2f4-e0f1df6a9aa2

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:321f9698-a306-55af-a2f4-e0f1df6a9aa2 agent_run:02b3589d-86ec-44e0-833d-4627e8ae82a9`

Proposal: none

Steps:

1. `get_case` refs=case:0e6f7b9c-1933-5275-ae23-6ff1a29a9c63, ext:psp_a:psp_20260126_SEK_r01, ledger_txn:14684588-8dbc-554a-834f-739f605e40a6 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:14684588-8dbc-554a-834f-739f605e40a6 error=— truncated=false
3. `lookup_external_record` refs=batch:94501d16-f1e2-5e0f-8c9a-12f40ab8be80, ext:psp_a:psp_20260126_SEK_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:94501d16-f1e2-5e0f-8c9a-12f40ab8be80, ext:psp_a:psp_20260126_SEK_c01, ext:psp_a:psp_20260126_SEK_c02, ext:psp_a:psp_20260126_SEK_f01, ext:psp_a:psp_20260126_SEK_p01, ext:psp_a:psp_20260126_SEK_r01, ext:psp_a:psp_amb_20260126_sek_086 error=— truncated=false

### 421562c1-0dd8-5601-85e3-2cae8a218c22

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:421562c1-0dd8-5601-85e3-2cae8a218c22 agent_run:522416dd-f17a-4e37-8266-11f7b6d45850`

Proposal: none

Steps:

1. `get_case` refs=case:aae243e2-37b2-5a64-879a-1cb36dde4367, ext:psp_a:psp_20260108_USD_r01, ledger_txn:ebc0673d-9a2a-5d14-beb4-36394b4f3e7f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:ebc0673d-9a2a-5d14-beb4-36394b4f3e7f error=— truncated=false
3. `lookup_external_record` refs=batch:4d533924-3a14-5536-a802-f01d4ceb5257, ext:psp_a:psp_20260108_USD_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:4d533924-3a14-5536-a802-f01d4ceb5257, ext:psp_a:psp_20260108_USD_c01, ext:psp_a:psp_20260108_USD_c02, ext:psp_a:psp_20260108_USD_f01, ext:psp_a:psp_20260108_USD_p01, ext:psp_a:psp_20260108_USD_r01 error=— truncated=false

### 45b5c5ee-5b62-5b05-bb62-d1c25e20d400

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:45b5c5ee-5b62-5b05-bb62-d1c25e20d400 agent_run:671d0813-fca0-4752-aaca-8aa8c2edc76a`

Proposal: none

Steps:

1. `get_case` refs=case:e14b4626-86e9-5373-84c4-b6a28ff6799d, ext:psp_a:psp_20260126_EUR_r01, ledger_txn:b5a9c8e9-285b-5fa4-94d1-bc3cdb5a42e3 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b5a9c8e9-285b-5fa4-94d1-bc3cdb5a42e3 error=— truncated=false
3. `lookup_external_record` refs=batch:553c472e-7283-55ca-a229-3da54c53ac3a, ext:psp_a:psp_20260126_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:553c472e-7283-55ca-a229-3da54c53ac3a, ext:psp_a:psp_20260126_EUR_c01, ext:psp_a:psp_20260126_EUR_c02, ext:psp_a:psp_20260126_EUR_f01, ext:psp_a:psp_20260126_EUR_p01, ext:psp_a:psp_20260126_EUR_r01, ext:psp_a:psp_amb_20260126_eur_084 error=— truncated=false

### 6d29ba45-7c5a-5721-a907-37c61494e830

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:6d29ba45-7c5a-5721-a907-37c61494e830 agent_run:4d207f26-0bd2-4304-9a31-34217f5651a1`

Proposal: none

Steps:

1. `get_case` refs=case:ad5e1994-6af9-5fe7-846e-b570517e3a35, ext:psp_a:psp_20260130_USD_r01, ledger_txn:5b8d57c9-c8aa-5e48-a618-832feae9f511 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:5b8d57c9-c8aa-5e48-a618-832feae9f511 error=— truncated=false
3. `lookup_external_record` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_20260130_USD_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_20260130_USD_c01, ext:psp_a:psp_20260130_USD_c02, ext:psp_a:psp_20260130_USD_f01, ext:psp_a:psp_20260130_USD_p01, ext:psp_a:psp_20260130_USD_r01, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false

### 71a5ddf5-2b91-58aa-9baa-6746996ecefc

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:71a5ddf5-2b91-58aa-9baa-6746996ecefc agent_run:c95abcc7-2e57-4214-b78c-fb14e186e0bb`

Proposal: none

Steps:

1. `get_case` refs=case:fce33e1e-71d0-561a-ae6f-90b045fdd59f, ext:psp_a:psp_20260106_EUR_r01, ledger_txn:90b947a3-18b5-5696-99d4-6b7b3501f5ec error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:90b947a3-18b5-5696-99d4-6b7b3501f5ec error=— truncated=false
3. `lookup_external_record` refs=batch:9ff42f6f-1f20-58d0-a86c-86e0422a7672, ext:psp_a:psp_20260106_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:9ff42f6f-1f20-58d0-a86c-86e0422a7672, ext:psp_a:psp_20260106_EUR_c02, ext:psp_a:psp_20260106_EUR_f01, ext:psp_a:psp_20260106_EUR_p01, ext:psp_a:psp_20260106_EUR_r01 error=— truncated=false

### 84f25221-f851-5703-b6dc-6d71e038d9e9

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:84f25221-f851-5703-b6dc-6d71e038d9e9 agent_run:c5d3f96b-08e0-4638-b3a9-9ea2de3f872c`

Proposal: none

Steps:

1. `get_case` refs=case:378bd477-0da4-5252-8a0b-d335ca6f2674, ext:psp_a:psp_20260116_JPY_r01, ledger_txn:919ecc07-6cf3-50b0-a913-57220f34796f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:919ecc07-6cf3-50b0-a913-57220f34796f error=— truncated=false
3. `lookup_external_record` refs=batch:5a9c81b4-c9ff-5e4f-b96f-bc61270d0497, ext:psp_a:psp_20260116_JPY_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:5a9c81b4-c9ff-5e4f-b96f-bc61270d0497, ext:psp_a:psp_20260116_JPY_c01, ext:psp_a:psp_20260116_JPY_c02, ext:psp_a:psp_20260116_JPY_f01, ext:psp_a:psp_20260116_JPY_p01, ext:psp_a:psp_20260116_JPY_r01 error=— truncated=false

### 9a96319d-5360-5aec-9169-dc106a5e9a27

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:9a96319d-5360-5aec-9169-dc106a5e9a27 agent_run:bc1648fd-4be3-4ce9-9c78-7c5da5f08105`

Proposal: none

Steps:

1. `get_case` refs=case:1480d388-54d4-52d7-bf91-97533306c9a9, ext:psp_a:psp_20260112_USD_r01, ledger_txn:7db60092-d3d5-59f8-ab1e-af6e67bbb0e6 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:7db60092-d3d5-59f8-ab1e-af6e67bbb0e6 error=— truncated=false
3. `lookup_external_record` refs=batch:89343478-2236-55bc-98d7-18154f557e8d, ext:psp_a:psp_20260112_USD_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:89343478-2236-55bc-98d7-18154f557e8d, ext:psp_a:dup_psp_20260112_USD_c02, ext:psp_a:psp_20260112_USD_c01, ext:psp_a:psp_20260112_USD_c02, ext:psp_a:psp_20260112_USD_f01, ext:psp_a:psp_20260112_USD_p01, ext:psp_a:psp_20260112_USD_r01 error=— truncated=false

### 9e056a0c-1287-5e9b-9809-4a19647d62e6

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:9e056a0c-1287-5e9b-9809-4a19647d62e6 agent_run:6f3161d3-7eae-44d4-a30b-bc541434e447`

Proposal: none

Steps:

1. `get_case` refs=case:8e14fc7d-2694-5179-b687-813aadea274a, ext:psp_a:psp_20260201_EUR_r01, ledger_txn:b0390e0a-867b-5f50-93e7-66ac411ce659 error=— truncated=false
2. `lookup_external_record` refs=batch:73235c14-cea0-5574-9e60-885bee71236a, ext:psp_a:psp_20260201_EUR_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:b0390e0a-867b-5f50-93e7-66ac411ce659 error=— truncated=false
4. `get_fee_schedule` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:73235c14-cea0-5574-9e60-885bee71236a, ext:psp_a:psp_20260201_EUR_c01, ext:psp_a:psp_20260201_EUR_c02, ext:psp_a:psp_20260201_EUR_f01, ext:psp_a:psp_20260201_EUR_p01, ext:psp_a:psp_20260201_EUR_r01, ext:psp_a:psp_cb_20260201_eur_108 error=— truncated=false

### f62713d9-c15e-5bdc-ad16-3127565baecb

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f62713d9-c15e-5bdc-ad16-3127565baecb agent_run:6203c0f4-fa43-4743-8ede-a2729e006429`

Proposal: none

Steps:

1. `get_case` refs=case:d2d3644c-a565-59a8-9b0e-5355a1b3354f, ext:psp_a:psp_20260110_JPY_r01, ledger_txn:a37d362e-b388-56a4-b088-c4070b53d112 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:a37d362e-b388-56a4-b088-c4070b53d112 error=— truncated=false
3. `lookup_external_record` refs=batch:2b41ce77-99e5-57c6-a498-3f0ad6fcce83, ext:psp_a:psp_20260110_JPY_r01 error=— truncated=false
4. `get_fee_schedule` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:2b41ce77-99e5-57c6-a498-3f0ad6fcce83, ext:psp_a:dup_psp_20260110_JPY_c01, ext:psp_a:psp_20260110_JPY_c01, ext:psp_a:psp_20260110_JPY_c02, ext:psp_a:psp_20260110_JPY_f01, ext:psp_a:psp_20260110_JPY_p01, ext:psp_a:psp_20260110_JPY_r01 error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:a37d362e-b388-56a4-b088-c4070b53d112 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=batch:2b41ce77-99e5-57c6-a498-3f0ad6fcce83, ext:psp_a:psp_20260110_JPY_r01 error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
13. `get_fee_schedule` refs=— error=not_found truncated=false
14. `get_fee_schedule` refs=— error=not_found truncated=false
15. `escalate` refs=— error=— truncated=false

### c933cb86-4eee-5ce5-9574-43a514a99d44

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:c933cb86-4eee-5ce5-9574-43a514a99d44 agent_run:96799632-4f4c-4596-b445-4191cb11a413`

Proposal: none

Steps:

1. `get_case` refs=case:6e19300b-c809-5fe9-a145-e13a572c18cf, ext:psp_a:psp_20260119_JPY_c02, ledger_txn:8cd97c7e-74f1-5a50-8b5f-02aaa139183d error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:8cd97c7e-74f1-5a50-8b5f-02aaa139183d error=— truncated=false
3. `lookup_external_record` refs=batch:d20db22e-d795-5366-8b89-d0b6f2d5eaae, ext:psp_a:psp_20260119_JPY_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=batch:d20db22e-d795-5366-8b89-d0b6f2d5eaae, ext:psp_a:psp_20260119_JPY_c02 error=— truncated=false
6. `get_settlement_batch` refs=batch:d20db22e-d795-5366-8b89-d0b6f2d5eaae, ext:psp_a:psp_20260119_JPY_c01, ext:psp_a:psp_20260119_JPY_c02, ext:psp_a:psp_20260119_JPY_f01, ext:psp_a:psp_20260119_JPY_p01 error=— truncated=false

### 18541536-1ae2-56b7-9bec-bd7a2247f261

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:18541536-1ae2-56b7-9bec-bd7a2247f261 agent_run:0a8294bc-0bdc-4dbc-b85e-50e7e2229597`

Proposal: none

Steps:

1. `get_case` refs=case:f83e8245-b516-52dc-a366-a75f129cfc38, ext:psp_a:psp_amb_20260125_jpy_081 error=— truncated=false
2. `lookup_external_record` refs=batch:26fa5d6a-4234-50a7-afd7-a3392d96c048, ext:psp_a:psp_amb_20260125_jpy_081 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:26fa5d6a-4234-50a7-afd7-a3392d96c048, ext:psp_a:dup_psp_20260125_JPY_c02, ext:psp_a:psp_20260125_JPY_c01, ext:psp_a:psp_20260125_JPY_c02, ext:psp_a:psp_20260125_JPY_f01, ext:psp_a:psp_20260125_JPY_p01, ext:psp_a:psp_amb_20260125_jpy_081 error=— truncated=false
5. `search_external_records` refs=batch:26fa5d6a-4234-50a7-afd7-a3392d96c048, ext:psp_a:psp_amb_20260125_jpy_081 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `escalate` refs=— error=invalid_arguments truncated=false
11. `escalate` refs=— error=invalid_arguments truncated=false
12. `escalate` refs=— error=invalid_arguments truncated=false
13. `escalate` refs=— error=invalid_arguments truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false

### 19687790-3eed-5ad9-967d-e1d54f9a3ed0

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:19687790-3eed-5ad9-967d-e1d54f9a3ed0 agent_run:94fd25d4-cd30-40c8-895d-e899a9811ad6`

Proposal: none

Steps:

1. `get_case` refs=case:74a4c1c9-b7ad-518e-8c14-e45252c16a80, ext:psp_a:psp_amb_20260124_usd_079 error=— truncated=false
2. `lookup_external_record` refs=batch:f42be488-de8a-53b8-8cca-9c20ecbe2c59, ext:psp_a:psp_amb_20260124_usd_079 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:f42be488-de8a-53b8-8cca-9c20ecbe2c59, ext:psp_a:psp_20260124_USD_c01, ext:psp_a:psp_20260124_USD_c02, ext:psp_a:psp_20260124_USD_f01, ext:psp_a:psp_20260124_USD_p01, ext:psp_a:psp_20260124_USD_r01, ext:psp_a:psp_amb_20260124_usd_079 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:f42be488-de8a-53b8-8cca-9c20ecbe2c59, ext:psp_a:psp_amb_20260124_usd_079 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:29f2be61-4ceb-510d-bb05-d5257604df7a error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:97e1dbb7-062b-501a-b9a1-7e5b4153e576 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:1d25a50b-b435-5e10-9140-31a7902ec921 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:b1880196-3e08-51e5-acf4-cdee43011ef7 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:89eba230-bc95-52fd-a16d-b1c5853c83e7 error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 2ab72078-543f-5be0-9cf9-a90dd081b685

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:2ab72078-543f-5be0-9cf9-a90dd081b685 agent_run:453bae4d-e4e2-4a9f-93e4-9e461e08e76e`

Proposal: none

Steps:

1. `get_case` refs=case:eff4915c-9cbd-5ed0-a1d7-4baad2482d81, ext:psp_a:psp_amb_20260127_eur_088 error=— truncated=false
2. `lookup_external_record` refs=batch:2bce331e-4c0d-59bc-8812-07ebba06a8f6, ext:psp_a:psp_amb_20260127_eur_088 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:2bce331e-4c0d-59bc-8812-07ebba06a8f6, ext:psp_a:psp_20260127_EUR_c01, ext:psp_a:psp_20260127_EUR_c02, ext:psp_a:psp_20260127_EUR_f01, ext:psp_a:psp_20260127_EUR_p01, ext:psp_a:psp_amb_20260127_eur_088 error=— truncated=false
5. `search_external_records` refs=batch:2bce331e-4c0d-59bc-8812-07ebba06a8f6, ext:psp_a:psp_amb_20260127_eur_088 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:5e9c0d1a-90ad-5261-af25-eecb66e55176 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:31bd69bc-6c5d-581e-9443-637d4dcb2b12 error=— truncated=false
10. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 2adfb8a6-ab32-5fe7-b6d6-acd282edd269

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:2adfb8a6-ab32-5fe7-b6d6-acd282edd269 agent_run:3561c183-10a8-403c-9e18-5b02af7858f3`

Proposal: none

Steps:

1. `get_case` refs=case:2796791b-3d12-53c6-a0f7-693c62168917, ext:psp_a:psp_amb_20260121_sek_066 error=— truncated=false
2. `lookup_external_record` refs=batch:d4ce90c2-bd89-5c42-99cf-b896f31c46d2, ext:psp_a:psp_amb_20260121_sek_066 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:d4ce90c2-bd89-5c42-99cf-b896f31c46d2, ext:psp_a:psp_20260121_SEK_c01, ext:psp_a:psp_20260121_SEK_c02, ext:psp_a:psp_20260121_SEK_f01, ext:psp_a:psp_20260121_SEK_p01, ext:psp_a:psp_amb_20260121_sek_066 error=— truncated=false
5. `search_external_records` refs=batch:d4ce90c2-bd89-5c42-99cf-b896f31c46d2, ext:psp_a:psp_amb_20260121_sek_066 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=batch:d4ce90c2-bd89-5c42-99cf-b896f31c46d2, ext:psp_a:psp_amb_20260121_sek_066 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:1c83a889-896c-583e-a1c2-c9ec79f54574 error=— truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:fce61075-7ac2-5655-ad6a-9a22cdda67df error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:77a7ab24-b576-562e-81c1-1168b2789ede error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:62fff001-5b85-530b-8a95-405dc5424d22 error=— truncated=false

### 2b0fe205-30c6-50b0-971b-9f9051206fe5

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:2b0fe205-30c6-50b0-971b-9f9051206fe5 agent_run:5119ec58-bfa1-40c0-beb2-528a71a7c973`

Proposal: none

Steps:

1. `get_case` refs=case:840f2cfd-fdcd-507f-afd8-498a2207d134, ext:psp_a:psp_amb_20260127_sek_090 error=— truncated=false
2. `lookup_external_record` refs=batch:2180c6cd-e36a-5771-bd69-e0043dc353af, ext:psp_a:psp_amb_20260127_sek_090 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:2180c6cd-e36a-5771-bd69-e0043dc353af, ext:psp_a:psp_20260127_SEK_c01, ext:psp_a:psp_20260127_SEK_f01, ext:psp_a:psp_20260127_SEK_p01, ext:psp_a:psp_amb_20260127_sek_090 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:2180c6cd-e36a-5771-bd69-e0043dc353af, ext:psp_a:psp_amb_20260127_sek_090 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `escalate` refs=— error=invalid_arguments truncated=false
10. `escalate` refs=— error=invalid_arguments truncated=false
11. `escalate` refs=— error=invalid_arguments truncated=false
12. `escalate` refs=— error=invalid_arguments truncated=false
13. `escalate` refs=— error=invalid_arguments truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false

### 35c9f2da-02f6-5476-8c6b-8a82046c3058

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:35c9f2da-02f6-5476-8c6b-8a82046c3058 agent_run:da068295-806f-4983-b429-e6247a3a1dd0`

Proposal: none

> I investigated the case and the full settlement batch. Here's what I found before deciding:
> 
> - **Break**: single 'external_only' break, USD, delta 0, referencing 'ext:psp_a:psp_amb_20260121_usd_067' (

Steps:

1. `get_case` refs=case:111bffb2-ddb0-5a7a-a034-e55e2195290f, ext:psp_a:psp_amb_20260121_usd_067 error=— truncated=false
2. `lookup_external_record` refs=batch:3e37ab5f-5d0c-5b73-8f5b-7835a6bc48ae, ext:psp_a:psp_amb_20260121_usd_067 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:3e37ab5f-5d0c-5b73-8f5b-7835a6bc48ae, ext:psp_a:psp_amb_20260121_usd_067 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:3e37ab5f-5d0c-5b73-8f5b-7835a6bc48ae, ext:psp_a:psp_20260121_USD_c01, ext:psp_a:psp_20260121_USD_c02, ext:psp_a:psp_20260121_USD_f01, ext:psp_a:psp_20260121_USD_p01, ext:psp_a:psp_amb_20260121_usd_067 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:4b46f360-66a3-509f-8772-5b1797405dca error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:48f78e83-601f-5d74-b2f6-c9c3b3c55463 error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:cee2938e-1fec-5aba-8230-23b66a480ba6 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:765cba51-d76f-5557-9e0b-dc82282279b2 error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### 35fbb6e4-131b-5b32-8aeb-99a446235e1d

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:35fbb6e4-131b-5b32-8aeb-99a446235e1d agent_run:77171b03-e462-42bf-8b5b-fac6cc472dfd`

Proposal: none

Steps:

1. `get_case` refs=case:86b5e4ae-962c-5dff-9046-6a3ab801d3d9, ext:psp_a:psp_amb_20260122_usd_071 error=— truncated=false
2. `lookup_external_record` refs=batch:d5140e2d-1aee-5621-8565-2b9f61cfb87e, ext:psp_a:psp_amb_20260122_usd_071 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:d5140e2d-1aee-5621-8565-2b9f61cfb87e, ext:psp_a:dup_psp_20260122_USD_c02, ext:psp_a:psp_20260122_USD_c01, ext:psp_a:psp_20260122_USD_c02, ext:psp_a:psp_20260122_USD_f01, ext:psp_a:psp_20260122_USD_p01, ext:psp_a:psp_20260122_USD_r01, ext:psp_a:psp_amb_20260122_usd_071 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=batch:d5140e2d-1aee-5621-8565-2b9f61cfb87e, ext:psp_a:psp_amb_20260122_usd_071 error=— truncated=false
7. `get_history` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:b01194b0-8e71-5a06-8af7-26febf97755f error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:ff465d1a-d2de-5d1e-a8a3-082b07f6fce6 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:566be45d-dc29-5876-8413-3def89c95953 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:bc91c3cd-f26a-54be-b6dd-73f449878b2b error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:19c3a9f8-eaaf-5e64-8cd5-443fa86ad9be error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 418da0b0-0441-55e9-b9f3-22d8e23be226

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:418da0b0-0441-55e9-b9f3-22d8e23be226 agent_run:b5f99078-4c8f-4620-9908-ce0b07de45e2`

Proposal: none

Steps:

1. `get_case` refs=case:f9132ba9-38a8-58f7-a8e3-e20732d61f5c, ext:psp_a:psp_amb_20260122_sek_070 error=— truncated=false
2. `lookup_external_record` refs=batch:2f9d6fa2-6e9f-5f17-9157-4a9875b5bd9d, ext:psp_a:psp_amb_20260122_sek_070 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:2f9d6fa2-6e9f-5f17-9157-4a9875b5bd9d, ext:psp_a:psp_20260122_SEK_c01, ext:psp_a:psp_20260122_SEK_c02, ext:psp_a:psp_20260122_SEK_f01, ext:psp_a:psp_20260122_SEK_p01, ext:psp_a:psp_20260122_SEK_r01, ext:psp_a:psp_amb_20260122_sek_070 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=batch:2f9d6fa2-6e9f-5f17-9157-4a9875b5bd9d, ext:psp_a:psp_amb_20260122_sek_070 error=— truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:e3e606f0-fe3b-5cd4-86cc-b286bcd225e3 error=— truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:454e78f4-9bf7-5125-9c79-8bc368a8f547 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:d38590bb-3986-59f5-9dc1-48cf0c49e0a0 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:9c97f43d-6ad0-5845-9961-ad7d41475e6d error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:bbcce839-5ad2-5195-8d16-7a2a1a60803e error=— truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 519b9e7f-2686-5261-a87d-3889b1b970a8

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:519b9e7f-2686-5261-a87d-3889b1b970a8 agent_run:7cd4993b-ec3d-40a0-ace1-5572f530d7c8`

Proposal: none

Steps:

1. `get_case` refs=case:f246b531-d6ab-5ba2-9a10-b6809ead8507, ext:psp_a:psp_amb_20260127_jpy_089 error=— truncated=false
2. `lookup_external_record` refs=batch:1b9b35e3-98d8-5c06-8559-2d989c05a1ca, ext:psp_a:psp_amb_20260127_jpy_089 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=batch:1b9b35e3-98d8-5c06-8559-2d989c05a1ca, ext:psp_a:psp_amb_20260127_jpy_089 error=— truncated=false
5. `get_settlement_batch` refs=batch:1b9b35e3-98d8-5c06-8559-2d989c05a1ca, ext:psp_a:dup_psp_20260127_JPY_c02, ext:psp_a:psp_20260127_JPY_c01, ext:psp_a:psp_20260127_JPY_c02, ext:psp_a:psp_20260127_JPY_f01, ext:psp_a:psp_20260127_JPY_p01, ext:psp_a:psp_amb_20260127_jpy_089 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:c3f550d2-15dc-57a1-9878-6d069426e8bd error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:cfd9f8f7-2308-5de5-a828-b5774a9bbf25 error=— truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `search_external_records` refs=batch:1b9b35e3-98d8-5c06-8559-2d989c05a1ca, ext:psp_a:psp_amb_20260127_jpy_089 error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:9d9e4719-568a-59f9-84e3-96428ae0f6bf error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:3e648803-981b-5b80-9438-078a17d73633 error=— truncated=false

### 6f4ce7f2-5e46-5a07-a26e-67b9ad10c519

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:6f4ce7f2-5e46-5a07-a26e-67b9ad10c519 agent_run:618cfab9-3a70-43e6-8b0d-55b10a22a480`

Proposal: none

Steps:

1. `get_case` refs=case:4ac793dc-3c11-533c-99c0-6d78d62c4a3b, ext:psp_a:psp_amb_20260124_eur_076 error=— truncated=false
2. `lookup_external_record` refs=batch:b10a87ed-d584-599f-9035-61cfff7acbf5, ext:psp_a:psp_amb_20260124_eur_076 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:b10a87ed-d584-599f-9035-61cfff7acbf5, ext:psp_a:psp_amb_20260124_eur_076 error=— truncated=false
6. `get_settlement_batch` refs=batch:b10a87ed-d584-599f-9035-61cfff7acbf5, ext:psp_a:psp_20260124_EUR_c01, ext:psp_a:psp_20260124_EUR_c02, ext:psp_a:psp_20260124_EUR_f01, ext:psp_a:psp_20260124_EUR_p01, ext:psp_a:psp_20260124_EUR_r01, ext:psp_a:psp_amb_20260124_eur_076 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:f7d06120-ff48-5a50-bc8a-b3d6b2a8eaaf error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:e5351c7f-4177-5692-ba2b-162a2f1b8bee error=— truncated=false
11. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
12. `search_external_records` refs=batch:b10a87ed-d584-599f-9035-61cfff7acbf5, ext:psp_a:psp_amb_20260124_eur_076 error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:4dabdd60-f34e-5484-8c5b-5b85baabe821 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:19254d8e-d3de-5973-a330-c294bdf514da error=— truncated=false

### 74785a1b-a234-5a44-9d0b-8f5f88da9099

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:74785a1b-a234-5a44-9d0b-8f5f88da9099 agent_run:d5f5f2f3-90dd-444b-bff2-e9b7782d5c08`

Proposal: none

Steps:

1. `get_case` refs=case:d3eed761-4cea-59ea-8f27-5454235f1820, ext:psp_a:psp_amb_20260124_jpy_077 error=— truncated=false
2. `lookup_external_record` refs=batch:23343247-4bc9-54fb-9d0e-1d42d9988347, ext:psp_a:psp_amb_20260124_jpy_077 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:23343247-4bc9-54fb-9d0e-1d42d9988347, ext:psp_a:psp_20260124_JPY_c01, ext:psp_a:psp_20260124_JPY_c02, ext:psp_a:psp_20260124_JPY_f01, ext:psp_a:psp_20260124_JPY_p01, ext:psp_a:psp_20260124_JPY_r01, ext:psp_a:psp_amb_20260124_jpy_077 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:23343247-4bc9-54fb-9d0e-1d42d9988347, ext:psp_a:psp_amb_20260124_jpy_077 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:7a92110f-8162-511e-8b7d-e0b762a2f0ca error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:44ad94d6-f7a6-5a71-aefc-b286265aba26 error=— truncated=false
13. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:192aa43a-c810-5bb6-8f76-eee1264460bb error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:6bde575f-2417-5b3b-ad36-34c1ae2613e3 error=— truncated=false

### 856d48ce-a58b-59dc-9b9d-9289ccb6f04f

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:856d48ce-a58b-59dc-9b9d-9289ccb6f04f agent_run:40847ede-d103-4b2c-894e-7c68ee8590c7`

Proposal: none

Steps:

1. `get_case` refs=case:0aba2fba-3fb0-51a9-8991-7cadb7a32001, ext:psp_a:psp_amb_20260126_usd_087 error=— truncated=false
2. `lookup_external_record` refs=batch:18c06a55-b882-5b7b-819a-a68b1698c104, ext:psp_a:psp_amb_20260126_usd_087 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:18c06a55-b882-5b7b-819a-a68b1698c104, ext:psp_a:psp_amb_20260126_usd_087 error=— truncated=false
7. `get_settlement_batch` refs=batch:18c06a55-b882-5b7b-819a-a68b1698c104, ext:psp_a:psp_20260126_USD_c01, ext:psp_a:psp_20260126_USD_c02, ext:psp_a:psp_20260126_USD_f01, ext:psp_a:psp_20260126_USD_p01, ext:psp_a:psp_20260126_USD_r01, ext:psp_a:psp_amb_20260126_usd_087 error=— truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `search_external_records` refs=batch:18c06a55-b882-5b7b-819a-a68b1698c104, ext:psp_a:psp_amb_20260126_usd_087 error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:1478b313-6cbe-5ff2-a093-2fd61b36adf8 error=— truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### 8cf8086b-a731-5ccd-95b8-a3d224e42202

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8cf8086b-a731-5ccd-95b8-a3d224e42202 agent_run:361b34a9-9a94-49fa-8edb-bce2983edd08`

Proposal: none

Steps:

1. `get_case` refs=case:85cabe8f-003a-5313-8e8f-38732257fa91, ext:psp_a:psp_amb_20260125_usd_083 error=— truncated=false
2. `lookup_external_record` refs=batch:864d532b-c9a8-5cb5-86f4-8bc2fd294733, ext:psp_a:psp_amb_20260125_usd_083 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:864d532b-c9a8-5cb5-86f4-8bc2fd294733, ext:psp_a:psp_amb_20260125_usd_083 error=— truncated=false
6. `get_settlement_batch` refs=batch:864d532b-c9a8-5cb5-86f4-8bc2fd294733, ext:psp_a:psp_20260125_USD_f01, ext:psp_a:psp_20260125_USD_p01, ext:psp_a:psp_amb_20260125_usd_083 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:d9a594b4-e3ae-5e46-bf68-863247dc3c66 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:22f28057-ad3a-5038-9d50-a7c11c1ece55 error=— truncated=false
9. `search_external_records` refs=batch:864d532b-c9a8-5cb5-86f4-8bc2fd294733, ext:psp_a:psp_amb_20260125_usd_083 error=— truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### 8e832cdb-69e7-50bf-b26b-d1ed9d51c92f

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8e832cdb-69e7-50bf-b26b-d1ed9d51c92f agent_run:575b0152-cec2-485f-a873-d1c1e106f8d3`

Proposal: none

Steps:

1. `get_case` refs=case:c973a723-3d1f-5d1a-8f51-c7b58f21c83c, ext:psp_a:psp_amb_20260124_sek_078 error=— truncated=false
2. `lookup_external_record` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_amb_20260124_sek_078 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_20260124_SEK_c01, ext:psp_a:psp_20260124_SEK_c02, ext:psp_a:psp_20260124_SEK_f01, ext:psp_a:psp_20260124_SEK_p01, ext:psp_a:psp_20260124_SEK_r01, ext:psp_a:psp_amb_20260124_sek_078 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_amb_20260124_sek_078 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:4316fd69-4574-5c96-9718-b83123723324 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:a993f7a2-f436-5d0e-bcbb-e4155d041d06 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:8bee424c-9292-53ca-b7a3-edaf97a6c96c error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:8b965542-2ec7-5799-9d9a-0d986bdd490f error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:f5e9a833-11f3-5c7a-ac61-17bdb6652f42 error=— truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### ac85e046-2776-5471-b0eb-f782e78319fd

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:ac85e046-2776-5471-b0eb-f782e78319fd agent_run:b07cc2dc-6a64-48d2-9c96-4285785f566f`

Proposal: none

Steps:

1. `get_case` refs=case:5541b9b8-9c1c-555f-b4ab-b85401797d46, ext:psp_a:psp_amb_20260125_eur_080 error=— truncated=false
2. `lookup_external_record` refs=batch:760ed446-ca8b-56f2-9592-4792b822b1e6, ext:psp_a:psp_amb_20260125_eur_080 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:760ed446-ca8b-56f2-9592-4792b822b1e6, ext:psp_a:psp_amb_20260125_eur_080 error=— truncated=false
5. `get_settlement_batch` refs=batch:760ed446-ca8b-56f2-9592-4792b822b1e6, ext:psp_a:psp_20260125_EUR_c01, ext:psp_a:psp_20260125_EUR_c02, ext:psp_a:psp_20260125_EUR_f01, ext:psp_a:psp_20260125_EUR_p01, ext:psp_a:psp_amb_20260125_eur_080 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:00ab6ee4-e1d9-507f-a4c3-f22c0d666bff error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:5ea875f0-15d1-540d-a13e-479577f7a3e8 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:c7265865-c13e-5091-ad22-6987808eb24a error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:f4c46c0b-0dba-5c9e-af84-4e0f95cacee1 error=— truncated=false
15. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false

### bfbb3713-6037-53e3-901b-0b0a82165191

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:bfbb3713-6037-53e3-901b-0b0a82165191 agent_run:9a22bec9-80f8-44c1-a788-7eb338f99033`

Proposal: none

> I have gathered the case, the external record, the settlement batch, the ledger counterparts for every other batch member, and the fee schedule. Let me summarize what I found before the handoff decisi

Steps:

1. `get_case` refs=case:16a19351-b23f-5a55-b434-6cffafb7e097, ext:psp_a:psp_amb_20260123_usd_075 error=— truncated=false
2. `lookup_external_record` refs=batch:c5c7c6b0-f3dc-5a3f-a67b-20e437d5f8a3, ext:psp_a:psp_amb_20260123_usd_075 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:c5c7c6b0-f3dc-5a3f-a67b-20e437d5f8a3, ext:psp_a:psp_20260123_USD_c01, ext:psp_a:psp_20260123_USD_c02, ext:psp_a:psp_20260123_USD_f01, ext:psp_a:psp_20260123_USD_p01, ext:psp_a:psp_amb_20260123_usd_075 error=— truncated=false
6. `search_external_records` refs=batch:c5c7c6b0-f3dc-5a3f-a67b-20e437d5f8a3, ext:psp_a:psp_amb_20260123_usd_075 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:b97d0493-6549-52cd-bf49-cb5d68f2a154 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:95731cc9-2bf2-5359-b65c-0ed8d0603212 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:47c011d2-fba3-5ffd-b6b0-e2b35d7596ed error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:c99fbab4-4df4-57b7-91d8-c3779ea743e0 error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### c993912a-e50d-5a45-aad7-034b28799f62

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:c993912a-e50d-5a45-aad7-034b28799f62 agent_run:c65c438a-e928-4dcb-bcbb-5e64622ac606`

Proposal: none

Steps:

1. `get_case` refs=case:0f2fa354-d653-52e8-843a-19015516c2a9, ext:psp_a:psp_amb_20260126_jpy_085 error=— truncated=false
2. `lookup_external_record` refs=batch:dcfa0f22-07ce-51ba-9ab9-5975638e6359, ext:psp_a:psp_amb_20260126_jpy_085 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:dcfa0f22-07ce-51ba-9ab9-5975638e6359, ext:psp_a:psp_20260126_JPY_c01, ext:psp_a:psp_20260126_JPY_c02, ext:psp_a:psp_20260126_JPY_f01, ext:psp_a:psp_20260126_JPY_p01, ext:psp_a:psp_20260126_JPY_r01, ext:psp_a:psp_amb_20260126_jpy_085 error=— truncated=false
6. `search_external_records` refs=batch:dcfa0f22-07ce-51ba-9ab9-5975638e6359, ext:psp_a:psp_amb_20260126_jpy_085 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:909f7389-0206-505c-8f06-969a81093249 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:2bb060b2-9b8c-5330-963f-212e4838591f error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:5c860e57-362d-50bc-b02b-f5569aedbf20 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:7fcaad9f-4376-5c04-aa61-7eba0c922f3a error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:cfcbf285-5f7e-58ab-85c0-ee37198948c3 error=— truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### cfcc0d94-24d6-516b-b7ca-4a48f20c3a09

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:cfcc0d94-24d6-516b-b7ca-4a48f20c3a09 agent_run:fd4d6d40-d739-42ec-8370-dafa910b8731`

Proposal: none

Steps:

1. `get_case` refs=case:e222e21b-7926-50c3-8af5-6ece0689c5f5, ext:psp_a:psp_amb_20260122_eur_068 error=— truncated=false
2. `lookup_external_record` refs=batch:c32ec414-1975-59d2-81d3-0be5cb033e40, ext:psp_a:psp_amb_20260122_eur_068 error=— truncated=false
3. `get_settlement_batch` refs=batch:c32ec414-1975-59d2-81d3-0be5cb033e40, ext:psp_a:psp_20260122_EUR_c01, ext:psp_a:psp_20260122_EUR_c02, ext:psp_a:psp_20260122_EUR_f01, ext:psp_a:psp_20260122_EUR_p01, ext:psp_a:psp_20260122_EUR_r01, ext:psp_a:psp_amb_20260122_eur_068 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:c32ec414-1975-59d2-81d3-0be5cb033e40, ext:psp_a:psp_amb_20260122_eur_068 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:b8e20133-b37b-53a3-b303-8f9b4257448d error=— truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:a0276e41-63a3-57aa-b5fc-5f051e890e3c error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:e2c23510-1439-584f-b66e-838ba9afb463 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:738d683d-6a50-5e86-8b4a-8b1841a71392 error=— truncated=false

### d7e0a4bf-2f67-5e98-9dcc-25ef997c3c90

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:d7e0a4bf-2f67-5e98-9dcc-25ef997c3c90 agent_run:7606fc48-3294-4a1f-ba16-190ea9aec937`

Proposal: none

Steps:

1. `get_case` refs=case:ac5d1967-9bcc-5e92-bb16-d39f615a23ea, ext:psp_a:psp_amb_20260123_eur_072 error=— truncated=false
2. `lookup_external_record` refs=batch:cb8410bb-52cb-5f9c-b2d9-f50bbcfe3f0e, ext:psp_a:psp_amb_20260123_eur_072 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:cb8410bb-52cb-5f9c-b2d9-f50bbcfe3f0e, ext:psp_a:psp_amb_20260123_eur_072 error=— truncated=false
5. `get_settlement_batch` refs=batch:cb8410bb-52cb-5f9c-b2d9-f50bbcfe3f0e, ext:psp_a:psp_20260123_EUR_c02, ext:psp_a:psp_20260123_EUR_f01, ext:psp_a:psp_20260123_EUR_p01, ext:psp_a:psp_amb_20260123_eur_072 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=batch:cb8410bb-52cb-5f9c-b2d9-f50bbcfe3f0e, ext:psp_a:psp_amb_20260123_eur_072 error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:223e207a-4469-5f04-aa28-d55e4579c93f error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:bd677c25-3f42-5380-875a-998bec79f11d error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:3ad5e959-6c0d-5f96-a2ac-3157224a1be3 error=— truncated=false
15. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false

### e26f338d-5fa0-5899-a242-2bb53d9d615b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:e26f338d-5fa0-5899-a242-2bb53d9d615b agent_run:bedce06a-dfc7-4f06-b014-07ba84f22ad2`

Proposal: none

Steps:

1. `get_case` refs=case:e2d3aad6-f783-5a68-b646-41589477e90b, ext:psp_a:psp_amb_20260123_sek_074 error=— truncated=false
2. `lookup_external_record` refs=batch:aee56c63-eccf-5618-9bb2-efd13c6bd871, ext:psp_a:psp_amb_20260123_sek_074 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:aee56c63-eccf-5618-9bb2-efd13c6bd871, ext:psp_a:psp_20260123_SEK_c01, ext:psp_a:psp_20260123_SEK_c02, ext:psp_a:psp_20260123_SEK_f01, ext:psp_a:psp_20260123_SEK_p01, ext:psp_a:psp_amb_20260123_sek_074 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:aee56c63-eccf-5618-9bb2-efd13c6bd871, ext:psp_a:psp_amb_20260123_sek_074 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:b1cfc58b-272a-5f1a-bd54-36a2fc67ee50 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:3eecd5df-4a49-5a5c-bf25-8df370f4860b error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:5bf6ec09-3859-5491-b02d-463fff11fbd9 error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### e5ae812f-8b9f-542a-9546-6f2d9003b51d

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:e5ae812f-8b9f-542a-9546-6f2d9003b51d agent_run:a6fd0a00-93c0-4a06-9306-041f68fb1733`

Proposal: none

Steps:

1. `get_case` refs=case:a570764e-656c-5639-903e-91d16f29009b, ext:psp_a:psp_amb_20260122_jpy_069 error=— truncated=false
2. `lookup_external_record` refs=batch:3d3ffe13-ca15-5cd3-a35f-4b07ce341114, ext:psp_a:psp_amb_20260122_jpy_069 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:3d3ffe13-ca15-5cd3-a35f-4b07ce341114, ext:psp_a:psp_amb_20260122_jpy_069 error=— truncated=false
6. `get_settlement_batch` refs=batch:3d3ffe13-ca15-5cd3-a35f-4b07ce341114, ext:psp_a:psp_20260122_JPY_c02, ext:psp_a:psp_20260122_JPY_f01, ext:psp_a:psp_20260122_JPY_p01, ext:psp_a:psp_20260122_JPY_r01, ext:psp_a:psp_amb_20260122_jpy_069 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:e118b710-be85-5e21-aa4e-b06e6b066abb error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:ac15404f-e7eb-5412-ae37-c97c68cb3f79 error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:4ec52f6f-7613-5e4b-9989-5e9b5b96d0aa error=— truncated=false

### f428077b-ae34-5f74-8ce7-8e5dc4801282

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f428077b-ae34-5f74-8ce7-8e5dc4801282 agent_run:959ecbb0-cb0e-4753-bcca-d39ad805860b`

Proposal: none

Steps:

1. `get_case` refs=case:29a4fb96-5ed1-5b7c-a766-56a3d7f2be5d, ext:psp_a:psp_amb_20260120_sek_062 error=— truncated=false
2. `lookup_external_record` refs=batch:95b6f20e-8892-5bae-ad50-dd5e7e332e17, ext:psp_a:psp_amb_20260120_sek_062 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:95b6f20e-8892-5bae-ad50-dd5e7e332e17, ext:psp_a:psp_20260120_SEK_c01, ext:psp_a:psp_20260120_SEK_f01, ext:psp_a:psp_20260120_SEK_p01, ext:psp_a:psp_20260120_SEK_r01, ext:psp_a:psp_amb_20260120_sek_062 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:95b6f20e-8892-5bae-ad50-dd5e7e332e17, ext:psp_a:psp_amb_20260120_sek_062 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:85218d8f-3f17-50ea-a7f5-65177b3f7353 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:ba3c7efd-6031-539d-89c5-0de5d658935e error=— truncated=false
11. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:0d6e5a9e-b9a3-50af-b016-a206fe43d6d3 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:1b783a6c-ff3b-56e3-aea3-8b41ecd72444 error=— truncated=false

### fce25a53-d80f-5f34-871f-fc307d2aff39

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:fce25a53-d80f-5f34-871f-fc307d2aff39 agent_run:e23f68ca-96ea-4bed-994a-e29cf976b15a`

Proposal: none

Steps:

1. `get_case` refs=case:9087533f-9153-56a5-9c9c-008bd43d783d, ext:psp_a:psp_amb_20260120_jpy_061 error=— truncated=false
2. `lookup_external_record` refs=batch:fe02d579-5fdd-5ffd-a628-b12f4fc1c6b2, ext:psp_a:psp_amb_20260120_jpy_061 error=— truncated=false
3. `get_settlement_batch` refs=batch:fe02d579-5fdd-5ffd-a628-b12f4fc1c6b2, ext:psp_a:psp_20260120_JPY_c02, ext:psp_a:psp_20260120_JPY_f01, ext:psp_a:psp_20260120_JPY_p01, ext:psp_a:psp_20260120_JPY_r01, ext:psp_a:psp_amb_20260120_jpy_061 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=batch:fe02d579-5fdd-5ffd-a628-b12f4fc1c6b2, ext:psp_a:psp_amb_20260120_jpy_061 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:add8ce6f-4ac3-5d2d-94e7-9932362ef8bc error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:86d74ecd-9616-5fae-a8dc-4b0845abca06 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:8585ab85-c949-592c-83f4-5786b28c3364 error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `search_external_records` refs=batch:fe02d579-5fdd-5ffd-a628-b12f4fc1c6b2, ext:psp_a:psp_amb_20260120_jpy_061 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:f457a82f-bd9a-57f0-95da-f8ef14f3956c error=— truncated=false

### fe1a1441-09ae-5947-8a83-424316e32d1e

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:fe1a1441-09ae-5947-8a83-424316e32d1e agent_run:0ad2d459-9ba7-426d-971c-3b4841050053`

Proposal: none

Steps:

1. `get_case` refs=case:9cdd7253-69ed-5263-ae60-6e5c335bac4c, ext:psp_a:psp_amb_20260121_jpy_065 error=— truncated=false
2. `lookup_external_record` refs=batch:9947ea8d-3eb1-50de-8b40-e807a010b4cd, ext:psp_a:psp_amb_20260121_jpy_065 error=— truncated=false
3. `get_settlement_batch` refs=batch:9947ea8d-3eb1-50de-8b40-e807a010b4cd, ext:psp_a:dup_psp_20260121_JPY_c02, ext:psp_a:psp_20260121_JPY_c01, ext:psp_a:psp_20260121_JPY_c02, ext:psp_a:psp_20260121_JPY_f01, ext:psp_a:psp_20260121_JPY_p01, ext:psp_a:psp_amb_20260121_jpy_065 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:9947ea8d-3eb1-50de-8b40-e807a010b4cd, ext:psp_a:psp_amb_20260121_jpy_065 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:47f41785-b46e-547a-ae3d-346ec9d4c6f4 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:58c4551c-ac74-5401-b787-d9aba6b9005d error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:8e7c8988-c4bf-5fc5-aef1-0ad7a100b8fe error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:536ec6fb-c531-54ca-9e52-18bcaa86a2ec error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 0e09a402-5fd6-54ac-80d3-11a8c7d6e96f

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:0e09a402-5fd6-54ac-80d3-11a8c7d6e96f agent_run:2d52315f-f6dc-418b-b9f5-e470c5c00fa0`

Proposal: none

Steps:

1. `get_case` refs=case:a189f690-dffb-53cb-a5d9-54c224e757f1, ledger_txn:416f8faa-4982-58ca-8a0f-1297b86d5ed7 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:416f8faa-4982-58ca-8a0f-1297b86d5ed7 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=ledger_txn:416f8faa-4982-58ca-8a0f-1297b86d5ed7 error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:fbef2e27-e0fc-5f86-9404-00ca4bf78379 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:f2c25a45-4e33-588c-b826-786d09afb414 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:1247e0c3-fee2-552a-a071-3348aea3b028 error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_settlement_batch` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `lookup_external_record` refs=— error=not_found truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 140c7b9d-3bf4-5791-b818-3fbaea36969f

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:140c7b9d-3bf4-5791-b818-3fbaea36969f agent_run:dfbe1dda-1780-49f1-9515-d8b0e424e914`

Proposal: none

Steps:

1. `get_case` refs=case:3c89b1a8-73f5-57a0-94c2-fd958c29bed7, ledger_txn:6034a1ef-751d-5f19-aab0-2fe1629a907b error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:6034a1ef-751d-5f19-aab0-2fe1629a907b error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:6034a1ef-751d-5f19-aab0-2fe1629a907b error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=invalid_arguments truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_settlement_batch` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:6034a1ef-751d-5f19-aab0-2fe1629a907b error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 2ca88700-878a-5520-8561-3bc20e3d307e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:2ca88700-878a-5520-8561-3bc20e3d307e agent_run:dce97aef-d9bd-4b08-ab23-ca37e597abc2`

Proposal: none

Steps:

1. `get_case` refs=case:3bc21b43-7ac1-5a2b-8c48-b3c99353eee4, ledger_txn:91e04770-83c0-5dae-b7ae-b82f7cbff3f1 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:91e04770-83c0-5dae-b7ae-b82f7cbff3f1 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:91e04770-83c0-5dae-b7ae-b82f7cbff3f1 error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_settlement_batch` refs=— error=not_found truncated=false
12. `lookup_external_record` refs=— error=not_found truncated=false
13. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 2e2c80bd-a2a4-590f-9d73-b6e96827e445

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:2e2c80bd-a2a4-590f-9d73-b6e96827e445 agent_run:114d723e-1f6d-499e-9660-59ae294f2e79`

Proposal: none

Steps:

1. `get_case` refs=case:1977c700-3299-56c7-8a6f-d22e2ff27879, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
2. `lookup_external_record` refs=batch:efc047f1-6097-58e9-a457-7f186ee51c90, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
3. `get_settlement_batch` refs=batch:efc047f1-6097-58e9-a457-7f186ee51c90, ext:psp_a:psp_20260129_SEK_c01, ext:psp_a:psp_20260129_SEK_c02, ext:psp_a:psp_20260129_SEK_f01, ext:psp_a:psp_20260129_SEK_p01, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=batch:efc047f1-6097-58e9-a457-7f186ee51c90, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:1692167d-6715-514a-8f29-86b1fd87fcd1 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:f2a5e691-0b92-50c3-a897-22fac0d4fd42 error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 34cd9dba-51a6-54e0-82b7-1fa2e57f5741

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:34cd9dba-51a6-54e0-82b7-1fa2e57f5741 agent_run:5ff24a75-eee2-4b61-9a6d-84e53e7c0361`

Proposal: none

Steps:

1. `get_case` refs=case:8e0cb8e6-9b4d-5610-a717-07887e30824c, ledger_txn:9fb3a5b1-8bdc-5dbd-9484-e0461194ead7 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:9fb3a5b1-8bdc-5dbd-9484-e0461194ead7 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `get_settlement_batch` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:9fb3a5b1-8bdc-5dbd-9484-e0461194ead7 error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 391ef844-1a79-5504-95a9-97a1fc7745eb

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:391ef844-1a79-5504-95a9-97a1fc7745eb agent_run:6c6628f7-4e8c-47e6-a4b4-981f88656b94`

Proposal: none

Steps:

1. `get_case` refs=case:bddd7490-f0de-5980-8987-3b616ff07dc7, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
2. `lookup_external_record` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
3. `get_settlement_batch` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:dup_psp_20260128_JPY_c02, ext:psp_a:psp_20260128_JPY_c01, ext:psp_a:psp_20260128_JPY_c02, ext:psp_a:psp_20260128_JPY_f01, ext:psp_a:psp_20260128_JPY_p01, ext:psp_a:psp_20260128_JPY_r01, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:ff314728-9c8e-5f5a-ad48-26a41518b262 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:9ec27bd5-18e5-5444-ae29-b1d580c24680 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:3f98d607-4cd5-5a86-9afc-9bf2435a8743 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:22d3e77d-0d41-54f1-a264-84cd72a6bac8 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:935e403c-442e-5b2a-8b96-6fb462d1108d error=— truncated=false
10. `get_history` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false

### 3a4ebb6b-4be6-5bc1-9092-659c9d614259

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3a4ebb6b-4be6-5bc1-9092-659c9d614259 agent_run:58faa911-ed1f-4896-ab87-85d4f8b92431`

Proposal: none

Steps:

1. `get_case` refs=case:fbba3f78-8d2b-5537-8521-0bdc518a756d, ledger_txn:2571d308-a7ed-5867-9277-ee6530f08edb error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:2571d308-a7ed-5867-9277-ee6530f08edb error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:2571d308-a7ed-5867-9277-ee6530f08edb error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:bd9b7ebe-322d-5c18-a0b6-1301ca32912b error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:65004ea1-a0c9-5eaa-8a20-100e8195d591 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:e3469ed4-fab8-5846-bad9-3abbc3d9a683 error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 483211c5-a8c4-5eff-b549-ad8005d1595d

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:483211c5-a8c4-5eff-b549-ad8005d1595d agent_run:3ef91b81-826f-4076-a6f0-fde3d80df134`

Proposal: none

Steps:

1. `get_case` refs=case:ae5ba618-8852-5f24-a879-6bc71a29d5b4, ledger_txn:b69bd347-1359-5fa4-81b1-cccac85af016 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b69bd347-1359-5fa4-81b1-cccac85af016 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:b69bd347-1359-5fa4-81b1-cccac85af016 error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_settlement_batch` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:f33c7284-4f6d-5fd8-82d9-72d617db6a9c error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:873c839d-0b90-5344-b813-8d4c310c3cfc error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:24d810b5-841c-51a0-9d95-5bd4bf5dfa07 error=— truncated=false

### 4e715c88-321d-59cf-85db-1725b0bbfe3d

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:4e715c88-321d-59cf-85db-1725b0bbfe3d agent_run:41d8d8d1-bd9a-4746-a7e2-0eed39f49bb2`

Proposal: none

Steps:

1. `get_case` refs=case:d5313c5e-f983-5c83-bacf-436a0543f5b3, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
2. `lookup_external_record` refs=batch:3f6629dd-53cf-5020-bbce-f80fa537916e, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:3f6629dd-53cf-5020-bbce-f80fa537916e, ext:psp_a:psp_20260129_USD_c01, ext:psp_a:psp_20260129_USD_c02, ext:psp_a:psp_20260129_USD_f01, ext:psp_a:psp_20260129_USD_p01, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=batch:3f6629dd-53cf-5020-bbce-f80fa537916e, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:985a517a-36fd-5ae5-bed6-dddc6a258398 error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:2b8345f3-eead-5db4-b604-a4ffb0c1c28f error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:5dd86747-2f1b-568f-b22c-950bfa9cf67d error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:ddf1c8df-872c-54d1-ad3f-29fc7f57aa5e error=— truncated=false

### 648f3a91-478a-58e4-9bcc-d2a76731f90e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:648f3a91-478a-58e4-9bcc-d2a76731f90e agent_run:315c6a1f-b050-473e-ac52-fd39219a8e8b`

Proposal: none

Steps:

1. `get_case` refs=case:cd8238ff-3f9c-51ef-9aaf-8ec4e5bdaf43, ledger_txn:f178e2f2-108f-5045-a1b0-5ce662b79521 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:f178e2f2-108f-5045-a1b0-5ce662b79521 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:f178e2f2-108f-5045-a1b0-5ce662b79521 error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:042b24d0-1555-5b8b-9ba9-e14a4161aec3 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:93a40c7f-6f0c-5417-9304-bf8298b1c622 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:41117126-eb5c-54bf-9074-97c77dee4312 error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `search_external_records` refs=— error=invalid_arguments truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 7a8a225c-34c5-51ff-95a2-d310ad6b8527

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:7a8a225c-34c5-51ff-95a2-d310ad6b8527 agent_run:1edeb55d-c6ae-44a7-8801-8675566db2bc`

Proposal: none

Steps:

1. `get_case` refs=case:b87bf206-53ad-5380-a81d-881ecff5df75, ledger_txn:b460046e-0f76-5523-8098-0cdc1a6d6bfe error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b460046e-0f76-5523-8098-0cdc1a6d6bfe error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=ledger_txn:b460046e-0f76-5523-8098-0cdc1a6d6bfe error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `get_settlement_batch` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `lookup_external_record` refs=— error=not_found truncated=false
12. `lookup_external_record` refs=— error=not_found truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:0dd1007c-02f6-533d-b9eb-af5dcec43c8e error=— truncated=false

### 813bf3e3-f7b4-5b01-9aff-ebdfd7cb37b6

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:813bf3e3-f7b4-5b01-9aff-ebdfd7cb37b6 agent_run:b89f2101-dccb-4f22-be26-a0311d6061ce`

Proposal: none

Steps:

1. `get_case` refs=case:71601462-f368-56d1-a23f-a6ebe3802483, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false
2. `lookup_external_record` refs=batch:9647e03b-5cbb-548c-929b-9cfe1e88a995, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false
3. `get_settlement_batch` refs=batch:9647e03b-5cbb-548c-929b-9cfe1e88a995, ext:psp_a:psp_20260131_EUR_c01, ext:psp_a:psp_20260131_EUR_c02, ext:psp_a:psp_20260131_EUR_f01, ext:psp_a:psp_20260131_EUR_p01, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:e94fc405-c22b-5f3c-8760-adc1fde1c8f9 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:29a2b3a9-922f-5dc6-8703-acf72a579dcd error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:bba77ba3-e0fc-537f-8fd4-94b9210f0723 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:d6b4de8f-124c-5b2e-bd98-14f598cd1715 error=— truncated=false
14. `search_external_records` refs=— error=invalid_arguments truncated=false
15. `search_external_records` refs=batch:9647e03b-5cbb-548c-929b-9cfe1e88a995, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false

### 8a35f096-f3aa-5b1f-b3d7-e20e7067310e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8a35f096-f3aa-5b1f-b3d7-e20e7067310e agent_run:5d396d99-cb15-4153-83d6-e6abe8c98781`

Proposal: none

Steps:

1. `get_case` refs=case:9361b67c-8e5f-5460-849e-ddccf477da71, ext:psp_a:psp_cmp_20260131_jpy_105 error=— truncated=false
2. `lookup_external_record` refs=batch:0ae00b74-afe5-558e-b90f-69aae920ebdf, ext:psp_a:psp_cmp_20260131_jpy_105 error=— truncated=false
3. `get_settlement_batch` refs=batch:0ae00b74-afe5-558e-b90f-69aae920ebdf, ext:psp_a:psp_20260131_JPY_c01, ext:psp_a:psp_20260131_JPY_c02, ext:psp_a:psp_20260131_JPY_f01, ext:psp_a:psp_20260131_JPY_p01, ext:psp_a:psp_cmp_20260131_jpy_105 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:0ae00b74-afe5-558e-b90f-69aae920ebdf, ext:psp_a:psp_cmp_20260131_jpy_105 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:ef578700-2b47-509e-bd9c-1c72e5dc6f63 error=— truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:3429da9c-b0c0-5e03-a371-81d3e144ebba error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:d54c9764-5a1e-5c12-9e8c-63801976017d error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:400414e5-a418-513b-b299-5f120a1f3fe8 error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 8e7c8028-16e0-546b-927d-f777854900bf

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8e7c8028-16e0-546b-927d-f777854900bf agent_run:2f145026-caf5-4b3e-8a29-f8b51c9f1c93`

Proposal: none

Steps:

1. `get_case` refs=case:bffd17c3-bea3-54a7-ad67-29f6c354d6f1, ledger_txn:6b4a91a4-aaf9-551b-af98-6845541e7f79 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:6b4a91a4-aaf9-551b-af98-6845541e7f79 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:6b4a91a4-aaf9-551b-af98-6845541e7f79 error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:e752c09f-25d9-5159-98d5-f6e0ac213da8 error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `get_settlement_batch` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:45bb8378-d678-536b-a4a6-a75a8665dab8 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:65e056ec-9c0a-5d58-b79e-5c49ce100df8 error=— truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 980d5931-8a37-5ebc-bf47-4de0aa8b7aec

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:980d5931-8a37-5ebc-bf47-4de0aa8b7aec agent_run:b1735606-f6b7-438d-a564-f4dd1d16ae8c`

Proposal: none

Steps:

1. `get_case` refs=case:6ea324ce-38f0-55fc-b1da-f5db26d31db0, ledger_txn:978271ad-d8e9-592f-bbce-607a0c480961 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:978271ad-d8e9-592f-bbce-607a0c480961 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:978271ad-d8e9-592f-bbce-607a0c480961 error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_settlement_batch` refs=— error=not_found truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:94d2cf82-d662-5850-8889-cee2703de731 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:99c2a4f2-76c2-55a1-aa06-04a94bc10f1d error=— truncated=false

### b16b2fd8-996a-5f0f-ac5a-0536c805130b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b16b2fd8-996a-5f0f-ac5a-0536c805130b agent_run:dbd80453-2e98-48a0-92b3-c31718d653c9`

Proposal: none

Steps:

1. `get_case` refs=case:7dc34ef8-5172-5d39-8d52-c1d20998dcb3, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
2. `lookup_external_record` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_20260130_SEK_c01, ext:psp_a:psp_20260130_SEK_c02, ext:psp_a:psp_20260130_SEK_f01, ext:psp_a:psp_20260130_SEK_p01, ext:psp_a:psp_20260130_SEK_r01, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:490052cb-7af7-5462-a80b-b4d473a1ffc9 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:71477504-bb35-5dfa-9f84-46d2624113f7 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:701b1cd5-5f00-5af7-af77-310ddf15fd49 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:269a80ba-567c-55d6-a7b5-dedb2a4c5186 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:0973ee5f-e89e-594a-b018-d05c37486142 error=— truncated=false
11. `search_external_records` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false

### b6779f43-83a3-54ab-9b72-5688e72d1807

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b6779f43-83a3-54ab-9b72-5688e72d1807 agent_run:0deeceec-75cd-4ef0-a88b-a90eb73e86e5`

Proposal: none

Steps:

1. `get_case` refs=case:410068c5-2044-5a2a-82e1-58d3d001e6e4, ledger_txn:3427f3d6-cd93-5635-bfd5-504473cb2cb1 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:3427f3d6-cd93-5635-bfd5-504473cb2cb1 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:3427f3d6-cd93-5635-bfd5-504473cb2cb1 error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `get_settlement_batch` refs=— error=not_found truncated=false

### b697a6f9-ff28-5844-924d-ac70c10409c3

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b697a6f9-ff28-5844-924d-ac70c10409c3 agent_run:327e4bf7-fa49-4c2d-97ac-2c52b9b589bf`

Proposal: none

Steps:

1. `get_case` refs=case:4f0602d6-e56b-59cf-9c43-b9202e804e0f, ledger_txn:28797395-c90b-5bfa-b01e-baa46d2ce65c error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:28797395-c90b-5bfa-b01e-baa46d2ce65c error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:28797395-c90b-5bfa-b01e-baa46d2ce65c error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `get_settlement_batch` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=invalid_arguments truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### d7765757-149f-516f-8dd2-0a533baf349e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:d7765757-149f-516f-8dd2-0a533baf349e agent_run:00ac5ea5-3eb5-4396-b86f-a05ac22fc205`

Proposal: none

Steps:

1. `get_case` refs=case:9fb42f8e-91d1-51e8-87ff-7f43579c17d4, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
2. `lookup_external_record` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
3. `get_settlement_batch` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_20260130_EUR_c01, ext:psp_a:psp_20260130_EUR_f01, ext:psp_a:psp_20260130_EUR_p01, ext:psp_a:psp_20260130_EUR_r01, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `search_external_records` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:1bdae583-cd11-5927-9649-01bdb44a93d1 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:a811a6e0-5447-5597-9160-00bb56ba0137 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:cc522d3a-ff1f-5483-842d-9b6e2006624a error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:cd685f46-5279-52bd-ae05-4bbfc572b8f0 error=— truncated=false

### dffec028-786b-5d28-b366-cbd31107c031

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:dffec028-786b-5d28-b366-cbd31107c031 agent_run:65b0d0c3-1e5c-4c7b-bf8e-6e24be346881`

Proposal: none

Steps:

1. `get_case` refs=case:f57090e3-d214-57fb-b7b8-40e9cbd52354, ledger_txn:41ca9d20-82a0-5ae5-868d-b80fc7c67959 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:41ca9d20-82a0-5ae5-868d-b80fc7c67959 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:41ca9d20-82a0-5ae5-868d-b80fc7c67959 error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_settlement_batch` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_external_record` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:a9a70769-ba90-5381-acba-16205c6a32df error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:e8495556-787f-5303-85f6-5013aa08d93a error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:a23fe613-0550-590c-b0f4-7dbacca30c1b error=— truncated=false

### e0880907-ccd6-5f67-8264-7fdb1807bfba

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:e0880907-ccd6-5f67-8264-7fdb1807bfba agent_run:d0481260-efc8-44ab-ace5-55d8950ad84a`

Proposal: none

Steps:

1. `get_case` refs=case:81f08f4f-c612-5fd6-beb7-9ccad7ae46d6, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
2. `lookup_external_record` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_20260129_JPY_c01, ext:psp_a:psp_20260129_JPY_f01, ext:psp_a:psp_20260129_JPY_p01, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:e5a889dc-64a0-51fb-aaf4-c2baaae0d0f0 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:773e43fc-6ca8-5c79-9e14-4dca78f1a9ae error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:27cdc170-2908-5fe0-ba02-76d691b7623b error=— truncated=false
9. `search_external_records` refs=batch:3a5fd750-1d1f-5037-8adb-984bade59fb4, ext:bank_x:bnk_20260129_JPY_payout error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `search_external_records` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
14. `get_settlement_batch` refs=batch:3a5fd750-1d1f-5037-8adb-984bade59fb4, ext:bank_x:bnk_20260129_JPY_fee, ext:bank_x:bnk_20260129_JPY_payout error=— truncated=false

### eb6a4609-96a6-5919-8d70-0e3f641c9f53

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:eb6a4609-96a6-5919-8d70-0e3f641c9f53 agent_run:ea6b397f-7871-4d43-8e89-d259039b113a`

Proposal: none

Steps:

1. `get_case` refs=case:29929e61-8fa0-5b2c-a7f5-0bf541230d6a, ledger_txn:1fb8e6e0-1906-53bf-920e-4843fa4e0b62 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1fb8e6e0-1906-53bf-920e-4843fa4e0b62 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:1fb8e6e0-1906-53bf-920e-4843fa4e0b62 error=— truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_settlement_batch` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:4daee17f-5e5a-5450-b74b-22c9ac6ee24c error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:2d6a8b61-75fd-58cf-8781-41bb12b95282 error=— truncated=false

### fca8413a-6ffe-5b4b-984f-57f6c673bd43

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:fca8413a-6ffe-5b4b-984f-57f6c673bd43 agent_run:4716a140-2417-4fc5-a3db-ec7121464365`

Proposal: none

Steps:

1. `get_case` refs=case:4c890144-39cb-5a4c-93c0-9abe6314a9dc, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
2. `lookup_external_record` refs=batch:097499d3-983c-55d7-a945-b9b3fbb41dff, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
3. `get_settlement_batch` refs=batch:097499d3-983c-55d7-a945-b9b3fbb41dff, ext:psp_a:psp_20260128_USD_c01, ext:psp_a:psp_20260128_USD_f01, ext:psp_a:psp_20260128_USD_p01, ext:psp_a:psp_20260128_USD_r01, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=batch:097499d3-983c-55d7-a945-b9b3fbb41dff, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:e84e03f0-09a7-5d50-b779-dd12a1e2f1bb error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:a2f7412b-c264-5a30-97b4-79ccfcbeee19 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:12847b6e-3126-5227-85cb-ae7940808926 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:6600cf52-571c-5d88-b481-03702d33b4df error=— truncated=false

### fe9dfbef-dc2d-58d1-8130-dc2a192e928d

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:fe9dfbef-dc2d-58d1-8130-dc2a192e928d agent_run:72e00e87-41b7-46d2-b66c-eeef7d9c4071`

Proposal: none

Steps:

1. `get_case` refs=case:a2532367-e849-5eb7-af61-0a12f228f45b, ledger_txn:c8971be1-d808-5cb6-aa77-770f5ec245df error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:c8971be1-d808-5cb6-aa77-770f5ec245df error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:c8971be1-d808-5cb6-aa77-770f5ec245df error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_settlement_batch` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:f3914055-14a9-51b1-bbd0-68524df6d7c9 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:45620a75-0e58-527a-a338-06e0a949cd6c error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:79edca66-80e4-5b28-8b92-35f5eea382bb error=— truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 07315221-1311-5e8e-95a5-154a9c52b1b5

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:07315221-1311-5e8e-95a5-154a9c52b1b5 agent_run:440254dc-80e2-40f2-9784-b9299296fcf9`

Proposal: none

Steps:

1. `get_case` refs=case:b096800b-0005-563c-bb42-6a4aff60af05, ext:psp_a:psp_cb_20260206_jpy_129 error=— truncated=false
2. `lookup_external_record` refs=batch:347feabe-46b1-5198-bc79-ad43ed8ee5a6, ext:psp_a:psp_cb_20260206_jpy_129 error=— truncated=false
3. `get_settlement_batch` refs=batch:347feabe-46b1-5198-bc79-ad43ed8ee5a6, ext:psp_a:psp_20260206_JPY_c01, ext:psp_a:psp_20260206_JPY_c02, ext:psp_a:psp_20260206_JPY_f01, ext:psp_a:psp_20260206_JPY_p01, ext:psp_a:psp_cb_20260206_jpy_129 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:ac8c90ee-6971-5598-a499-d56ce2a4cb83 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:1acdc4e4-969e-5c5c-a3e8-ca021332f102 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:b4a8b18a-906a-55ab-ad71-b36c8580d8f2 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:af7e3c6a-f0ad-53fb-956e-c8e807b3b227 error=— truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### 274303e8-1663-5d59-8971-01328bee0938

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:274303e8-1663-5d59-8971-01328bee0938 agent_run:4a2092ce-7b53-4c4b-90cf-deb41f3fde7c`

Proposal: none

Steps:

1. `get_case` refs=case:609e8e14-5131-58d4-a157-64aa77ea0848, ext:psp_a:psp_cb_20260202_jpy_113 error=— truncated=false
2. `lookup_external_record` refs=batch:7405e203-c6dc-5b45-9509-8faa6ebf89b5, ext:psp_a:psp_cb_20260202_jpy_113 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:7405e203-c6dc-5b45-9509-8faa6ebf89b5, ext:psp_a:psp_20260202_JPY_c01, ext:psp_a:psp_20260202_JPY_c02, ext:psp_a:psp_20260202_JPY_f01, ext:psp_a:psp_20260202_JPY_p01, ext:psp_a:psp_cb_20260202_jpy_113 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:89c5d7d4-74a2-5546-82a6-9edf854f2806 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:618b31ba-adc1-5107-bc87-8c554f65945b error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:1e66d0dd-addb-56c7-84f4-06d3252109a1 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:d98a2f1f-b70c-5ce1-8943-1ebecd84d034 error=— truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### 3b9290d1-730c-5d75-abcc-e230148537f3

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3b9290d1-730c-5d75-abcc-e230148537f3 agent_run:eda51228-db47-4b7d-b310-bd9c792412c3`

Proposal: none

Steps:

1. `get_case` refs=case:63e07870-5eed-569a-a1d4-caed29fe96ea, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
2. `lookup_external_record` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:dup_psp_20260201_SEK_c02, ext:psp_a:psp_20260201_SEK_c01, ext:psp_a:psp_20260201_SEK_c02, ext:psp_a:psp_20260201_SEK_f01, ext:psp_a:psp_20260201_SEK_p01, ext:psp_a:psp_20260201_SEK_r01, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:669d2dfc-2877-504a-b3e7-a0b61dfc6074 error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:2e81c889-c399-5df3-9d34-87407fe7f0a4 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:b4c434d5-9b66-5a5c-a19e-25bc51a1c1f0 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:af1195ff-d9f8-5736-9f68-989e9b2b5d1d error=— truncated=false

### 3e3f8731-ea62-5e77-89bf-02d188b1516b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3e3f8731-ea62-5e77-89bf-02d188b1516b agent_run:ea961248-9d0f-4705-a715-8bd63db35e21`

Proposal: none

Steps:

1. `get_case` refs=case:03f7f6de-25f4-5408-b397-8683998f5fac, ext:psp_a:psp_cb_20260201_usd_111 error=— truncated=false
2. `lookup_external_record` refs=batch:d4c47016-2ddc-5bc0-aae6-d8bb4f045e09, ext:psp_a:psp_cb_20260201_usd_111 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:d4c47016-2ddc-5bc0-aae6-d8bb4f045e09, ext:psp_a:psp_20260201_USD_c01, ext:psp_a:psp_20260201_USD_c02, ext:psp_a:psp_20260201_USD_f01, ext:psp_a:psp_20260201_USD_p01, ext:psp_a:psp_20260201_USD_r01, ext:psp_a:psp_cb_20260201_usd_111 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `get_fee_schedule` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:b0d6c2e2-4fe9-5ae5-947c-8990d320fd25 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:a20f4ad0-e3df-58ac-bc95-7d2e2322fc3c error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:67bc3413-01b1-54cd-853f-6808b6aaabc8 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:7d3e793c-0e50-5686-ada3-06bf359f20e2 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:94c6cff5-6477-5ccd-8e6f-fb4f4eb19c00 error=— truncated=false

### 40246b8c-0ce8-5f15-aa86-a0dbd94abed1

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:40246b8c-0ce8-5f15-aa86-a0dbd94abed1 agent_run:4776780b-820d-421a-b3eb-eca2adfaf799`

Proposal: none

Steps:

1. `get_case` refs=case:1c312cad-5752-5e57-b9f9-195d339989ba, ext:psp_a:psp_cb_20260205_jpy_125 error=— truncated=false
2. `lookup_external_record` refs=batch:16601f60-adde-57d3-b948-26cbd486e307, ext:psp_a:psp_cb_20260205_jpy_125 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:16601f60-adde-57d3-b948-26cbd486e307, ext:psp_a:dup_psp_20260205_JPY_c02, ext:psp_a:psp_20260205_JPY_c01, ext:psp_a:psp_20260205_JPY_c02, ext:psp_a:psp_20260205_JPY_f01, ext:psp_a:psp_20260205_JPY_p01, ext:psp_a:psp_20260205_JPY_r01, ext:psp_a:psp_cb_20260205_jpy_125 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=batch:16601f60-adde-57d3-b948-26cbd486e307, ext:psp_a:psp_cb_20260205_jpy_125 error=— truncated=false
8. `get_fee_schedule` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:94035035-fbd3-5024-894e-729e8f769955 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:e128f36e-c479-5fa8-a972-80c46933f880 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:edceae9f-f3e1-5373-8604-3f2c56fd781d error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:dc963d43-60c8-5763-9015-0590378c2334 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:40008a10-7146-593c-845e-ceacf270bc53 error=— truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 413870b4-d50d-5901-8863-ca72cf237962

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:413870b4-d50d-5901-8863-ca72cf237962 agent_run:f59525b2-f43d-40c7-b0de-abf4804b01ad`

Proposal: none

Steps:

1. `get_case` refs=case:4f14fa5c-6a00-520b-87f9-6af3f0d67162, ext:psp_a:psp_cb_20260206_eur_128 error=— truncated=false
2. `lookup_external_record` refs=batch:122615b7-3276-5f38-894a-0b66626a2e9d, ext:psp_a:psp_cb_20260206_eur_128 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:122615b7-3276-5f38-894a-0b66626a2e9d, ext:psp_a:psp_20260206_EUR_c01, ext:psp_a:psp_20260206_EUR_c02, ext:psp_a:psp_20260206_EUR_f01, ext:psp_a:psp_20260206_EUR_p01, ext:psp_a:psp_cb_20260206_eur_128 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:b085a1a3-9d3d-5a08-91ec-379755e45201 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:62160bb3-5d4d-5c7f-afb6-ef50f99eb4bc error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:0a5b2143-38dc-51f1-b394-33d69cf2b0af error=— truncated=false
10. `search_external_records` refs=— error=invalid_arguments truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:335cc1c2-dae4-5309-9d3b-0e6bd2f7a822 error=— truncated=false
12. `search_external_records` refs=batch:122615b7-3276-5f38-894a-0b66626a2e9d, ext:psp_a:psp_cb_20260206_eur_128 error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### 71c3f578-397c-5ab5-8856-6d2e05424100

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:71c3f578-397c-5ab5-8856-6d2e05424100 agent_run:4b4a5e4f-1f8e-4d1d-abac-ddf109cac839`

Proposal: none

Steps:

1. `get_case` refs=case:8f24f9a3-be45-5819-8c68-cdaa2efc01c4, ext:psp_a:psp_cb_20260131_usd_107 error=— truncated=false
2. `lookup_external_record` refs=batch:2ccf6353-10e9-5f91-96fa-4e73a1d35f40, ext:psp_a:psp_cb_20260131_usd_107 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:2ccf6353-10e9-5f91-96fa-4e73a1d35f40, ext:psp_a:psp_20260131_USD_c01, ext:psp_a:psp_20260131_USD_c02, ext:psp_a:psp_20260131_USD_f01, ext:psp_a:psp_20260131_USD_p01, ext:psp_a:psp_cb_20260131_usd_107 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=batch:2ccf6353-10e9-5f91-96fa-4e73a1d35f40, ext:psp_a:psp_cb_20260131_usd_107 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:ac989386-d162-5b41-8ece-d7493f78ddd3 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:726a0b62-aeb3-561b-a32c-8282539f3fa5 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:61dba62c-bedc-57e9-a6e4-9456bfef7904 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:d38956f6-4f40-5302-97b3-4387249c0c6e error=— truncated=false
11. `get_fee_schedule` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 748bad32-9c5c-53b0-80fe-d14533c1dc73

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:748bad32-9c5c-53b0-80fe-d14533c1dc73 agent_run:4dc7ac61-4867-4d1d-80ed-b68ed79701d3`

Proposal: none

Steps:

1. `get_case` refs=case:3e36aef8-9445-5325-a955-20751cc1fa74, ext:psp_a:psp_cb_20260203_sek_118 error=— truncated=false
2. `lookup_external_record` refs=batch:e7d10594-c88f-5eda-bb56-b3e737567463, ext:psp_a:psp_cb_20260203_sek_118 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:e7d10594-c88f-5eda-bb56-b3e737567463, ext:psp_a:dup_psp_20260203_SEK_c02, ext:psp_a:psp_20260203_SEK_c01, ext:psp_a:psp_20260203_SEK_c02, ext:psp_a:psp_20260203_SEK_f01, ext:psp_a:psp_20260203_SEK_p01, ext:psp_a:psp_20260203_SEK_r01, ext:psp_a:psp_cb_20260203_sek_118 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_fee_schedule` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:b0003170-ab0a-5f6e-9dda-46347a93d3db error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:c3cf2b26-dffa-5b51-ab39-db873caf2301 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:0b4e448e-f63c-5cf7-9165-0261c1af935f error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:983e51aa-7a07-5a25-b73a-e3f36fc12c2a error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:6dd5adce-9066-5ea7-b56d-6acbf74a50f0 error=— truncated=false

### 7df021dc-c925-57db-a143-f40598664c38

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:7df021dc-c925-57db-a143-f40598664c38 agent_run:862a5292-4d6e-4533-99d8-9d0f3a5f7edc`

Proposal: none

Steps:

1. `get_case` refs=case:83433249-c85c-58f9-954b-e28653728aaf, ext:psp_a:psp_cb_20260204_sek_122 error=— truncated=false
2. `lookup_external_record` refs=batch:df70e835-a9f9-567e-b34b-12c5e936244a, ext:psp_a:psp_cb_20260204_sek_122 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:df70e835-a9f9-567e-b34b-12c5e936244a, ext:psp_a:dup_psp_20260204_SEK_c01, ext:psp_a:psp_20260204_SEK_c01, ext:psp_a:psp_20260204_SEK_c02, ext:psp_a:psp_20260204_SEK_f01, ext:psp_a:psp_20260204_SEK_p01, ext:psp_a:psp_cb_20260204_sek_122 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_fee_schedule` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:d7dd460e-bfff-5f8b-bc24-991c93a4c34b error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:b8182b5d-a81a-5931-b1ed-8d8a912d60ae error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:50e53fa4-ce8e-5b9d-bb37-79d2a8612f54 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:905a340d-1d11-57c6-8d00-c5d16f09e490 error=— truncated=false

### 975c2ed5-d35a-534d-b2db-94f8e427fb03

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:975c2ed5-d35a-534d-b2db-94f8e427fb03 agent_run:a023707d-5463-4d8f-b015-69c006310d15`

Proposal: none

Steps:

1. `get_case` refs=case:b8f10b22-5934-5b47-aa41-b3b453b951b1, ext:psp_a:psp_cb_20260202_sek_114 error=— truncated=false
2. `lookup_external_record` refs=batch:c2e2c26a-93c1-53d0-afbd-f7deedd93b34, ext:psp_a:psp_cb_20260202_sek_114 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:c2e2c26a-93c1-53d0-afbd-f7deedd93b34, ext:psp_a:psp_20260202_SEK_c01, ext:psp_a:psp_20260202_SEK_c02, ext:psp_a:psp_20260202_SEK_f01, ext:psp_a:psp_20260202_SEK_p01, ext:psp_a:psp_cb_20260202_sek_114 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=invalid_arguments truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:50c7ad65-65b2-5a71-9a15-31ad91a92ced error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:1f846c2a-22f1-529a-b7a1-c3e68562dee2 error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:61b565da-26ec-520b-bb67-a537d2efe501 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:ff6fdba0-a2ad-5c89-9460-73cf3fdae628 error=— truncated=false

### 9a482bcb-0b80-5672-8c6e-f2d0c5725174

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:9a482bcb-0b80-5672-8c6e-f2d0c5725174 agent_run:f43ff30f-1af8-4cac-9f02-2991c32d485a`

Proposal: none

Steps:

1. `get_case` refs=case:a00ab547-0922-50bf-bfcb-1d57eea3a811, ext:psp_a:psp_cb_20260205_sek_126 error=— truncated=false
2. `lookup_external_record` refs=batch:58170205-ed6a-5a0a-92e5-6d9f60406a18, ext:psp_a:psp_cb_20260205_sek_126 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:58170205-ed6a-5a0a-92e5-6d9f60406a18, ext:psp_a:psp_20260205_SEK_c01, ext:psp_a:psp_20260205_SEK_c02, ext:psp_a:psp_20260205_SEK_f01, ext:psp_a:psp_20260205_SEK_p01, ext:psp_a:psp_20260205_SEK_r01, ext:psp_a:psp_cb_20260205_sek_126 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:d594079b-2693-5f21-9c18-5a6367553718 error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:9f46e77f-a92d-5c2f-bd10-a6e87f45e58a error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:376e0d77-2576-578b-b437-37b76fbc213b error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:406d24b6-ea10-5d40-b0ef-d1cb81f1a038 error=— truncated=false
13. `search_external_records` refs=batch:58170205-ed6a-5a0a-92e5-6d9f60406a18, ext:psp_a:psp_cb_20260205_sek_126 error=— truncated=false

### 9fa1f2f1-137f-5c8e-94af-255a547fde09

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:9fa1f2f1-137f-5c8e-94af-255a547fde09 agent_run:64b27414-f2e9-47c8-bbb4-9c73da3b72b8`

Proposal: none

Steps:

1. `get_case` refs=case:d48fe0a7-a31e-5c0c-8ffd-3999b63fa681, ext:psp_a:psp_cb_20260207_usd_135 error=— truncated=false
2. `lookup_external_record` refs=batch:61f626dd-686f-545a-9b64-7211ce8794cf, ext:psp_a:psp_cb_20260207_usd_135 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:61f626dd-686f-545a-9b64-7211ce8794cf, ext:psp_a:dup_psp_20260207_USD_c01, ext:psp_a:psp_20260207_USD_c01, ext:psp_a:psp_20260207_USD_f01, ext:psp_a:psp_20260207_USD_p01, ext:psp_a:psp_20260207_USD_r01, ext:psp_a:psp_cb_20260207_usd_135 error=— truncated=false
6. `search_external_records` refs=batch:61f626dd-686f-545a-9b64-7211ce8794cf, ext:psp_a:psp_cb_20260207_usd_135 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `escalate` refs=— error=invalid_arguments truncated=false
13. `escalate` refs=— error=invalid_arguments truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### ab7ffcd9-2481-50bb-9136-3d772c0eae57

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:ab7ffcd9-2481-50bb-9136-3d772c0eae57 agent_run:7674c012-9f1f-46b6-a278-6595a5581f4f`

Proposal: none

Steps:

1. `get_case` refs=case:dc7333d4-992a-501a-9b22-501bf295fd30, ext:psp_a:psp_cb_20260207_jpy_133 error=— truncated=false
2. `lookup_external_record` refs=batch:bd6d7855-5b43-539b-849d-89c374d04b57, ext:psp_a:psp_cb_20260207_jpy_133 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:bd6d7855-5b43-539b-849d-89c374d04b57, ext:psp_a:psp_20260207_JPY_c01, ext:psp_a:psp_20260207_JPY_f01, ext:psp_a:psp_20260207_JPY_p01, ext:psp_a:psp_20260207_JPY_r01, ext:psp_a:psp_cb_20260207_jpy_133 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `escalate` refs=— error=invalid_arguments truncated=false
12. `escalate` refs=— error=invalid_arguments truncated=false
13. `escalate` refs=— error=invalid_arguments truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### bae018ed-0c19-585e-9cc6-9cfc27aa1b9d

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:bae018ed-0c19-585e-9cc6-9cfc27aa1b9d agent_run:13d1cf6a-7f23-4491-a565-aefd74ca5d65`

Proposal: none

Steps:

1. `get_case` refs=case:e8a9bccf-6c67-5c51-b584-65cb9839b556, ext:psp_a:psp_cb_20260204_eur_120 error=— truncated=false
2. `lookup_external_record` refs=batch:053232c0-b859-5ce4-b5e9-9562656b444d, ext:psp_a:psp_cb_20260204_eur_120 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:053232c0-b859-5ce4-b5e9-9562656b444d, ext:psp_a:psp_20260204_EUR_c02, ext:psp_a:psp_20260204_EUR_f01, ext:psp_a:psp_20260204_EUR_p01, ext:psp_a:psp_cb_20260204_eur_120 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=batch:053232c0-b859-5ce4-b5e9-9562656b444d, ext:psp_a:psp_cb_20260204_eur_120 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:622b7dd3-0f04-5feb-a890-9a98c0bfda0a error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:5046e006-52e9-5c59-be90-055857b04416 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:64889545-cc7e-5d56-949b-e32e4618bf42 error=— truncated=false
14. `get_fee_schedule` refs=— error=not_found truncated=false
15. `search_external_records` refs=— error=— truncated=false

### bdb039db-03f6-5149-beba-ec728674f084

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:bdb039db-03f6-5149-beba-ec728674f084 agent_run:de3802c4-780c-4db3-8795-42a8b2ef2d92`

Proposal: none

Steps:

1. `get_case` refs=case:ebee29aa-8d2a-56d9-9a60-58ed5852cea1, ext:psp_a:psp_cb_20260206_sek_130 error=— truncated=false
2. `lookup_external_record` refs=batch:429977d0-555a-59a9-955c-52601679a4bc, ext:psp_a:psp_cb_20260206_sek_130 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:429977d0-555a-59a9-955c-52601679a4bc, ext:psp_a:dup_psp_20260206_SEK_c01, ext:psp_a:psp_20260206_SEK_c01, ext:psp_a:psp_20260206_SEK_c02, ext:psp_a:psp_20260206_SEK_f01, ext:psp_a:psp_20260206_SEK_p01, ext:psp_a:psp_cb_20260206_sek_130 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=batch:429977d0-555a-59a9-955c-52601679a4bc, ext:psp_a:psp_cb_20260206_sek_130 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:61a12b14-0f85-592b-9ea6-ac6939fbd3ee error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:337e1c75-25be-5626-a83c-51497cfc9052 error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:49e3f8ff-1669-509f-a8a3-cea0118777cf error=— truncated=false
14. `search_external_records` refs=— error=invalid_arguments truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### c3908406-5f66-5f3e-b324-bded1be2576b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:c3908406-5f66-5f3e-b324-bded1be2576b agent_run:e1e46e36-6fa0-4d42-abb3-c119fcf2a2e1`

Proposal: none

Steps:

1. `get_case` refs=case:d5fe4e87-9e8a-5827-b1c9-406e006113b9, ext:psp_a:psp_cb_20260205_eur_124 error=— truncated=false
2. `lookup_external_record` refs=batch:da584542-e9fe-585d-8b25-29b42cfb5f29, ext:psp_a:psp_cb_20260205_eur_124 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:da584542-e9fe-585d-8b25-29b42cfb5f29, ext:psp_a:dup_psp_20260205_EUR_c01, ext:psp_a:psp_20260205_EUR_c01, ext:psp_a:psp_20260205_EUR_c02, ext:psp_a:psp_20260205_EUR_f01, ext:psp_a:psp_20260205_EUR_p01, ext:psp_a:psp_20260205_EUR_r01, ext:psp_a:psp_cb_20260205_eur_124 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=invalid_arguments truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:0e6e5ad0-fad1-5e86-9077-0f97415080f9 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:2f6b6913-120b-54a6-ae24-2e62c3267672 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:127946ea-d09e-5df0-a438-946265b2df3d error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:14c6d8d8-2bf8-573f-808c-6a72a5e95b1c error=— truncated=false

### ce9c545b-388a-51d3-a904-f823f921cf03

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:ce9c545b-388a-51d3-a904-f823f921cf03 agent_run:286cca35-d914-44c5-8857-ac7fca149823`

Proposal: none

Steps:

1. `get_case` refs=case:523e228b-f0ff-534b-9557-5e1b32995548, ext:psp_a:psp_cb_20260205_usd_127 error=— truncated=false
2. `lookup_external_record` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_cb_20260205_usd_127 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_20260205_USD_c01, ext:psp_a:psp_20260205_USD_c02, ext:psp_a:psp_20260205_USD_f01, ext:psp_a:psp_20260205_USD_p01, ext:psp_a:psp_20260205_USD_r01, ext:psp_a:psp_cb_20260205_usd_127 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:1e67f069-219c-59f3-954f-a78ef17d89c6 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_cb_20260205_usd_127 error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:974727c3-b9df-50e9-9266-49f1fe5b5daa error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:6e5598d5-4d9e-5b2a-ac60-7ec3c050f67f error=— truncated=false
13. `lookup_ledger_txn` refs=— error=not_found truncated=false
14. `get_fee_schedule` refs=— error=not_found truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### dfb0b86a-e6dd-547c-88be-f8b7cf0a1ace

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:dfb0b86a-e6dd-547c-88be-f8b7cf0a1ace agent_run:0f8d85df-8625-4452-bec2-bf581c90def0`

Proposal: none

Steps:

1. `get_case` refs=case:24e2ffd9-998a-5dea-bf9f-f936b8bdfe9f, ext:psp_a:psp_cb_20260207_eur_132 error=— truncated=false
2. `lookup_external_record` refs=batch:9034eae6-1a93-53a2-a530-aef173dc57ff, ext:psp_a:psp_cb_20260207_eur_132 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:9034eae6-1a93-53a2-a530-aef173dc57ff, ext:psp_a:psp_20260207_EUR_c01, ext:psp_a:psp_20260207_EUR_c02, ext:psp_a:psp_20260207_EUR_f01, ext:psp_a:psp_20260207_EUR_p01, ext:psp_a:psp_20260207_EUR_r01, ext:psp_a:psp_cb_20260207_eur_132 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `search_external_records` refs=batch:9034eae6-1a93-53a2-a530-aef173dc57ff, ext:psp_a:psp_cb_20260207_eur_132 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:b92c86bb-37b3-595f-b749-97ded1c6289e error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:2f4702df-d28e-5897-9a2a-4b84557f3e4c error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:2f87ff8b-7185-57d4-984f-d5a61f29ea5a error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:ee17bf84-89df-57c6-896a-99e3a21a468b error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:8fa08269-ff5e-547f-99b6-37b18b01f38c error=— truncated=false

### eeca8108-0130-5985-b7fb-b627cafe6b55

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:eeca8108-0130-5985-b7fb-b627cafe6b55 agent_run:d99d8735-7627-48a3-8b0c-c9b465ec4434`

Proposal: none

Steps:

1. `get_case` refs=case:720dc22a-ce01-5a94-bc53-9af6999f3ad2, ext:psp_a:psp_cb_20260204_jpy_121 error=— truncated=false
2. `lookup_external_record` refs=batch:a68b7c53-18f9-599e-9415-106cb47bc6ad, ext:psp_a:psp_cb_20260204_jpy_121 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:a68b7c53-18f9-599e-9415-106cb47bc6ad, ext:psp_a:dup_psp_20260204_JPY_c02, ext:psp_a:psp_20260204_JPY_c01, ext:psp_a:psp_20260204_JPY_c02, ext:psp_a:psp_20260204_JPY_f01, ext:psp_a:psp_20260204_JPY_p01, ext:psp_a:psp_cb_20260204_jpy_121 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=batch:a68b7c53-18f9-599e-9415-106cb47bc6ad, ext:psp_a:psp_cb_20260204_jpy_121 error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:e10daa45-f57c-59b3-ae55-0565b8ce16fd error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:c7e7dabd-39b2-5fa0-a7d3-70015e050d5e error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:4e271cbc-d2cb-5074-a109-ddf0a126b909 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:f4eb5476-5e27-581f-80f5-d460dfaadabf error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false

### f0e37c50-c717-562a-b02f-cbb10598fb23

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f0e37c50-c717-562a-b02f-cbb10598fb23 agent_run:a86b0007-453f-437b-9bf6-5f4899b22f3e`

Proposal: none

Steps:

1. `get_case` refs=case:b2d4d19f-89d0-5362-b758-d4a0e7de63af, ext:psp_a:psp_cb_20260201_jpy_109 error=— truncated=false
2. `lookup_external_record` refs=batch:b547fb4e-0417-56ba-a8ed-3535a5183e51, ext:psp_a:psp_cb_20260201_jpy_109 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:b547fb4e-0417-56ba-a8ed-3535a5183e51, ext:psp_a:psp_20260201_JPY_c01, ext:psp_a:psp_20260201_JPY_c02, ext:psp_a:psp_20260201_JPY_f01, ext:psp_a:psp_20260201_JPY_p01, ext:psp_a:psp_20260201_JPY_r01, ext:psp_a:psp_cb_20260201_jpy_109 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=batch:b547fb4e-0417-56ba-a8ed-3535a5183e51, ext:psp_a:psp_cb_20260201_jpy_109 error=— truncated=false
10. `lookup_ledger_txn` refs=— error=not_found truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:4a20e739-2f07-5903-b9ec-b0f73abb29f7 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:1b38f548-fa61-5fde-bcae-01f4941b2884 error=— truncated=false
14. `lookup_ledger_txn` refs=— error=not_found truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### fe080630-7b99-57f3-bbce-e2e415268c30

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:fe080630-7b99-57f3-bbce-e2e415268c30 agent_run:a8552ee6-1239-4b20-a109-e2693a6849c3`

Proposal: none

> I have the full picture. Let me verify the reasoning before proposing:
> 
> - Break 'e331193d': side 'external_only', delta −15498 SEK, one external ref 'psp_a:psp_cb_20260207_sek_134'.
> - That record is a

Steps:

1. `get_case` refs=case:976414df-cd5d-5ffc-b082-54ab2231e91c, ext:psp_a:psp_cb_20260207_sek_134 error=— truncated=false
2. `lookup_external_record` refs=batch:e1653767-0664-5540-96e0-f9e43c21bb01, ext:psp_a:psp_cb_20260207_sek_134 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:e1653767-0664-5540-96e0-f9e43c21bb01, ext:psp_a:psp_20260207_SEK_c01, ext:psp_a:psp_20260207_SEK_c02, ext:psp_a:psp_20260207_SEK_f01, ext:psp_a:psp_20260207_SEK_p01, ext:psp_a:psp_20260207_SEK_r01, ext:psp_a:psp_cb_20260207_sek_134 error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:2b1d579b-ef17-527a-8e02-6e99caed4edc error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:482f890e-b7af-518c-b85b-f68e062536cc error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:e670e8d8-83a8-5a37-9be3-5c1fafbe376c error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:d41148a5-bf81-5a8b-8f5e-03614bb735c2 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:bbb0effb-f139-5677-b1ee-53cc55c02d01 error=— truncated=false
13. `search_external_records` refs=batch:e1653767-0664-5540-96e0-f9e43c21bb01, ext:psp_a:psp_cb_20260207_sek_134 error=— truncated=false
14. `get_fee_schedule` refs=— error=not_found truncated=false
15. `propose_adjustment` refs=— error=invalid_arguments truncated=false

### 27b4227c-4e36-551f-8c5e-e97f328a987d

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:27b4227c-4e36-551f-8c5e-e97f328a987d agent_run:0f8d1d8f-13d8-483e-81d2-47dd9a60ec55`

Proposal: none

> I've gathered the fee schedule and settlement batch context. Analysis:
> 
> - **Break**: JPY 'amount_mismatch', delta −1 minor unit, between ledger txn '48c79a5b…' and external record 'ext:psp_a:psp_20260

Steps:

1. `get_case` refs=case:79e95dea-96ac-57c4-82c8-e0a71a017db0, ext:psp_a:psp_20260109_JPY_c02, ledger_txn:48c79a5b-c77f-54bb-9acb-9571337cdc55 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:48c79a5b-c77f-54bb-9acb-9571337cdc55 error=— truncated=false
3. `lookup_external_record` refs=batch:b2aea6cd-8f51-5da2-9033-793d9db2f027, ext:psp_a:psp_20260109_JPY_c02 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:b2aea6cd-8f51-5da2-9033-793d9db2f027, ext:psp_a:psp_20260109_JPY_c01, ext:psp_a:psp_20260109_JPY_c02, ext:psp_a:psp_20260109_JPY_f01, ext:psp_a:psp_20260109_JPY_p01 error=— truncated=false

### 494f4d3c-eb7d-5fda-aa99-396d934bd490

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:494f4d3c-eb7d-5fda-aa99-396d934bd490 agent_run:969cf570-9e72-4730-ac40-6f9b1b8d9f20`

Proposal: none

Steps:

1. `get_case` refs=case:7b5cf499-c482-5f5d-a40a-484c06aad19a, ext:psp_a:psp_20260131_EUR_c02, ledger_txn:bba77ba3-e0fc-537f-8fd4-94b9210f0723 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:bba77ba3-e0fc-537f-8fd4-94b9210f0723 error=— truncated=false
3. `lookup_external_record` refs=batch:9647e03b-5cbb-548c-929b-9cfe1e88a995, ext:psp_a:psp_20260131_EUR_c02 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:9647e03b-5cbb-548c-929b-9cfe1e88a995, ext:psp_a:psp_20260131_EUR_c01, ext:psp_a:psp_20260131_EUR_c02, ext:psp_a:psp_20260131_EUR_f01, ext:psp_a:psp_20260131_EUR_p01, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false

### 5bc02d82-c6d5-5db9-89f5-a7b43471f694

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:5bc02d82-c6d5-5db9-89f5-a7b43471f694 agent_run:066b233e-a497-4e11-b5c5-7334602c14e4`

Proposal: none

Steps:

1. `get_case` refs=case:5143094d-6656-5995-bd9c-dea9019dab15, ext:psp_a:psp_20260108_SEK_c02, ledger_txn:4ea633d5-b16b-5e18-89f2-13b79cb19298 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:4ea633d5-b16b-5e18-89f2-13b79cb19298 error=— truncated=false
3. `lookup_external_record` refs=batch:c8055585-c440-56f9-b6de-3967c2f02669, ext:psp_a:psp_20260108_SEK_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
6. `get_settlement_batch` refs=batch:c8055585-c440-56f9-b6de-3967c2f02669, ext:psp_a:dup_psp_20260108_SEK_c01, ext:psp_a:psp_20260108_SEK_c01, ext:psp_a:psp_20260108_SEK_c02, ext:psp_a:psp_20260108_SEK_f01, ext:psp_a:psp_20260108_SEK_p01, ext:psp_a:psp_20260108_SEK_r01 error=— truncated=false
7. `propose_adjustment` refs=— error=invalid_arguments truncated=false

### 6d0e9989-7513-50ba-aaae-9044557638b7

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:6d0e9989-7513-50ba-aaae-9044557638b7 agent_run:c93d9669-3c85-4732-8ee8-36cbfbe05e41`

Proposal: none

> **Fee schedule check complete.** Schedule 'ae4aef3c' (psp_a, charge, JPY, valid from 2026-01-05, still in force on 2026-01-25) is fixed 30 minor + 290 bps. On gross 4996: 4996 × 0.029 = 144.884, + 30 

Steps:

1. `get_case` refs=case:3d6efdcb-c0dd-579e-b6f3-5f2c7f37d405, ext:psp_a:psp_20260125_JPY_c01, ledger_txn:8c164e86-fc77-50c7-878e-3ef52f37d177 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:8c164e86-fc77-50c7-878e-3ef52f37d177 error=— truncated=false
3. `lookup_external_record` refs=batch:26fa5d6a-4234-50a7-afd7-a3392d96c048, ext:psp_a:psp_20260125_JPY_c01 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:26fa5d6a-4234-50a7-afd7-a3392d96c048, ext:psp_a:dup_psp_20260125_JPY_c02, ext:psp_a:psp_20260125_JPY_c01, ext:psp_a:psp_20260125_JPY_c02, ext:psp_a:psp_20260125_JPY_f01, ext:psp_a:psp_20260125_JPY_p01, ext:psp_a:psp_amb_20260125_jpy_081 error=— truncated=false
7. `propose_adjustment` refs=— error=invalid_arguments truncated=false

### 99737479-5dbb-5929-a2bd-5105d13c440c

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:99737479-5dbb-5929-a2bd-5105d13c440c agent_run:b2a5ca6f-543b-488b-8961-a85712df5d2c`

Proposal: none

> I have enough to resolve this case.
> 
> **Analysis:**
> - Ledger txn '2342309c-…' (charge, 2026-01-07): gross 5628 (debited clearing_psp_a_jpy / credited revenue_jpy), fee 193 (debited fees_expense_jpy / c

Steps:

1. `get_case` refs=case:81bb9674-6805-5d63-a011-7c0564de3740, ext:psp_a:psp_20260107_JPY_c02, ledger_txn:2342309c-4a72-51fb-b52e-e2be81c870d6 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:2342309c-4a72-51fb-b52e-e2be81c870d6 error=— truncated=false
3. `lookup_external_record` refs=batch:05c32c07-9d66-5ec6-8ec2-984cecfa26f9, ext:psp_a:psp_20260107_JPY_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
6. `get_settlement_batch` refs=batch:05c32c07-9d66-5ec6-8ec2-984cecfa26f9, ext:psp_a:dup_psp_20260107_JPY_c01, ext:psp_a:psp_20260107_JPY_b01, ext:psp_a:psp_20260107_JPY_c01, ext:psp_a:psp_20260107_JPY_c02, ext:psp_a:psp_20260107_JPY_f01, ext:psp_a:psp_20260107_JPY_p01 error=— truncated=false
7. `propose_adjustment` refs=— error=invalid_arguments truncated=false

### acd56734-01fd-593a-8947-8cc76cdb8c80

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:acd56734-01fd-593a-8947-8cc76cdb8c80 agent_run:221ad32d-60fc-4c40-9352-5fbac4ee3aa4`

Proposal: none

Steps:

1. `get_case` refs=case:202c3b50-4200-5eac-8822-59a9a03f35a3, ext:psp_a:psp_20260123_SEK_c01, ledger_txn:b1cfc58b-272a-5f1a-bd54-36a2fc67ee50 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b1cfc58b-272a-5f1a-bd54-36a2fc67ee50 error=— truncated=false
3. `lookup_external_record` refs=batch:aee56c63-eccf-5618-9bb2-efd13c6bd871, ext:psp_a:psp_20260123_SEK_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
6. `get_settlement_batch` refs=batch:aee56c63-eccf-5618-9bb2-efd13c6bd871, ext:psp_a:psp_20260123_SEK_c01, ext:psp_a:psp_20260123_SEK_c02, ext:psp_a:psp_20260123_SEK_f01, ext:psp_a:psp_20260123_SEK_p01, ext:psp_a:psp_amb_20260123_sek_074 error=— truncated=false

### d7327607-814f-51df-9079-35ea67a12eb1

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:d7327607-814f-51df-9079-35ea67a12eb1 agent_run:40f28781-1657-4ee8-bac0-fbcb2eaf9ef0`

Proposal: none

> I have enough to resolve this break. Analysis:
> 
> - **Ledger txn 33a0c234…** (2026-02-08, SEK charge): gross 67 301 debit 'clearing_psp_a_sek', credit 'revenue_sek' 67 301; fee 2 052 debit 'fees_expense

Steps:

1. `get_case` refs=case:78ff6b16-9cf9-5ada-ae31-f8d0409590b0, ext:psp_a:psp_20260208_SEK_c01, ledger_txn:33a0c234-ccb0-5c39-9bef-822822e9b25b error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:33a0c234-ccb0-5c39-9bef-822822e9b25b error=— truncated=false
3. `lookup_external_record` refs=batch:6f158ecf-c966-5e10-87ac-54038a0d9164, ext:psp_a:psp_20260208_SEK_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
6. `get_settlement_batch` refs=batch:6f158ecf-c966-5e10-87ac-54038a0d9164, ext:psp_a:psp_20260208_SEK_c01, ext:psp_a:psp_20260208_SEK_c02, ext:psp_a:psp_20260208_SEK_f01, ext:psp_a:psp_20260208_SEK_p01 error=— truncated=false

### d903c29f-96a7-54ce-a5fd-10d2da867f4c

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:d903c29f-96a7-54ce-a5fd-10d2da867f4c agent_run:36331cef-5c25-422e-be9d-653e5a7983b4`

Proposal: none

Steps:

1. `get_case` refs=case:de04af45-0ebc-565e-92f8-8895e3e1155a, ext:psp_a:psp_20260125_EUR_c01, ledger_txn:00ab6ee4-e1d9-507f-a4c3-f22c0d666bff error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:00ab6ee4-e1d9-507f-a4c3-f22c0d666bff error=— truncated=false
3. `lookup_external_record` refs=batch:760ed446-ca8b-56f2-9592-4792b822b1e6, ext:psp_a:psp_20260125_EUR_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
6. `get_settlement_batch` refs=batch:760ed446-ca8b-56f2-9592-4792b822b1e6, ext:psp_a:psp_20260125_EUR_c01, ext:psp_a:psp_20260125_EUR_c02, ext:psp_a:psp_20260125_EUR_f01, ext:psp_a:psp_20260125_EUR_p01, ext:psp_a:psp_amb_20260125_eur_080 error=— truncated=false

### 00b395a1-4bc8-51d9-8082-591afc9fb764

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:00b395a1-4bc8-51d9-8082-591afc9fb764 agent_run:f648a6c6-bf56-408a-8fff-a5650434ce31`

Proposal: none

Steps:

1. `get_case` refs=case:3e0b9fd8-a811-5ee8-b503-e5363a783182, ext:psp_a:psp_fx_20260105_usd_055, ledger_txn:ae9628bd-9218-59d5-885e-8cc0aa346210 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:ae9628bd-9218-59d5-885e-8cc0aa346210 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_055 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false

_Snapshot truncated by the safe bound._

### 0413a47d-c53b-5fdb-8f23-a8334e6449cf

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:0413a47d-c53b-5fdb-8f23-a8334e6449cf agent_run:8b5eb196-e66e-4383-a314-0bb80c41b863`

Proposal: none

> I have enough to act. Summary of the evidence gathered:
> 
> - **Break**: 'amount_mismatch', USD, delta 1 minor unit, on scope 'c7b077c6…'; ledger txn '79ba60f6-34e1-5a42-91a9-54cc57dc6ffc' vs external re

Steps:

1. `get_case` refs=case:295663e7-348a-580a-be3d-48448bed16aa, ext:psp_a:psp_fx_20260105_usd_054, ledger_txn:79ba60f6-34e1-5a42-91a9-54cc57dc6ffc error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:79ba60f6-34e1-5a42-91a9-54cc57dc6ffc error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_054 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `get_fx_rate` refs=— error=not_found truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:79ba60f6-34e1-5a42-91a9-54cc57dc6ffc error=— truncated=false

_Snapshot truncated by the safe bound._

### 33dee9d6-8e92-5a66-994c-14021ea6b551

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:33dee9d6-8e92-5a66-994c-14021ea6b551 agent_run:e070d1b3-29e4-4a6f-be5f-e91345ea4b55`

Proposal: none

> I have the full picture now. Summary of findings before I record a proposal:
> 
> - **Break:** 1-minor-unit (USD 0.01) mismatch on 'psp_fx_20260105_usd_043', side 'amount_mismatch'.
> - **External record:**

Steps:

1. `get_case` refs=case:0cd1507d-5c2f-549b-8540-d75f5dc47367, ext:psp_a:psp_fx_20260105_usd_043, ledger_txn:63fd9336-7649-5572-8ee9-5cd48db9369a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:63fd9336-7649-5572-8ee9-5cd48db9369a error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_043 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:d3636058-d98a-59eb-aaf7-b78dd8af5b6b error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:7d693cc8-7435-5fe9-bb4a-095912779bb6 error=— truncated=false
10. `propose_adjustment` refs=— error=invalid_arguments truncated=false

_Snapshot truncated by the safe bound._

### 39197382-6f95-512d-a917-8f053ce78dad

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:39197382-6f95-512d-a917-8f053ce78dad agent_run:2cd98854-0d98-44a6-ad64-93a40c3d353d`

Proposal: none

> I have the ledger transaction, the external PSP record, the batch, and the fee schedule. Let me summarize what I found before acting.
> 
> **Break:** 'amount_mismatch', USD, delta 1 minor unit.
> - Ledger t

Steps:

1. `get_case` refs=case:8d7da45b-a7da-5f92-a9b0-75d898049841, ext:psp_a:psp_fx_20260105_usd_035, ledger_txn:df27e6b8-a4b2-5e6d-8f0d-e088558e7e9a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:df27e6b8-a4b2-5e6d-8f0d-e088558e7e9a error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_035 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:df27e6b8-a4b2-5e6d-8f0d-e088558e7e9a error=— truncated=false

_Snapshot truncated by the safe bound._

### 39b88020-00b2-532c-b3cb-b23f1c27684a

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:39b88020-00b2-532c-b3cb-b23f1c27684a agent_run:d549847c-a380-4389-9d77-bbd93b47a5ed`

Proposal: none

Steps:

1. `get_case` refs=case:33c6a20a-a6d5-512f-8100-21b81e657b3e, ext:psp_a:psp_fx_20260105_usd_056, ledger_txn:0a57e7a5-d506-5f71-a1a6-65da64fb9ddb error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:0a57e7a5-d506-5f71-a1a6-65da64fb9ddb error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_056 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `get_fx_rate` refs=— error=not_found truncated=false
10. `propose_adjustment` refs=— error=business_rule_violation truncated=false

_Snapshot truncated by the safe bound._

### 42ddbd28-7f93-575b-a6cb-da48763ab78e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:42ddbd28-7f93-575b-a6cb-da48763ab78e agent_run:add4d2ae-ec07-46d6-9cfb-80e3b345e1a9`

Proposal: none

Steps:

1. `get_case` refs=case:b75079ee-9c5b-5f8a-ac53-e1d728ab0817, ext:psp_a:psp_fx_20260105_usd_046, ledger_txn:2ecbeefd-d71d-5f65-bfff-f7d6e7a675aa error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:2ecbeefd-d71d-5f65-bfff-f7d6e7a675aa error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_046 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `get_fx_rate` refs=— error=not_found truncated=false
10. `propose_adjustment` refs=— error=business_rule_violation truncated=false
11. `escalate` refs=— error=invalid_arguments truncated=false

_Snapshot truncated by the safe bound._

### 44c10b75-73cf-5e01-8598-26bccff4cc84

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:44c10b75-73cf-5e01-8598-26bccff4cc84 agent_run:c7247c12-275e-4cb7-abe6-4cf247cd0912`

Proposal: none

> I have enough to act: the break is a 1-minor-unit USD difference on a single EUR→USD FX-converted charge.

Steps:

1. `get_case` refs=case:ed3ef0e1-b1a7-5e03-a594-87fa50713bf0, ext:psp_a:psp_fx_20260105_usd_038, ledger_txn:16bc6be8-a85d-5489-8a7c-461956e612e1 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:16bc6be8-a85d-5489-8a7c-461956e612e1 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_038 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `escalate` refs=— error=invalid_arguments truncated=false

_Snapshot truncated by the safe bound._

### 46e66297-3ed9-5dcf-b2cc-55c1b07a086c

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:46e66297-3ed9-5dcf-b2cc-55c1b07a086c agent_run:eb63ea44-bbe0-455f-b009-c75b38e0b2c9`

Proposal: none

Steps:

1. `get_case` refs=case:bfbf774f-845a-5576-bfca-cff05f1104a8, ext:psp_a:psp_fx_20260105_usd_041, ledger_txn:a013c49a-58f4-5a63-ac9d-2aee1adc7d29 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_041 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:a013c49a-58f4-5a63-ac9d-2aee1adc7d29 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `propose_adjustment` refs=— error=business_rule_violation truncated=false
10. `escalate` refs=— error=invalid_arguments truncated=false

_Snapshot truncated by the safe bound._

### 516049f4-241c-51a0-a33a-bc0f4ae12cb0

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:516049f4-241c-51a0-a33a-bc0f4ae12cb0 agent_run:904a5e14-e71a-4352-bc65-b819828fafbd`

Proposal: none

Steps:

1. `get_case` refs=case:05f6ea21-b2e2-5e98-954f-6db262ba9d0c, ext:psp_a:psp_fx_20260105_usd_045, ledger_txn:9f9f8709-c2de-577a-8d75-65b143c22b29 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:9f9f8709-c2de-577a-8d75-65b143c22b29 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:7d693cc8-7435-5fe9-bb4a-095912779bb6 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:2ecbeefd-d71d-5f65-bfff-f7d6e7a675aa error=— truncated=false
11. `propose_adjustment` refs=— error=business_rule_violation truncated=false

_Snapshot truncated by the safe bound._

### 5af99f33-415a-5f7e-b121-7c110a17c88d

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:5af99f33-415a-5f7e-b121-7c110a17c88d agent_run:39595217-9a76-4593-a115-284c98fd6ab9`

Proposal: none

Steps:

1. `get_case` refs=case:1d3cd422-e156-5483-84a4-873929fb895c, ext:psp_a:psp_fx_20260105_usd_051, ledger_txn:0a9a32cb-31cc-5e18-9ef3-88c3b205d8d9 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:0a9a32cb-31cc-5e18-9ef3-88c3b205d8d9 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_051 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:f1a13082-b6ee-577b-b990-cc11d1ddfcd7 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:395a1f2b-be4c-5848-8ec0-fb92fc02a327 error=— truncated=false

_Snapshot truncated by the safe bound._

### 80138658-b234-5868-bdee-d2d94c0b1416

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:80138658-b234-5868-bdee-d2d94c0b1416 agent_run:edbefe40-8826-4785-bd53-bf5782bd4486`

Proposal: none

Steps:

1. `get_case` refs=case:7a6d1676-adee-5622-a1f0-60f18094bd15, ext:psp_a:psp_fx_20260105_usd_040, ledger_txn:3085b93d-579c-59dd-b8af-3d7fa6552db1 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:3085b93d-579c-59dd-b8af-3d7fa6552db1 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_040 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:3085b93d-579c-59dd-b8af-3d7fa6552db1 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `get_fx_rate` refs=— error=not_found truncated=false

_Snapshot truncated by the safe bound._

### 8236981e-63a5-59cb-8367-048163ae92ff

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8236981e-63a5-59cb-8367-048163ae92ff agent_run:efc6d992-4c1d-46d8-bb94-7ca4fc744928`

Proposal: none

Steps:

1. `get_case` refs=case:6356e38a-e2f6-5828-98d7-de96e038cc8d, ext:psp_a:psp_fx_20260105_usd_047, ledger_txn:135fdb85-4cad-5e09-b0cb-c702c2972c0d error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:135fdb85-4cad-5e09-b0cb-c702c2972c0d error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_047 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:2ecbeefd-d71d-5f65-bfff-f7d6e7a675aa error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:852cf810-e133-5a17-9d89-68da9e67bf44 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:8a16a499-85cb-5e0a-a71f-f66c73c81cb2 error=— truncated=false

_Snapshot truncated by the safe bound._

### 8ae642b8-26e3-5e36-8555-73618a0de6b9

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8ae642b8-26e3-5e36-8555-73618a0de6b9 agent_run:506bc6c0-1a01-492e-b43b-3da3c648171a`

Proposal: none

Steps:

1. `get_case` refs=case:bbffe9c8-239e-5e28-913d-e2aa58da61fa, ext:psp_a:psp_fx_20260105_usd_059, ledger_txn:c261bee3-9d17-5661-95df-235a68035c50 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:c261bee3-9d17-5661-95df-235a68035c50 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_059 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:1f24f016-a1de-52b9-a5d7-2700f50874cb error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:8a16a499-85cb-5e0a-a71f-f66c73c81cb2 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:3b87a587-20f1-5ffe-bb46-8f01b0566e3c error=— truncated=false

_Snapshot truncated by the safe bound._

### 8f656836-4c64-586b-aea4-32afdeeec0e7

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8f656836-4c64-586b-aea4-32afdeeec0e7 agent_run:e60d90d8-a1eb-4838-8741-7dbfe7201cbc`

Proposal: none

> The proposed balanced entry was rejected by the policy engine because one of the account codes I used from the matched ledger entries ('clearing_psp_a_usd' / 'revenue_usd') is not on the allowed adjus

Steps:

1. `get_case` refs=case:a5a49892-640b-57f5-af7d-25d780eb681b, ext:psp_a:psp_fx_20260105_usd_050, ledger_txn:f1a13082-b6ee-577b-b990-cc11d1ddfcd7 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:f1a13082-b6ee-577b-b990-cc11d1ddfcd7 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_050 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:c70634d6-20d4-529f-bc8d-3cc1c0f413fe error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:0a9a32cb-31cc-5e18-9ef3-88c3b205d8d9 error=— truncated=false
11. `propose_adjustment` refs=— error=invalid_arguments truncated=false
12. `propose_adjustment` refs=— error=business_rule_violation truncated=false

_Snapshot truncated by the safe bound._

### a3c89723-8592-51b7-a07d-60916c3e160e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:a3c89723-8592-51b7-a07d-60916c3e160e agent_run:1c1405a7-edb6-4b60-a5ac-d6d5a6b101a8`

Proposal: none

Steps:

1. `get_case` refs=case:241ff5d6-b8c5-5a01-b6ec-e206f13f6bbe, ext:psp_a:psp_fx_20260105_usd_036, ledger_txn:1a861a37-8ad6-5d63-86ee-17b3cb363faa error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1a861a37-8ad6-5d63-86ee-17b3cb363faa error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_036 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
11. `propose_adjustment` refs=— error=business_rule_violation truncated=false

_Snapshot truncated by the safe bound._

### a4267bed-d6e3-50bb-895a-f6b52ebacc8c

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:a4267bed-d6e3-50bb-895a-f6b52ebacc8c agent_run:36e71862-c02b-4e84-b97b-b8a6699060dc`

Proposal: none

> I have enough evidence to propose a correction. The ledger booked the FX-converted charge 1 cent below the PSP-reported amount, and the sibling FX conversions in the same batch show the identical 1-ce

Steps:

1. `get_case` refs=case:669a104e-29ef-530f-908e-9743994781a3, ext:psp_a:psp_fx_20260105_usd_048, ledger_txn:852cf810-e133-5a17-9d89-68da9e67bf44 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:852cf810-e133-5a17-9d89-68da9e67bf44 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_048 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:852cf810-e133-5a17-9d89-68da9e67bf44 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:135fdb85-4cad-5e09-b0cb-c702c2972c0d error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:c70634d6-20d4-529f-bc8d-3cc1c0f413fe error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:8a16a499-85cb-5e0a-a71f-f66c73c81cb2 error=— truncated=false
13. `get_fx_rate` refs=— error=not_found truncated=false

_Snapshot truncated by the safe bound._

### b120c477-562b-5edc-9f35-e6709e0b432a

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b120c477-562b-5edc-9f35-e6709e0b432a agent_run:dc6b1cec-8310-450a-8c29-2fe98b50a021`

Proposal: none

> ## Case analysis
> 
> **Break:** 'amount_mismatch', USD, delta **1 minor unit** (side 'amount_mismatch', scope 'c7b077c6…').
> 
> **Evidence gathered:**
> - External record 'ext:psp_a:psp_fx_20260105_usd_058' (

Steps:

1. `get_case` refs=case:65991966-2da8-5c19-9206-bd74615f4e04, ext:psp_a:psp_fx_20260105_usd_058, ledger_txn:1f24f016-a1de-52b9-a5d7-2700f50874cb error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_058 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:1f24f016-a1de-52b9-a5d7-2700f50874cb error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `propose_link` refs=— error=invalid_arguments truncated=false

_Snapshot truncated by the safe bound._

### b252b68d-be84-58c1-814c-9a9ab4ed8bc5

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b252b68d-be84-58c1-814c-9a9ab4ed8bc5 agent_run:280619f3-d1a4-414e-9fe4-0f66767a240e`

Proposal: none

Steps:

1. `get_case` refs=case:2e071188-9563-532c-8c31-932559b70cc1, ext:psp_a:psp_fx_20260105_usd_052, ledger_txn:395a1f2b-be4c-5848-8ec0-fb92fc02a327 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:395a1f2b-be4c-5848-8ec0-fb92fc02a327 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_052 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:395a1f2b-be4c-5848-8ec0-fb92fc02a327 error=— truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:0a9a32cb-31cc-5e18-9ef3-88c3b205d8d9 error=— truncated=false
10. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:e9d54dbe-498e-5287-a4fc-2f6e5bbbfab4 error=— truncated=false

_Snapshot truncated by the safe bound._

### ba4f6c8b-9f58-5f36-b5c1-c226c191666f

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:ba4f6c8b-9f58-5f36-b5c1-c226c191666f agent_run:fe4eed13-40b3-4488-883c-27853a58a2b6`

Proposal: none

> I have the case, ledger transaction, external record, batch, fee schedule, and history. The delta is exactly 1 USD minor unit on an FX-converted charge booked from EUR, with matching reference, kind, 

Steps:

1. `get_case` refs=case:e39920ad-8673-5664-b48f-f4e232df5b34, ext:psp_a:psp_fx_20260105_usd_034, ledger_txn:58b82249-66bb-5e5f-905e-2a5994b10315 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:58b82249-66bb-5e5f-905e-2a5994b10315 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_034 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `propose_adjustment` refs=— error=invalid_arguments truncated=false
9. `propose_adjustment` refs=— error=business_rule_violation truncated=false

_Snapshot truncated by the safe bound._

### d0dd4ff4-bbd3-576f-9a46-9c61de1da1d1

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:d0dd4ff4-bbd3-576f-9a46-9c61de1da1d1 agent_run:8a81a1f3-e270-4937-8b48-fd60da073eaa`

Proposal: none

Steps:

1. `get_case` refs=case:4b945ece-4cf8-5387-abd1-26b1d5e0b3e8, ext:psp_a:psp_fx_20260105_usd_049, ledger_txn:c70634d6-20d4-529f-bc8d-3cc1c0f413fe error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:c70634d6-20d4-529f-bc8d-3cc1c0f413fe error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_049 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `search_external_records` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_049 error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_fx_rate` refs=— error=not_found truncated=false

_Snapshot truncated by the safe bound._

### f19042eb-cf19-5f58-a812-ecfcea9c857e

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f19042eb-cf19-5f58-a812-ecfcea9c857e agent_run:49ba1821-9894-442c-b1d7-827e0228c06b`

Proposal: none

> I have the case data, ledger transaction, external record, the batch it belongs to, and a history lookup (no similar resolved cases). The FX rate lookup for EUR→USD on 2026-01-05 returned not found, s

Steps:

1. `get_case` refs=case:71050e1d-e2a8-5de4-8ce8-f88c55e8191a, ext:psp_a:psp_fx_20260105_usd_039, ledger_txn:0f025b59-8522-52fa-b5f7-a5826b58a5ba error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:0f025b59-8522-52fa-b5f7-a5826b58a5ba error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_039 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false

_Snapshot truncated by the safe bound._

### 1a3bf458-d985-5048-8f66-e8addb4bd6f0

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:1a3bf458-d985-5048-8f66-e8addb4bd6f0 agent_run:3533ab1e-44c8-47ad-896a-b8c6d044ef30`

Proposal: none

> I have the full picture now. Key observations:
> 
> - Ledger txn '454e78f4…' (charge, value date 2026-01-22, booked 10:01Z): clearing debit 50,618 / clearing credit 1,568 / fees expense debit 1,568 / reve

Steps:

1. `get_case` refs=case:199e2ef2-aaa2-580b-a7dc-e3f36ac7a9b8, ext:psp_a:psp_20260122_SEK_c02, ledger_txn:454e78f4-9bf7-5125-9c79-8bc368a8f547 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:454e78f4-9bf7-5125-9c79-8bc368a8f547 error=— truncated=false
3. `lookup_external_record` refs=batch:2f9d6fa2-6e9f-5f17-9157-4a9875b5bd9d, ext:psp_a:psp_20260122_SEK_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:2f9d6fa2-6e9f-5f17-9157-4a9875b5bd9d, ext:psp_a:psp_20260122_SEK_c01, ext:psp_a:psp_20260122_SEK_c02, ext:psp_a:psp_20260122_SEK_f01, ext:psp_a:psp_20260122_SEK_p01, ext:psp_a:psp_20260122_SEK_r01, ext:psp_a:psp_amb_20260122_sek_070 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:454e78f4-9bf7-5125-9c79-8bc368a8f547 error=— truncated=false
7. `search_external_records` refs=batch:2f9d6fa2-6e9f-5f17-9157-4a9875b5bd9d, ext:psp_a:psp_20260122_SEK_c02 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=batch:2f9d6fa2-6e9f-5f17-9157-4a9875b5bd9d, ext:psp_a:psp_20260122_SEK_c02 error=— truncated=false

### 2419532b-4807-5133-8233-1e473604da94

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:2419532b-4807-5133-8233-1e473604da94 agent_run:8ae59cae-671f-4d20-9e37-8eebee8c1720`

Proposal: none

> ## Analysis
> 
> **Break b468300e:** side 'ledger_only', USD, delta **18,225** minor ($182.25), pointing at ledger txn '29f2be61…' and external record 'ext:psp_a:psp_20260124_USD_c01'.
> 
> **What the data sh

Steps:

1. `get_case` refs=case:bc111cba-d927-5771-aa5a-479dd6f7228f, ext:psp_a:psp_20260124_USD_c01, ledger_txn:29f2be61-4ceb-510d-bb05-d5257604df7a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:29f2be61-4ceb-510d-bb05-d5257604df7a error=— truncated=false
3. `lookup_external_record` refs=batch:f42be488-de8a-53b8-8cca-9c20ecbe2c59, ext:psp_a:psp_20260124_USD_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:f42be488-de8a-53b8-8cca-9c20ecbe2c59, ext:psp_a:psp_20260124_USD_c01, ext:psp_a:psp_20260124_USD_c02, ext:psp_a:psp_20260124_USD_f01, ext:psp_a:psp_20260124_USD_p01, ext:psp_a:psp_20260124_USD_r01, ext:psp_a:psp_amb_20260124_usd_079 error=— truncated=false
6. `search_external_records` refs=batch:f42be488-de8a-53b8-8cca-9c20ecbe2c59, ext:psp_a:psp_20260124_USD_c01 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:29f2be61-4ceb-510d-bb05-d5257604df7a error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `propose_link` refs=— error=invalid_arguments truncated=false

### 35ef848c-0502-5daa-a572-34339d026443

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:35ef848c-0502-5daa-a572-34339d026443 agent_run:2c7db5a2-9a19-4ae3-8b8d-34cc8a8f09c9`

Proposal: none

Steps:

1. `get_case` refs=case:24d8a353-936e-5915-83b5-8b55a584d827, ext:psp_a:psp_20260206_EUR_c01, ledger_txn:0a5b2143-38dc-51f1-b394-33d69cf2b0af error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:0a5b2143-38dc-51f1-b394-33d69cf2b0af error=— truncated=false
3. `lookup_external_record` refs=batch:122615b7-3276-5f38-894a-0b66626a2e9d, ext:psp_a:psp_20260206_EUR_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:122615b7-3276-5f38-894a-0b66626a2e9d, ext:psp_a:psp_20260206_EUR_c01, ext:psp_a:psp_20260206_EUR_c02, ext:psp_a:psp_20260206_EUR_f01, ext:psp_a:psp_20260206_EUR_p01, ext:psp_a:psp_cb_20260206_eur_128 error=— truncated=false
6. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:0a5b2143-38dc-51f1-b394-33d69cf2b0af error=— truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false

### 394aa9a9-be2c-5960-9437-5582d449c563

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:394aa9a9-be2c-5960-9437-5582d449c563 agent_run:95fc717b-4a55-4b6e-9477-352e6a71cbda`

Proposal: none

Steps:

1. `get_case` refs=case:52cb1d4c-9c10-523f-b914-46b8d00a0209, ext:psp_a:psp_20260202_JPY_c02, ledger_txn:1e66d0dd-addb-56c7-84f4-06d3252109a1 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1e66d0dd-addb-56c7-84f4-06d3252109a1 error=— truncated=false
3. `lookup_external_record` refs=batch:7405e203-c6dc-5b45-9509-8faa6ebf89b5, ext:psp_a:psp_20260202_JPY_c02 error=— truncated=false
4. `get_settlement_batch` refs=batch:7405e203-c6dc-5b45-9509-8faa6ebf89b5, ext:psp_a:psp_20260202_JPY_c01, ext:psp_a:psp_20260202_JPY_c02, ext:psp_a:psp_20260202_JPY_f01, ext:psp_a:psp_20260202_JPY_p01, ext:psp_a:psp_cb_20260202_jpy_113 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:1e66d0dd-addb-56c7-84f4-06d3252109a1 error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:89c5d7d4-74a2-5546-82a6-9edf854f2806 error=— truncated=false
9. `search_external_records` refs=batch:7405e203-c6dc-5b45-9509-8faa6ebf89b5, ext:psp_a:psp_20260202_JPY_c02 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:618b31ba-adc1-5107-bc87-8c554f65945b error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:d98a2f1f-b70c-5ce1-8943-1ebecd84d034 error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 42748c49-bcbd-5c10-8e04-ec8a0fd30da8

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:42748c49-bcbd-5c10-8e04-ec8a0fd30da8 agent_run:10295fd7-5fbd-4eb7-b9d2-704224527185`

Proposal: none

> The data is consistent once I reconcile both sides. Let me summarize before proposing:
> 
> - **Break**: 'side=ledger_only', SEK, delta 9946 minor (99.46), pointing at ledger txn 'c0a684c9…' and external 

Steps:

1. `get_case` refs=case:e9c05c92-9c35-5b68-833f-f8d0ff1733e6, ext:psp_a:psp_20260127_SEK_c01, ledger_txn:c0a684c9-6017-57d2-964e-61f22054b37e error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:c0a684c9-6017-57d2-964e-61f22054b37e error=— truncated=false
3. `lookup_external_record` refs=batch:2180c6cd-e36a-5771-bd69-e0043dc353af, ext:psp_a:psp_20260127_SEK_c01 error=— truncated=false
4. `get_settlement_batch` refs=batch:2180c6cd-e36a-5771-bd69-e0043dc353af, ext:psp_a:psp_20260127_SEK_c01, ext:psp_a:psp_20260127_SEK_f01, ext:psp_a:psp_20260127_SEK_p01, ext:psp_a:psp_amb_20260127_sek_090 error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:c0a684c9-6017-57d2-964e-61f22054b37e error=— truncated=false
8. `search_external_records` refs=batch:2180c6cd-e36a-5771-bd69-e0043dc353af, ext:psp_a:psp_20260127_SEK_c01 error=— truncated=false
9. `propose_link` refs=— error=invalid_arguments truncated=false

### 42d9090e-d99b-5bc0-9789-87b514798deb

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:42d9090e-d99b-5bc0-9789-87b514798deb agent_run:c79637e2-d387-41b4-98b1-2b5154bd110f`

Proposal: none

Steps:

1. `get_case` refs=case:6c1ab114-146f-5e80-bdd3-e2f97f2237ae, ext:psp_a:psp_20260123_EUR_c02, ledger_txn:223e207a-4469-5f04-aa28-d55e4579c93f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:223e207a-4469-5f04-aa28-d55e4579c93f error=— truncated=false
3. `lookup_external_record` refs=batch:cb8410bb-52cb-5f9c-b2d9-f50bbcfe3f0e, ext:psp_a:psp_20260123_EUR_c02 error=— truncated=false
4. `get_settlement_batch` refs=batch:cb8410bb-52cb-5f9c-b2d9-f50bbcfe3f0e, ext:psp_a:psp_20260123_EUR_c02, ext:psp_a:psp_20260123_EUR_f01, ext:psp_a:psp_20260123_EUR_p01, ext:psp_a:psp_amb_20260123_eur_072 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:223e207a-4469-5f04-aa28-d55e4579c93f error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
8. `search_external_records` refs=batch:cb8410bb-52cb-5f9c-b2d9-f50bbcfe3f0e, ext:psp_a:psp_20260123_EUR_c02 error=— truncated=false

### 4a8340e9-cdfb-586f-9c30-6d04a7875b8b

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:4a8340e9-cdfb-586f-9c30-6d04a7875b8b agent_run:2679787d-6db7-4253-853e-c1bd6699d519`

Proposal: none

Steps:

1. `get_case` refs=case:5c98afdf-c15e-5610-aee5-be25306af191, ext:psp_a:psp_20260114_USD_c02, ledger_txn:13be8461-0ddc-5793-9a7f-e1d17fc27a2a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:13be8461-0ddc-5793-9a7f-e1d17fc27a2a error=— truncated=false
3. `lookup_external_record` refs=batch:92d44fde-8250-5f17-9da0-ab9c7b242a78, ext:psp_a:psp_20260114_USD_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:92d44fde-8250-5f17-9da0-ab9c7b242a78, ext:psp_a:dup_psp_20260114_USD_c01, ext:psp_a:psp_20260114_USD_c01, ext:psp_a:psp_20260114_USD_c02, ext:psp_a:psp_20260114_USD_f01, ext:psp_a:psp_20260114_USD_p01, ext:psp_a:psp_20260114_USD_r01 error=— truncated=false
6. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:13be8461-0ddc-5793-9a7f-e1d17fc27a2a error=— truncated=false

### 8024d09a-2bec-51b6-9179-1054cdbe9e00

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8024d09a-2bec-51b6-9179-1054cdbe9e00 agent_run:11c08689-72fe-4d4d-af1c-115b87cbd62c`

Proposal: none

> I have enough to resolve this break. Analysis:
> 
> - **Break**: 'side=ledger_only', JPY delta **8374** minor units, with ledger txn '1991beef…' and external record 'ext:psp_a:psp_20260207_JPY_c01' attach

Steps:

1. `get_case` refs=case:e797eadd-3aa4-5dba-8af0-8ab46e8dece8, ext:psp_a:psp_20260207_JPY_c01, ledger_txn:1991beef-a102-52b1-af26-5fb88dcafe49 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1991beef-a102-52b1-af26-5fb88dcafe49 error=— truncated=false
3. `lookup_external_record` refs=batch:bd6d7855-5b43-539b-849d-89c374d04b57, ext:psp_a:psp_20260207_JPY_c01 error=— truncated=false
4. `get_settlement_batch` refs=batch:bd6d7855-5b43-539b-849d-89c374d04b57, ext:psp_a:psp_20260207_JPY_c01, ext:psp_a:psp_20260207_JPY_f01, ext:psp_a:psp_20260207_JPY_p01, ext:psp_a:psp_20260207_JPY_r01, ext:psp_a:psp_cb_20260207_jpy_133 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:1991beef-a102-52b1-af26-5fb88dcafe49 error=— truncated=false
7. `search_external_records` refs=batch:bd6d7855-5b43-539b-849d-89c374d04b57, ext:psp_a:psp_20260207_JPY_c01 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false

### 99fc81fb-c656-5a59-8063-d9e29a9843bd

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:99fc81fb-c656-5a59-8063-d9e29a9843bd agent_run:741dfdc1-ec41-4002-ab39-a19a881a9ffe`

Proposal: none

Steps:

1. `get_case` refs=case:a3299e12-5e58-5668-8d75-77a8e7fb7488, ext:psp_a:psp_20260109_JPY_c01, ledger_txn:3aeb2dec-887f-5616-83d7-c6556516ca15 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:3aeb2dec-887f-5616-83d7-c6556516ca15 error=— truncated=false
3. `lookup_external_record` refs=batch:b2aea6cd-8f51-5da2-9033-793d9db2f027, ext:psp_a:psp_20260109_JPY_c01 error=— truncated=false
4. `get_settlement_batch` refs=batch:b2aea6cd-8f51-5da2-9033-793d9db2f027, ext:psp_a:psp_20260109_JPY_c01, ext:psp_a:psp_20260109_JPY_c02, ext:psp_a:psp_20260109_JPY_f01, ext:psp_a:psp_20260109_JPY_p01 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
7. `search_external_records` refs=batch:b2aea6cd-8f51-5da2-9033-793d9db2f027, ext:psp_a:psp_20260109_JPY_c01 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:48c79a5b-c77f-54bb-9acb-9571337cdc55 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:68ea86bf-b2c1-51f6-9d0b-dba75a87bed7 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:3aeb2dec-887f-5616-83d7-c6556516ca15 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:2911104e-407b-51ff-9d04-150792d1158c error=— truncated=false
12. `propose_link` refs=— error=invalid_arguments truncated=false

### 9a342bb5-03e1-51da-a3a6-59fd4db21641

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:9a342bb5-03e1-51da-a3a6-59fd4db21641 agent_run:cfb79f7e-8b9e-49dc-a66c-fc7bd859ca5c`

Proposal: none

Steps:

1. `get_case` refs=case:010fe36b-d7dd-5cc1-96c4-ec670126fbc2, ext:psp_a:psp_20260128_EUR_c02, ledger_txn:1715f574-a8e4-5fb7-9b68-6a39ab5aac8a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1715f574-a8e4-5fb7-9b68-6a39ab5aac8a error=— truncated=false
3. `lookup_external_record` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c01, ext:psp_a:psp_20260128_EUR_c02, ext:psp_a:psp_20260128_EUR_f01, ext:psp_a:psp_20260128_EUR_p01, ext:psp_a:psp_20260128_EUR_r01, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
6. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:1715f574-a8e4-5fb7-9b68-6a39ab5aac8a error=— truncated=false
8. `search_external_records` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c02 error=— truncated=false

### 9fd19b27-d4c8-5f30-8912-7646f38f593f

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:9fd19b27-d4c8-5f30-8912-7646f38f593f agent_run:ad6a7aaa-ea28-46b6-8634-959e1fa96934`

Proposal: none

Steps:

1. `get_case` refs=case:039955f9-081f-593e-85a6-c4d3720c9832, ext:psp_a:psp_20260117_EUR_c01, ledger_txn:e2120ee0-c372-5ed8-9eb2-ba4009c55ac7 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:e2120ee0-c372-5ed8-9eb2-ba4009c55ac7 error=— truncated=false
3. `lookup_external_record` refs=batch:f376c2e1-e9f8-5db2-bfd1-760a02413f48, ext:psp_a:psp_20260117_EUR_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:f376c2e1-e9f8-5db2-bfd1-760a02413f48, ext:psp_a:dup_psp_20260117_EUR_c02, ext:psp_a:psp_20260117_EUR_c01, ext:psp_a:psp_20260117_EUR_c02, ext:psp_a:psp_20260117_EUR_f01, ext:psp_a:psp_20260117_EUR_p01 error=— truncated=false
6. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=invalid_arguments truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:e2120ee0-c372-5ed8-9eb2-ba4009c55ac7 error=— truncated=false
9. `search_external_records` refs=— error=invalid_arguments truncated=false

### ac5115d4-c4d6-560f-828d-f51726249754

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:ac5115d4-c4d6-560f-828d-f51726249754 agent_run:b14eec5b-36fb-47bc-885b-16aef97a508f`

Proposal: none

Steps:

1. `get_case` refs=case:c490ede8-c6e6-54ad-b4c7-8cc7c7a7f3e7, ext:psp_a:psp_20260201_USD_c02, ledger_txn:7d3e793c-0e50-5686-ada3-06bf359f20e2 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:7d3e793c-0e50-5686-ada3-06bf359f20e2 error=— truncated=false
3. `lookup_external_record` refs=batch:d4c47016-2ddc-5bc0-aae6-d8bb4f045e09, ext:psp_a:psp_20260201_USD_c02 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:d4c47016-2ddc-5bc0-aae6-d8bb4f045e09, ext:psp_a:psp_20260201_USD_c01, ext:psp_a:psp_20260201_USD_c02, ext:psp_a:psp_20260201_USD_f01, ext:psp_a:psp_20260201_USD_p01, ext:psp_a:psp_20260201_USD_r01, ext:psp_a:psp_cb_20260201_usd_111 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:7d3e793c-0e50-5686-ada3-06bf359f20e2 error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:b0d6c2e2-4fe9-5ae5-947c-8990d320fd25 error=— truncated=false
9. `search_external_records` refs=batch:d4c47016-2ddc-5bc0-aae6-d8bb4f045e09, ext:psp_a:psp_20260201_USD_c02 error=— truncated=false

### c83fdee9-bdc2-5011-9804-003a3c2bacc0

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:c83fdee9-bdc2-5011-9804-003a3c2bacc0 agent_run:2edc0039-792d-4ecc-bad6-9862f3ba7c47`

Proposal: none

Steps:

1. `get_case` refs=case:93541c4a-bffe-5f8f-8ec4-1a3d049a70ea, ext:psp_a:psp_20260110_USD_c01, ledger_txn:7d9e4147-99d6-5a27-83a9-34666fda5d0b error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:7d9e4147-99d6-5a27-83a9-34666fda5d0b error=— truncated=false
3. `lookup_external_record` refs=batch:7d3811e8-2888-545a-9f80-d03b7da90296, ext:psp_a:psp_20260110_USD_c01 error=— truncated=false
4. `get_settlement_batch` refs=batch:7d3811e8-2888-545a-9f80-d03b7da90296, ext:psp_a:psp_20260110_USD_c01, ext:psp_a:psp_20260110_USD_c02, ext:psp_a:psp_20260110_USD_f01, ext:psp_a:psp_20260110_USD_p01, ext:psp_a:psp_20260110_USD_r01 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_fee_schedule` refs=— error=invalid_arguments truncated=false

### d8440700-cbeb-5981-bb33-ddafd8ec38e9

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:d8440700-cbeb-5981-bb33-ddafd8ec38e9 agent_run:5e599860-8540-4e07-b8b8-0abc64577f3c`

Proposal: none

Steps:

1. `get_case` refs=case:0e86c285-1def-5b26-b8ad-8f8bd6dc58aa, ext:psp_a:psp_20260201_SEK_c01, ledger_txn:669d2dfc-2877-504a-b3e7-a0b61dfc6074 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:669d2dfc-2877-504a-b3e7-a0b61dfc6074 error=— truncated=false
3. `lookup_external_record` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:psp_20260201_SEK_c01 error=— truncated=false
4. `get_settlement_batch` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:dup_psp_20260201_SEK_c02, ext:psp_a:psp_20260201_SEK_c01, ext:psp_a:psp_20260201_SEK_c02, ext:psp_a:psp_20260201_SEK_f01, ext:psp_a:psp_20260201_SEK_p01, ext:psp_a:psp_20260201_SEK_r01, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:669d2dfc-2877-504a-b3e7-a0b61dfc6074 error=— truncated=false
8. `search_external_records` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:psp_20260201_SEK_c01 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false

### e30704a6-d83c-5367-bef9-0df9d04633bd

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:e30704a6-d83c-5367-bef9-0df9d04633bd agent_run:6831c90b-9c3f-4422-979e-f1e115e21eef`

Proposal: none

> Analysis complete. The ledger txn and the PSP record agree on gross (22,188), fee (673 — matches the fee schedule: 290 bps = 643.45 + 30 fixed = 673.45 → 673) and net (21,515 = 22,188 − 673). The ledg

Steps:

1. `get_case` refs=case:23547415-1a0d-5c56-8bee-63a2a7919764, ext:psp_a:psp_20260123_USD_c02, ledger_txn:47c011d2-fba3-5ffd-b6b0-e2b35d7596ed error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:47c011d2-fba3-5ffd-b6b0-e2b35d7596ed error=— truncated=false
3. `lookup_external_record` refs=batch:c5c7c6b0-f3dc-5a3f-a67b-20e437d5f8a3, ext:psp_a:psp_20260123_USD_c02 error=— truncated=false
4. `get_settlement_batch` refs=batch:c5c7c6b0-f3dc-5a3f-a67b-20e437d5f8a3, ext:psp_a:psp_20260123_USD_c01, ext:psp_a:psp_20260123_USD_c02, ext:psp_a:psp_20260123_USD_f01, ext:psp_a:psp_20260123_USD_p01, ext:psp_a:psp_amb_20260123_usd_075 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:47c011d2-fba3-5ffd-b6b0-e2b35d7596ed error=— truncated=false
7. `search_external_records` refs=batch:c5c7c6b0-f3dc-5a3f-a67b-20e437d5f8a3, ext:psp_a:psp_20260123_USD_c02 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `propose_link` refs=— error=invalid_arguments truncated=false

### eb553588-5930-5609-83bb-a4ba76b56f59

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:eb553588-5930-5609-83bb-a4ba76b56f59 agent_run:56049cd7-503e-4625-af4d-fae3b9c634b8`

Proposal: none

Steps:

1. `get_case` refs=case:62104e56-db5b-5993-88a5-8a2709b38058, ext:psp_a:psp_20260127_JPY_c01, ledger_txn:9d9e4719-568a-59f9-84e3-96428ae0f6bf error=— truncated=false
2. `lookup_external_record` refs=batch:1b9b35e3-98d8-5c06-8559-2d989c05a1ca, ext:psp_a:psp_20260127_JPY_c01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:9d9e4719-568a-59f9-84e3-96428ae0f6bf error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:1b9b35e3-98d8-5c06-8559-2d989c05a1ca, ext:psp_a:dup_psp_20260127_JPY_c02, ext:psp_a:psp_20260127_JPY_c01, ext:psp_a:psp_20260127_JPY_c02, ext:psp_a:psp_20260127_JPY_f01, ext:psp_a:psp_20260127_JPY_p01, ext:psp_a:psp_amb_20260127_jpy_089 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:9d9e4719-568a-59f9-84e3-96428ae0f6bf error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=invalid_arguments truncated=false
10. `search_external_records` refs=batch:1b9b35e3-98d8-5c06-8559-2d989c05a1ca, ext:psp_a:psp_20260127_JPY_c01 error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `propose_link` refs=— error=invalid_arguments truncated=false

### efbe8c69-8f3b-5445-aad2-d1dc50247da3

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:efbe8c69-8f3b-5445-aad2-d1dc50247da3 agent_run:c866538d-78ff-41fe-a5bf-beb7d1943a21`

Proposal: none

Steps:

1. `get_case` refs=case:049f7372-4668-50ac-a62d-4c9564d037f1, ext:psp_a:psp_20260105_USD_c02, ledger_txn:f95dcd47-8822-5c2c-82eb-44e1a2973a85 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:f95dcd47-8822-5c2c-82eb-44e1a2973a85 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c02 error=— truncated=false
4. `get_settlement_batch` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c01, ext:psp_a:psp_20260105_USD_c02, ext:psp_a:psp_20260105_USD_f01, ext:psp_a:psp_20260105_USD_p01, ext:psp_a:psp_fx_20260105_usd_031, ext:psp_a:psp_fx_20260105_usd_032, ext:psp_a:psp_fx_20260105_usd_033, ext:psp_a:psp_fx_20260105_usd_034, ext:psp_a:psp_fx_20260105_usd_035, ext:psp_a:psp_fx_20260105_usd_036, ext:psp_a:psp_fx_20260105_usd_037, ext:psp_a:psp_fx_20260105_usd_038, ext:psp_a:psp_fx_20260105_usd_039, ext:psp_a:psp_fx_20260105_usd_040, ext:psp_a:psp_fx_20260105_usd_041, ext:psp_a:psp_fx_20260105_usd_042, ext:psp_a:psp_fx_20260105_usd_043, ext:psp_a:psp_fx_20260105_usd_044, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:f95dcd47-8822-5c2c-82eb-44e1a2973a85 error=— truncated=false
7. `search_external_records` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_20260105_USD_c02 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false

_Snapshot truncated by the safe bound._

### f5d7cd51-ce3d-5697-93d6-b21b11ab37d6

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:f5d7cd51-ce3d-5697-93d6-b21b11ab37d6 agent_run:d28b1f25-4bd7-4c64-af8d-cb048f10d4b3`

Proposal: none

Steps:

1. `get_case` refs=case:79f6eb7e-4951-57e3-8e08-bc77faf4f415, ext:psp_a:psp_20260129_JPY_c01, ledger_txn:773e43fc-6ca8-5c79-9e14-4dca78f1a9ae error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:773e43fc-6ca8-5c79-9e14-4dca78f1a9ae error=— truncated=false
3. `lookup_external_record` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_20260129_JPY_c01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_20260129_JPY_c01, ext:psp_a:psp_20260129_JPY_f01, ext:psp_a:psp_20260129_JPY_p01, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:773e43fc-6ca8-5c79-9e14-4dca78f1a9ae error=— truncated=false
7. `search_external_records` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_20260129_JPY_c01 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false

### f5f19c8e-941c-5095-9894-ed4e43285556

Locator: `run:75bc9906-9ad0-4153-8756-82d548b33195 scenario:f5f19c8e-941c-5095-9894-ed4e43285556 agent_run:0f31adfa-dc8f-431d-b167-41edd44e5453`

Proposal: none

Steps:

1. `get_case` refs=case:b70c670b-20ca-5446-8839-163a2e66825d, ext:psp_a:psp_20260128_EUR_c01, ledger_txn:a4666577-283a-5a5f-b415-0d33fda709e5 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:a4666577-283a-5a5f-b415-0d33fda709e5 error=— truncated=false
3. `lookup_external_record` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c01 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c01, ext:psp_a:psp_20260128_EUR_c02, ext:psp_a:psp_20260128_EUR_f01, ext:psp_a:psp_20260128_EUR_p01, ext:psp_a:psp_20260128_EUR_r01, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:a4666577-283a-5a5f-b415-0d33fda709e5 error=— truncated=false
8. `search_external_records` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c01 error=— truncated=false

### 09dc3076-70c1-59ff-a1da-4c493334dfff

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:09dc3076-70c1-59ff-a1da-4c493334dfff agent_run:fc23e44c-8ac4-43b4-80a3-6eddb597738d`

Proposal: none

Steps:

1. `get_case` refs=case:30603e80-b773-5bfd-917e-c2b1ec36a548, ledger_txn:b6eeafa9-1342-5940-9078-b333b4ad221b error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b6eeafa9-1342-5940-9078-b333b4ad221b error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_settlement_batch` refs=— error=not_found truncated=false
11. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 0cc59dae-a136-53b4-bb63-63ee6b78a89c

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:0cc59dae-a136-53b4-bb63-63ee6b78a89c agent_run:be8a7c29-7714-495d-96b9-3ac6e509ecea`

Proposal: none

Steps:

1. `get_case` refs=case:8160f731-2009-5024-9173-e69e5201f968, ledger_txn:633d2e18-4804-599e-b6ca-5b88a96cc40f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:633d2e18-4804-599e-b6ca-5b88a96cc40f error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `lookup_external_record` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `lookup_external_record` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_settlement_batch` refs=— error=not_found truncated=false
13. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 15f0f821-3057-5529-bfd9-0912e3c03ded

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:15f0f821-3057-5529-bfd9-0912e3c03ded agent_run:06fe3564-3a5f-41e2-98a4-0ec69e14cad9`

Proposal: none

Steps:

1. `get_case` refs=case:30ffe520-74f7-5327-a09a-8769aecc6ff7, ledger_txn:407d28f2-1cd5-5fff-a4fb-8feac18a7f4b error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:407d28f2-1cd5-5fff-a4fb-8feac18a7f4b error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:407d28f2-1cd5-5fff-a4fb-8feac18a7f4b error=— truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
14. `lookup_external_record` refs=— error=not_found truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 1af31180-fc28-5023-af8a-3e70ad52205a

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:1af31180-fc28-5023-af8a-3e70ad52205a agent_run:4cf669c6-7531-4b49-9ab4-59b7c0a683cf`

Proposal: none

Steps:

1. `get_case` refs=case:b4d282ff-9af4-50a2-86bf-bcfdfeeb495c, ledger_txn:275d934d-ee8e-5d7b-9817-4dff4bf7d3ab error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:275d934d-ee8e-5d7b-9817-4dff4bf7d3ab error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:275d934d-ee8e-5d7b-9817-4dff4bf7d3ab error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
8. `lookup_external_record` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=invalid_arguments truncated=false

### 1ea5def1-bc6c-50b8-b353-dea6ee78592d

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:1ea5def1-bc6c-50b8-b353-dea6ee78592d agent_run:79314611-e393-44fc-8a70-404f55a3272b`

Proposal: none

Steps:

1. `get_case` refs=case:a8831786-f34f-5ab2-9718-cce9cb47199c, ledger_txn:a1232518-22ae-552b-bca3-d5410a1e545f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:a1232518-22ae-552b-bca3-d5410a1e545f error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:a1232518-22ae-552b-bca3-d5410a1e545f error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `lookup_external_record` refs=— error=not_found truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false

### 283b0141-d996-5bd5-940b-41cfb6872cf6

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:283b0141-d996-5bd5-940b-41cfb6872cf6 agent_run:3b6e8d21-d701-42e7-8b17-82dd5a921ffc`

Proposal: none

Steps:

1. `get_case` refs=case:caf7c32b-eaf7-54b4-b9b5-749bbc890d64, ledger_txn:dddcc75f-3c34-5362-9cdb-b9d73b569268 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:dddcc75f-3c34-5362-9cdb-b9d73b569268 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=ledger_txn:dddcc75f-3c34-5362-9cdb-b9d73b569268 error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=invalid_arguments truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 2971a722-8eea-5032-80e3-cb05f2af3426

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:2971a722-8eea-5032-80e3-cb05f2af3426 agent_run:198f7f81-970c-49ba-baa8-d8092a46692b`

Proposal: none

Steps:

1. `get_case` refs=case:9002a6dd-4738-5f4d-ab07-b8fe1d2fec95, ledger_txn:b8986e82-63b2-508b-8c2d-3ee1dd1d7132 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b8986e82-63b2-508b-8c2d-3ee1dd1d7132 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:b8986e82-63b2-508b-8c2d-3ee1dd1d7132 error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
10. `get_settlement_batch` refs=— error=not_found truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=invalid_arguments truncated=false
13. `search_external_records` refs=— error=invalid_arguments truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 3a323ec3-63cb-5686-8577-d428cdd2be15

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3a323ec3-63cb-5686-8577-d428cdd2be15 agent_run:c24a6317-ddff-47ac-9614-be44eaf8dd44`

Proposal: none

Steps:

1. `get_case` refs=case:73c65a4b-50bc-5339-8d90-23baa167bfd1, ledger_txn:08eed9a2-06ea-55f1-b172-93483e3ebe2f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:08eed9a2-06ea-55f1-b172-93483e3ebe2f error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:08eed9a2-06ea-55f1-b172-93483e3ebe2f error=— truncated=false
7. `get_settlement_batch` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 3a7a851b-5fec-5af6-8604-ad44b891a6c0

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3a7a851b-5fec-5af6-8604-ad44b891a6c0 agent_run:05a8740d-6c04-4bd9-a4c7-3df23e8850ad`

Proposal: none

Steps:

1. `get_case` refs=case:be459a91-34ed-5e19-a56c-c6b40dff7669, ledger_txn:34a8bd43-12e8-5930-be8d-3845d5827248 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:34a8bd43-12e8-5930-be8d-3845d5827248 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=— error=not_found truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:34a8bd43-12e8-5930-be8d-3845d5827248 error=— truncated=false
10. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 3e444902-8ce4-5f39-93f8-00250eb9a9ff

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3e444902-8ce4-5f39-93f8-00250eb9a9ff agent_run:9d5b705c-b0e8-4d77-83ac-b490d8a39be4`

Proposal: none

Steps:

1. `get_case` refs=case:e1be17a7-2b31-5c12-902d-b927fb21000f, ledger_txn:fc6490eb-70d6-514e-9dfe-bbe0b17a9212 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:fc6490eb-70d6-514e-9dfe-bbe0b17a9212 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:fc6490eb-70d6-514e-9dfe-bbe0b17a9212 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_settlement_batch` refs=— error=not_found truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=invalid_arguments truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 3ffd0e19-30bb-5e4d-af70-8219f13cdc06

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3ffd0e19-30bb-5e4d-af70-8219f13cdc06 agent_run:4f2bb0f0-7a1a-4c42-ba12-734ab89ae8eb`

Proposal: none

Steps:

1. `get_case` refs=case:e34a6773-eebd-5975-9e4d-127e5ae8c839, ledger_txn:fa42bcb4-e908-5cbc-95eb-2ea644efdab4 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:fa42bcb4-e908-5cbc-95eb-2ea644efdab4 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:fa42bcb4-e908-5cbc-95eb-2ea644efdab4 error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `get_settlement_batch` refs=— error=not_found truncated=false

### 54b5e440-7cac-5b0a-a672-3f7c7a808063

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:54b5e440-7cac-5b0a-a672-3f7c7a808063 agent_run:807f4c28-8a6f-4bf8-aa84-4e2b0f86a195`

Proposal: none

Steps:

1. `get_case` refs=case:12161258-be87-5cef-b9de-c888904a96a3, ledger_txn:cd009ad4-47e6-59dd-bf11-dbe14f152aa8 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:cd009ad4-47e6-59dd-bf11-dbe14f152aa8 error=— truncated=false
3. `search_external_records` refs=— error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_settlement_batch` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `get_fee_schedule` refs=— error=not_found truncated=false
15. `lookup_external_record` refs=— error=not_found truncated=false

### 56ad5eba-886d-5bbf-bc7e-44659fc235e5

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:56ad5eba-886d-5bbf-bc7e-44659fc235e5 agent_run:92e8f473-2984-4f96-8f4f-550cb5681be2`

Proposal: none

Steps:

1. `get_case` refs=case:bdaea92b-0bd5-5d0a-b8b0-3b7fb707514d, ledger_txn:8176f587-99a0-5b40-9ee9-820880bde4b3 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:8176f587-99a0-5b40-9ee9-820880bde4b3 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:8176f587-99a0-5b40-9ee9-820880bde4b3 error=— truncated=false
7. `get_settlement_batch` refs=— error=not_found truncated=false
8. `lookup_external_record` refs=— error=not_found truncated=false
9. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
10. `search_external_records` refs=— error=invalid_arguments truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 5a2d9e1c-77dc-5ea7-ac7e-f7b3d1ad6bc4

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:5a2d9e1c-77dc-5ea7-ac7e-f7b3d1ad6bc4 agent_run:e3765af0-f070-487d-9f86-e5cc26abedec`

Proposal: none

Steps:

1. `get_case` refs=case:95733297-04bd-5c7d-b5af-d1311bac740b, ledger_txn:bb5cedb3-5b14-54ef-ac2a-f92cddffe7c9 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:bb5cedb3-5b14-54ef-ac2a-f92cddffe7c9 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:bb5cedb3-5b14-54ef-ac2a-f92cddffe7c9 error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_settlement_batch` refs=— error=not_found truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 5c01a19e-4fe3-5cc1-bf91-c99dcd52605c

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:5c01a19e-4fe3-5cc1-bf91-c99dcd52605c agent_run:48005eb7-ab26-409c-9b6f-b34a5e745b46`

Proposal: none

Steps:

1. `get_case` refs=case:cd05a74d-2ba6-55a9-b7ea-fe3ac1374b0e, ledger_txn:379d2b6e-0c69-5c3b-8a54-be3ab414200e error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:379d2b6e-0c69-5c3b-8a54-be3ab414200e error=— truncated=false
3. `search_external_records` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_settlement_batch` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 61901e45-4b90-569c-bbce-1e8cca268532

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:61901e45-4b90-569c-bbce-1e8cca268532 agent_run:4962bebd-3c30-466d-af3e-407cdf109fb9`

Proposal: none

Steps:

1. `get_case` refs=case:10761686-956e-5e15-9a0c-ba8e178d774b, ledger_txn:c4276b3f-9264-5e67-95d8-bee392b60931 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:c4276b3f-9264-5e67-95d8-bee392b60931 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:c4276b3f-9264-5e67-95d8-bee392b60931 error=— truncated=false
7. `lookup_external_record` refs=— error=not_found truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=invalid_arguments truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `lookup_external_record` refs=— error=not_found truncated=false

### 6dcac1d9-07d6-55d0-9d0c-feecd6771969

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:6dcac1d9-07d6-55d0-9d0c-feecd6771969 agent_run:45c36b90-b7db-4a69-a11f-dc92cc0d75c6`

Proposal: none

Steps:

1. `get_case` refs=case:80b1cc98-c4c2-522a-a63b-b6ad29696fd0, ledger_txn:11744d8f-2aa4-57a0-bc48-7f9a9076d70a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:11744d8f-2aa4-57a0-bc48-7f9a9076d70a error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:11744d8f-2aa4-57a0-bc48-7f9a9076d70a error=— truncated=false
7. `get_settlement_batch` refs=— error=not_found truncated=false
8. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=invalid_arguments truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=invalid_arguments truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 792f7367-1f17-519d-9f8d-499be8873c63

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:792f7367-1f17-519d-9f8d-499be8873c63 agent_run:d41bcbb4-f31e-4ff9-9d7d-a401aab0b38b`

Proposal: none

Steps:

1. `get_case` refs=case:588d3974-0bad-5d47-b6fd-ea43b976973f, ledger_txn:78b8af66-c12f-5f3b-9781-a4f7f2463d37 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:78b8af66-c12f-5f3b-9781-a4f7f2463d37 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:78b8af66-c12f-5f3b-9781-a4f7f2463d37 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 8d78c09b-eaaf-5c26-8a5f-b01c745f0c94

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:8d78c09b-eaaf-5c26-8a5f-b01c745f0c94 agent_run:30adfa9c-9999-47f0-8ec2-11be4d48f2d8`

Proposal: none

Steps:

1. `get_case` refs=case:7258e79d-ccfa-5220-9472-ce122f19c991, ledger_txn:4488a2b5-7b7c-51d0-a471-d1f3e8669b0e error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:4488a2b5-7b7c-51d0-a471-d1f3e8669b0e error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `get_settlement_batch` refs=— error=not_found truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:4488a2b5-7b7c-51d0-a471-d1f3e8669b0e error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 914de008-bd9d-5909-b800-828a58322aad

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:914de008-bd9d-5909-b800-828a58322aad agent_run:6f36d367-89e4-4d6a-bce6-37de431aa154`

Proposal: none

Steps:

1. `get_case` refs=case:ddca8c16-595e-5fe9-ad64-6236c1ba2eaf, ledger_txn:23bda8f3-a878-5b39-b3cd-040293b020c1 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:23bda8f3-a878-5b39-b3cd-040293b020c1 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=invalid_arguments truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_settlement_batch` refs=— error=not_found truncated=false
13. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 96afcfe8-b56c-5cbe-ad67-a0de6f8484fc

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:96afcfe8-b56c-5cbe-ad67-a0de6f8484fc agent_run:36f8d5bb-410e-4297-a9ca-948c61de69ca`

Proposal: none

Steps:

1. `get_case` refs=case:8d6774ea-583b-58e2-ba18-546b8dea6003, ledger_txn:ed8657fb-3daf-58dc-8a05-91437f482b77 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:ed8657fb-3daf-58dc-8a05-91437f482b77 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:ed8657fb-3daf-58dc-8a05-91437f482b77 error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_settlement_batch` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=invalid_arguments truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
15. `lookup_external_record` refs=— error=not_found truncated=false

### a0438d1f-6d02-5a34-adaa-3d28e75d0285

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:a0438d1f-6d02-5a34-adaa-3d28e75d0285 agent_run:3567cbd3-2aa7-4f6b-90f9-277b7f82880f`

Proposal: none

Steps:

1. `get_case` refs=case:9ebe09f1-750c-5a02-8330-3b34f4c1d1f9, ledger_txn:d36809fb-e7b6-5191-befb-b9399b79c15a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:d36809fb-e7b6-5191-befb-b9399b79c15a error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:d36809fb-e7b6-5191-befb-b9399b79c15a error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_settlement_batch` refs=— error=not_found truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false

### b87afebc-ce5c-50bf-b9c2-572f12ad50a0

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:b87afebc-ce5c-50bf-b9c2-572f12ad50a0 agent_run:e95ab8dc-38bb-48d0-a7c2-df5375d51d5b`

Proposal: none

Steps:

1. `get_case` refs=case:f17843ed-899d-5dec-b324-adc3ce5d9260, ledger_txn:5cc705be-0f01-53ef-823f-723c3217cff2 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:5cc705be-0f01-53ef-823f-723c3217cff2 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:5cc705be-0f01-53ef-823f-723c3217cff2 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### bd608cd9-2e81-5296-a11b-919134115dd3

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:bd608cd9-2e81-5296-a11b-919134115dd3 agent_run:e70cfec5-f876-4262-8fb8-c798ce74f522`

Proposal: none

Steps:

1. `get_case` refs=case:6703005a-ed17-5205-a773-4b1db82a554f, ledger_txn:8a5b7b73-3421-5a19-bf94-a6ff874b5dd8 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:8a5b7b73-3421-5a19-bf94-a6ff874b5dd8 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:8a5b7b73-3421-5a19-bf94-a6ff874b5dd8 error=— truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `lookup_external_record` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### cf1ab8f4-1338-56c4-90cb-515d160c10c9

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:cf1ab8f4-1338-56c4-90cb-515d160c10c9 agent_run:1ebce8e9-ee1e-4ee5-a902-ff7555931e72`

Proposal: none

Steps:

1. `get_case` refs=case:f5abaa8e-0704-587c-ac09-295ce7eebe7d, ledger_txn:75608163-a681-5f35-bf9d-f595afa95c20 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:75608163-a681-5f35-bf9d-f595afa95c20 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `lookup_external_record` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_settlement_batch` refs=— error=not_found truncated=false
11. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
12. `search_external_records` refs=— error=invalid_arguments truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### d3ed2e84-cdcf-55f2-aca0-983f93fcd228

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:d3ed2e84-cdcf-55f2-aca0-983f93fcd228 agent_run:41dc677f-7da1-42f0-9fa1-8560ea4dc603`

Proposal: none

Steps:

1. `get_case` refs=case:b3e45e85-2224-5240-98b6-27cb49a7ed14, ledger_txn:07589322-fbb7-5c3b-9a6d-445f7ff07d05 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:07589322-fbb7-5c3b-9a6d-445f7ff07d05 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:07589322-fbb7-5c3b-9a6d-445f7ff07d05 error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
10. `get_fee_schedule` refs=— error=not_found truncated=false
11. `get_settlement_batch` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `get_settlement_batch` refs=— error=not_found truncated=false
15. `search_external_records` refs=— error=invalid_arguments truncated=false

### d62177f2-59d3-5ba3-be2a-13050f353725

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:d62177f2-59d3-5ba3-be2a-13050f353725 agent_run:3fd1bdf4-d0f5-4f9d-b287-2f8b8a366e9d`

Proposal: none

Steps:

1. `get_case` refs=case:3b3dac34-0e51-59b7-bf63-e985db0a95c3, ledger_txn:1907051c-e9ec-59a9-973f-da41bc0f9405 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1907051c-e9ec-59a9-973f-da41bc0f9405 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:1907051c-e9ec-59a9-973f-da41bc0f9405 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `get_settlement_batch` refs=— error=not_found truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### ef5c4fe1-39db-539c-9ed7-256cf3842bd7

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:ef5c4fe1-39db-539c-9ed7-256cf3842bd7 agent_run:25bce7c2-24a9-4a80-83d0-c447a2fd7f21`

Proposal: none

Steps:

1. `get_case` refs=case:365d9061-8ea0-5b3f-b6df-c57b76afffc6, ledger_txn:2f71c551-9646-533d-bc0b-7229f24789ec error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:2f71c551-9646-533d-bc0b-7229f24789ec error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_settlement_batch` refs=— error=not_found truncated=false
9. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:2f71c551-9646-533d-bc0b-7229f24789ec error=— truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### f6d3878a-93f9-5303-bd6a-9eb3895db49b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f6d3878a-93f9-5303-bd6a-9eb3895db49b agent_run:34abff7d-df26-4573-b52f-a685a306d470`

Proposal: none

Steps:

1. `get_case` refs=case:45c0ffa5-124b-5897-b052-4bee2e6be0b9, ledger_txn:9f2982cc-a51f-5626-b2dc-c7831e220659 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:9f2982cc-a51f-5626-b2dc-c7831e220659 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `get_settlement_batch` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=invalid_arguments truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `lookup_external_record` refs=— error=not_found truncated=false

### f9e43e5d-565c-5652-8591-f085f085359d

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:f9e43e5d-565c-5652-8591-f085f085359d agent_run:7d85bbbf-129a-4e9b-b1a7-fbcef6f6e585`

Proposal: none

Steps:

1. `get_case` refs=case:536c78b2-f210-5730-87fd-609474400b75, ledger_txn:af19c540-70b7-5657-8b79-f7b050c83bec error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:af19c540-70b7-5657-8b79-f7b050c83bec error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:af19c540-70b7-5657-8b79-f7b050c83bec error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
11. `lookup_external_record` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=invalid_arguments truncated=false
13. `search_external_records` refs=— error=invalid_arguments truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### 06d0085a-4df8-56ab-bc19-a00858438464

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:06d0085a-4df8-56ab-bc19-a00858438464 agent_run:9a0195b9-d4f4-4392-877a-ce1fe5e13ded`

Proposal: none

Steps:

1. `get_case` refs=case:2f4d4ab0-8eea-58d5-8a71-cea98e5b5289, ext:psp_a:psp_20260120_EUR_r01, ledger_txn:2424eb23-ed8f-5b18-b560-473c5fb09443 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:2424eb23-ed8f-5b18-b560-473c5fb09443 error=— truncated=false
3. `lookup_external_record` refs=batch:095d8789-f0c0-5353-ae8d-8d8e408302d6, ext:psp_a:psp_20260120_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:095d8789-f0c0-5353-ae8d-8d8e408302d6, ext:psp_a:psp_20260120_EUR_c01, ext:psp_a:psp_20260120_EUR_f01, ext:psp_a:psp_20260120_EUR_p01, ext:psp_a:psp_20260120_EUR_r01 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:2424eb23-ed8f-5b18-b560-473c5fb09443 error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_fee_schedule` refs=— error=not_found truncated=false
13. `search_external_records` refs=batch:095d8789-f0c0-5353-ae8d-8d8e408302d6, ext:psp_a:psp_20260120_EUR_r01 error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:a0a88dc0-8cba-5a64-ba53-7f6e700265a0 error=— truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### 0eefca2e-818c-532e-a5a4-fb2e859306b9

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:0eefca2e-818c-532e-a5a4-fb2e859306b9 agent_run:5c862cfc-2458-431f-94d4-b5e48a0aa959`

Proposal: none

Steps:

1. `get_case` refs=case:72c7196d-2486-56ca-9184-77a5ad561338, ext:psp_a:psp_20260128_JPY_r01, ledger_txn:22d3e77d-0d41-54f1-a264-84cd72a6bac8 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:22d3e77d-0d41-54f1-a264-84cd72a6bac8 error=— truncated=false
3. `lookup_external_record` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:psp_20260128_JPY_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:dup_psp_20260128_JPY_c02, ext:psp_a:psp_20260128_JPY_c01, ext:psp_a:psp_20260128_JPY_c02, ext:psp_a:psp_20260128_JPY_f01, ext:psp_a:psp_20260128_JPY_p01, ext:psp_a:psp_20260128_JPY_r01, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
6. `get_fee_schedule` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:22d3e77d-0d41-54f1-a264-84cd72a6bac8 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:9ec27bd5-18e5-5444-ae29-b1d580c24680 error=— truncated=false
11. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:3f98d607-4cd5-5a86-9afc-9bf2435a8743 error=— truncated=false
13. `lookup_ledger_txn` refs=ledger_txn:935e403c-442e-5b2a-8b96-6fb462d1108d error=— truncated=false
14. `lookup_ledger_txn` refs=ledger_txn:ff314728-9c8e-5f5a-ad48-26a41518b262 error=— truncated=false
15. `lookup_ledger_txn` refs=— error=not_found truncated=false

### 10066788-e057-5ff4-8295-cb5e7957c943

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:10066788-e057-5ff4-8295-cb5e7957c943 agent_run:137d676f-9724-41f2-9581-740bb5a245f6`

Proposal: none

Steps:

1. `get_case` refs=case:d8ceffb3-f445-556f-a4fa-e52f9573b0b1, ext:psp_a:psp_20260205_USD_r01, ledger_txn:6e5598d5-4d9e-5b2a-ac60-7ec3c050f67f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:6e5598d5-4d9e-5b2a-ac60-7ec3c050f67f error=— truncated=false
3. `lookup_external_record` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_20260205_USD_r01 error=— truncated=false
4. `get_settlement_batch` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_20260205_USD_c01, ext:psp_a:psp_20260205_USD_c02, ext:psp_a:psp_20260205_USD_f01, ext:psp_a:psp_20260205_USD_p01, ext:psp_a:psp_20260205_USD_r01, ext:psp_a:psp_cb_20260205_usd_127 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_fee_schedule` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:6e5598d5-4d9e-5b2a-ac60-7ec3c050f67f error=— truncated=false
10. `search_external_records` refs=— error=invalid_arguments truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_20260205_USD_r01 error=— truncated=false
14. `get_fx_rate` refs=— error=invalid_arguments truncated=false
15. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false

### 240017d2-ba4c-56e4-8c0d-f5723894014b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:240017d2-ba4c-56e4-8c0d-f5723894014b agent_run:4ce839fc-a23b-4ffe-acf0-58d499bb0ca8`

Proposal: none

Steps:

1. `get_case` refs=case:0fd1d609-9b94-5205-89d2-000925de15a4, ext:psp_a:psp_20260124_SEK_r01, ledger_txn:8b965542-2ec7-5799-9d9a-0d986bdd490f error=— truncated=false
2. `lookup_external_record` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_20260124_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:8b965542-2ec7-5799-9d9a-0d986bdd490f error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_20260124_SEK_c01, ext:psp_a:psp_20260124_SEK_c02, ext:psp_a:psp_20260124_SEK_f01, ext:psp_a:psp_20260124_SEK_p01, ext:psp_a:psp_20260124_SEK_r01, ext:psp_a:psp_amb_20260124_sek_078 error=— truncated=false
6. `get_fee_schedule` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:8b965542-2ec7-5799-9d9a-0d986bdd490f error=— truncated=false
10. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
11. `get_fee_schedule` refs=— error=not_found truncated=false
12. `get_fee_schedule` refs=— error=not_found truncated=false

### 371091f6-2683-50f4-8c90-041c0e40851f

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:371091f6-2683-50f4-8c90-041c0e40851f agent_run:6dfe0443-9b6f-4b4d-ab29-d2a8a0291664`

Proposal: none

Steps:

1. `get_case` refs=case:f566139f-c51d-57cd-9ffb-1c5cd87dc302, ext:psp_a:psp_20260114_SEK_r01, ledger_txn:fa670050-1282-5c43-8d6b-2857d9c8f9d8 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:fa670050-1282-5c43-8d6b-2857d9c8f9d8 error=— truncated=false
3. `lookup_external_record` refs=batch:f2b1645b-1fee-5b7c-93ad-2d7431dea347, ext:psp_a:psp_20260114_SEK_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:f2b1645b-1fee-5b7c-93ad-2d7431dea347, ext:psp_a:dup_psp_20260114_SEK_c02, ext:psp_a:psp_20260114_SEK_c01, ext:psp_a:psp_20260114_SEK_c02, ext:psp_a:psp_20260114_SEK_f01, ext:psp_a:psp_20260114_SEK_p01, ext:psp_a:psp_20260114_SEK_r01 error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:fa670050-1282-5c43-8d6b-2857d9c8f9d8 error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
10. `get_fee_schedule` refs=— error=not_found truncated=false

### 37e45da1-b4c6-51d6-9797-656f6abce872

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:37e45da1-b4c6-51d6-9797-656f6abce872 agent_run:f45d4788-7ed3-48bc-9874-292b8a897802`

Proposal: none

Steps:

1. `get_case` refs=case:84a5e66a-3a08-5a68-8576-05f467ebc8c5, ext:psp_a:psp_20260114_EUR_r01, ledger_txn:6af27659-10aa-5282-ae16-bdd565557e9d error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:6af27659-10aa-5282-ae16-bdd565557e9d error=— truncated=false
3. `lookup_external_record` refs=batch:0deba858-e00e-5a5d-b1ca-5befad9d7baf, ext:psp_a:psp_20260114_EUR_r01 error=— truncated=false
4. `get_settlement_batch` refs=batch:0deba858-e00e-5a5d-b1ca-5befad9d7baf, ext:psp_a:psp_20260114_EUR_c02, ext:psp_a:psp_20260114_EUR_f01, ext:psp_a:psp_20260114_EUR_p01, ext:psp_a:psp_20260114_EUR_r01 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_fee_schedule` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:6af27659-10aa-5282-ae16-bdd565557e9d error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=batch:0deba858-e00e-5a5d-b1ca-5befad9d7baf, ext:psp_a:psp_20260114_EUR_r01 error=— truncated=false

### 3a637e29-f198-5d64-be98-1b542623e9ce

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:3a637e29-f198-5d64-be98-1b542623e9ce agent_run:c8bc25ff-2a42-4570-93e1-9e5fca3a739c`

Proposal: none

Steps:

1. `get_case` refs=case:3303ed4f-bbc3-5999-91d6-2ddea4f3ed71, ext:psp_a:psp_20260120_SEK_r01, ledger_txn:0d6e5a9e-b9a3-50af-b016-a206fe43d6d3 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:0d6e5a9e-b9a3-50af-b016-a206fe43d6d3 error=— truncated=false
3. `lookup_external_record` refs=batch:95b6f20e-8892-5bae-ad50-dd5e7e332e17, ext:psp_a:psp_20260120_SEK_r01 error=— truncated=false
4. `get_settlement_batch` refs=batch:95b6f20e-8892-5bae-ad50-dd5e7e332e17, ext:psp_a:psp_20260120_SEK_c01, ext:psp_a:psp_20260120_SEK_f01, ext:psp_a:psp_20260120_SEK_p01, ext:psp_a:psp_20260120_SEK_r01, ext:psp_a:psp_amb_20260120_sek_062 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:0d6e5a9e-b9a3-50af-b016-a206fe43d6d3 error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_fee_schedule` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
11. `get_fee_schedule` refs=— error=not_found truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false

### 3f269824-615b-5b4f-ad10-4252930c4e14

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:3f269824-615b-5b4f-ad10-4252930c4e14 agent_run:8eda90c7-1a64-419b-a026-175be9e21fa0`

Proposal: none

Steps:

1. `get_case` refs=case:cc0d3e50-bb8a-5575-8e8e-166fc06235e8, ext:psp_a:psp_20260205_SEK_r01, ledger_txn:376e0d77-2576-578b-b437-37b76fbc213b error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:376e0d77-2576-578b-b437-37b76fbc213b error=— truncated=false
3. `lookup_external_record` refs=batch:58170205-ed6a-5a0a-92e5-6d9f60406a18, ext:psp_a:psp_20260205_SEK_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:58170205-ed6a-5a0a-92e5-6d9f60406a18, ext:psp_a:psp_20260205_SEK_c01, ext:psp_a:psp_20260205_SEK_c02, ext:psp_a:psp_20260205_SEK_f01, ext:psp_a:psp_20260205_SEK_p01, ext:psp_a:psp_20260205_SEK_r01, ext:psp_a:psp_cb_20260205_sek_126 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:376e0d77-2576-578b-b437-37b76fbc213b error=— truncated=false
9. `lookup_ledger_txn` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=batch:58170205-ed6a-5a0a-92e5-6d9f60406a18, ext:psp_a:psp_20260205_SEK_r01 error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### 443b2da4-4683-53e4-9dfb-7640a94bb3cb

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:443b2da4-4683-53e4-9dfb-7640a94bb3cb agent_run:eb4d5ca4-6960-43e7-bc45-0c1c4009d13c`

Proposal: none

> ## Case summary
> 
> **Break** 'e7e1c25f…' — scope 'f5848b83…', side 'amount_mismatch', JPY, delta **540 minor units**, status 'in_case'.
> 
> **Evidence gathered:**
> 
> \| Source \| Amount (JPY minor) \| Detail \|
> 

Steps:

1. `get_case` refs=case:5c3567fc-c225-5d7e-b19b-5c418cd65021, ext:psp_a:psp_20260118_JPY_r01, ledger_txn:1f0d386d-4f5d-51c8-9829-6f5917d6570c error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1f0d386d-4f5d-51c8-9829-6f5917d6570c error=— truncated=false
3. `lookup_external_record` refs=batch:9ced2b17-f356-5893-bdb4-6af890636f45, ext:psp_a:psp_20260118_JPY_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:9ced2b17-f356-5893-bdb4-6af890636f45, ext:psp_a:psp_20260118_JPY_c01, ext:psp_a:psp_20260118_JPY_c02, ext:psp_a:psp_20260118_JPY_f01, ext:psp_a:psp_20260118_JPY_p01, ext:psp_a:psp_20260118_JPY_r01 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:1f0d386d-4f5d-51c8-9829-6f5917d6570c error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=batch:9ced2b17-f356-5893-bdb4-6af890636f45, ext:psp_a:psp_20260118_JPY_r01 error=— truncated=false
12. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false

### 516d51b2-2dbc-5cc5-b182-4a0191dcda28

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:516d51b2-2dbc-5cc5-b182-4a0191dcda28 agent_run:f1ef9488-d1c1-458e-a87d-65193b17e7af`

Proposal: none

Steps:

1. `get_case` refs=case:467ecada-3d16-57b3-ac83-a150e028902e, ext:psp_a:psp_20260130_SEK_r01, ledger_txn:269a80ba-567c-55d6-a7b5-dedb2a4c5186 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:269a80ba-567c-55d6-a7b5-dedb2a4c5186 error=— truncated=false
3. `lookup_external_record` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_20260130_SEK_r01 error=— truncated=false
4. `get_settlement_batch` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_20260130_SEK_c01, ext:psp_a:psp_20260130_SEK_c02, ext:psp_a:psp_20260130_SEK_f01, ext:psp_a:psp_20260130_SEK_p01, ext:psp_a:psp_20260130_SEK_r01, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `get_fee_schedule` refs=— error=not_found truncated=false
11. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:269a80ba-567c-55d6-a7b5-dedb2a4c5186 error=— truncated=false
13. `search_external_records` refs=— error=invalid_arguments truncated=false

### 63872bdc-c71f-5cc1-b7d3-aa625a6556db

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:63872bdc-c71f-5cc1-b7d3-aa625a6556db agent_run:1b3c51f0-0b48-4fbf-9590-f6cea282aa91`

Proposal: none

Steps:

1. `get_case` refs=case:61b7a277-b97b-5e84-aeb3-a72c07fd6ec3, ext:psp_a:psp_20260110_EUR_r01, ledger_txn:ee3b2876-ff47-5c4c-b0ab-5bf6f16bb9e8 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:ee3b2876-ff47-5c4c-b0ab-5bf6f16bb9e8 error=— truncated=false
3. `lookup_external_record` refs=batch:79a8cfdc-98cd-58fb-b6f5-7eddbc1fc164, ext:psp_a:psp_20260110_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:79a8cfdc-98cd-58fb-b6f5-7eddbc1fc164, ext:psp_a:dup_psp_20260110_EUR_c02, ext:psp_a:psp_20260110_EUR_c01, ext:psp_a:psp_20260110_EUR_c02, ext:psp_a:psp_20260110_EUR_f01, ext:psp_a:psp_20260110_EUR_p01, ext:psp_a:psp_20260110_EUR_r01 error=— truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:ee3b2876-ff47-5c4c-b0ab-5bf6f16bb9e8 error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `get_fx_rate` refs=— error=not_found truncated=false
12. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false
14. `search_external_records` refs=batch:79a8cfdc-98cd-58fb-b6f5-7eddbc1fc164, ext:psp_a:psp_20260110_EUR_r01 error=— truncated=false
15. `lookup_ledger_txn` refs=ledger_txn:3f644a85-ca76-5cd9-98d4-b56c1436531a error=— truncated=false

### 6805a477-814c-5efa-a631-a3b75efc7b4c

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:6805a477-814c-5efa-a631-a3b75efc7b4c agent_run:bd3f355b-9d65-40df-8663-83fdf82f45b0`

Proposal: none

Steps:

1. `get_case` refs=case:65968bb8-033b-5322-b436-c0d6f6999908, ext:psp_a:psp_20260126_JPY_r01, ledger_txn:7fcaad9f-4376-5c04-aa61-7eba0c922f3a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:7fcaad9f-4376-5c04-aa61-7eba0c922f3a error=— truncated=false
3. `lookup_external_record` refs=batch:dcfa0f22-07ce-51ba-9ab9-5975638e6359, ext:psp_a:psp_20260126_JPY_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:dcfa0f22-07ce-51ba-9ab9-5975638e6359, ext:psp_a:psp_20260126_JPY_c01, ext:psp_a:psp_20260126_JPY_c02, ext:psp_a:psp_20260126_JPY_f01, ext:psp_a:psp_20260126_JPY_p01, ext:psp_a:psp_20260126_JPY_r01, ext:psp_a:psp_amb_20260126_jpy_085 error=— truncated=false
6. `get_fee_schedule` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=invalid_arguments truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:7fcaad9f-4376-5c04-aa61-7eba0c922f3a error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
14. `get_fee_schedule` refs=— error=not_found truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### 84fb07e0-aa90-51a5-95f4-4ea3c927c3ff

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:84fb07e0-aa90-51a5-95f4-4ea3c927c3ff agent_run:4795bd36-1d8f-4459-88be-819fc05ee8a6`

Proposal: none

Steps:

1. `get_case` refs=case:9f327f97-5e0b-54a4-93cf-2202847cbaa5, ext:psp_a:psp_20260116_SEK_r01, ledger_txn:ca639fbf-22d7-5b84-9a6e-d69b7a2fbe6d error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:ca639fbf-22d7-5b84-9a6e-d69b7a2fbe6d error=— truncated=false
3. `lookup_external_record` refs=batch:c5bf2848-b0d4-5231-8c55-cb4d3f66c5d2, ext:psp_a:psp_20260116_SEK_r01 error=— truncated=false
4. `get_fee_schedule` refs=— error=not_found truncated=false
5. `get_settlement_batch` refs=batch:c5bf2848-b0d4-5231-8c55-cb4d3f66c5d2, ext:psp_a:psp_20260116_SEK_f01, ext:psp_a:psp_20260116_SEK_p01, ext:psp_a:psp_20260116_SEK_r01 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:ca639fbf-22d7-5b84-9a6e-d69b7a2fbe6d error=— truncated=false
9. `get_fee_schedule` refs=— error=not_found truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=batch:c5bf2848-b0d4-5231-8c55-cb4d3f66c5d2, ext:psp_a:psp_20260116_SEK_r01 error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `escalate` refs=— error=invalid_arguments truncated=false
14. `escalate` refs=— error=invalid_arguments truncated=false
15. `escalate` refs=— error=invalid_arguments truncated=false

### cd99a490-eede-5734-a065-ce31d65b7b66

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:cd99a490-eede-5734-a065-ce31d65b7b66 agent_run:263c45a0-f24a-4169-8e61-76123eae5792`

Proposal: none

Steps:

1. `get_case` refs=case:825ffd33-056f-5bdc-95d4-5bc637f0b442, ext:psp_a:psp_20260203_SEK_r01, ledger_txn:0b4e448e-f63c-5cf7-9165-0261c1af935f error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:0b4e448e-f63c-5cf7-9165-0261c1af935f error=— truncated=false
3. `lookup_external_record` refs=batch:e7d10594-c88f-5eda-bb56-b3e737567463, ext:psp_a:psp_20260203_SEK_r01 error=— truncated=false
4. `get_settlement_batch` refs=batch:e7d10594-c88f-5eda-bb56-b3e737567463, ext:psp_a:dup_psp_20260203_SEK_c02, ext:psp_a:psp_20260203_SEK_c01, ext:psp_a:psp_20260203_SEK_c02, ext:psp_a:psp_20260203_SEK_f01, ext:psp_a:psp_20260203_SEK_p01, ext:psp_a:psp_20260203_SEK_r01, ext:psp_a:psp_cb_20260203_sek_118 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_fee_schedule` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:0b4e448e-f63c-5cf7-9165-0261c1af935f error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `get_fee_schedule` refs=— error=not_found truncated=false

### dcfaa7d4-9331-582a-8542-d2d87e8e976e

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:dcfaa7d4-9331-582a-8542-d2d87e8e976e agent_run:3d6f0d71-2399-4203-8a59-ccf7b224fd62`

Proposal: none

Steps:

1. `get_case` refs=case:9a7fd874-aac2-55f8-91ac-5b7bd98bcc0a, ext:psp_a:psp_20260122_EUR_r01, ledger_txn:738d683d-6a50-5e86-8b4a-8b1841a71392 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:738d683d-6a50-5e86-8b4a-8b1841a71392 error=— truncated=false
3. `lookup_external_record` refs=batch:c32ec414-1975-59d2-81d3-0be5cb033e40, ext:psp_a:psp_20260122_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:c32ec414-1975-59d2-81d3-0be5cb033e40, ext:psp_a:psp_20260122_EUR_c01, ext:psp_a:psp_20260122_EUR_c02, ext:psp_a:psp_20260122_EUR_f01, ext:psp_a:psp_20260122_EUR_p01, ext:psp_a:psp_20260122_EUR_r01, ext:psp_a:psp_amb_20260122_eur_068 error=— truncated=false
6. `get_fee_schedule` refs=— error=not_found truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:738d683d-6a50-5e86-8b4a-8b1841a71392 error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=invalid_arguments truncated=false
12. `get_fee_schedule` refs=— error=not_found truncated=false
13. `get_fee_schedule` refs=— error=not_found truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### df056804-a22a-5581-af52-a6f5e9b4e233

Locator: `run:7b529ad2-8c6d-41bb-b722-b168af144a4f scenario:df056804-a22a-5581-af52-a6f5e9b4e233 agent_run:2d3d3b1c-a305-4ee0-b51f-c71e47bdae25`

Proposal: none

Steps:

1. `get_case` refs=case:c86d7c89-387f-5381-99e7-01265d964800, ext:psp_a:psp_20260130_EUR_r01, ledger_txn:cc522d3a-ff1f-5483-842d-9b6e2006624a error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:cc522d3a-ff1f-5483-842d-9b6e2006624a error=— truncated=false
3. `lookup_external_record` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_20260130_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_20260130_EUR_c01, ext:psp_a:psp_20260130_EUR_f01, ext:psp_a:psp_20260130_EUR_p01, ext:psp_a:psp_20260130_EUR_r01, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:cc522d3a-ff1f-5483-842d-9b6e2006624a error=— truncated=false
7. `get_fee_schedule` refs=— error=not_found truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_20260130_EUR_r01 error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false
12. `get_fx_rate` refs=— error=not_found truncated=false
13. `get_fx_rate` refs=— error=not_found truncated=false
14. `search_external_records` refs=— error=— truncated=false
15. `search_external_records` refs=— error=— truncated=false

### e6bb0dcd-6365-5247-8c8a-4703371f5c1b

Locator: `run:db12d163-1815-4a9b-aa81-e8fee2c7f87e scenario:e6bb0dcd-6365-5247-8c8a-4703371f5c1b agent_run:b8baf8cb-2433-4bbb-9fba-68978537047e`

Proposal: none

Steps:

1. `get_case` refs=case:bb77e7a3-f560-5dce-aade-48816f099789, ext:psp_a:psp_20260126_USD_r01, ledger_txn:b059956a-96c0-5bc8-8fef-b5b2b0d243a9 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b059956a-96c0-5bc8-8fef-b5b2b0d243a9 error=— truncated=false
3. `lookup_external_record` refs=batch:18c06a55-b882-5b7b-819a-a68b1698c104, ext:psp_a:psp_20260126_USD_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_settlement_batch` refs=batch:18c06a55-b882-5b7b-819a-a68b1698c104, ext:psp_a:psp_20260126_USD_c01, ext:psp_a:psp_20260126_USD_c02, ext:psp_a:psp_20260126_USD_f01, ext:psp_a:psp_20260126_USD_p01, ext:psp_a:psp_20260126_USD_r01, ext:psp_a:psp_amb_20260126_usd_087 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:b059956a-96c0-5bc8-8fef-b5b2b0d243a9 error=— truncated=false
8. `search_external_records` refs=— error=— truncated=false
9. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
10. `search_external_records` refs=— error=— truncated=false
11. `search_external_records` refs=— error=— truncated=false

