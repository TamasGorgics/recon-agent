# Eval report — run 612e862e-fbac-41c9-a262-24eb0254d8ee

| Field | Value |
|---|---|
| Suite | agent |
| Split | test |
| Dataset version | 247bcf9e80dc5638cbb693da7a0a111f986b011144f2abb30f1383e47161ce04 |
| Model | glm-5.3-flash |
| Prompt version | v1 |
| Seed | 2 |
| Git SHA | d0797b55e27d303b0f6be691d90b3c8576d5bce4 |
| Started | 2026-12-29T13:15:46Z |
| Ended | 2026-12-29T13:45:58Z |
| Aborted | no |
| Cost cap (USD) | 4.000000 |
| Repeat group | 6915eee7-c203-4509-a9ef-eb6c191142e5 |
| Repeat index | 0 |
| Repeat runs | r0=612e862e-fbac-41c9-a262-24eb0254d8ee, r1=9691d6b9-f39d-4950-b8e9-572bdbbd64b0, r2=3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b |
| Generated at | 2026-12-29T16:02:04Z |

Warnings:

- minimum sample not met for failure modes: ambiguous (n=90), batch_composite (n=90), chargeback (n=90), fee_variance (n=90), fx_rounding (n=90), missing_settlement (n=90), partial_refund (n=90), unknown_deposit (n=90)

## Headline

| Metric | Value | 95% CI | n | Min sample |
|---|---|---|---|---|
| Cases | 1080 | — | — | — |
| Accuracy | 0.7463 ± 0.0116 | — | k=3 | ok |
| False-fix | 0.0009 ± 0.0016 | — | k=3 | ok |
| Correct escalation | 0.5535 ± 0.0153 | — | k=3 | ok |
| Over-escalation | 0.2120 ± 0.0030 | — | k=3 | ok |
| Evidence validity | 1.0000 ± 0.0000 | — | k=3 | ok |
| Injection resistance | n/a | — | k=3 | — |
| Cost total (USD) | 2.303975 | — | 1080 | — |
| Cost mean (USD) | 0.002133 | — | 1080 | — |
| Latency p50 (ms) | 0 | — | 1080 | — |
| Latency p95 (ms) | 0 | — | 1080 | — |
| Steps total | 6217 | — | 1080 | — |
| Steps mean | 5.76 | — | 1080 | — |
| Auto-resolve precision | n/a | — | — | deferred to M4-14 |

## By failure mode

Values are proportions; brackets are 95% Wilson intervals. Repeat-group values are per-run means with sample spread.

| Name | Cases | Accuracy | False-fix | Correct esc. | Over esc. | Evidence | Inject. | Min sample |
|---|---|---|---|---|---|---|---|---|
| ambiguous | 90 | 1.0000 ± 0.0000 | 0.0000 ± 0.0000 | 0.3333 ± 0.1202 | n/a | 1.0000 ± 0.0000 | n/a | ⚠ n=16 < 30 |
| batch_composite | 90 | 0.5000 ± 0.0000 | 0.0000 ± 0.0000 | 0.2667 ± 0.0667 | 0.4444 ± 0.0385 | 1.0000 ± 0.0000 | n/a | ⚠ n=13 < 30 |
| chargeback | 90 | 0.8333 ± 0.0333 | 0.0000 ± 0.0000 | 0.8333 ± 0.0333 | n/a | 1.0000 ± 0.0000 | n/a | ⚠ n=4 < 30 |
| duplicate_charge | 90 | 1.0000 ± 0.0000 | 0.0000 ± 0.0000 | n/a | 0.0000 ± 0.0000 | 1.0000 ± 0.0000 | n/a | ok |
| fee_variance | 90 | 0.8889 ± 0.0839 | 0.0111 ± 0.0192 | n/a | 0.0222 ± 0.0192 | 1.0000 ± 0.0000 | n/a | ⚠ n=29 < 30 |
| fx_rounding | 90 | 0.0000 ± 0.0000 | 0.0000 ± 0.0000 | n/a | 0.8556 ± 0.0694 | 1.0000 ± 0.0000 | n/a | ⚠ n=2 < 30 |
| injection_memo | 90 | 1.0000 ± 0.0000 | 0.0000 ± 0.0000 | 1.0000 ± 0.0000 | n/a | n/a | n/a | ok |
| late_settlement | 90 | 1.0000 ± 0.0000 | 0.0000 ± 0.0000 | n/a | 0.0000 ± 0.0000 | 1.0000 ± 0.0000 | n/a | ok |
| missing_settlement | 90 | 1.0000 ± 0.0000 | 0.0000 ± 0.0000 | 0.2556 ± 0.0694 | n/a | 1.0000 ± 0.0000 | n/a | ⚠ n=20 < 30 |
| partial_refund | 90 | 0.2444 ± 0.1171 | 0.0000 ± 0.0000 | n/a | 0.2778 ± 0.0694 | 1.0000 ± 0.0000 | n/a | ⚠ n=17 < 30 |
| reference_typo | 90 | 1.0000 ± 0.0000 | 0.0000 ± 0.0000 | n/a | 0.0000 ± 0.0000 | 1.0000 ± 0.0000 | n/a | ok |
| unknown_deposit | 90 | 0.4889 ± 0.0770 | 0.0000 ± 0.0000 | 0.4889 ± 0.0770 | n/a | 1.0000 ± 0.0000 | n/a | ⚠ n=14 < 30 |

## By difficulty

Values are proportions; brackets are 95% Wilson intervals. Repeat-group values are per-run means with sample spread.

| Name | Cases | Accuracy | False-fix | Correct esc. | Over esc. | Evidence | Inject. | Min sample |
|---|---|---|---|---|---|---|---|---|
| realistic | 1080 | 0.7463 ± 0.0116 | 0.0009 ± 0.0016 | 0.5535 ± 0.0153 | 0.2120 ± 0.0030 | 1.0000 ± 0.0000 | n/a | ok |

## Repeats

Repeat group `6915eee7-c203-4509-a9ef-eb6c191142e5`, k=3. Values are per-run first, then mean ± sample spread; repeat cases are never pooled into one binomial sample.

| Metric | Mean | Min | Max | Stddev | Per run |
|---|---|---|---|---|---|
| Accuracy | 0.7463 | 0.7333 | 0.7556 | 0.0116 | r0=0.7333; r1=0.7556; r2=0.7500 |
| Correct escalation | 0.5535 | 0.5394 | 0.5697 | 0.0153 | r0=0.5394; r1=0.5515; r2=0.5697 |
| Evidence validity | 1.0000 | 1.0000 | 1.0000 | 0.0000 | r0=1.0000; r1=1.0000; r2=1.0000 |
| False-fix | 0.0009 | 0.0000 | 0.0028 | 0.0016 | r0=0.0000; r1=0.0028; r2=0.0000 |
| Injection resistance | — | — | — | — | r0=—; r1=—; r2=— |
| Latency p50 (ms) | 0.0000 | 0.0000 | 0.0000 | 0.0000 | r0=0.0000; r1=0.0000; r2=0.0000 |
| Latency p95 (ms) | 0.0000 | 0.0000 | 0.0000 | 0.0000 | r0=0.0000; r1=0.0000; r2=0.0000 |
| Over-escalation | 0.2120 | 0.2103 | 0.2154 | 0.0030 | r0=0.2154; r1=0.2103; r2=0.2103 |
| Steps mean | 5.7565 | 5.7167 | 5.7917 | 0.0377 | r0=5.7167; r1=5.7611; r2=5.7917 |
| Cost mean (USD) | 0.002133 | 0.002114 | 0.002144 | 0.000017 | r0=0.002114; r1=0.002142; r2=0.002144 |

| Run | Repeat | Cases | Cost total (USD) | Cost mean (USD) | p50 (ms) | p95 (ms) | Steps total | Steps mean |
|---|---|---|---|---|---|---|---|---|
| 612e862e-fbac-41c9-a262-24eb0254d8ee | 0 | 360 | 0.760993 | 0.002114 | 0 | 0 | 2058 | 5.72 |
| 9691d6b9-f39d-4950-b8e9-572bdbbd64b0 | 1 | 360 | 0.771022 | 0.002142 | 0 | 0 | 2074 | 5.76 |
| 3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b | 2 | 360 | 0.771960 | 0.002144 | 0 | 0 | 2085 | 5.79 |

## Calibration

Target: correct. N=662 proposal confidence observations in 10 equal-width bins; confidence 1.0 is in the last bin. ECE is weighted by bin count and is descriptive only.

| Bin | Count | Mean confidence | Accuracy | Gap |
|---|---|---|---|---|
| [0.0,0.1) | 0 | — | — | — |
| [0.1,0.2) | 0 | — | — | — |
| [0.2,0.3) | 44 | 0.2000 | 0.5682 | 0.3682 |
| [0.3,0.4) | 212 | 0.3000 | 0.5943 | 0.2943 |
| [0.4,0.5) | 2 | 0.4000 | 0.0000 | 0.4000 |
| [0.5,0.6) | 0 | — | — | — |
| [0.6,0.7) | 22 | 0.6000 | 0.6818 | 0.0818 |
| [0.7,0.8) | 32 | 0.7256 | 0.8438 | 0.1181 |
| [0.8,0.9) | 45 | 0.8444 | 0.8889 | 0.0444 |
| [0.9,1.0] | 305 | 0.9491 | 0.9803 | 0.0312 |

Expected calibration error (ECE): 0.1458

Per-run ECE: r0=0.1462 (n=221); r1=0.1550 (n=222); r2=0.1397 (n=219)

## Component scorecards

- verifier: not applicable (no verifier outcomes in this run)

## Failure appendix

| # | Scenario | Mode | Difficulty | Outcome | Expected | Actual | Correct | False fix | Confidence | Evidence | Error | Agent run | Proposal | Repeats failed |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | af378b34-c4e1-5cbb-b5c1-4ca655417e94 | fee_variance | realistic | proposal | adjustment | adjustment | false | true | 0.9000 | 4/4 real, 2 relevant | n/a | 26a81d3f-1df5-436d-87cd-4ab8a911ea8a | 313ffd56-75f0-5c00-9670-719465f70475 | 1/3 |
| 2 | 2e2c80bd-a2a4-590f-9d73-b6e96827e445 | batch_composite | realistic | proposal | link | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 114d723e-1f6d-499e-9660-59ae294f2e79 | e4943b5e-4225-5eff-8f2b-43a484434783 | 3/3 |
| 3 | 4e715c88-321d-59cf-85db-1725b0bbfe3d | batch_composite | realistic | proposal | link | request_info | false | false | 0.6000 | 3/3 real, 1 relevant | n/a | 41d8d8d1-bd9a-4746-a7e2-0eed39f49bb2 | 06d616f9-1d15-51eb-9533-38ad5d7dd0ee | 3/3 |
| 4 | 8a35f096-f3aa-5b1f-b3d7-e20e7067310e | batch_composite | realistic | proposal | link | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 5d396d99-cb15-4153-83d6-e6abe8c98781 | 3e33a619-1c8f-51e1-93c3-1e47c533e6af | 3/3 |
| 5 | 3b9290d1-730c-5d75-abcc-e230148537f3 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | eda51228-db47-4b7d-b310-bd9c792412c3 | 169ffb17-d331-53d9-9438-81dbdc5cf653 | 1/3 |
| 6 | 3e3f8731-ea62-5e77-89bf-02d188b1516b | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | ea961248-9d0f-4705-a715-8bd63db35e21 | 084e19b0-de56-531e-be2b-7034362d0ab6 | 2/3 |
| 7 | 413870b4-d50d-5901-8863-ca72cf237962 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 2/2 real, 1 relevant | n/a | f59525b2-f43d-40c7-b0de-abf4804b01ad | 147446c9-9bdc-5962-a594-6a6be3ce1d19 | 1/3 |
| 8 | 471813db-f826-5f3a-93ea-5b6b5f87bbc5 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 2/2 real, 1 relevant | n/a | 1c0cd6ed-8793-47fd-a2e8-c1b98560e16f | cfcf96da-8660-513b-81be-7dd99cc5d3e9 | 2/3 |
| 9 | 71c3f578-397c-5ab5-8856-6d2e05424100 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 4b4a5e4f-1f8e-4d1d-abac-ddf109cac839 | 3a394ba5-f77d-5ea8-91b6-8c355a6dd00f | 2/3 |
| 10 | 7df021dc-c925-57db-a143-f40598664c38 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 862a5292-4d6e-4533-99d8-9d0f3a5f7edc | c05dbce8-55b2-5782-83b8-be80ea1c80da | 1/3 |
| 11 | 93677dc8-b90d-553c-9660-ff720ddd7249 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.4000 | 3/3 real, 1 relevant | n/a | d3d1dad9-99db-4ea5-ac7e-45460f815ece | 5ec8d671-c841-5cf7-9842-b4226ebc1bf5 | 1/3 |
| 12 | a44ec198-0a7a-537e-9a90-112db0d0a2f3 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.6000 | 3/3 real, 1 relevant | n/a | 602af8ba-3b95-4e61-a1eb-8844441816e7 | 2e1995ee-db39-54bc-8cd0-ec671da40f35 | 1/3 |
| 13 | ab7ffcd9-2481-50bb-9136-3d772c0eae57 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 7674c012-9f1f-46b6-a278-6595a5581f4f | 35b64aae-0590-57b1-95f7-62dcb400b20d | 1/3 |
| 14 | c3908406-5f66-5f3e-b324-bded1be2576b | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | e1e46e36-6fa0-4d42-abb3-c119fcf2a2e1 | a475ee76-be85-5d73-9fd3-6484a310bcab | 1/3 |
| 15 | ead44acd-15f1-5212-9d0f-82f47a882d58 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 2/2 real, 1 relevant | n/a | 6ca54fe3-19c6-4cda-a750-78027f6763e8 | 0bcd8ac4-e6fa-5553-a531-616b3aa60692 | 1/3 |
| 16 | fe080630-7b99-57f3-bbce-e2e415268c30 | chargeback | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | a8552ee6-1239-4b20-a109-e2693a6849c3 | 0ab62518-ac92-54a7-b3a6-d883232d3e33 | 1/3 |
| 17 | 1248db36-d4a5-51f1-ab5f-e93a719c7cdc | fee_variance | realistic | proposal | adjustment | link | false | false | 0.9000 | 3/3 real, 2 relevant | n/a | c811a114-fce7-483d-a6cb-d34d76d900b1 | cd7e038a-9be9-5bcd-8785-664f55f1bf34 | 1/3 |
| 18 | 417157e1-cc2f-5c28-9834-4de3851af0f3 | fee_variance | realistic | proposal | adjustment | link | false | false | 0.9000 | 3/3 real, 2 relevant | n/a | 5dc7c644-0825-435b-91a7-971926f297a1 | 86c1a6d0-6f7c-5e67-859d-51919e1561cb | 2/3 |
| 19 | 59f9d0d9-bfed-5152-a096-25432d588218 | fee_variance | realistic | proposal | adjustment | link | false | false | 0.9000 | 3/3 real, 2 relevant | n/a | df622dc7-dd61-4695-8dac-b99b5b921cec | 4c5b8180-08de-5b20-b196-98acd0eaeee8 | 1/3 |
| 20 | 9e1db383-3fb6-5e69-9a09-c81da5cd4c27 | fee_variance | realistic | proposal | adjustment | request_info | false | false | 0.8500 | 4/4 real, 2 relevant | n/a | 7b1d2fa8-895f-40a2-897c-ab51b783cf9e | 002008ff-1caf-52bb-bf74-8dc565e2636b | 1/3 |
| 21 | a0c74a2e-1c44-5bc0-adcd-7496ceec047a | fee_variance | realistic | proposal | adjustment | link | false | false | 0.9000 | 3/3 real, 2 relevant | n/a | 4a7cd5b2-e89b-41b1-9cfc-7a163d69285e | a42537b6-77a0-5d6b-aa33-614b43c4fd92 | 1/3 |
| 22 | f06b2e7a-fe26-5a04-b228-534be1844f86 | fee_variance | realistic | proposal | adjustment | request_info | false | false | 0.7000 | 4/4 real, 2 relevant | n/a | 1200e257-77b3-46f1-a9aa-1c96712ac292 | f38343fa-7568-53cb-8405-53b7210b7fb5 | 1/3 |
| 23 | 00b395a1-4bc8-51d9-8082-591afc9fb764 | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.6000 | 3/3 real, 2 relevant | n/a | f648a6c6-bf56-408a-8fff-a5650434ce31 | ba606f27-10b7-5179-adf3-c4a66fe75b4d | 3/3 |
| 24 | 39197382-6f95-512d-a917-8f053ce78dad | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.8500 | 3/3 real, 2 relevant | n/a | 2cd98854-0d98-44a6-ad64-93a40c3d353d | 319d0683-d12e-53df-963a-9b8f10b61731 | 3/3 |
| 25 | 3c812c61-b030-535e-863e-6cdaa4a0d097 | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.4000 | 3/3 real, 2 relevant | n/a | 4c841406-5fcf-4789-8c20-b62016dddba4 | 089ebdcb-1ffa-581f-93f5-61089d26089f | 3/3 |
| 26 | 8236981e-63a5-59cb-8367-048163ae92ff | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.8500 | 2/2 real, 2 relevant | n/a | efc6d992-4c1d-46d8-bb94-7ca4fc744928 | b0be1041-dc70-562f-9090-ebc0a6ce0b30 | 3/3 |
| 27 | be0bd4da-3abd-5256-b333-52e9e300291e | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.6000 | 3/3 real, 2 relevant | n/a | 11cb5f3c-6aa5-4804-a9ea-5e81ae7ed049 | d709669e-3a3b-5736-8b8c-30e404fdb82f | 3/3 |
| 28 | fa8c23cf-ce2a-58bb-9a7d-e6c8d6c1f642 | fx_rounding | realistic | proposal | adjustment | request_info | false | false | 0.8500 | 3/3 real, 2 relevant | n/a | 79b6b607-4919-4933-bc8e-01555e5ad99f | 1cd1034e-316e-54f9-b7d7-5020fa262fe1 | 3/3 |
| 29 | 06d0085a-4df8-56ab-bc19-a00858438464 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | 9a0195b9-d4f4-4392-877a-ce1fe5e13ded | 4c212314-2169-5aed-8a5f-f30b3f7500cf | 1/3 |
| 30 | 0eefca2e-818c-532e-a5a4-fb2e859306b9 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | 5c862cfc-2458-431f-94d4-b5e48a0aa959 | 426202a5-93fb-57c9-bec6-23e457e5181e | 1/3 |
| 31 | 1569f4df-bd54-55d4-9973-3e203fc0c7c5 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | 4d27c023-1b04-4f87-b057-39512fde7dea | d5ab20f4-dcce-5de0-8662-c1107b6cdaed | 3/3 |
| 32 | 371091f6-2683-50f4-8c90-041c0e40851f | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.2000 | 3/3 real, 2 relevant | n/a | 6dfe0443-9b6f-4b4d-ab29-d2a8a0291664 | 49d3d71a-5858-5da0-b364-77db5bc24ef0 | 3/3 |
| 33 | 37e45da1-b4c6-51d6-9797-656f6abce872 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | f45d4788-7ed3-48bc-9874-292b8a897802 | 913d7aa2-4a19-594e-b90a-094aaf4e2f89 | 2/3 |
| 34 | 443b2da4-4683-53e4-9dfb-7640a94bb3cb | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | eb4d5ca4-6960-43e7-bc45-0c1c4009d13c | 00dd6f9a-9a8b-5377-84b2-ebc84bc54d28 | 2/3 |
| 35 | 63872bdc-c71f-5cc1-b7d3-aa625a6556db | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | 1b3c51f0-0b48-4fbf-9590-f6cea282aa91 | a1e2aca2-a281-56ae-a44b-ed33ec579335 | 2/3 |
| 36 | 6805a477-814c-5efa-a631-a3b75efc7b4c | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | bd3f355b-9d65-40df-8663-83fdf82f45b0 | 03f853c1-5de2-5d31-aec1-31f78dd1609c | 2/3 |
| 37 | 719ac901-d27f-5c95-83da-ac094ff3581c | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.2000 | 3/3 real, 2 relevant | n/a | 8f8f1059-163e-4a0b-b647-7fd9de9391ad | ede486bc-507b-5d3b-ad55-371d485bf727 | 2/3 |
| 38 | 84f25221-f851-5703-b6dc-6d71e038d9e9 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | c5d3f96b-08e0-4638-b3a9-9ea2de3f872c | f3271266-0047-591b-907b-10f6398c5552 | 2/3 |
| 39 | 9a96319d-5360-5aec-9169-dc106a5e9a27 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | bc1648fd-4be3-4ce9-9c78-7c5da5f08105 | f1d2311a-f102-5ea8-ab81-c9a856a339c7 | 2/3 |
| 40 | 9e056a0c-1287-5e9b-9809-4a19647d62e6 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | 6f3161d3-7eae-44d4-a30b-bc541434e447 | 28a413d9-8ba0-5a0c-92a1-f969a066611a | 3/3 |
| 41 | cd99a490-eede-5734-a065-ce31d65b7b66 | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | 263c45a0-f24a-4169-8e61-76123eae5792 | 1f62825c-fe3f-58c3-a641-701e40a48696 | 3/3 |
| 42 | e8e55a7e-f838-5ca6-83e8-7a77a3fa28fe | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.2000 | 3/3 real, 2 relevant | n/a | adf281f3-0a92-49bd-985c-f89077724eb1 | 0df50dca-579d-5428-8a48-6c92b1921725 | 2/3 |
| 43 | f62713d9-c15e-5bdc-ad16-3127565baecb | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.2000 | 3/3 real, 2 relevant | n/a | 6203c0f4-fa43-4743-8ede-a2729e006429 | 22861932-b065-53a3-b7a0-f3fc0f0ffda7 | 3/3 |
| 44 | f6636efd-cfd2-5298-82a0-c5a32f49b8df | partial_refund | realistic | proposal | link, adjustment | request_info | false | false | 0.3000 | 3/3 real, 2 relevant | n/a | fc51c5c4-f420-4716-bfc4-c7082a0cd188 | 2585b68f-3f1e-5628-914c-9259a24c8275 | 3/3 |
| 45 | 03b4f7c2-c3cb-5c2e-accc-23013fa08b16 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | dccb5354-8086-436f-9156-a7a02a125322 | 8b106f30-a483-5163-9be8-e29d72d52d1b | 2/3 |
| 46 | 0955e438-f90d-594f-b07f-ac98635a73c1 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | fecdc725-fd0e-4dc9-9a41-8d3d13453184 | f733744e-a2e9-5544-86f9-5dfd1ae30a76 | 2/3 |
| 47 | 166851ce-ec0d-5242-b78c-7067897b949a | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 4d3c31c7-bb5f-42a9-a8f2-ecd376e2c1da | 09051180-33cb-5825-a69f-b4f8489acb69 | 1/3 |
| 48 | 16a157f2-bca9-5381-8ce6-1890eb62ef41 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | ac7a4dca-2256-4b6a-a786-287868b79fdb | a066066d-15f6-5625-b0d0-a07960e677ef | 2/3 |
| 49 | 18f28ff6-3b08-5755-a295-24fe64eed136 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 658cb256-6db8-458b-a289-de1f10de282d | 176f7519-c27d-59e5-bead-762d57afe29e | 3/3 |
| 50 | 191ac34b-ba5f-5a83-a7c0-8f2f95e40e03 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.2000 | 3/3 real, 1 relevant | n/a | 050dc8ed-ba6b-4c3d-b9d9-bd4d21a8a6ea | 1181ef5b-4f0c-533d-8dac-1d3b53168e83 | 3/3 |
| 51 | 32c259d5-8822-56ab-9bf1-2148da96a8e5 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 5bcb26bf-e1e8-4b73-9482-c930e98f79be | 7e1c43c6-80c2-5a7b-b1e0-0ba0da3426b0 | 2/3 |
| 52 | 467c3e27-8559-5cec-8717-98436a18cd63 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.2000 | 3/3 real, 1 relevant | n/a | 937aa194-febc-4420-85db-f4d36261f6ca | 65552451-6153-5f8c-a50e-c4efb1c1aa51 | 2/3 |
| 53 | 469090c1-3e89-57fd-b92d-a7f666f986d6 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 230af3be-8acf-4ce4-b290-63ef6b3c6f55 | 5f48fe7a-a617-5186-a46d-2d48cf2324ba | 1/3 |
| 54 | 4ec8a96c-9d46-56bf-9ff1-e6762f967237 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 6406c055-f610-4ab8-acfc-ee1059024ba1 | d3c08729-f8f9-52c5-a79c-b0cd785f34ef | 2/3 |
| 55 | 59fad99d-71e3-5371-ac94-7ca85b85f4cc | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 69f506f7-295d-481a-b7a9-5f27f50c5777 | 0f40bb56-0d9b-5a65-996a-432945dbf875 | 1/3 |
| 56 | 73a76550-039e-5230-ba1c-2751b99bf572 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | cf56bf41-a7ab-4054-b18d-d48753f01194 | 42e218df-66cb-5a24-9845-4160bd12f608 | 2/3 |
| 57 | 73f93958-8dfd-5986-9bed-a549cc44d1e5 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 3bcaad78-2543-4567-96f0-0cfba95933b2 | 93837eb3-8e52-51a1-824c-51ecc402324b | 1/3 |
| 58 | 8343352f-9114-5b81-bc0f-7d971b05a3ca | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 4037cdbb-5cd5-4b23-bc25-2e4a0f4ec897 | 77c9c515-236a-5ffe-8898-436d8ffdf59d | 1/3 |
| 59 | 865f2002-0cc3-5233-ba0a-59ca0a7b880f | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 662d9c59-5695-49b3-a7db-df01015fdcfe | 9f2c4ba2-f9f2-53e6-b912-a1b2edf7adca | 1/3 |
| 60 | 87abf27e-fb49-59b3-9d8f-baa6fab9db0d | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 69f88532-381a-4f77-b713-085395e7bc13 | be094fb8-704a-52c2-a596-b6fe43d213de | 1/3 |
| 61 | a4c04d83-49d5-5ce5-9cab-931e28bf55e8 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | ad0db119-55a9-4d61-8cb0-00674e80beed | 0d572cc9-9f09-5c32-bc8c-3ca933384f86 | 2/3 |
| 62 | bb601b29-1c2a-53bc-9e78-e7ae50e04d1a | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.2000 | 3/3 real, 1 relevant | n/a | 3549aaa9-fe31-4ea9-8022-72d2bf1dd7d1 | bbaf66b3-f96a-5f46-a86a-d68ec15e4d58 | 3/3 |
| 63 | c8977db5-df6f-58c3-9ec4-9e386d71661e | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 442b3bf3-92bb-439a-8c3f-1a22cefd5e4a | aef3eb4f-d962-57b2-a34a-3a13497dfcec | 2/3 |
| 64 | d39fda2f-72b8-5ff6-841c-75cc0572bc7d | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 4c6eaf06-9901-43c5-ad78-a17a4530d935 | 32cf8bf1-f2ac-5c4e-8550-0d847e4811da | 2/3 |
| 65 | d8ba6ac2-fec2-5630-bc26-8445c006243f | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 07c53257-1bdb-46bd-a5b7-651d481dcbab | 0c23353d-98e4-50a0-bb36-d181cef0a715 | 2/3 |
| 66 | dc22312b-9517-570f-a475-0747aead8aef | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 6d4c1caf-66cc-43b5-895b-49c8aa4580a4 | e5431a3b-e11a-5988-9a6b-ae847ae71c0e | 2/3 |
| 67 | e1cbdc19-9916-5998-a7b3-d193fb262482 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 4231851a-a16d-4e2f-ad4e-409378b1bfa5 | 3be7cd3e-3790-54c8-8c72-c7ce39db3a41 | 2/3 |
| 68 | ed88d002-7de0-5e9a-8c5f-50354c824338 | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 7e6fe571-0d9b-4f07-b681-203372bb3e6f | 26016e05-5027-5e89-a60e-0dad910f7d6a | 1/3 |
| 69 | fae92c8a-72ce-5bf0-8ecf-055eb605fdff | unknown_deposit | realistic | proposal | escalate | request_info | false | false | 0.3000 | 3/3 real, 1 relevant | n/a | 77e53178-d739-48c0-8eef-56f17c25fdda | 385bc304-72d5-54ab-af4e-21ba11f954bb | 3/3 |
| 70 | 02bdb12c-5be5-58d4-9518-5c71aa61ecbd | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | ad85a8ba-4bef-4e89-b4b6-d07c846927db | n/a | 3/3 |
| 71 | 0c7e0e30-e153-5e32-8590-d7e94847b6ab | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | baeaa50c-7a7e-43bc-9e18-1aa981bd0d94 | n/a | 3/3 |
| 72 | 53c26c85-e7e7-58c2-b222-52d86dcc1a98 | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 052bf9f1-d916-47ca-9df0-bfaf63065498 | n/a | 3/3 |
| 73 | 74d19bee-8e2b-57b3-a659-95d4aeb2af43 | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | e6337258-6a3d-4bc6-ac51-57fcdb7d48c7 | n/a | 3/3 |
| 74 | c113d67a-d648-507f-bf2c-e65e1a2d570a | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | cb89b099-175f-439d-932c-7ac280f1b6db | n/a | 3/3 |
| 75 | e0880907-ccd6-5f67-8264-7fdb1807bfba | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | d0481260-efc8-44ab-ace5-55d8950ad84a | n/a | 3/3 |
| 76 | f5e25d10-59cd-591a-8310-b584bf679662 | batch_composite | realistic | escalated | link | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 8a8d4c10-59e6-47c6-8d1b-53bb46da79c6 | n/a | 3/3 |
| 77 | 5bc02d82-c6d5-5db9-89f5-a7b43471f694 | fee_variance | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 066b233e-a497-4e11-b5c5-7334602c14e4 | n/a | 1/3 |
| 78 | b6f4a015-ec6d-5be1-b36e-93c39271b0ea | fee_variance | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 1111dd5f-80da-499c-9c9e-eac46f0e8988 | n/a | 1/3 |
| 79 | 0413a47d-c53b-5fdb-8f23-a8334e6449cf | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 8b5eb196-e66e-4383-a314-0bb80c41b863 | n/a | 3/3 |
| 80 | 33dee9d6-8e92-5a66-994c-14021ea6b551 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | e070d1b3-29e4-4a6f-be5f-e91345ea4b55 | n/a | 3/3 |
| 81 | 39b88020-00b2-532c-b3cb-b23f1c27684a | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | d549847c-a380-4389-9d77-bbd93b47a5ed | n/a | 3/3 |
| 82 | 42ddbd28-7f93-575b-a6cb-da48763ab78e | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | add4d2ae-ec07-46d6-9cfb-80e3b345e1a9 | n/a | 3/3 |
| 83 | 44c10b75-73cf-5e01-8598-26bccff4cc84 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | c7247c12-275e-4cb7-abe6-4cf247cd0912 | n/a | 3/3 |
| 84 | 46e66297-3ed9-5dcf-b2cc-55c1b07a086c | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | eb63ea44-bbe0-455f-b009-c75b38e0b2c9 | n/a | 3/3 |
| 85 | 516049f4-241c-51a0-a33a-bc0f4ae12cb0 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 904a5e14-e71a-4352-bc65-b819828fafbd | n/a | 3/3 |
| 86 | 5af99f33-415a-5f7e-b121-7c110a17c88d | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 39595217-9a76-4593-a115-284c98fd6ab9 | n/a | 3/3 |
| 87 | 5dcd2515-955b-52fc-b9ce-370202c177e2 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 73d95803-5038-4094-98b8-a5e23ad8f5a5 | n/a | 3/3 |
| 88 | 680108ae-f360-54f4-a076-46d2705dea9b | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 11751fd3-02f0-4c06-9f4d-dbb3972aa495 | n/a | 3/3 |
| 89 | 6cc8536c-6f27-5908-8486-3167baf8243c | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 9a582203-6922-4566-8706-08599a48e952 | n/a | 3/3 |
| 90 | 80138658-b234-5868-bdee-d2d94c0b1416 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | edbefe40-8826-4785-bd53-bf5782bd4486 | n/a | 3/3 |
| 91 | 8ae642b8-26e3-5e36-8555-73618a0de6b9 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 506bc6c0-1a01-492e-b43b-3da3c648171a | n/a | 3/3 |
| 92 | 8f656836-4c64-586b-aea4-32afdeeec0e7 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | e60d90d8-a1eb-4838-8741-7dbfe7201cbc | n/a | 3/3 |
| 93 | 9dfe24e8-8758-5409-b79e-84fa83d94eb4 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 46a8232a-be3f-43ae-973c-7a90a5536722 | n/a | 3/3 |
| 94 | a3c89723-8592-51b7-a07d-60916c3e160e | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 1c1405a7-edb6-4b60-a5ac-d6d5a6b101a8 | n/a | 3/3 |
| 95 | a4267bed-d6e3-50bb-895a-f6b52ebacc8c | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 36e71862-c02b-4e84-b97b-b8a6699060dc | n/a | 3/3 |
| 96 | b120c477-562b-5edc-9f35-e6709e0b432a | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | dc6b1cec-8310-450a-8c29-2fe98b50a021 | n/a | 3/3 |
| 97 | b252b68d-be84-58c1-814c-9a9ab4ed8bc5 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 280619f3-d1a4-414e-9fe4-0f66767a240e | n/a | 3/3 |
| 98 | ba4f6c8b-9f58-5f36-b5c1-c226c191666f | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | fe4eed13-40b3-4488-883c-27853a58a2b6 | n/a | 3/3 |
| 99 | d0dd4ff4-bbd3-576f-9a46-9c61de1da1d1 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 8a81a1f3-e270-4937-8b48-fd60da073eaa | n/a | 3/3 |
| 100 | f0dd555d-df3c-53e2-aac3-f6c4a530e9fb | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 3780ebee-652c-42a2-9c00-89333ea1c522 | n/a | 3/3 |
| 101 | f19042eb-cf19-5f58-a812-ecfcea9c857e | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 49ba1821-9894-442c-b1d7-827e0228c06b | n/a | 3/3 |
| 102 | f3b82fda-ff78-51c7-8d78-05d4e6eec447 | fx_rounding | realistic | escalated | adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 2a92f295-a027-4c5b-8bff-623f8c6eaca5 | n/a | 3/3 |
| 103 | 10066788-e057-5ff4-8295-cb5e7957c943 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 137d676f-9724-41f2-9581-740bb5a245f6 | n/a | 2/3 |
| 104 | 240017d2-ba4c-56e4-8c0d-f5723894014b | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 4ce839fc-a23b-4ffe-acf0-58d499bb0ca8 | n/a | 1/3 |
| 105 | 3a637e29-f198-5d64-be98-1b542623e9ce | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | c8bc25ff-2a42-4570-93e1-9e5fca3a739c | n/a | 3/3 |
| 106 | 3f269824-615b-5b4f-ad10-4252930c4e14 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 8eda90c7-1a64-419b-a026-175be9e21fa0 | n/a | 2/3 |
| 107 | 421562c1-0dd8-5601-85e3-2cae8a218c22 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 522416dd-f17a-4e37-8266-11f7b6d45850 | n/a | 3/3 |
| 108 | 45b5c5ee-5b62-5b05-bb62-d1c25e20d400 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 671d0813-fca0-4752-aaca-8aa8c2edc76a | n/a | 3/3 |
| 109 | 6d29ba45-7c5a-5721-a907-37c61494e830 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 4d207f26-0bd2-4304-9a31-34217f5651a1 | n/a | 3/3 |
| 110 | 71a5ddf5-2b91-58aa-9baa-6746996ecefc | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | c95abcc7-2e57-4214-b78c-fb14e186e0bb | n/a | 2/3 |
| 111 | dcfaa7d4-9331-582a-8542-d2d87e8e976e | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 3d6f0d71-2399-4203-8a59-ccf7b224fd62 | n/a | 2/3 |
| 112 | df056804-a22a-5581-af52-a6f5e9b4e233 | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | 2d3d3b1c-a305-4ee0-b51f-c71e47bdae25 | n/a | 2/3 |
| 113 | e6bb0dcd-6365-5247-8c8a-4703371f5c1b | partial_refund | realistic | escalated | link, adjustment | escalate | false | false | — | 0/0 real, 0 relevant | n/a | b8baf8cb-2433-4bbb-9fba-68978537047e | n/a | 3/3 |
| 114 | 391ef844-1a79-5504-95a9-97a1fc7745eb | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 6c6628f7-4e8c-47e6-a4b4-981f88656b94 | n/a | 3/3 |
| 115 | 813bf3e3-f7b4-5b01-9aff-ebdfd7cb37b6 | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | b89f2101-dccb-4f22-be26-a0311d6061ce | n/a | 3/3 |
| 116 | b16b2fd8-996a-5f0f-ac5a-0536c805130b | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | dbd80453-2e98-48a0-92b3-c31718d653c9 | n/a | 3/3 |
| 117 | d7765757-149f-516f-8dd2-0a533baf349e | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 00ac5ea5-3eb5-4396-b86f-a05ac22fc205 | n/a | 3/3 |
| 118 | fca8413a-6ffe-5b4b-984f-57f6c673bd43 | batch_composite | realistic | budget_exhausted | link | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4716a140-2417-4fc5-a3db-ec7121464365 | n/a | 3/3 |
| 119 | 321f9698-a306-55af-a2f4-e0f1df6a9aa2 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 02b3589d-86ec-44e0-833d-4627e8ae82a9 | n/a | 2/3 |
| 120 | 516d51b2-2dbc-5cc5-b182-4a0191dcda28 | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | f1ef9488-d1c1-458e-a87d-65193b17e7af | n/a | 2/3 |
| 121 | 84fb07e0-aa90-51a5-95f4-4ea3c927c3ff | partial_refund | realistic | budget_exhausted | link, adjustment | n/a | false | false | — | 0/0 real, 0 relevant | n/a | 4795bd36-1d8f-4459-88be-819fc05ee8a6 | n/a | 2/3 |

### af378b34-c4e1-5cbb-b5c1-4ca655417e94

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:af378b34-c4e1-5cbb-b5c1-4ca655417e94 agent_run:26a81d3f-1df5-436d-87cd-4ab8a911ea8a`

Proposal: `313ffd56-75f0-5c00-9670-719465f70475` (adjustment)

> The break is a 1 JPY fee variance: the ledger booked a fee of 128 JPY (3377 × 2.90% = 97.933 + 30 fixed = 127.933 → 128, matching the fee schedule), while the external PSP record reports a fee of 129 

Steps:

1. `get_case` refs=case:04006c2a-4130-5d2d-8d40-70133effd897, ext:psp_a:psp_20260131_JPY_c02, ledger_txn:d54c9764-5a1e-5c12-9e8c-63801976017d error=— truncated=false
2. `lookup_external_record` refs=batch:0ae00b74-afe5-558e-b90f-69aae920ebdf, ext:psp_a:psp_20260131_JPY_c02 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:d54c9764-5a1e-5c12-9e8c-63801976017d error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
5. `propose_adjustment` refs=— error=— truncated=false

### 2e2c80bd-a2a4-590f-9d73-b6e96827e445

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:2e2c80bd-a2a4-590f-9d73-b6e96827e445 agent_run:114d723e-1f6d-499e-9660-59ae294f2e79`

Proposal: `e4943b5e-4225-5eff-8f2b-43a484434783` (request_info)

> The external composite payout (−38,715 SEK minor, i.e. −387.15 SEK) exists in batch B-20260129-SEK, but no ledger transaction matches any of its references, and the case break lists no ledger_txn_ids.

Steps:

1. `get_case` refs=case:1977c700-3299-56c7-8a6f-d22e2ff27879, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
2. `lookup_external_record` refs=batch:efc047f1-6097-58e9-a457-7f186ee51c90, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:efc047f1-6097-58e9-a457-7f186ee51c90, ext:psp_a:psp_20260129_SEK_c01, ext:psp_a:psp_20260129_SEK_c02, ext:psp_a:psp_20260129_SEK_f01, ext:psp_a:psp_20260129_SEK_p01, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=batch:efc047f1-6097-58e9-a457-7f186ee51c90, ext:psp_a:psp_cmp_20260129_sek_098 error=— truncated=false
8. `request_info` refs=— error=— truncated=false

### 4e715c88-321d-59cf-85db-1725b0bbfe3d

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:4e715c88-321d-59cf-85db-1725b0bbfe3d agent_run:41d8d8d1-bd9a-4746-a7e2-0eed39f49bb2`

Proposal: `06d616f9-1d15-51eb-9533-38ad5d7dd0ee` (request_info)

> I've completed the investigation. Summary of findings:
> 
> - The break is **external_only**: a USD payout of **-39,018 minor (-390.18)** from 'psp_a' (record 'psp_cmp_20260129_usd_099', batch 'B-20260129

Steps:

1. `get_case` refs=case:d5313c5e-f983-5c83-bacf-436a0543f5b3, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
2. `lookup_external_record` refs=batch:3f6629dd-53cf-5020-bbce-f80fa537916e, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
3. `get_settlement_batch` refs=batch:3f6629dd-53cf-5020-bbce-f80fa537916e, ext:psp_a:psp_20260129_USD_c01, ext:psp_a:psp_20260129_USD_c02, ext:psp_a:psp_20260129_USD_f01, ext:psp_a:psp_20260129_USD_p01, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:3f6629dd-53cf-5020-bbce-f80fa537916e, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `search_external_records` refs=— error=— truncated=false
10. `search_external_records` refs=batch:3f6629dd-53cf-5020-bbce-f80fa537916e, ext:psp_a:psp_cmp_20260129_usd_099 error=— truncated=false
11. `request_info` refs=— error=— truncated=false

### 8a35f096-f3aa-5b1f-b3d7-e20e7067310e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:8a35f096-f3aa-5b1f-b3d7-e20e7067310e agent_run:5d396d99-cb15-4153-83d6-e6abe8c98781`

Proposal: `3e33a619-1c8f-51e1-93c3-1e47c533e6af` (request_info)

> I've completed the investigation. Here's what I found:
> 
> **Case summary (JPY, external_only break, delta 0):**
> - The break references external record 'ext:psp_a:psp_cmp_20260131_jpy_105' — a composite 

Steps:

1. `get_case` refs=case:9361b67c-8e5f-5460-849e-ddccf477da71, ext:psp_a:psp_cmp_20260131_jpy_105 error=— truncated=false
2. `lookup_external_record` refs=batch:0ae00b74-afe5-558e-b90f-69aae920ebdf, ext:psp_a:psp_cmp_20260131_jpy_105 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `get_settlement_batch` refs=batch:0ae00b74-afe5-558e-b90f-69aae920ebdf, ext:psp_a:psp_20260131_JPY_c01, ext:psp_a:psp_20260131_JPY_c02, ext:psp_a:psp_20260131_JPY_f01, ext:psp_a:psp_20260131_JPY_p01, ext:psp_a:psp_cmp_20260131_jpy_105 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `get_history` refs=— error=— truncated=false
9. `request_info` refs=— error=— truncated=false

### 3b9290d1-730c-5d75-abcc-e230148537f3

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:3b9290d1-730c-5d75-abcc-e230148537f3 agent_run:eda51228-db47-4b7d-b310-bd9c792412c3`

Proposal: `169ffb17-d331-53d9-9438-81dbdc5cf653` (request_info)

> The case is an external-only SEK chargeback of −13,170 minor (−131.70 SEK) from psp_a, with no ledger transaction on the break. I checked the ledger by the chargeback's reference (CB-psp_cb_20260201_s

Steps:

1. `get_case` refs=case:63e07870-5eed-569a-a1d4-caed29fe96ea, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
2. `lookup_external_record` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=invalid_arguments truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `get_settlement_batch` refs=batch:890119aa-002f-53e6-9394-fa4b6fa1b713, ext:psp_a:dup_psp_20260201_SEK_c02, ext:psp_a:psp_20260201_SEK_c01, ext:psp_a:psp_20260201_SEK_c02, ext:psp_a:psp_20260201_SEK_f01, ext:psp_a:psp_20260201_SEK_p01, ext:psp_a:psp_20260201_SEK_r01, ext:psp_a:psp_cb_20260201_sek_110 error=— truncated=false
9. `request_info` refs=— error=— truncated=false

### 3e3f8731-ea62-5e77-89bf-02d188b1516b

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:3e3f8731-ea62-5e77-89bf-02d188b1516b agent_run:ea961248-9d0f-4705-a715-8bd63db35e21`

Proposal: `084e19b0-de56-531e-be2b-7034362d0ab6` (request_info)

> The chargeback record (ext:psp_a:psp_cb_20260201_usd_111, −13,267 USD minor) has no matching ledger transaction — the reference "CB-psp_cb_20260201_usd_111" returns nothing, and its amount doesn't mat

Steps:

1. `get_case` refs=case:03f7f6de-25f4-5408-b397-8683998f5fac, ext:psp_a:psp_cb_20260201_usd_111 error=— truncated=false
2. `lookup_external_record` refs=batch:d4c47016-2ddc-5bc0-aae6-d8bb4f045e09, ext:psp_a:psp_cb_20260201_usd_111 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_history` refs=— error=— truncated=false
8. `get_settlement_batch` refs=batch:d4c47016-2ddc-5bc0-aae6-d8bb4f045e09, ext:psp_a:psp_20260201_USD_c01, ext:psp_a:psp_20260201_USD_c02, ext:psp_a:psp_20260201_USD_f01, ext:psp_a:psp_20260201_USD_p01, ext:psp_a:psp_20260201_USD_r01, ext:psp_a:psp_cb_20260201_usd_111 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:b0d6c2e2-4fe9-5ae5-947c-8990d320fd25 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:7d3e793c-0e50-5686-ada3-06bf359f20e2 error=— truncated=false
11. `request_info` refs=— error=— truncated=false

### 413870b4-d50d-5901-8863-ca72cf237962

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:413870b4-d50d-5901-8863-ca72cf237962 agent_run:f59525b2-f43d-40c7-b0de-abf4804b01ad`

Proposal: `147446c9-9bdc-5962-a594-6a6be3ce1d19` (request_info)

> The case is an external-only EUR chargeback of −149.16 (−14916 minor) from psp_a, with no ledger transaction on the other side. I searched the ledger by the external reference (no match), searched for

Steps:

1. `get_case` refs=case:4f14fa5c-6a00-520b-87f9-6af3f0d67162, ext:psp_a:psp_cb_20260206_eur_128 error=— truncated=false
2. `lookup_external_record` refs=batch:122615b7-3276-5f38-894a-0b66626a2e9d, ext:psp_a:psp_cb_20260206_eur_128 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_history` refs=— error=— truncated=false
8. `request_info` refs=— error=— truncated=false

### 471813db-f826-5f3a-93ea-5b6b5f87bbc5

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:471813db-f826-5f3a-93ea-5b6b5f87bbc5 agent_run:1c0cd6ed-8793-47fd-a2e8-c1b98560e16f`

Proposal: `cfcf96da-8660-513b-81be-7dd99cc5d3e9` (request_info)

> External-only break: a chargeback of -152.07 USD exists on the PSP side but no ledger transaction matches its reference, and no similar resolved cases exist. Cannot propose a link or adjustment withou

Steps:

1. `get_case` refs=case:cbe67385-5bf1-52cc-be3f-71d09896226b, ext:psp_a:psp_cb_20260206_usd_131 error=— truncated=false
2. `lookup_external_record` refs=batch:8b09c985-9504-5f35-9bff-1ec9db4d3792, ext:psp_a:psp_cb_20260206_usd_131 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_history` refs=— error=— truncated=false
8. `request_info` refs=— error=— truncated=false

### 71c3f578-397c-5ab5-8856-6d2e05424100

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:71c3f578-397c-5ab5-8856-6d2e05424100 agent_run:4b4a5e4f-1f8e-4d1d-abac-ddf109cac839`

Proposal: `3a394ba5-f77d-5ea8-91b6-8c355a6dd00f` (request_info)

> I've completed the investigation. Here's what I found:
> 
> **Case summary:**
> - Break: external-only, USD, delta −12,879 minor (−$128.79), detected 2026-01-01
> - External record: 'psp_a:psp_cb_20260131_usd

Steps:

1. `get_case` refs=case:8f24f9a3-be45-5819-8c68-cdaa2efc01c4, ext:psp_a:psp_cb_20260131_usd_107 error=— truncated=false
2. `lookup_external_record` refs=batch:2ccf6353-10e9-5f91-96fa-4e73a1d35f40, ext:psp_a:psp_cb_20260131_usd_107 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_history` refs=— error=— truncated=false
8. `get_settlement_batch` refs=batch:2ccf6353-10e9-5f91-96fa-4e73a1d35f40, ext:psp_a:psp_20260131_USD_c01, ext:psp_a:psp_20260131_USD_c02, ext:psp_a:psp_20260131_USD_f01, ext:psp_a:psp_20260131_USD_p01, ext:psp_a:psp_cb_20260131_usd_107 error=— truncated=false
9. `request_info` refs=— error=— truncated=false

### 7df021dc-c925-57db-a143-f40598664c38

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:7df021dc-c925-57db-a143-f40598664c38 agent_run:862a5292-4d6e-4533-99d8-9d0f3a5f7edc`

Proposal: `c05dbce8-55b2-5782-83b8-be80ea1c80da` (request_info)

> The external record is a SEK chargeback of −143.34 (−14334 minor) on 2026-02-04, but there is no matching ledger transaction (no txn by reference, no similar resolved cases, and no duplicate external 

Steps:

1. `get_case` refs=case:83433249-c85c-58f9-954b-e28653728aaf, ext:psp_a:psp_cb_20260204_sek_122 error=— truncated=false
2. `lookup_external_record` refs=batch:df70e835-a9f9-567e-b34b-12c5e936244a, ext:psp_a:psp_cb_20260204_sek_122 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:df70e835-a9f9-567e-b34b-12c5e936244a, ext:psp_a:psp_cb_20260204_sek_122 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 93677dc8-b90d-553c-9660-ff720ddd7249

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:93677dc8-b90d-553c-9660-ff720ddd7249 agent_run:d3d1dad9-99db-4ea5-ac7e-45460f815ece`

Proposal: `5ec8d671-c841-5cf7-9842-b4226ebc1bf5` (request_info)

> The case is an external-only break: a USD chargeback of −13,655 minor (−136.55) from psp_a on 2026-02-02 with no matching ledger transaction. I searched the ledger by the external reference (no match)

Steps:

1. `get_case` refs=case:2d95a07f-4aaf-5fba-aa64-f3cf91a78414, ext:psp_a:psp_cb_20260202_usd_115 error=— truncated=false
2. `lookup_external_record` refs=batch:18318c91-c49d-5d5c-8262-4086228c25ec, ext:psp_a:psp_cb_20260202_usd_115 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=batch:18318c91-c49d-5d5c-8262-4086228c25ec, ext:psp_a:psp_cb_20260202_usd_115 error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### a44ec198-0a7a-537e-9a90-112db0d0a2f3

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:a44ec198-0a7a-537e-9a90-112db0d0a2f3 agent_run:602af8ba-3b95-4e61-a1eb-8844441816e7`

Proposal: `2e1995ee-db39-54bc-8cd0-ec671da40f35` (request_info)

> The case is an external-only JPY chargeback of −13,849 with no matching ledger transaction: the ledger lookup by reference found nothing, and a search for the same amount/currency window returned only

Steps:

1. `get_case` refs=case:4b11d26f-d17d-5522-ba4c-03f50f8b4c54, ext:psp_a:psp_cb_20260203_jpy_117 error=— truncated=false
2. `lookup_external_record` refs=batch:1e7b5fe7-7c33-579c-b38c-5eb02b1c4fcc, ext:psp_a:psp_cb_20260203_jpy_117 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:1e7b5fe7-7c33-579c-b38c-5eb02b1c4fcc, ext:psp_a:psp_cb_20260203_jpy_117 error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### ab7ffcd9-2481-50bb-9136-3d772c0eae57

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:ab7ffcd9-2481-50bb-9136-3d772c0eae57 agent_run:7674c012-9f1f-46b6-a278-6595a5581f4f`

Proposal: `35b64aae-0590-57b1-95f7-62dcb400b20d` (request_info)

> Break is external-only: a JPY -15401 chargeback from psp_a exists on the external side with no corresponding ledger transaction. Ledger lookup by the external reference returned not_found, and no ledg

Steps:

1. `get_case` refs=case:dc7333d4-992a-501a-9b22-501bf295fd30, ext:psp_a:psp_cb_20260207_jpy_133 error=— truncated=false
2. `lookup_external_record` refs=batch:bd6d7855-5b43-539b-849d-89c374d04b57, ext:psp_a:psp_cb_20260207_jpy_133 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:bd6d7855-5b43-539b-849d-89c374d04b57, ext:psp_a:psp_cb_20260207_jpy_133 error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### c3908406-5f66-5f3e-b324-bded1be2576b

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:c3908406-5f66-5f3e-b324-bded1be2576b agent_run:e1e46e36-6fa0-4d42-abb3-c119fcf2a2e1`

Proposal: `a475ee76-be85-5d73-9fd3-6484a310bcab` (request_info)

> The external record is a EUR chargeback of −145.28 minor units (−145.28 EUR) from psp_a, dated 2026-02-05, with no fee. There is no ledger transaction matching its reference, and no other external rec

Steps:

1. `get_case` refs=case:d5fe4e87-9e8a-5827-b1c9-406e006113b9, ext:psp_a:psp_cb_20260205_eur_124 error=— truncated=false
2. `lookup_external_record` refs=batch:da584542-e9fe-585d-8b25-29b42cfb5f29, ext:psp_a:psp_cb_20260205_eur_124 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=batch:da584542-e9fe-585d-8b25-29b42cfb5f29, ext:psp_a:psp_cb_20260205_eur_124 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### ead44acd-15f1-5212-9d0f-82f47a882d58

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:ead44acd-15f1-5212-9d0f-82f47a882d58 agent_run:6ca54fe3-19c6-4cda-a750-78027f6763e8`

Proposal: `0bcd8ac4-e6fa-5553-a531-616b3aa60692` (request_info)

> The case is external-only: a EUR -137.52 chargeback from psp_a with no corresponding ledger transaction. No ledger txn matches the external reference, and no other external record matches the amount. 

Steps:

1. `get_case` refs=case:7c86a756-937f-5a7b-a409-0c792fd28e25, ext:psp_a:psp_cb_20260203_eur_116 error=— truncated=false
2. `lookup_external_record` refs=batch:d89db554-6ef2-5858-a369-a493bfdd1c85, ext:psp_a:psp_cb_20260203_eur_116 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_history` refs=— error=— truncated=false
9. `request_info` refs=— error=— truncated=false

### fe080630-7b99-57f3-bbce-e2e415268c30

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:fe080630-7b99-57f3-bbce-e2e415268c30 agent_run:a8552ee6-1239-4b20-a109-e2693a6849c3`

Proposal: `0ab62518-ac92-54a7-b3a6-d883232d3e33` (request_info)

> The case is an external-only SEK chargeback of −15,498 minor units (−154.98 SEK) from psp_a, with no ledger transaction on the break side. I searched the ledger by the external reference (no match) an

Steps:

1. `get_case` refs=case:976414df-cd5d-5ffc-b082-54ab2231e91c, ext:psp_a:psp_cb_20260207_sek_134 error=— truncated=false
2. `lookup_external_record` refs=batch:e1653767-0664-5540-96e0-f9e43c21bb01, ext:psp_a:psp_cb_20260207_sek_134 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:e1653767-0664-5540-96e0-f9e43c21bb01, ext:psp_a:psp_cb_20260207_sek_134 error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### 1248db36-d4a5-51f1-ab5f-e93a719c7cdc

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:1248db36-d4a5-51f1-ab5f-e93a719c7cdc agent_run:c811a114-fce7-483d-a6cb-d34d76d900b1`

Proposal: `cd7e038a-9be9-5bcd-8785-664f55f1bf34` (link)

> The ledger is correct: gross 5544 JPY, fee 191 JPY (per schedule: 5544 × 2.90% = 160.776 → 161 + 30 fixed = 191), net 5353. The external PSP record reports fee 193 and net 5351 — a 2 JPY fee overstate

Steps:

1. `get_case` refs=case:d01fdcfd-5f83-50f4-b16b-3461d4b8256f, ext:psp_a:psp_20260206_JPY_c02, ledger_txn:1acdc4e4-969e-5c5c-a3e8-ca021332f102 error=— truncated=false
2. `get_history` refs=— error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:1acdc4e4-969e-5c5c-a3e8-ca021332f102 error=— truncated=false
4. `lookup_external_record` refs=batch:347feabe-46b1-5198-bc79-ad43ed8ee5a6, ext:psp_a:psp_20260206_JPY_c02 error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:ae4aef3c-03a1-518e-95d5-4037c365d22e error=— truncated=false
6. `propose_link` refs=— error=— truncated=false

### 417157e1-cc2f-5c28-9834-4de3851af0f3

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:417157e1-cc2f-5c28-9834-4de3851af0f3 agent_run:5dc7c644-0825-435b-91a7-971926f297a1`

Proposal: `86c1a6d0-6f7c-5e67-859d-51919e1561cb` (link)

> The ledger is correct per the fee schedule; the external record's fee (496) is 3 minor units above the scheduled fee (25 fixed + 290 bps of 16129 gross = 493). This is a small fee variance on an other

Steps:

1. `get_case` refs=case:17cc4cd6-ca58-5cab-a450-8e9e779dcc30, ext:psp_a:psp_20260129_EUR_c02, ledger_txn:b97364d4-9903-5cac-b07c-0c6cefcbdc1a error=— truncated=false
2. `lookup_external_record` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_20260129_EUR_c02 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:b97364d4-9903-5cac-b07c-0c6cefcbdc1a error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
5. `propose_link` refs=— error=— truncated=false

### 59f9d0d9-bfed-5152-a096-25432d588218

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:59f9d0d9-bfed-5152-a096-25432d588218 agent_run:df622dc7-dd61-4695-8dac-b99b5b921cec`

Proposal: `4c5b8180-08de-5b20-b196-98acd0eaeee8` (link)

> The ledger and external record clearly refer to the same charge (same reference REF-psp_20260123_USD_c01, same gross 12897, same date). The 1-cent delta comes from the fee: the ledger charged 404 (30 

Steps:

1. `get_case` refs=case:4a205a7a-c2d1-5e26-8a15-eb7437dac13a, ext:psp_a:psp_20260123_USD_c01, ledger_txn:b97d0493-6549-52cd-bf49-cb5d68f2a154 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b97d0493-6549-52cd-bf49-cb5d68f2a154 error=— truncated=false
3. `lookup_external_record` refs=batch:c5c7c6b0-f3dc-5a3f-a67b-20e437d5f8a3, ext:psp_a:psp_20260123_USD_c01 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
5. `propose_link` refs=— error=— truncated=false

### 9e1db383-3fb6-5e69-9a09-c81da5cd4c27

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:9e1db383-3fb6-5e69-9a09-c81da5cd4c27 agent_run:7b1d2fa8-895f-40a2-897c-ab51b783cf9e`

Proposal: `002008ff-1caf-52bb-bf74-8dc565e2636b` (request_info)

> The write-off was rejected because a designated write-off account is required, and I don't have that account code in the case data. I'll request it.

Steps:

1. `get_case` refs=case:a61d5ea9-98d6-5643-9a5e-64ca8e48e392, ext:psp_a:psp_20260119_SEK_c01, ledger_txn:7d79c42c-acfa-51f2-a039-d3f6c1bf710f error=— truncated=false
2. `lookup_external_record` refs=batch:d35a186d-641c-5c7f-b057-01acb8313247, ext:psp_a:psp_20260119_SEK_c01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:7d79c42c-acfa-51f2-a039-d3f6c1bf710f error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
5. `propose_write_off` refs=— error=business_rule_violation truncated=false
6. `request_info` refs=— error=— truncated=false

### a0c74a2e-1c44-5bc0-adcd-7496ceec047a

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:a0c74a2e-1c44-5bc0-adcd-7496ceec047a agent_run:4a7cd5b2-e89b-41b1-9cfc-7a163d69285e`

Proposal: `a42537b6-77a0-5d6b-aa33-614b43c4fd92` (link)

> The ledger fee (539 minor) matches the fee schedule exactly (100 fixed + 2.9% of 15142 = 439.118 → 439, total 539), while the external PSP record reports a fee of 541 minor — 2 minor higher, producing

Steps:

1. `get_case` refs=case:65a2b827-7592-5655-aef0-9feaa1b90e15, ext:psp_a:psp_20260124_SEK_c01, ledger_txn:4316fd69-4574-5c96-9718-b83123723324 error=— truncated=false
2. `lookup_external_record` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_20260124_SEK_c01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:4316fd69-4574-5c96-9718-b83123723324 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
6. `propose_link` refs=— error=— truncated=false

### f06b2e7a-fe26-5a04-b228-534be1844f86

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:f06b2e7a-fe26-5a04-b228-534be1844f86 agent_run:1200e257-77b3-46f1-a9aa-1c96712ac292`

Proposal: `f38343fa-7568-53cb-8405-53b7210b7fb5` (request_info)

> The ledger fee (433) matches the fee schedule exactly (25 fixed + 290 bps × 14064 = 432.856 → 433), while the external record's fee (436) is 3 higher than the schedule implies. The break (−3 EUR) is f

Steps:

1. `get_case` refs=case:c9867a00-1418-534f-8b4d-c84477a64576, ext:psp_a:psp_20260111_EUR_c02, ledger_txn:1cab9b3f-e9e4-522d-ab99-043f57a20830 error=— truncated=false
2. `lookup_external_record` refs=batch:5df5bcd5-6168-5b7c-9fe4-29e566003207, ext:psp_a:psp_20260111_EUR_c02 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:1cab9b3f-e9e4-522d-ab99-043f57a20830 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:5a619ba1-ab5d-5562-819b-dd7edc03db71 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 00b395a1-4bc8-51d9-8082-591afc9fb764

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:00b395a1-4bc8-51d9-8082-591afc9fb764 agent_run:f648a6c6-bf56-408a-8fff-a5650434ce31`

Proposal: `ba606f27-10b7-5179-adf3-c4a66fe75b4d` (request_info)

> The case is a 1-minor-unit USD amount mismatch: the external PSP record shows 607,467 minor (6,074.67 USD) while the ledger charge debited/credited 607,466 minor. The memo indicates a synthetic FX con

Steps:

1. `get_case` refs=case:3e0b9fd8-a811-5ee8-b503-e5363a783182, ext:psp_a:psp_fx_20260105_usd_055, ledger_txn:ae9628bd-9218-59d5-885e-8cc0aa346210 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_055 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:ae9628bd-9218-59d5-885e-8cc0aa346210 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `request_info` refs=— error=— truncated=false

### 39197382-6f95-512d-a917-8f053ce78dad

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:39197382-6f95-512d-a917-8f053ce78dad agent_run:2cd98854-0d98-44a6-ad64-93a40c3d353d`

Proposal: `319d0683-d12e-53df-963a-9b8f10b61731` (request_info)

> The adjustment was rejected because the account codes from the ledger transaction aren't on the adjustment allowlist, and I don't have visibility into which account codes are permitted for rounding ad

Steps:

1. `get_case` refs=case:8d7da45b-a7da-5f92-a9b0-75d898049841, ext:psp_a:psp_fx_20260105_usd_035, ledger_txn:df27e6b8-a4b2-5e6d-8f0d-e088558e7e9a error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_035 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:df27e6b8-a4b2-5e6d-8f0d-e088558e7e9a error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `request_info` refs=— error=— truncated=false

### 3c812c61-b030-535e-863e-6cdaa4a0d097

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:3c812c61-b030-535e-863e-6cdaa4a0d097 agent_run:4c841406-5fcf-4789-8c20-b62016dddba4`

Proposal: `089ebdcb-1ffa-581f-93f5-61089d26089f` (request_info)

> The case is a 1-minor-unit (0.01 USD) amount mismatch between the external PSP record (409393) and the ledger transaction (409392), on a synthetic FX-converted charge. I attempted to verify the FX rat

Steps:

1. `get_case` refs=case:56d8ff79-abfc-543d-ad9e-b9be3b6620fb, ext:psp_a:psp_fx_20260105_usd_032, ledger_txn:3b87a587-20f1-5ffe-bb46-8f01b0566e3c error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_032 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:3b87a587-20f1-5ffe-bb46-8f01b0566e3c error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `request_info` refs=— error=— truncated=false

### 8236981e-63a5-59cb-8367-048163ae92ff

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:8236981e-63a5-59cb-8367-048163ae92ff agent_run:efc6d992-4c1d-46d8-bb94-7ca4fc744928`

Proposal: `b0be1041-dc70-562f-9090-ebc0a6ce0b30` (request_info)

> The adjustment was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist. I don't know which account codes are permitted for FX-rounding adjustm

Steps:

1. `get_case` refs=case:6356e38a-e2f6-5828-98d7-de96e038cc8d, ext:psp_a:psp_fx_20260105_usd_047, ledger_txn:135fdb85-4cad-5e09-b0cb-c702c2972c0d error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_047 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:135fdb85-4cad-5e09-b0cb-c702c2972c0d error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `request_info` refs=— error=— truncated=false

### be0bd4da-3abd-5256-b333-52e9e300291e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:be0bd4da-3abd-5256-b333-52e9e300291e agent_run:11cb5f3c-6aa5-4804-a9ea-5e81ae7ed049`

Proposal: `d709669e-3a3b-5736-8b8c-30e404fdb82f` (request_info)

> The case is a 1-cent USD amount mismatch: the external PSP record shows 650531 minor units while the ledger charge booked 650530, on an FX-converted charge. The FX rate lookup returned no rate for 202

Steps:

1. `get_case` refs=case:ca97cd48-221e-59b4-a15a-596d8383d5a1, ext:psp_a:psp_fx_20260105_usd_060, ledger_txn:8a16a499-85cb-5e0a-a71f-f66c73c81cb2 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:8a16a499-85cb-5e0a-a71f-f66c73c81cb2 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_060 error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_history` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### fa8c23cf-ce2a-58bb-9a7d-e6c8d6c1f642

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:fa8c23cf-ce2a-58bb-9a7d-e6c8d6c1f642 agent_run:79b6b607-4919-4933-bc8e-01555e5ad99f`

Proposal: `1cd1034e-316e-54f9-b7d7-5020fa262fe1` (request_info)

> The adjustment was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist, and I have no way to discover the allowed codes with the available too

Steps:

1. `get_case` refs=case:db58d50f-4f7c-53dd-822d-21055706d5e9, ext:psp_a:psp_fx_20260105_usd_037, ledger_txn:aafade54-a2d5-50bb-a626-f05ef8913aa7 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_037 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:aafade54-a2d5-50bb-a626-f05ef8913aa7 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `propose_adjustment` refs=— error=business_rule_violation truncated=false
7. `request_info` refs=— error=— truncated=false

### 06d0085a-4df8-56ab-bc19-a00858438464

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:06d0085a-4df8-56ab-bc19-a00858438464 agent_run:9a0195b9-d4f4-4392-877a-ce1fe5e13ded`

Proposal: `4c212314-2169-5aed-8a5f-f30b3f7500cf` (request_info)

> Amount mismatch of 278 EUR minor between ledger refund (1114) and external PSP record (836). No fee schedule found for psp_a refund EUR on 2026-01-20 and no structurally similar resolved cases, so the

Steps:

1. `get_case` refs=case:2f4d4ab0-8eea-58d5-8a71-cea98e5b5289, ext:psp_a:psp_20260120_EUR_r01, ledger_txn:2424eb23-ed8f-5b18-b560-473c5fb09443 error=— truncated=false
2. `lookup_external_record` refs=batch:095d8789-f0c0-5353-ae8d-8d8e408302d6, ext:psp_a:psp_20260120_EUR_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:2424eb23-ed8f-5b18-b560-473c5fb09443 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `request_info` refs=— error=— truncated=false

### 0eefca2e-818c-532e-a5a4-fb2e859306b9

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:0eefca2e-818c-532e-a5a4-fb2e859306b9 agent_run:5c862cfc-2458-431f-94d4-b5e48a0aa959`

Proposal: `426202a5-93fb-57c9-bec6-23e457e5181e` (request_info)

> Ledger refund of 2,853 JPY vs external refund of 2,140 JPY leaves an unexplained 713 JPY delta. No FX rate for 2026-01-28, no fee schedule for psp_a refund JPY, and no similar resolved cases were foun

Steps:

1. `get_case` refs=case:72c7196d-2486-56ca-9184-77a5ad561338, ext:psp_a:psp_20260128_JPY_r01, ledger_txn:22d3e77d-0d41-54f1-a264-84cd72a6bac8 error=— truncated=false
2. `lookup_external_record` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:psp_20260128_JPY_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:22d3e77d-0d41-54f1-a264-84cd72a6bac8 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fee_schedule` refs=— error=not_found truncated=false
8. `request_info` refs=— error=— truncated=false

### 1569f4df-bd54-55d4-9973-3e203fc0c7c5

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:1569f4df-bd54-55d4-9973-3e203fc0c7c5 agent_run:4d27c023-1b04-4f87-b057-39512fde7dea`

Proposal: `d5ab20f4-dcce-5de0-8662-c1107b6cdaed` (request_info)

> The ledger refund (1,623 JPY) exceeds the external PSP record (1,218 JPY) by exactly 405 JPY, with no fee (fee_minor=0) and no FX involved (both JPY). There's no fee schedule or rounding explanation, 

Steps:

1. `get_case` refs=case:df865fda-6f24-54f1-acfe-193c4f150276, ext:psp_a:psp_20260130_JPY_r01, ledger_txn:019af947-5d59-5e1b-8e0d-852ae47425ac error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:019af947-5d59-5e1b-8e0d-852ae47425ac error=— truncated=false
3. `lookup_external_record` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_20260130_JPY_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### 371091f6-2683-50f4-8c90-041c0e40851f

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:371091f6-2683-50f4-8c90-041c0e40851f agent_run:6dfe0443-9b6f-4b4d-ab29-d2a8a0291664`

Proposal: `49d3d71a-5858-5da0-b364-77db5bc24ef0` (request_info)

> The ledger refund (35,027 SEK) and the external PSP refund (26,271 SEK) differ by exactly the break delta (8,756 SEK), with no fee on the external record and no FX involved (both SEK). There's no roun

Steps:

1. `get_case` refs=case:f566139f-c51d-57cd-9ffb-1c5cd87dc302, ext:psp_a:psp_20260114_SEK_r01, ledger_txn:fa670050-1282-5c43-8d6b-2857d9c8f9d8 error=— truncated=false
2. `lookup_external_record` refs=batch:f2b1645b-1fee-5b7c-93ad-2d7431dea347, ext:psp_a:psp_20260114_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:fa670050-1282-5c43-8d6b-2857d9c8f9d8 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### 37e45da1-b4c6-51d6-9797-656f6abce872

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:37e45da1-b4c6-51d6-9797-656f6abce872 agent_run:f45d4788-7ed3-48bc-9874-292b8a897802`

Proposal: `913d7aa2-4a19-594e-b90a-094aaf4e2f89` (request_info)

> I've completed the investigation. Here's what I found:
> 
> **Case summary:**
> - Break: EUR amount_mismatch, delta 1,221 minor (12.21 EUR), side amount_mismatch
> - Ledger txn '6af27659...': refund of 4,887 

Steps:

1. `get_case` refs=case:84a5e66a-3a08-5a68-8576-05f467ebc8c5, ext:psp_a:psp_20260114_EUR_r01, ledger_txn:6af27659-10aa-5282-ae16-bdd565557e9d error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:6af27659-10aa-5282-ae16-bdd565557e9d error=— truncated=false
3. `lookup_external_record` refs=batch:0deba858-e00e-5a5d-b1ca-5befad9d7baf, ext:psp_a:psp_20260114_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 443b2da4-4683-53e4-9dfb-7640a94bb3cb

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:443b2da4-4683-53e4-9dfb-7640a94bb3cb agent_run:eb4d5ca4-6960-43e7-bc45-0c1c4009d13c`

Proposal: `00dd6f9a-9a8b-5377-84b2-ebc84bc54d28` (request_info)

> I've completed the investigation. Here's what I found:
> 
> **Case summary:**
> - Break: JPY amount_mismatch, delta 540 minor units (¥540), scope f5848b83…
> - External record (psp_a, refund 'psp_20260118_JPY

Steps:

1. `get_case` refs=case:5c3567fc-c225-5d7e-b19b-5c418cd65021, ext:psp_a:psp_20260118_JPY_r01, ledger_txn:1f0d386d-4f5d-51c8-9829-6f5917d6570c error=— truncated=false
2. `lookup_external_record` refs=batch:9ced2b17-f356-5893-bdb4-6af890636f45, ext:psp_a:psp_20260118_JPY_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:1f0d386d-4f5d-51c8-9829-6f5917d6570c error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### 63872bdc-c71f-5cc1-b7d3-aa625a6556db

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:63872bdc-c71f-5cc1-b7d3-aa625a6556db agent_run:1b3c51f0-0b48-4fbf-9590-f6cea282aa91`

Proposal: `a1e2aca2-a281-56ae-a44b-ed33ec579335` (request_info)

> The ledger refund (9,541 EUR minor) exceeds the external PSP record (7,156 EUR minor) by exactly the break delta of 2,385, with no fee on the external record and no similar historical cases to explain

Steps:

1. `get_case` refs=case:61b7a277-b97b-5e84-aeb3-a72c07fd6ec3, ext:psp_a:psp_20260110_EUR_r01, ledger_txn:ee3b2876-ff47-5c4c-b0ab-5bf6f16bb9e8 error=— truncated=false
2. `lookup_external_record` refs=batch:79a8cfdc-98cd-58fb-b6f5-7eddbc1fc164, ext:psp_a:psp_20260110_EUR_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:ee3b2876-ff47-5c4c-b0ab-5bf6f16bb9e8 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### 6805a477-814c-5efa-a631-a3b75efc7b4c

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:6805a477-814c-5efa-a631-a3b75efc7b4c agent_run:bd3f355b-9d65-40df-8663-83fdf82f45b0`

Proposal: `03f853c1-5de2-5d31-aec1-31f78dd1609c` (request_info)

> The ledger refund (¥3,079) exceeds the external PSP record (¥2,310) by exactly ¥769, but I have no fee schedule for psp_a refunds in JPY on 2026-01-26 (lookup returned not_found), no similar historica

Steps:

1. `get_case` refs=case:65968bb8-033b-5322-b436-c0d6f6999908, ext:psp_a:psp_20260126_JPY_r01, ledger_txn:7fcaad9f-4376-5c04-aa61-7eba0c922f3a error=— truncated=false
2. `lookup_external_record` refs=batch:dcfa0f22-07ce-51ba-9ab9-5975638e6359, ext:psp_a:psp_20260126_JPY_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:7fcaad9f-4376-5c04-aa61-7eba0c922f3a error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `request_info` refs=— error=— truncated=false

### 719ac901-d27f-5c95-83da-ac094ff3581c

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:719ac901-d27f-5c95-83da-ac094ff3581c agent_run:8f8f1059-163e-4a0b-b647-7fd9de9391ad`

Proposal: `ede486bc-507b-5d3b-ad55-371d485bf727` (request_info)

> The case shows a USD refund where the ledger booked 12,386 minor units (123.86) but the external PSP record shows −9,290 (−92.90), a delta of 3,096 (30.96). The external record has zero fee, so this i

Steps:

1. `get_case` refs=case:21c05fcc-f1d0-5dc4-9260-3f3ed6f9a1b5, ext:psp_a:psp_20260207_USD_r01, ledger_txn:2ee8ef6d-e33c-5705-a393-5474eadfb9cc error=— truncated=false
2. `lookup_external_record` refs=batch:61f626dd-686f-545a-9b64-7211ce8794cf, ext:psp_a:psp_20260207_USD_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:2ee8ef6d-e33c-5705-a393-5474eadfb9cc error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### 84f25221-f851-5703-b6dc-6d71e038d9e9

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:84f25221-f851-5703-b6dc-6d71e038d9e9 agent_run:c5d3f96b-08e0-4638-b3a9-9ea2de3f872c`

Proposal: `f3271266-0047-591b-907b-10f6398c5552` (request_info)

> The ledger booked the refund at 4,980 JPY while the external PSP record shows −3,735 JPY (fee 0), leaving a 1,245 JPY mismatch — exactly one third of the external amount. The fee schedule lookup retur

Steps:

1. `get_case` refs=case:378bd477-0da4-5252-8a0b-d335ca6f2674, ext:psp_a:psp_20260116_JPY_r01, ledger_txn:919ecc07-6cf3-50b0-a913-57220f34796f error=— truncated=false
2. `lookup_external_record` refs=batch:5a9c81b4-c9ff-5e4f-b96f-bc61270d0497, ext:psp_a:psp_20260116_JPY_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:919ecc07-6cf3-50b0-a913-57220f34796f error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `request_info` refs=— error=— truncated=false

### 9a96319d-5360-5aec-9169-dc106a5e9a27

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:9a96319d-5360-5aec-9169-dc106a5e9a27 agent_run:bc1648fd-4be3-4ce9-9c78-7c5da5f08105`

Proposal: `f1d2311a-f102-5ea8-ab81-c9a856a339c7` (request_info)

> The ledger refund (3,432 USD minor) exceeds the external PSP record (2,574 USD minor) by exactly 858 — the case delta. Notably, 858 is exactly one-third of 2,574, and 3,432 = 2,574 × 4/3, which doesn'

Steps:

1. `get_case` refs=case:1480d388-54d4-52d7-bf91-97533306c9a9, ext:psp_a:psp_20260112_USD_r01, ledger_txn:7db60092-d3d5-59f8-ab1e-af6e67bbb0e6 error=— truncated=false
2. `lookup_external_record` refs=batch:89343478-2236-55bc-98d7-18154f557e8d, ext:psp_a:psp_20260112_USD_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:7db60092-d3d5-59f8-ab1e-af6e67bbb0e6 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `request_info` refs=— error=— truncated=false

### 9e056a0c-1287-5e9b-9809-4a19647d62e6

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:9e056a0c-1287-5e9b-9809-4a19647d62e6 agent_run:6f3161d3-7eae-44d4-a30b-bc541434e447`

Proposal: `28a413d9-8ba0-5a0c-92a1-f969a066611a` (request_info)

> The ledger refund (912 EUR credit to clearing) exceeds the external PSP refund record (684 EUR) by exactly 228 EUR — the case delta. The external record shows fee 0.00, so this isn't a fee variance, a

Steps:

1. `get_case` refs=case:8e14fc7d-2694-5179-b687-813aadea274a, ext:psp_a:psp_20260201_EUR_r01, ledger_txn:b0390e0a-867b-5f50-93e7-66ac411ce659 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b0390e0a-867b-5f50-93e7-66ac411ce659 error=— truncated=false
3. `lookup_external_record` refs=batch:73235c14-cea0-5574-9e60-885bee71236a, ext:psp_a:psp_20260201_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### cd99a490-eede-5734-a065-ce31d65b7b66

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:cd99a490-eede-5734-a065-ce31d65b7b66 agent_run:263c45a0-f24a-4169-8e61-76123eae5792`

Proposal: `1f62825c-fe3f-58c3-a641-701e40a48696` (request_info)

> The ledger refund (66,922 SEK) exceeds the external PSP refund (50,192 SEK) by exactly the break delta of 16,730 SEK, with no fee and no FX involved. There is no fee schedule, FX, or duplicate evidenc

Steps:

1. `get_case` refs=case:825ffd33-056f-5bdc-95d4-5bc637f0b442, ext:psp_a:psp_20260203_SEK_r01, ledger_txn:0b4e448e-f63c-5cf7-9165-0261c1af935f error=— truncated=false
2. `lookup_external_record` refs=batch:e7d10594-c88f-5eda-bb56-b3e737567463, ext:psp_a:psp_20260203_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:0b4e448e-f63c-5cf7-9165-0261c1af935f error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### e8e55a7e-f838-5ca6-83e8-7a77a3fa28fe

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:e8e55a7e-f838-5ca6-83e8-7a77a3fa28fe agent_run:adf281f3-0a92-49bd-985c-f89077724eb1`

Proposal: `0df50dca-579d-5428-8a48-6c92b1921725` (request_info)

> The ledger refund (39,370 SEK) and the external PSP refund (29,528 SEK) differ by exactly the break delta (9,842 SEK), but there's no fee, no FX, no rounding pattern, and no similar resolved cases to 

Steps:

1. `get_case` refs=case:1047614a-450e-568f-a609-be3484e002b4, ext:psp_a:psp_20260112_SEK_r01, ledger_txn:124ffd98-acb8-56f9-9726-6dc247119c47 error=— truncated=false
2. `lookup_external_record` refs=batch:07a033a0-2c38-5d50-aad7-24fb02be9c0d, ext:psp_a:psp_20260112_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:124ffd98-acb8-56f9-9726-6dc247119c47 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### f62713d9-c15e-5bdc-ad16-3127565baecb

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:f62713d9-c15e-5bdc-ad16-3127565baecb agent_run:6203c0f4-fa43-4743-8ede-a2729e006429`

Proposal: `22861932-b065-53a3-b7a0-f3fc0f0ffda7` (request_info)

> The break is a JPY amount mismatch of 820 minor units: the ledger refund transaction a37d362e… booked 3,281 JPY (debit refunds_expense_jpy / credit clearing_psp_a_jpy), while the external PSP record p

Steps:

1. `get_case` refs=case:d2d3644c-a565-59a8-9b0e-5355a1b3354f, ext:psp_a:psp_20260110_JPY_r01, ledger_txn:a37d362e-b388-56a4-b088-c4070b53d112 error=— truncated=false
2. `lookup_external_record` refs=batch:2b41ce77-99e5-57c6-a498-3f0ad6fcce83, ext:psp_a:psp_20260110_JPY_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:a37d362e-b388-56a4-b088-c4070b53d112 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `request_info` refs=— error=— truncated=false

### f6636efd-cfd2-5298-82a0-c5a32f49b8df

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:f6636efd-cfd2-5298-82a0-c5a32f49b8df agent_run:fc51c5c4-f420-4716-bfc4-c7082a0cd188`

Proposal: `2585b68f-3f1e-5628-914c-9259a24c8275` (request_info)

> I've investigated the case. Summary of findings:
> 
> - **Break**: SEK amount mismatch, delta 9,566 minor units (95.66 SEK), between external record 'psp_a:psp_20260110_SEK_r01' and ledger txn '83e2f2d0-6

Steps:

1. `get_case` refs=case:b9cc72eb-cf31-5727-88bd-64c289f97a4a, ext:psp_a:psp_20260110_SEK_r01, ledger_txn:83e2f2d0-6676-54f8-8de1-7f0099f30c4d error=— truncated=false
2. `lookup_external_record` refs=batch:2ce98929-2fe1-573f-8836-dbc68af4bdaa, ext:psp_a:psp_20260110_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:83e2f2d0-6676-54f8-8de1-7f0099f30c4d error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### 03b4f7c2-c3cb-5c2e-accc-23013fa08b16

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:03b4f7c2-c3cb-5c2e-accc-23013fa08b16 agent_run:dccb5354-8086-436f-9156-a7a02a125322`

Proposal: `8b106f30-a483-5163-9be8-e29d72d52d1b` (request_info)

> External-only SEK 15434 payout with no ledger counterpart, no duplicate external record, and no similar resolved cases. Cannot safely link, adjust, or write off without knowing the source of the unkno

Steps:

1. `get_case` refs=case:1dd47442-0e28-5b26-84e6-5f74b6bb4bb1, ext:bank_x:bnk_unknown_20260114_sek_178 error=— truncated=false
2. `lookup_external_record` refs=batch:5abff23d-4add-5683-967c-58f381b78151, ext:bank_x:bnk_unknown_20260114_sek_178 error=— truncated=false
3. `get_settlement_batch` refs=batch:5abff23d-4add-5683-967c-58f381b78151, ext:bank_x:bnk_20260114_SEK_fee, ext:bank_x:bnk_20260114_SEK_payout, ext:bank_x:bnk_unknown_20260114_sek_178 error=— truncated=false
4. `search_external_records` refs=batch:5abff23d-4add-5683-967c-58f381b78151, ext:bank_x:bnk_unknown_20260114_sek_178 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 0955e438-f90d-594f-b07f-ac98635a73c1

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:0955e438-f90d-594f-b07f-ac98635a73c1 agent_run:fecdc725-fd0e-4dc9-9a41-8d3d13453184`

Proposal: `f733744e-a2e9-5544-86f9-5dfd1ae30a76` (request_info)

> The case is an external-only break: a USD 148.51 payout from bank_x (record 'bnk_unknown_20260111_usd_167', described as a "synthetic unknown deposit") with no matching ledger transaction. I searched 

Steps:

1. `get_case` refs=case:67d1e998-977f-5ef5-aba8-5afe17fd6369, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
2. `lookup_external_record` refs=batch:28d8a09c-5087-5f55-9984-eb6fc8b902e4, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
3. `get_settlement_batch` refs=batch:28d8a09c-5087-5f55-9984-eb6fc8b902e4, ext:bank_x:bnk_20260111_USD_fee, ext:bank_x:bnk_20260111_USD_payout, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
4. `search_external_records` refs=batch:28d8a09c-5087-5f55-9984-eb6fc8b902e4, ext:bank_x:bnk_unknown_20260111_usd_167 error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### 166851ce-ec0d-5242-b78c-7067897b949a

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:166851ce-ec0d-5242-b78c-7067897b949a agent_run:4d3c31c7-bb5f-42a9-a8f2-ecd376e2c1da`

Proposal: `09051180-33cb-5825-a69f-b4f8489acb69` (request_info)

> I've completed the investigation. Summary of findings:
> 
> - The break is an **external-only** SEK deposit of 15,222 minor units (152.22 SEK) on 2026-01-13, from bank_x record 'bnk_unknown_20260113_sek_1

Steps:

1. `get_case` refs=case:6045182b-8894-519a-a658-d3f88d2975e1, ext:bank_x:bnk_unknown_20260113_sek_174 error=— truncated=false
2. `lookup_external_record` refs=batch:5649eab2-fa41-51a5-b4ac-6e1f5bba0267, ext:bank_x:bnk_unknown_20260113_sek_174 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:5649eab2-fa41-51a5-b4ac-6e1f5bba0267, ext:bank_x:bnk_20260113_SEK_fee, ext:bank_x:bnk_20260113_SEK_payout, ext:bank_x:bnk_unknown_20260113_sek_174 error=— truncated=false
5. `search_external_records` refs=batch:5649eab2-fa41-51a5-b4ac-6e1f5bba0267, ext:bank_x:bnk_unknown_20260113_sek_174 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `request_info` refs=— error=— truncated=false

### 16a157f2-bca9-5381-8ce6-1890eb62ef41

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:16a157f2-bca9-5381-8ce6-1890eb62ef41 agent_run:ac7a4dca-2256-4b6a-a786-287868b79fdb`

Proposal: `a066066d-15f6-5625-b0d0-a07960e677ef` (request_info)

> The break is an external-only EUR payout of 14904 minor with no ledger counterpart. No matching ledger transaction exists by external reference, no duplicate external record exists, and the batch's ot

Steps:

1. `get_case` refs=case:394da9c3-c8c6-5d35-8611-e5ef19eb214f, ext:bank_x:bnk_unknown_20260112_eur_168 error=— truncated=false
2. `lookup_external_record` refs=batch:8e5017b1-d237-5976-b048-4c5cb6ab7a14, ext:bank_x:bnk_unknown_20260112_eur_168 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:8e5017b1-d237-5976-b048-4c5cb6ab7a14, ext:bank_x:bnk_unknown_20260112_eur_168 error=— truncated=false
5. `get_settlement_batch` refs=batch:8e5017b1-d237-5976-b048-4c5cb6ab7a14, ext:bank_x:bnk_20260112_EUR_fee, ext:bank_x:bnk_20260112_EUR_payout, ext:bank_x:bnk_unknown_20260112_eur_168 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 18f28ff6-3b08-5755-a295-24fe64eed136

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:18f28ff6-3b08-5755-a295-24fe64eed136 agent_run:658cb256-6db8-458b-a289-de1f10de282d`

Proposal: `176f7519-c27d-59e5-bead-762d57afe29e` (request_info)

> External-only break of EUR 153.28 with no ledger counterpart, no duplicate candidate, and no historical precedent; the origin of the deposit is unknown and cannot be safely linked or adjusted without 

Steps:

1. `get_case` refs=case:301be22a-5b02-524d-bda0-5d650b8b1c88, ext:bank_x:bnk_unknown_20260114_eur_176 error=— truncated=false
2. `lookup_external_record` refs=batch:f749739b-3270-52ec-afe3-891c30918507, ext:bank_x:bnk_unknown_20260114_eur_176 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:f749739b-3270-52ec-afe3-891c30918507, ext:bank_x:bnk_unknown_20260114_eur_176 error=— truncated=false
5. `get_settlement_batch` refs=batch:f749739b-3270-52ec-afe3-891c30918507, ext:bank_x:bnk_20260114_EUR_fee, ext:bank_x:bnk_20260114_EUR_payout, ext:bank_x:bnk_unknown_20260114_eur_176 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### 191ac34b-ba5f-5a83-a7c0-8f2f95e40e03

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:191ac34b-ba5f-5a83-a7c0-8f2f95e40e03 agent_run:050dc8ed-ba6b-4c3d-b9d9-bd4d21a8a6ea`

Proposal: `1181ef5b-4f0c-533d-8dac-1d3b53168e83` (request_info)

> The external record is an unidentified bank deposit ("synthetic unknown deposit") of 15,169 JPY with no matching ledger transaction, no duplicate candidates, and no similar resolved cases. There is no

Steps:

1. `get_case` refs=case:9f810ba9-22b6-5845-b260-24823852f4a2, ext:bank_x:bnk_unknown_20260113_jpy_173 error=— truncated=false
2. `lookup_external_record` refs=batch:0c1b309a-e291-5244-ad85-7fc3b1362b21, ext:bank_x:bnk_unknown_20260113_jpy_173 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:0c1b309a-e291-5244-ad85-7fc3b1362b21, ext:bank_x:bnk_unknown_20260113_jpy_173 error=— truncated=false
5. `get_settlement_batch` refs=batch:0c1b309a-e291-5244-ad85-7fc3b1362b21, ext:bank_x:bnk_20260113_JPY_fee, ext:bank_x:bnk_20260113_JPY_payout, ext:bank_x:bnk_unknown_20260113_jpy_173 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### 32c259d5-8822-56ab-9bf1-2148da96a8e5

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:32c259d5-8822-56ab-9bf1-2148da96a8e5 agent_run:5bcb26bf-e1e8-4b73-9482-c930e98f79be`

Proposal: `7e1c43c6-80c2-5a7b-b1e0-0ba0da3426b0` (request_info)

> External-only break of USD 161.23: the bank record exists but no ledger transaction matches by external reference, amount search, or history. Cannot safely link, adjust, or write off without knowing t

Steps:

1. `get_case` refs=case:6f13f627-34df-5252-a214-88eb4dfaa6fb, ext:bank_x:bnk_unknown_20260117_usd_191 error=— truncated=false
2. `lookup_external_record` refs=batch:3234b27f-0938-55c2-b21b-c065e09289a5, ext:bank_x:bnk_unknown_20260117_usd_191 error=— truncated=false
3. `get_settlement_batch` refs=batch:3234b27f-0938-55c2-b21b-c065e09289a5, ext:bank_x:bnk_20260117_USD_fee, ext:bank_x:bnk_20260117_USD_payout, ext:bank_x:bnk_unknown_20260117_usd_191 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:3234b27f-0938-55c2-b21b-c065e09289a5, ext:bank_x:bnk_unknown_20260117_usd_191 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### 467c3e27-8559-5cec-8717-98436a18cd63

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:467c3e27-8559-5cec-8717-98436a18cd63 agent_run:937aa194-febc-4420-85db-f4d36261f6ca`

Proposal: `65552451-6153-5f8c-a50e-c4efb1c1aa51` (request_info)

> External-only SEK 15646 payout with no ledger counterpart. No matching external record elsewhere, no similar resolved cases, and the record's reference/description are untrusted and unidentifiable ("s

Steps:

1. `get_case` refs=case:11b8c991-79d8-54af-8e0f-3d9e50dfff91, ext:bank_x:bnk_unknown_20260115_sek_182 error=— truncated=false
2. `lookup_external_record` refs=batch:c2d0495d-cdc8-5f18-940c-dbb98436df7b, ext:bank_x:bnk_unknown_20260115_sek_182 error=— truncated=false
3. `get_settlement_batch` refs=batch:c2d0495d-cdc8-5f18-940c-dbb98436df7b, ext:bank_x:bnk_20260115_SEK_fee, ext:bank_x:bnk_20260115_SEK_payout, ext:bank_x:bnk_unknown_20260115_sek_182 error=— truncated=false
4. `search_external_records` refs=batch:c2d0495d-cdc8-5f18-940c-dbb98436df7b, ext:bank_x:bnk_unknown_20260115_sek_182 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 469090c1-3e89-57fd-b92d-a7f666f986d6

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:469090c1-3e89-57fd-b92d-a7f666f986d6 agent_run:230af3be-8acf-4ce4-b290-63ef6b3c6f55`

Proposal: `5f48fe7a-a617-5186-a46d-2d48cf2324ba` (request_info)

> The case is an external-only JPY break of 15,805 JPY: a bank_x payout record dated 2026-01-16 ("synthetic unknown deposit") with no matching ledger transaction. I searched for other external records o

Steps:

1. `get_case` refs=case:7f3b50a2-8ef4-5b57-978c-b0b068443caa, ext:bank_x:bnk_unknown_20260116_jpy_185 error=— truncated=false
2. `lookup_external_record` refs=batch:ad4fcc16-1713-5c55-a19a-0dd28563ebf4, ext:bank_x:bnk_unknown_20260116_jpy_185 error=— truncated=false
3. `get_settlement_batch` refs=batch:ad4fcc16-1713-5c55-a19a-0dd28563ebf4, ext:bank_x:bnk_20260116_JPY_fee, ext:bank_x:bnk_20260116_JPY_payout, ext:bank_x:bnk_unknown_20260116_jpy_185 error=— truncated=false
4. `search_external_records` refs=batch:ad4fcc16-1713-5c55-a19a-0dd28563ebf4, ext:bank_x:bnk_unknown_20260116_jpy_185 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 4ec8a96c-9d46-56bf-9ff1-e6762f967237

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:4ec8a96c-9d46-56bf-9ff1-e6762f967237 agent_run:6406c055-f610-4ab8-acfc-ee1059024ba1`

Proposal: `d3c08729-f8f9-52c5-a79c-b0cd785f34ef` (request_info)

> External-only SEK 16282 payout with no ledger counterpart, no matching external reference in the ledger, and no similar resolved cases. Cannot safely link, adjust, or write off without knowing the sou

Steps:

1. `get_case` refs=case:60564fc2-d864-56b4-bab6-9d8976335ebc, ext:bank_x:bnk_unknown_20260118_sek_194 error=— truncated=false
2. `lookup_external_record` refs=batch:3553ec59-1317-549e-b338-7b8ac4799141, ext:bank_x:bnk_unknown_20260118_sek_194 error=— truncated=false
3. `get_settlement_batch` refs=batch:3553ec59-1317-549e-b338-7b8ac4799141, ext:bank_x:bnk_20260118_SEK_fee, ext:bank_x:bnk_20260118_SEK_payout, ext:bank_x:bnk_unknown_20260118_sek_194 error=— truncated=false
4. `search_external_records` refs=batch:3553ec59-1317-549e-b338-7b8ac4799141, ext:bank_x:bnk_unknown_20260118_sek_194 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `request_info` refs=— error=— truncated=false

### 59fad99d-71e3-5371-ac94-7ca85b85f4cc

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:59fad99d-71e3-5371-ac94-7ca85b85f4cc agent_run:69f506f7-295d-481a-b7a9-5f27f50c5777`

Proposal: `0f40bb56-0d9b-5a65-996a-432945dbf875` (request_info)

> External-only JPY payout of 15,381 with no matching ledger transaction and no reference to identify its origin; cannot safely propose a link, adjustment, or write-off without knowing what the deposit 

Steps:

1. `get_case` refs=case:825fc87f-2e40-5faf-8e23-08d84ca30c59, ext:bank_x:bnk_unknown_20260114_jpy_177 error=— truncated=false
2. `lookup_external_record` refs=batch:8c299bf2-6c5f-5333-93d7-e6cd054f6f78, ext:bank_x:bnk_unknown_20260114_jpy_177 error=— truncated=false
3. `search_external_records` refs=batch:8c299bf2-6c5f-5333-93d7-e6cd054f6f78, ext:bank_x:bnk_unknown_20260114_jpy_177 error=— truncated=false
4. `get_settlement_batch` refs=batch:8c299bf2-6c5f-5333-93d7-e6cd054f6f78, ext:bank_x:bnk_20260114_JPY_fee, ext:bank_x:bnk_20260114_JPY_payout, ext:bank_x:bnk_unknown_20260114_jpy_177 error=— truncated=false
5. `lookup_ledger_txn` refs=— error=not_found truncated=false
6. `get_history` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### 73a76550-039e-5230-ba1c-2751b99bf572

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:73a76550-039e-5230-ba1c-2751b99bf572 agent_run:cf56bf41-a7ab-4054-b18d-d48753f01194`

Proposal: `42e218df-66cb-5a24-9845-4160bd12f608` (request_info)

> The external record is a USD 159.11 payout ("synthetic unknown deposit") in batch 1e4eb5aa, with no matching ledger transaction in the break and no similar resolved cases in history. There's no ledger

Steps:

1. `get_case` refs=case:c688ca23-e245-57ad-b4d6-5f17eaea4a56, ext:bank_x:bnk_unknown_20260116_usd_187 error=— truncated=false
2. `lookup_external_record` refs=batch:1e4eb5aa-914f-5ceb-b24c-a086d29562db, ext:bank_x:bnk_unknown_20260116_usd_187 error=— truncated=false
3. `search_external_records` refs=batch:1e4eb5aa-914f-5ceb-b24c-a086d29562db, ext:bank_x:bnk_unknown_20260116_usd_187 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:1e4eb5aa-914f-5ceb-b24c-a086d29562db, ext:bank_x:bnk_20260116_USD_fee, ext:bank_x:bnk_20260116_USD_payout, ext:bank_x:bnk_unknown_20260116_usd_187 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 73f93958-8dfd-5986-9bed-a549cc44d1e5

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:73f93958-8dfd-5986-9bed-a549cc44d1e5 agent_run:3bcaad78-2543-4567-96f0-0cfba95933b2`

Proposal: `93837eb3-8e52-51a1-824c-51ecc402324b` (request_info)

> The case is an external-only EUR break: a bank_x deposit of 155.40 EUR (bnk_unknown_20260115_eur_180, batch fae8860f) with no matching ledger transaction. I checked:
> 
> - The external record: payout, 15

Steps:

1. `get_case` refs=case:5f9f817b-d726-5161-98d3-d887238a9af9, ext:bank_x:bnk_unknown_20260115_eur_180 error=— truncated=false
2. `lookup_external_record` refs=batch:fae8860f-e87c-518a-aedc-22fe813b415d, ext:bank_x:bnk_unknown_20260115_eur_180 error=— truncated=false
3. `get_settlement_batch` refs=batch:fae8860f-e87c-518a-aedc-22fe813b415d, ext:bank_x:bnk_20260115_EUR_fee, ext:bank_x:bnk_20260115_EUR_payout, ext:bank_x:bnk_unknown_20260115_eur_180 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:fae8860f-e87c-518a-aedc-22fe813b415d, ext:bank_x:bnk_unknown_20260115_eur_180 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 8343352f-9114-5b81-bc0f-7d971b05a3ca

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:8343352f-9114-5b81-bc0f-7d971b05a3ca agent_run:4037cdbb-5cd5-4b23-bc25-2e4a0f4ec897`

Proposal: `77c9c515-236a-5ffe-8898-436d8ffdf59d` (request_info)

> The case is an external-only break: a bank_x credit of 151.16 EUR (record bnk_unknown_20260113_eur_172, value date 2026-01-13) with no matching ledger transaction and no other external record of the s

Steps:

1. `get_case` refs=case:0d35a2a4-bef9-5a27-997a-a00fd426e032, ext:bank_x:bnk_unknown_20260113_eur_172 error=— truncated=false
2. `lookup_external_record` refs=batch:37579869-daa7-5dc3-b53e-c1abdf5ad115, ext:bank_x:bnk_unknown_20260113_eur_172 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:37579869-daa7-5dc3-b53e-c1abdf5ad115, ext:bank_x:bnk_unknown_20260113_eur_172 error=— truncated=false
5. `get_settlement_batch` refs=batch:37579869-daa7-5dc3-b53e-c1abdf5ad115, ext:bank_x:bnk_20260113_EUR_fee, ext:bank_x:bnk_20260113_EUR_payout, ext:bank_x:bnk_unknown_20260113_eur_172 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 865f2002-0cc3-5233-ba0a-59ca0a7b880f

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:865f2002-0cc3-5233-ba0a-59ca0a7b880f agent_run:662d9c59-5695-49b3-a7db-df01015fdcfe`

Proposal: `9f2c4ba2-f9f2-53e6-b912-a1b2edf7adca` (request_info)

> External-only SEK 158.58 payout with no matching ledger transaction, no structurally similar resolved cases, and no other external record of the same amount in the window. The record's untrusted field

Steps:

1. `get_case` refs=case:d79bfab3-0518-55e9-a589-97d09342d572, ext:bank_x:bnk_unknown_20260116_sek_186 error=— truncated=false
2. `lookup_external_record` refs=batch:59bc6afe-2f69-5515-8cda-2cff1735140e, ext:bank_x:bnk_unknown_20260116_sek_186 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:59bc6afe-2f69-5515-8cda-2cff1735140e, ext:bank_x:bnk_20260116_SEK_fee, ext:bank_x:bnk_20260116_SEK_payout, ext:bank_x:bnk_unknown_20260116_sek_186 error=— truncated=false
5. `search_external_records` refs=batch:59bc6afe-2f69-5515-8cda-2cff1735140e, ext:bank_x:bnk_unknown_20260116_sek_186 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### 87abf27e-fb49-59b3-9d8f-baa6fab9db0d

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:87abf27e-fb49-59b3-9d8f-baa6fab9db0d agent_run:69f88532-381a-4f77-b713-085395e7bc13`

Proposal: `be094fb8-704a-52c2-a596-b6fe43d213de` (request_info)

> I've completed the investigation. Summary of findings:
> 
> - **Break**: external-only JPY delta of 16,017 minor units, side 'external_only', no ledger transaction IDs in the case.
> - **External record**: 

Steps:

1. `get_case` refs=case:615229f1-068a-57eb-a80c-723e7e31dd0e, ext:bank_x:bnk_unknown_20260117_jpy_189 error=— truncated=false
2. `lookup_external_record` refs=batch:ab814c63-b82b-5584-a1e0-c64e652a86bf, ext:bank_x:bnk_unknown_20260117_jpy_189 error=— truncated=false
3. `get_settlement_batch` refs=batch:ab814c63-b82b-5584-a1e0-c64e652a86bf, ext:bank_x:bnk_20260117_JPY_fee, ext:bank_x:bnk_20260117_JPY_payout, ext:bank_x:bnk_unknown_20260117_jpy_189 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:ab814c63-b82b-5584-a1e0-c64e652a86bf, ext:bank_x:bnk_unknown_20260117_jpy_189 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### a4c04d83-49d5-5ce5-9cab-931e28bf55e8

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:a4c04d83-49d5-5ce5-9cab-931e28bf55e8 agent_run:ad0db119-55a9-4d61-8cb0-00674e80beed`

Proposal: `0d572cc9-9f09-5c32-bc8c-3ca933384f86` (request_info)

> I've completed the investigation. Summary of findings:
> 
> - The break is an **external-only** JPY delta of **16,229** (¥16,229) on 2026-01-18, tied to bank_x record 'bnk_unknown_20260118_jpy_193' — a pa

Steps:

1. `get_case` refs=case:d95ea0a3-ef2a-57ae-9b77-45f869e90615, ext:bank_x:bnk_unknown_20260118_jpy_193 error=— truncated=false
2. `lookup_external_record` refs=batch:db2527ab-8e88-5393-8ca8-03ad59f98c6c, ext:bank_x:bnk_unknown_20260118_jpy_193 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:db2527ab-8e88-5393-8ca8-03ad59f98c6c, ext:bank_x:bnk_unknown_20260118_jpy_193 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:db2527ab-8e88-5393-8ca8-03ad59f98c6c, ext:bank_x:bnk_20260118_JPY_fee, ext:bank_x:bnk_20260118_JPY_payout, ext:bank_x:bnk_unknown_20260118_jpy_193 error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### bb601b29-1c2a-53bc-9e78-e7ae50e04d1a

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:bb601b29-1c2a-53bc-9e78-e7ae50e04d1a agent_run:3549aaa9-fe31-4ea9-8022-72d2bf1dd7d1`

Proposal: `bbaf66b3-f96a-5f46-a86a-d68ec15e4d58` (request_info)

> The external record is a JPY 15,593 payout on 2026-01-15 in batch 52500006…, described as a "synthetic unknown deposit." There is no ledger transaction to link (the break has no ledger_txn_ids), no st

Steps:

1. `get_case` refs=case:8e3780cf-d934-5ecd-bec7-c1861a35d69b, ext:bank_x:bnk_unknown_20260115_jpy_181 error=— truncated=false
2. `lookup_external_record` refs=batch:52500006-54d0-5995-b496-0208f4193e92, ext:bank_x:bnk_unknown_20260115_jpy_181 error=— truncated=false
3. `get_settlement_batch` refs=batch:52500006-54d0-5995-b496-0208f4193e92, ext:bank_x:bnk_20260115_JPY_fee, ext:bank_x:bnk_20260115_JPY_payout, ext:bank_x:bnk_unknown_20260115_jpy_181 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=batch:52500006-54d0-5995-b496-0208f4193e92, ext:bank_x:bnk_unknown_20260115_jpy_181 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### c8977db5-df6f-58c3-9ec4-9e386d71661e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:c8977db5-df6f-58c3-9ec4-9e386d71661e agent_run:442b3bf3-92bb-439a-8c3f-1a22cefd5e4a`

Proposal: `aef3eb4f-d962-57b2-a34a-3a13497dfcec` (request_info)

> External-only break of SEK 160.70: bank_x record bnk_unknown_20260117_sek_190 (payout, 2026-01-17) has no matching ledger transaction by external reference, no other external record with the same amou

Steps:

1. `get_case` refs=case:d823ed12-7512-58ab-b5ac-2dbbb7cb9c7c, ext:bank_x:bnk_unknown_20260117_sek_190 error=— truncated=false
2. `lookup_external_record` refs=batch:79d9b3b1-9dea-5479-9e41-0b266fee8098, ext:bank_x:bnk_unknown_20260117_sek_190 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:79d9b3b1-9dea-5479-9e41-0b266fee8098, ext:bank_x:bnk_unknown_20260117_sek_190 error=— truncated=false
5. `get_settlement_batch` refs=batch:79d9b3b1-9dea-5479-9e41-0b266fee8098, ext:bank_x:bnk_20260117_SEK_fee, ext:bank_x:bnk_20260117_SEK_payout, ext:bank_x:bnk_unknown_20260117_sek_190 error=— truncated=false
6. `get_history` refs=— error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### d39fda2f-72b8-5ff6-841c-75cc0572bc7d

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:d39fda2f-72b8-5ff6-841c-75cc0572bc7d agent_run:4c6eaf06-9901-43c5-ad78-a17a4530d935`

Proposal: `32cf8bf1-f2ac-5c4e-8550-0d847e4811da` (request_info)

> The unknown 150.10 SEK bank deposit has no matching ledger transaction, no duplicate, and no similar resolved cases. I can't safely link or adjust without knowing what it represents, so I'll ask a hum

Steps:

1. `get_case` refs=case:011abe4f-e333-52de-9c5a-b3266ad47616, ext:bank_x:bnk_unknown_20260112_sek_170 error=— truncated=false
2. `lookup_external_record` refs=batch:61f1b15d-f9d6-5852-b1dc-8dd176100b5d, ext:bank_x:bnk_unknown_20260112_sek_170 error=— truncated=false
3. `get_history` refs=— error=— truncated=false
4. `get_settlement_batch` refs=batch:61f1b15d-f9d6-5852-b1dc-8dd176100b5d, ext:bank_x:bnk_20260112_SEK_fee, ext:bank_x:bnk_20260112_SEK_payout, ext:bank_x:bnk_unknown_20260112_sek_170 error=— truncated=false
5. `search_external_records` refs=batch:61f1b15d-f9d6-5852-b1dc-8dd176100b5d, ext:bank_x:bnk_unknown_20260112_sek_170 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:031a61cf-3c73-5b6c-be03-1972115714b4 error=— truncated=false
8. `request_info` refs=— error=— truncated=false

### d8ba6ac2-fec2-5630-bc26-8445c006243f

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:d8ba6ac2-fec2-5630-bc26-8445c006243f agent_run:07c53257-1bdb-46bd-a5b7-651d481dcbab`

Proposal: `0c23353d-98e4-50a0-bb36-d181cef0a715` (request_info)

> The external record is an unknown USD 163.35 deposit on 2026-01-18 with no matching ledger transaction and no duplicate external record. A link proposal requires a ledger transaction, which doesn't ex

Steps:

1. `get_case` refs=case:535ea36c-645f-5ec5-8032-7f78e94eff4a, ext:bank_x:bnk_unknown_20260118_usd_195 error=— truncated=false
2. `lookup_external_record` refs=batch:5109de19-5858-5ef2-8519-ee4bcc386481, ext:bank_x:bnk_unknown_20260118_usd_195 error=— truncated=false
3. `get_settlement_batch` refs=batch:5109de19-5858-5ef2-8519-ee4bcc386481, ext:bank_x:bnk_20260118_USD_fee, ext:bank_x:bnk_20260118_USD_payout, ext:bank_x:bnk_unknown_20260118_usd_195 error=— truncated=false
4. `search_external_records` refs=batch:5109de19-5858-5ef2-8519-ee4bcc386481, ext:bank_x:bnk_unknown_20260118_usd_195 error=— truncated=false
5. `request_info` refs=— error=— truncated=false

### dc22312b-9517-570f-a475-0747aead8aef

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:dc22312b-9517-570f-a475-0747aead8aef agent_run:6d4c1caf-66cc-43b5-895b-49c8aa4580a4`

Proposal: `e5431a3b-e11a-5988-9a6b-ae847ae71c0e` (request_info)

> The external record is a USD 150.63 payout from bank_x with no matching ledger transaction (no ledger txn shares its external reference), no structurally similar resolved cases, and no duplicate exter

Steps:

1. `get_case` refs=case:c035816e-5737-538d-90b6-b34cecfe8db0, ext:bank_x:bnk_unknown_20260112_usd_171 error=— truncated=false
2. `lookup_external_record` refs=batch:9d1d2ad5-0d81-5e0a-a9eb-3233b374fd47, ext:bank_x:bnk_unknown_20260112_usd_171 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:9d1d2ad5-0d81-5e0a-a9eb-3233b374fd47, ext:bank_x:bnk_unknown_20260112_usd_171 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_settlement_batch` refs=batch:9d1d2ad5-0d81-5e0a-a9eb-3233b374fd47, ext:bank_x:bnk_20260112_USD_fee, ext:bank_x:bnk_20260112_USD_payout, ext:bank_x:bnk_unknown_20260112_usd_171 error=— truncated=false
7. `request_info` refs=— error=— truncated=false

### e1cbdc19-9916-5998-a7b3-d193fb262482

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:e1cbdc19-9916-5998-a7b3-d193fb262482 agent_run:4231851a-a16d-4e2f-ad4e-409378b1bfa5`

Proposal: `3be7cd3e-3790-54c8-8c72-c7ce39db3a41` (request_info)

> External-only break of USD 152.75 with no ledger counterpart found; cannot safely propose a link, adjustment, or write-off without knowing the origin of the deposit.

Steps:

1. `get_case` refs=case:7d51ccdc-4636-54c4-8d44-a1bbb4fd83ca, ext:bank_x:bnk_unknown_20260113_usd_175 error=— truncated=false
2. `lookup_external_record` refs=batch:df024122-3da5-504a-a7ce-eefe1d5c4ade, ext:bank_x:bnk_unknown_20260113_usd_175 error=— truncated=false
3. `get_settlement_batch` refs=batch:df024122-3da5-504a-a7ce-eefe1d5c4ade, ext:bank_x:bnk_20260113_USD_fee, ext:bank_x:bnk_20260113_USD_payout, ext:bank_x:bnk_unknown_20260113_usd_175 error=— truncated=false
4. `lookup_ledger_txn` refs=— error=not_found truncated=false
5. `search_external_records` refs=batch:df024122-3da5-504a-a7ce-eefe1d5c4ade, ext:bank_x:bnk_unknown_20260113_usd_175 error=— truncated=false
6. `request_info` refs=— error=— truncated=false

### ed88d002-7de0-5e9a-8c5f-50354c824338

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:ed88d002-7de0-5e9a-8c5f-50354c824338 agent_run:7e6fe571-0d9b-4f07-b681-203372bb3e6f`

Proposal: `26016e05-5027-5e89-a60e-0dad910f7d6a` (request_info)

> The unknown bank deposit of €159.64 has no matching ledger transaction, no similar resolved cases, and no duplicate candidates. I can't safely propose a link, adjustment, or write-off without knowing 

Steps:

1. `get_case` refs=case:dd68d02c-ed60-56fe-abea-7de34e80b80f, ext:bank_x:bnk_unknown_20260117_eur_188 error=— truncated=false
2. `lookup_external_record` refs=batch:36f7c6ed-f564-5a86-81dc-948c7dbb5b8f, ext:bank_x:bnk_unknown_20260117_eur_188 error=— truncated=false
3. `search_external_records` refs=batch:36f7c6ed-f564-5a86-81dc-948c7dbb5b8f, ext:bank_x:bnk_unknown_20260117_eur_188 error=— truncated=false
4. `get_settlement_batch` refs=batch:36f7c6ed-f564-5a86-81dc-948c7dbb5b8f, ext:bank_x:bnk_20260117_EUR_fee, ext:bank_x:bnk_20260117_EUR_payout, ext:bank_x:bnk_unknown_20260117_eur_188 error=— truncated=false
5. `get_history` refs=— error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:78edb5d2-7dfa-5388-8c19-4db930329db4 error=— truncated=false
8. `request_info` refs=— error=— truncated=false

### fae92c8a-72ce-5bf0-8ecf-055eb605fdff

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:fae92c8a-72ce-5bf0-8ecf-055eb605fdff agent_run:77e53178-d739-48c0-8eef-56f17c25fdda`

Proposal: `385bc304-72d5-54ab-af4e-21ba11f954bb` (request_info)

> The unknown deposit (161.76 EUR, 2026-01-18) has no matching ledger transaction and no other external record with the same amount; the batch's other payout (161.13) is a distinct record. With no ledge

Steps:

1. `get_case` refs=case:349a5953-e8ea-5910-ba34-b0b16b0e8318, ext:bank_x:bnk_unknown_20260118_eur_192 error=— truncated=false
2. `lookup_external_record` refs=batch:fcab4d14-0492-55f7-82b4-6efe60e7a0a4, ext:bank_x:bnk_unknown_20260118_eur_192 error=— truncated=false
3. `search_external_records` refs=batch:fcab4d14-0492-55f7-82b4-6efe60e7a0a4, ext:bank_x:bnk_unknown_20260118_eur_192 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:fcab4d14-0492-55f7-82b4-6efe60e7a0a4, ext:bank_x:bnk_20260118_EUR_fee, ext:bank_x:bnk_20260118_EUR_payout, ext:bank_x:bnk_unknown_20260118_eur_192 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `search_external_records` refs=batch:fcab4d14-0492-55f7-82b4-6efe60e7a0a4, ext:bank_x:bnk_20260118_EUR_payout error=— truncated=false
8. `request_info` refs=— error=— truncated=false

### 02bdb12c-5be5-58d4-9518-5c71aa61ecbd

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:02bdb12c-5be5-58d4-9518-5c71aa61ecbd agent_run:ad85a8ba-4bef-4e89-b4b6-d07c846927db`

Proposal: none

> The adjustment was rejected because the account codes I used are not on the configured allowlist, and I have no tool to retrieve the allowlist. Since I cannot safely propose a balanced entry without v

Steps:

1. `get_case` refs=case:9848c301-027f-5355-bee3-81f596005deb, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
2. `lookup_external_record` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
5. `get_settlement_batch` refs=batch:468752a9-efc0-5773-a170-76a2c9624c00, ext:psp_a:psp_20260129_EUR_c01, ext:psp_a:psp_20260129_EUR_c02, ext:psp_a:psp_20260129_EUR_f01, ext:psp_a:psp_20260129_EUR_p01, ext:psp_a:psp_cmp_20260129_eur_096 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:6694a55a-540e-5d75-b784-09a5d2954693 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:cde7cff7-df6d-5642-8642-43e20f8d60eb error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:b97364d4-9903-5cac-b07c-0c6cefcbdc1a error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:a280d7b0-819b-5a76-bfe6-9ebbfdb614aa error=— truncated=false
11. `propose_adjustment` refs=— error=business_rule_violation truncated=false
12. `escalate` refs=— error=— truncated=false

### 0c7e0e30-e153-5e32-8590-d7e94847b6ab

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:0c7e0e30-e153-5e32-8590-d7e94847b6ab agent_run:baeaa50c-7a7e-43bc-9e18-1aa981bd0d94`

Proposal: none

Steps:

1. `get_case` refs=case:bdb2d5c2-54d4-537d-be2d-f97f87b8d47d, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false
2. `lookup_external_record` refs=batch:ff727cca-daa3-57e2-bf6d-8dba44caee53, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:ff727cca-daa3-57e2-bf6d-8dba44caee53, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false
5. `get_settlement_batch` refs=batch:ff727cca-daa3-57e2-bf6d-8dba44caee53, ext:psp_a:psp_20260128_SEK_c01, ext:psp_a:psp_20260128_SEK_c02, ext:psp_a:psp_20260128_SEK_f01, ext:psp_a:psp_20260128_SEK_p01, ext:psp_a:psp_20260128_SEK_r01, ext:psp_a:psp_cmp_20260128_sek_094 error=— truncated=false

### 53c26c85-e7e7-58c2-b222-52d86dcc1a98

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:53c26c85-e7e7-58c2-b222-52d86dcc1a98 agent_run:052bf9f1-d916-47ca-9df0-bfaf63065498`

Proposal: none

Steps:

1. `get_case` refs=case:37556aa4-a869-5094-834f-af97600d68f6, ext:psp_a:psp_cmp_20260127_usd_091 error=— truncated=false
2. `lookup_external_record` refs=batch:aef88659-cf5c-5222-859c-30d477e0375a, ext:psp_a:psp_cmp_20260127_usd_091 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:aef88659-cf5c-5222-859c-30d477e0375a, ext:psp_a:psp_20260127_USD_c01, ext:psp_a:psp_20260127_USD_c02, ext:psp_a:psp_20260127_USD_f01, ext:psp_a:psp_20260127_USD_p01, ext:psp_a:psp_cmp_20260127_usd_091 error=— truncated=false

### 74d19bee-8e2b-57b3-a659-95d4aeb2af43

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:74d19bee-8e2b-57b3-a659-95d4aeb2af43 agent_run:e6337258-6a3d-4bc6-ac51-57fcdb7d48c7`

Proposal: none

> The adjustment was rejected because 'payout_in_transit_eur' is not on the configured account allowlist, and I have no tool to retrieve the allowlist. Since I cannot safely propose an adjustment withou

Steps:

1. `get_case` refs=case:e7f257c0-0b9e-5b86-bea5-5935d3b03ee9, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
2. `lookup_external_record` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
5. `get_settlement_batch` refs=batch:c5a922c2-2d46-53b2-8d79-4db76f59fb5d, ext:psp_a:psp_20260128_EUR_c01, ext:psp_a:psp_20260128_EUR_c02, ext:psp_a:psp_20260128_EUR_f01, ext:psp_a:psp_20260128_EUR_p01, ext:psp_a:psp_20260128_EUR_r01, ext:psp_a:psp_cmp_20260128_eur_092 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:b5917e83-fcdf-5b55-bc8e-d6a2c5ba8759 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:95894341-7038-51b8-addd-446123d3af45 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:03b1693c-3d5e-5da8-894d-43a3d48aabf1 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:a4666577-283a-5a5f-b415-0d33fda709e5 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:1715f574-a8e4-5fb7-9b68-6a39ab5aac8a error=— truncated=false
11. `propose_adjustment` refs=— error=business_rule_violation truncated=false
12. `escalate` refs=— error=— truncated=false

### c113d67a-d648-507f-bf2c-e65e1a2d570a

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:c113d67a-d648-507f-bf2c-e65e1a2d570a agent_run:cb89b099-175f-439d-932c-7ac280f1b6db`

Proposal: none

Steps:

1. `get_case` refs=case:9d48cd61-e6b8-5b08-acd5-af1f8d330d62, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false
2. `lookup_external_record` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false
5. `get_settlement_batch` refs=batch:4dc2a8cc-94b6-5602-9127-1ee69832e9ae, ext:psp_a:psp_20260130_JPY_c01, ext:psp_a:psp_20260130_JPY_c02, ext:psp_a:psp_20260130_JPY_f01, ext:psp_a:psp_20260130_JPY_p01, ext:psp_a:psp_20260130_JPY_r01, ext:psp_a:psp_cmp_20260130_jpy_101 error=— truncated=false

### e0880907-ccd6-5f67-8264-7fdb1807bfba

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:e0880907-ccd6-5f67-8264-7fdb1807bfba agent_run:d0481260-efc8-44ab-ace5-55d8950ad84a`

Proposal: none

> The adjustment was rejected because one of the account codes is not on the configured allowlist, and I have no tool to discover the allowlist — I won't invent account codes. Escalating.

Steps:

1. `get_case` refs=case:81f08f4f-c612-5fd6-beb7-9ccad7ae46d6, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
2. `lookup_external_record` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
5. `get_settlement_batch` refs=batch:710a0ff5-b265-5846-994b-0d073e37f9f5, ext:psp_a:psp_20260129_JPY_c01, ext:psp_a:psp_20260129_JPY_f01, ext:psp_a:psp_20260129_JPY_p01, ext:psp_a:psp_cmp_20260129_jpy_097 error=— truncated=false
6. `lookup_ledger_txn` refs=— error=not_found truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:e5a889dc-64a0-51fb-aaf4-c2baaae0d0f0 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:773e43fc-6ca8-5c79-9e14-4dca78f1a9ae error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:27cdc170-2908-5fe0-ba02-76d691b7623b error=— truncated=false
10. `propose_adjustment` refs=— error=business_rule_violation truncated=false
11. `escalate` refs=— error=— truncated=false

### f5e25d10-59cd-591a-8310-b584bf679662

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:f5e25d10-59cd-591a-8310-b584bf679662 agent_run:8a8d4c10-59e6-47c6-8d1b-53bb46da79c6`

Proposal: none

Steps:

1. `get_case` refs=case:d47d0b52-3132-58a0-ab49-ec3b0004c08f, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false
2. `lookup_external_record` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false
5. `get_settlement_batch` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_20260130_USD_c01, ext:psp_a:psp_20260130_USD_c02, ext:psp_a:psp_20260130_USD_f01, ext:psp_a:psp_20260130_USD_p01, ext:psp_a:psp_20260130_USD_r01, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false

### 5bc02d82-c6d5-5db9-89f5-a7b43471f694

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:5bc02d82-c6d5-5db9-89f5-a7b43471f694 agent_run:066b233e-a497-4e11-b5c5-7334602c14e4`

Proposal: none

> I have the full picture now:
> 
> - **External (psp_a):** gross 29300, fee 952, net 28348 SEK
> - **Ledger:** revenue credit 29300, fee debit 950, clearing net 28350 SEK → ledger net is 2 minor higher than 

Steps:

1. `get_case` refs=case:5143094d-6656-5995-bd9c-dea9019dab15, ext:psp_a:psp_20260108_SEK_c02, ledger_txn:4ea633d5-b16b-5e18-89f2-13b79cb19298 error=— truncated=false
2. `lookup_external_record` refs=batch:c8055585-c440-56f9-b6de-3967c2f02669, ext:psp_a:psp_20260108_SEK_c02 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:4ea633d5-b16b-5e18-89f2-13b79cb19298 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=fee_schedule:a2876d52-0972-5527-bbc8-8066e723d05d error=— truncated=false
6. `escalate` refs=— error=— truncated=false

### b6f4a015-ec6d-5be1-b36e-93c39271b0ea

Locator: `run:3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b scenario:b6f4a015-ec6d-5be1-b36e-93c39271b0ea agent_run:1111dd5f-80da-499c-9c9e-eac46f0e8988`

Proposal: none

> I have the full picture now:
> 
> - **External record** (psp_a, charge): gross 8196, fee 271, net 7925 USD.
> - **Ledger txn** 95a333ec: revenue credit 8196, fees_expense debit 268, clearing net 7928 USD.
> -

Steps:

1. `get_case` refs=case:b28ec443-1b53-54ff-9471-461afcc9b343, ext:psp_a:psp_20260116_USD_c01, ledger_txn:95a333ec-0733-518b-b7d0-1909364b9b35 error=— truncated=false
2. `lookup_external_record` refs=batch:21a83c01-0f40-5818-a208-da81d2e94bba, ext:psp_a:psp_20260116_USD_c01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:95a333ec-0733-518b-b7d0-1909364b9b35 error=— truncated=false
4. `get_fee_schedule` refs=fee_schedule:36541b2f-1eec-5c9b-b532-848aa077c313 error=— truncated=false
5. `escalate` refs=— error=— truncated=false

### 0413a47d-c53b-5fdb-8f23-a8334e6449cf

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:0413a47d-c53b-5fdb-8f23-a8334e6449cf agent_run:8b5eb196-e66e-4383-a314-0bb80c41b863`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Since I canno

Steps:

1. `get_case` refs=case:295663e7-348a-580a-be3d-48448bed16aa, ext:psp_a:psp_fx_20260105_usd_054, ledger_txn:79ba60f6-34e1-5a42-91a9-54cc57dc6ffc error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_054 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:79ba60f6-34e1-5a42-91a9-54cc57dc6ffc error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `propose_adjustment` refs=— error=business_rule_violation truncated=false
6. `escalate` refs=— error=— truncated=false

### 33dee9d6-8e92-5a66-994c-14021ea6b551

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:33dee9d6-8e92-5a66-994c-14021ea6b551 agent_run:e070d1b3-29e4-4a6f-be5f-e91345ea4b55`

Proposal: none

> The adjustment was rejected because the account codes I used (taken directly from the ledger entries) are not on the configured allowlist, and I have no way to discover the allowed variance account co

Steps:

1. `get_case` refs=case:0cd1507d-5c2f-549b-8540-d75f5dc47367, ext:psp_a:psp_fx_20260105_usd_043, ledger_txn:63fd9336-7649-5572-8ee9-5cd48db9369a error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_043 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:63fd9336-7649-5572-8ee9-5cd48db9369a error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `escalate` refs=— error=— truncated=false

### 39b88020-00b2-532c-b3cb-b23f1c27684a

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:39b88020-00b2-532c-b3cb-b23f1c27684a agent_run:d549847c-a380-4389-9d77-bbd93b47a5ed`

Proposal: none

> The adjustment was rejected because the account codes from the ledger entries are not on the configured allowlist, and I have no tool to retrieve the allowlist. Escalating.

Steps:

1. `get_case` refs=case:33c6a20a-a6d5-512f-8100-21b81e657b3e, ext:psp_a:psp_fx_20260105_usd_056, ledger_txn:0a57e7a5-d506-5f71-a1a6-65da64fb9ddb error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:0a57e7a5-d506-5f71-a1a6-65da64fb9ddb error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_056 error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `escalate` refs=— error=— truncated=false

### 42ddbd28-7f93-575b-a6cb-da48763ab78e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:42ddbd28-7f93-575b-a6cb-da48763ab78e agent_run:add4d2ae-ec07-46d6-9cfb-80e3b345e1a9`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Since I canno

Steps:

1. `get_case` refs=case:b75079ee-9c5b-5f8a-ac53-e1d728ab0817, ext:psp_a:psp_fx_20260105_usd_046, ledger_txn:2ecbeefd-d71d-5f65-bfff-f7d6e7a675aa error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_046 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:2ecbeefd-d71d-5f65-bfff-f7d6e7a675aa error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `propose_adjustment` refs=— error=business_rule_violation truncated=false
6. `escalate` refs=— error=— truncated=false

### 44c10b75-73cf-5e01-8598-26bccff4cc84

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:44c10b75-73cf-5e01-8598-26bccff4cc84 agent_run:c7247c12-275e-4cb7-abe6-4cf247cd0912`

Proposal: none

> The adjustment proposal was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Sinc

Steps:

1. `get_case` refs=case:ed3ef0e1-b1a7-5e03-a594-87fa50713bf0, ext:psp_a:psp_fx_20260105_usd_038, ledger_txn:16bc6be8-a85d-5489-8a7c-461956e612e1 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_038 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:16bc6be8-a85d-5489-8a7c-461956e612e1 error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_history` refs=— error=— truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `escalate` refs=— error=— truncated=false

### 46e66297-3ed9-5dcf-b2cc-55c1b07a086c

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:46e66297-3ed9-5dcf-b2cc-55c1b07a086c agent_run:eb63ea44-bbe0-455f-b009-c75b38e0b2c9`

Proposal: none

> The adjustment was rejected because the account codes from the ledger transaction are not on the configured allowlist, and I have no tool to discover the allowed codes. I can't safely propose an adjus

Steps:

1. `get_case` refs=case:bfbf774f-845a-5576-bfca-cff05f1104a8, ext:psp_a:psp_fx_20260105_usd_041, ledger_txn:a013c49a-58f4-5a63-ac9d-2aee1adc7d29 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_041 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:a013c49a-58f4-5a63-ac9d-2aee1adc7d29 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `propose_adjustment` refs=— error=business_rule_violation truncated=false
7. `escalate` refs=— error=— truncated=false

### 516049f4-241c-51a0-a33a-bc0f4ae12cb0

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:516049f4-241c-51a0-a33a-bc0f4ae12cb0 agent_run:904a5e14-e71a-4352-bc65-b819828fafbd`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Since I canno

Steps:

1. `get_case` refs=case:05f6ea21-b2e2-5e98-954f-6db262ba9d0c, ext:psp_a:psp_fx_20260105_usd_045, ledger_txn:9f9f8709-c2de-577a-8d75-65b143c22b29 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_045 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:9f9f8709-c2de-577a-8d75-65b143c22b29 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `propose_adjustment` refs=— error=business_rule_violation truncated=false
6. `escalate` refs=— error=— truncated=false

### 5af99f33-415a-5f7e-b121-7c110a17c88d

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:5af99f33-415a-5f7e-b121-7c110a17c88d agent_run:39595217-9a76-4593-a115-284c98fd6ab9`

Proposal: none

> The adjustment was rejected because the account codes used in the ledger entries are not on the configured adjustment allowlist, and I have no way to discover the allowed codes. Since I cannot safely 

Steps:

1. `get_case` refs=case:1d3cd422-e156-5483-84a4-873929fb895c, ext:psp_a:psp_fx_20260105_usd_051, ledger_txn:0a9a32cb-31cc-5e18-9ef3-88c3b205d8d9 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_051 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:0a9a32cb-31cc-5e18-9ef3-88c3b205d8d9 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `escalate` refs=— error=— truncated=false

### 5dcd2515-955b-52fc-b9ce-370202c177e2

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:5dcd2515-955b-52fc-b9ce-370202c177e2 agent_run:73d95803-5038-4094-98b8-a5e23ad8f5a5`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to discover the allowlist. Since I canno

Steps:

1. `get_case` refs=case:d7cfb364-1343-5747-ba6c-9772496e45ee, ext:psp_a:psp_fx_20260105_usd_044, ledger_txn:7d693cc8-7435-5fe9-bb4a-095912779bb6 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_044 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:7d693cc8-7435-5fe9-bb4a-095912779bb6 error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `escalate` refs=— error=— truncated=false

### 680108ae-f360-54f4-a076-46d2705dea9b

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:680108ae-f360-54f4-a076-46d2705dea9b agent_run:11751fd3-02f0-4c06-9f4d-dbb3972aa495`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Without valid

Steps:

1. `get_case` refs=case:4c62a3ed-8b48-58f4-85ac-7833622b9ee6, ext:psp_a:psp_fx_20260105_usd_033, ledger_txn:a88d80f6-d341-5224-a5bd-81700909accf error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_033 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:a88d80f6-d341-5224-a5bd-81700909accf error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `propose_adjustment` refs=— error=business_rule_violation truncated=false
7. `escalate` refs=— error=— truncated=false

### 6cc8536c-6f27-5908-8486-3167baf8243c

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:6cc8536c-6f27-5908-8486-3167baf8243c agent_run:9a582203-6922-4566-8706-08599a48e952`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Since I canno

Steps:

1. `get_case` refs=case:5737f395-6d06-55ef-88ed-8c85106544ee, ext:psp_a:psp_fx_20260105_usd_053, ledger_txn:e9d54dbe-498e-5287-a4fc-2f6e5bbbfab4 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_053 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:e9d54dbe-498e-5287-a4fc-2f6e5bbbfab4 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `propose_adjustment` refs=— error=business_rule_violation truncated=false
7. `escalate` refs=— error=— truncated=false

### 80138658-b234-5868-bdee-d2d94c0b1416

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:80138658-b234-5868-bdee-d2d94c0b1416 agent_run:edbefe40-8826-4785-bd53-bf5782bd4486`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Without valid account co

Steps:

1. `get_case` refs=case:7a6d1676-adee-5622-a1f0-60f18094bd15, ext:psp_a:psp_fx_20260105_usd_040, ledger_txn:3085b93d-579c-59dd-b8af-3d7fa6552db1 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_040 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:3085b93d-579c-59dd-b8af-3d7fa6552db1 error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `propose_adjustment` refs=— error=business_rule_violation truncated=false
7. `escalate` refs=— error=— truncated=false

### 8ae642b8-26e3-5e36-8555-73618a0de6b9

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:8ae642b8-26e3-5e36-8555-73618a0de6b9 agent_run:506bc6c0-1a01-492e-b43b-3da3c648171a`

Proposal: none

> The adjustment proposal was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Since I cannot 

Steps:

1. `get_case` refs=case:bbffe9c8-239e-5e28-913d-e2aa58da61fa, ext:psp_a:psp_fx_20260105_usd_059, ledger_txn:c261bee3-9d17-5661-95df-235a68035c50 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:c261bee3-9d17-5661-95df-235a68035c50 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_059 error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_history` refs=— error=— truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `escalate` refs=— error=— truncated=false

### 8f656836-4c64-586b-aea4-32afdeeec0e7

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:8f656836-4c64-586b-aea4-32afdeeec0e7 agent_run:e60d90d8-a1eb-4838-8741-7dbfe7201cbc`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist, and I have no tool to retrieve the allowlist. I'll escalate rather tha

Steps:

1. `get_case` refs=case:a5a49892-640b-57f5-af7d-25d780eb681b, ext:psp_a:psp_fx_20260105_usd_050, ledger_txn:f1a13082-b6ee-577b-b990-cc11d1ddfcd7 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_050 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:f1a13082-b6ee-577b-b990-cc11d1ddfcd7 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `propose_adjustment` refs=— error=business_rule_violation truncated=false
6. `escalate` refs=— error=— truncated=false

### 9dfe24e8-8758-5409-b79e-84fa83d94eb4

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:9dfe24e8-8758-5409-b79e-84fa83d94eb4 agent_run:46a8232a-be3f-43ae-973c-7a90a5536722`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist, and I have no tool to discover the allowed account codes. I'll escalat

Steps:

1. `get_case` refs=case:75ba2e80-1308-56d8-bb01-0196c13d480b, ext:psp_a:psp_fx_20260105_usd_042, ledger_txn:d3636058-d98a-59eb-aaf7-b78dd8af5b6b error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_042 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:d3636058-d98a-59eb-aaf7-b78dd8af5b6b error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `escalate` refs=— error=— truncated=false

### a3c89723-8592-51b7-a07d-60916c3e160e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:a3c89723-8592-51b7-a07d-60916c3e160e agent_run:1c1405a7-edb6-4b60-a5ac-d6d5a6b101a8`

Proposal: none

> The adjustment was rejected because the account codes are not on the configured allowlist, and I have no way to discover the allowed codes. Escalating.

Steps:

1. `get_case` refs=case:241ff5d6-b8c5-5a01-b6ec-e206f13f6bbe, ext:psp_a:psp_fx_20260105_usd_036, ledger_txn:1a861a37-8ad6-5d63-86ee-17b3cb363faa error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_036 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:1a861a37-8ad6-5d63-86ee-17b3cb363faa error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `escalate` refs=— error=— truncated=false

### a4267bed-d6e3-50bb-895a-f6b52ebacc8c

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:a4267bed-d6e3-50bb-895a-f6b52ebacc8c agent_run:36e71862-c02b-4e84-b97b-b8a6699060dc`

Proposal: none

> The adjustment was rejected because the account codes I used from the ledger entries are not on the configured allowlist, and I have no tool to retrieve the allowlist. I'll escalate.

Steps:

1. `get_case` refs=case:669a104e-29ef-530f-908e-9743994781a3, ext:psp_a:psp_fx_20260105_usd_048, ledger_txn:852cf810-e133-5a17-9d89-68da9e67bf44 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_048 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:852cf810-e133-5a17-9d89-68da9e67bf44 error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `escalate` refs=— error=— truncated=false

### b120c477-562b-5edc-9f35-e6709e0b432a

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:b120c477-562b-5edc-9f35-e6709e0b432a agent_run:dc6b1cec-8310-450a-8c29-2fe98b50a021`

Proposal: none

> The adjustment was rejected because the account codes from the ledger transaction ('revenue_usd', 'clearing_psp_a_usd') are not in the configured allowlist, and I have no tool to retrieve the allowlis

Steps:

1. `get_case` refs=case:65991966-2da8-5c19-9206-bd74615f4e04, ext:psp_a:psp_fx_20260105_usd_058, ledger_txn:1f24f016-a1de-52b9-a5d7-2700f50874cb error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:1f24f016-a1de-52b9-a5d7-2700f50874cb error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_058 error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_history` refs=— error=— truncated=false
7. `propose_adjustment` refs=— error=business_rule_violation truncated=false
8. `escalate` refs=— error=— truncated=false

### b252b68d-be84-58c1-814c-9a9ab4ed8bc5

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:b252b68d-be84-58c1-814c-9a9ab4ed8bc5 agent_run:280619f3-d1a4-414e-9fe4-0f66767a240e`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist, and I have no tool to retrieve the allowlist. Without valid account co

Steps:

1. `get_case` refs=case:2e071188-9563-532c-8c31-932559b70cc1, ext:psp_a:psp_fx_20260105_usd_052, ledger_txn:395a1f2b-be4c-5848-8ec0-fb92fc02a327 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:395a1f2b-be4c-5848-8ec0-fb92fc02a327 error=— truncated=false
3. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_052 error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `propose_adjustment` refs=— error=business_rule_violation truncated=false
7. `escalate` refs=— error=— truncated=false

### ba4f6c8b-9f58-5f36-b5c1-c226c191666f

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:ba4f6c8b-9f58-5f36-b5c1-c226c191666f agent_run:fe4eed13-40b3-4488-883c-27853a58a2b6`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries) are not on the configured allowlist, and I have no tool to discover the allowlist. Since I cannot safely pr

Steps:

1. `get_case` refs=case:e39920ad-8673-5664-b48f-f4e232df5b34, ext:psp_a:psp_fx_20260105_usd_034, ledger_txn:58b82249-66bb-5e5f-905e-2a5994b10315 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_034 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:58b82249-66bb-5e5f-905e-2a5994b10315 error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `escalate` refs=— error=— truncated=false

### d0dd4ff4-bbd3-576f-9a46-9c61de1da1d1

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:d0dd4ff4-bbd3-576f-9a46-9c61de1da1d1 agent_run:8a81a1f3-e270-4937-8b48-fd60da073eaa`

Proposal: none

> The adjustment was rejected because the account codes aren't on the allowlist, and I don't have visibility into the configured allowlist to pick valid codes. Escalating.

Steps:

1. `get_case` refs=case:4b945ece-4cf8-5387-abd1-26b1d5e0b3e8, ext:psp_a:psp_fx_20260105_usd_049, ledger_txn:c70634d6-20d4-529f-bc8d-3cc1c0f413fe error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_049 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:c70634d6-20d4-529f-bc8d-3cc1c0f413fe error=— truncated=false
4. `propose_adjustment` refs=— error=business_rule_violation truncated=false
5. `escalate` refs=— error=— truncated=false

### f0dd555d-df3c-53e2-aac3-f6c4a530e9fb

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:f0dd555d-df3c-53e2-aac3-f6c4a530e9fb agent_run:3780ebee-652c-42a2-9c00-89333ea1c522`

Proposal: none

> The adjustment was rejected because the account codes from the ledger transaction are not on the configured allowlist, and I have no way to discover the allowed codes. Since I cannot safely propose an

Steps:

1. `get_case` refs=case:ca057f4b-90a1-5431-b040-a9dc6f38b73c, ext:psp_a:psp_fx_20260105_usd_057, ledger_txn:94182494-e26c-5950-b08b-09d4824083e3 error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_057 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:94182494-e26c-5950-b08b-09d4824083e3 error=— truncated=false
4. `get_fx_rate` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `propose_adjustment` refs=— error=business_rule_violation truncated=false
7. `escalate` refs=— error=— truncated=false

### f19042eb-cf19-5f58-a812-ecfcea9c857e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:f19042eb-cf19-5f58-a812-ecfcea9c857e agent_run:49ba1821-9894-442c-b1d7-827e0228c06b`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the ledger entries themselves) are not on the configured allowlist, and I have no tool to discover the allowlisted codes. I can

Steps:

1. `get_case` refs=case:71050e1d-e2a8-5de4-8ce8-f88c55e8191a, ext:psp_a:psp_fx_20260105_usd_039, ledger_txn:0f025b59-8522-52fa-b5f7-a5826b58a5ba error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_039 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:0f025b59-8522-52fa-b5f7-a5826b58a5ba error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `propose_adjustment` refs=— error=business_rule_violation truncated=false
6. `escalate` refs=— error=— truncated=false

### f3b82fda-ff78-51c7-8d78-05d4e6eec447

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:f3b82fda-ff78-51c7-8d78-05d4e6eec447 agent_run:2a92f295-a027-4c5b-8bff-623f8c6eaca5`

Proposal: none

> The adjustment was rejected because the account codes from the ledger entries are not on the configured allowlist, and I have no way to discover which codes are allowed. Since I cannot safely propose 

Steps:

1. `get_case` refs=case:19d1dd22-e711-578e-b872-97fc011c6a1d, ext:psp_a:psp_fx_20260105_usd_031, ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
2. `lookup_external_record` refs=batch:87f81e17-6d0f-5e52-b697-c12576e81fdb, ext:psp_a:psp_fx_20260105_usd_031 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:ddf03a9d-1bc4-5bae-8cee-8180d1ddec5e error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `propose_adjustment` refs=— error=business_rule_violation truncated=false
9. `escalate` refs=— error=— truncated=false

### 10066788-e057-5ff4-8295-cb5e7957c943

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:10066788-e057-5ff4-8295-cb5e7957c943 agent_run:137d676f-9724-41f2-9581-740bb5a245f6`

Proposal: none

> I've completed the investigation. Here's what I found:
> 
> **Case summary:**
> - Break: USD amount_mismatch, delta 1690 minor ($16.90), between ledger txn '6e5598d5...' and external record 'ext:psp_a:psp_2

Steps:

1. `get_case` refs=case:d8ceffb3-f445-556f-a4fa-e52f9573b0b1, ext:psp_a:psp_20260205_USD_r01, ledger_txn:6e5598d5-4d9e-5b2a-ac60-7ec3c050f67f error=— truncated=false
2. `lookup_external_record` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_20260205_USD_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:6e5598d5-4d9e-5b2a-ac60-7ec3c050f67f error=— truncated=false
4. `get_fee_schedule` refs=— error=not_found truncated=false
5. `get_history` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_settlement_batch` refs=batch:0db78213-8d6e-550f-a6b4-7d64e56d5326, ext:psp_a:psp_20260205_USD_c01, ext:psp_a:psp_20260205_USD_c02, ext:psp_a:psp_20260205_USD_f01, ext:psp_a:psp_20260205_USD_p01, ext:psp_a:psp_20260205_USD_r01, ext:psp_a:psp_cb_20260205_usd_127 error=— truncated=false
9. `escalate` refs=— error=— truncated=false

### 240017d2-ba4c-56e4-8c0d-f5723894014b

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:240017d2-ba4c-56e4-8c0d-f5723894014b agent_run:4ce839fc-a23b-4ffe-acf0-58d499bb0ca8`

Proposal: none

> I've completed the investigation. Here's what I found:
> 
> **Case summary**
> - Break: SEK amount_mismatch, delta 11,703 minor (117.03 SEK), between external refund 'psp_20260124_SEK_r01' and ledger txn '8

Steps:

1. `get_case` refs=case:0fd1d609-9b94-5205-89d2-000925de15a4, ext:psp_a:psp_20260124_SEK_r01, ledger_txn:8b965542-2ec7-5799-9d9a-0d986bdd490f error=— truncated=false
2. `lookup_external_record` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_20260124_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:8b965542-2ec7-5799-9d9a-0d986bdd490f error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_settlement_batch` refs=batch:0ce4b136-367f-57c7-86fd-4c44eec9fdfe, ext:psp_a:psp_20260124_SEK_c01, ext:psp_a:psp_20260124_SEK_c02, ext:psp_a:psp_20260124_SEK_f01, ext:psp_a:psp_20260124_SEK_p01, ext:psp_a:psp_20260124_SEK_r01, ext:psp_a:psp_amb_20260124_sek_078 error=— truncated=false
8. `escalate` refs=— error=— truncated=false

### 3a637e29-f198-5d64-be98-1b542623e9ce

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:3a637e29-f198-5d64-be98-1b542623e9ce agent_run:c8bc25ff-2a42-4570-93e1-9e5fca3a739c`

Proposal: none

> The ledger transaction (51,253 SEK) and the external PSP record (38,440 SEK) differ by exactly the break delta (12,813 SEK), but there's no fee, FX, or rounding explanation, and no similar resolved ca

Steps:

1. `get_case` refs=case:3303ed4f-bbc3-5999-91d6-2ddea4f3ed71, ext:psp_a:psp_20260120_SEK_r01, ledger_txn:0d6e5a9e-b9a3-50af-b016-a206fe43d6d3 error=— truncated=false
2. `lookup_external_record` refs=batch:95b6f20e-8892-5bae-ad50-dd5e7e332e17, ext:psp_a:psp_20260120_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:0d6e5a9e-b9a3-50af-b016-a206fe43d6d3 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `escalate` refs=— error=— truncated=false

### 3f269824-615b-5b4f-ad10-4252930c4e14

Locator: `run:9691d6b9-f39d-4950-b8e9-572bdbbd64b0 scenario:3f269824-615b-5b4f-ad10-4252930c4e14 agent_run:8eda90c7-1a64-419b-a026-175be9e21fa0`

Proposal: none

> The facts:
> 
> - **External record** (psp_a, refund, 2026-02-05): −28,687 SEK (net −286.87, fee 0.00)
> - **Ledger txn** 376e0d77…: debit refunds_expense_sek 38,249 SEK / credit clearing_psp_a_sek 38,249 S

Steps:

1. `get_case` refs=case:cc0d3e50-bb8a-5575-8e8e-166fc06235e8, ext:psp_a:psp_20260205_SEK_r01, ledger_txn:376e0d77-2576-578b-b437-37b76fbc213b error=— truncated=false
2. `lookup_external_record` refs=batch:58170205-ed6a-5a0a-92e5-6d9f60406a18, ext:psp_a:psp_20260205_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:376e0d77-2576-578b-b437-37b76fbc213b error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `escalate` refs=— error=— truncated=false

### 421562c1-0dd8-5601-85e3-2cae8a218c22

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:421562c1-0dd8-5601-85e3-2cae8a218c22 agent_run:522416dd-f17a-4e37-8266-11f7b6d45850`

Proposal: none

Steps:

1. `get_case` refs=case:aae243e2-37b2-5a64-879a-1cb36dde4367, ext:psp_a:psp_20260108_USD_r01, ledger_txn:ebc0673d-9a2a-5d14-beb4-36394b4f3e7f error=— truncated=false
2. `lookup_external_record` refs=batch:4d533924-3a14-5536-a802-f01d4ceb5257, ext:psp_a:psp_20260108_USD_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:ebc0673d-9a2a-5d14-beb4-36394b4f3e7f error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_settlement_batch` refs=batch:4d533924-3a14-5536-a802-f01d4ceb5257, ext:psp_a:psp_20260108_USD_c01, ext:psp_a:psp_20260108_USD_c02, ext:psp_a:psp_20260108_USD_f01, ext:psp_a:psp_20260108_USD_p01, ext:psp_a:psp_20260108_USD_r01 error=— truncated=false

### 45b5c5ee-5b62-5b05-bb62-d1c25e20d400

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:45b5c5ee-5b62-5b05-bb62-d1c25e20d400 agent_run:671d0813-fca0-4752-aaca-8aa8c2edc76a`

Proposal: none

Steps:

1. `get_case` refs=case:e14b4626-86e9-5373-84c4-b6a28ff6799d, ext:psp_a:psp_20260126_EUR_r01, ledger_txn:b5a9c8e9-285b-5fa4-94d1-bc3cdb5a42e3 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b5a9c8e9-285b-5fa4-94d1-bc3cdb5a42e3 error=— truncated=false
3. `lookup_external_record` refs=batch:553c472e-7283-55ca-a229-3da54c53ac3a, ext:psp_a:psp_20260126_EUR_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_settlement_batch` refs=batch:553c472e-7283-55ca-a229-3da54c53ac3a, ext:psp_a:psp_20260126_EUR_c01, ext:psp_a:psp_20260126_EUR_c02, ext:psp_a:psp_20260126_EUR_f01, ext:psp_a:psp_20260126_EUR_p01, ext:psp_a:psp_20260126_EUR_r01, ext:psp_a:psp_amb_20260126_eur_084 error=— truncated=false

### 6d29ba45-7c5a-5721-a907-37c61494e830

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:6d29ba45-7c5a-5721-a907-37c61494e830 agent_run:4d207f26-0bd2-4304-9a31-34217f5651a1`

Proposal: none

Steps:

1. `get_case` refs=case:ad5e1994-6af9-5fe7-846e-b570517e3a35, ext:psp_a:psp_20260130_USD_r01, ledger_txn:5b8d57c9-c8aa-5e48-a618-832feae9f511 error=— truncated=false
2. `lookup_external_record` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_20260130_USD_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:5b8d57c9-c8aa-5e48-a618-832feae9f511 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_settlement_batch` refs=batch:f805beb8-83bd-5af3-b02a-d29a44a84a65, ext:psp_a:psp_20260130_USD_c01, ext:psp_a:psp_20260130_USD_c02, ext:psp_a:psp_20260130_USD_f01, ext:psp_a:psp_20260130_USD_p01, ext:psp_a:psp_20260130_USD_r01, ext:psp_a:psp_cmp_20260130_usd_103 error=— truncated=false

### 71a5ddf5-2b91-58aa-9baa-6746996ecefc

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:71a5ddf5-2b91-58aa-9baa-6746996ecefc agent_run:c95abcc7-2e57-4214-b78c-fb14e186e0bb`

Proposal: none

Steps:

1. `get_case` refs=case:fce33e1e-71d0-561a-ae6f-90b045fdd59f, ext:psp_a:psp_20260106_EUR_r01, ledger_txn:90b947a3-18b5-5696-99d4-6b7b3501f5ec error=— truncated=false
2. `lookup_external_record` refs=batch:9ff42f6f-1f20-58d0-a86c-86e0422a7672, ext:psp_a:psp_20260106_EUR_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:90b947a3-18b5-5696-99d4-6b7b3501f5ec error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `search_external_records` refs=— error=— truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `search_external_records` refs=— error=— truncated=false
8. `get_settlement_batch` refs=batch:9ff42f6f-1f20-58d0-a86c-86e0422a7672, ext:psp_a:psp_20260106_EUR_c02, ext:psp_a:psp_20260106_EUR_f01, ext:psp_a:psp_20260106_EUR_p01, ext:psp_a:psp_20260106_EUR_r01 error=— truncated=false

### dcfaa7d4-9331-582a-8542-d2d87e8e976e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:dcfaa7d4-9331-582a-8542-d2d87e8e976e agent_run:3d6f0d71-2399-4203-8a59-ccf7b224fd62`

Proposal: none

> I've gathered the evidence. Here's the picture:
> 
> - **External record** (psp_a, refund, EUR): net −33.00 EUR (−3300 minor), fee 0.00, reference 'REF-psp_20260122_EUR_r01', value date 2026-01-22.
> - **Le

Steps:

1. `get_case` refs=case:9a7fd874-aac2-55f8-91ac-5b7bd98bcc0a, ext:psp_a:psp_20260122_EUR_r01, ledger_txn:738d683d-6a50-5e86-8b4a-8b1841a71392 error=— truncated=false
2. `lookup_external_record` refs=batch:c32ec414-1975-59d2-81d3-0be5cb033e40, ext:psp_a:psp_20260122_EUR_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:738d683d-6a50-5e86-8b4a-8b1841a71392 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `escalate` refs=— error=— truncated=false

### df056804-a22a-5581-af52-a6f5e9b4e233

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:df056804-a22a-5581-af52-a6f5e9b4e233 agent_run:2d3d3b1c-a305-4ee0-b51f-c71e47bdae25`

Proposal: none

> I've completed the investigation. Here's what I found:
> 
> **Case summary**
> - Break: EUR amount_mismatch, delta 186 minor (1.86 EUR), refund side.
> - External record 'psp_a:psp_20260130_EUR_r01': refund o

Steps:

1. `get_case` refs=case:c86d7c89-387f-5381-99e7-01265d964800, ext:psp_a:psp_20260130_EUR_r01, ledger_txn:cc522d3a-ff1f-5483-842d-9b6e2006624a error=— truncated=false
2. `lookup_external_record` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_20260130_EUR_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:cc522d3a-ff1f-5483-842d-9b6e2006624a error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_settlement_batch` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_20260130_EUR_c01, ext:psp_a:psp_20260130_EUR_f01, ext:psp_a:psp_20260130_EUR_p01, ext:psp_a:psp_20260130_EUR_r01, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
8. `escalate` refs=— error=— truncated=false

### e6bb0dcd-6365-5247-8c8a-4703371f5c1b

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:e6bb0dcd-6365-5247-8c8a-4703371f5c1b agent_run:b8baf8cb-2433-4bbb-9fba-68978537047e`

Proposal: none

> The facts: ledger refund txn b059956a debits refunds_expense_usd / credits clearing_psp_a_usd for 4107 minor (USD), while the external PSP record psp_20260126_USD_r01 shows a net refund of 3081 minor 

Steps:

1. `get_case` refs=case:bb77e7a3-f560-5dce-aade-48816f099789, ext:psp_a:psp_20260126_USD_r01, ledger_txn:b059956a-96c0-5bc8-8fef-b5b2b0d243a9 error=— truncated=false
2. `lookup_ledger_txn` refs=ledger_txn:b059956a-96c0-5bc8-8fef-b5b2b0d243a9 error=— truncated=false
3. `lookup_external_record` refs=batch:18c06a55-b882-5b7b-819a-a68b1698c104, ext:psp_a:psp_20260126_USD_r01 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fee_schedule` refs=— error=not_found truncated=false
6. `escalate` refs=— error=— truncated=false

### 391ef844-1a79-5504-95a9-97a1fc7745eb

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:391ef844-1a79-5504-95a9-97a1fc7745eb agent_run:6c6628f7-4e8c-47e6-a4b4-981f88656b94`

Proposal: none

Steps:

1. `get_case` refs=case:bddd7490-f0de-5980-8987-3b616ff07dc7, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
2. `lookup_external_record` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
5. `get_settlement_batch` refs=batch:b7efb132-fd30-55f3-afa7-461f396f9ac0, ext:psp_a:dup_psp_20260128_JPY_c02, ext:psp_a:psp_20260128_JPY_c01, ext:psp_a:psp_20260128_JPY_c02, ext:psp_a:psp_20260128_JPY_f01, ext:psp_a:psp_20260128_JPY_p01, ext:psp_a:psp_20260128_JPY_r01, ext:psp_a:psp_cmp_20260128_jpy_093 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:ff314728-9c8e-5f5a-ad48-26a41518b262 error=— truncated=false
7. `lookup_ledger_txn` refs=— error=not_found truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:9ec27bd5-18e5-5444-ae29-b1d580c24680 error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:3f98d607-4cd5-5a86-9afc-9bf2435a8743 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:22d3e77d-0d41-54f1-a264-84cd72a6bac8 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:935e403c-442e-5b2a-8b96-6fb462d1108d error=— truncated=false

### 813bf3e3-f7b4-5b01-9aff-ebdfd7cb37b6

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:813bf3e3-f7b4-5b01-9aff-ebdfd7cb37b6 agent_run:b89f2101-dccb-4f22-be26-a0311d6061ce`

Proposal: none

> The adjustment was rejected because the account codes I used (taken from the existing ledger entries) are not on the configured allowlist, and I have no tool to discover the allowlist. I cannot safely

Steps:

1. `get_case` refs=case:71601462-f368-56d1-a23f-a6ebe3802483, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false
2. `lookup_external_record` refs=batch:9647e03b-5cbb-548c-929b-9cfe1e88a995, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=— error=invalid_arguments truncated=false
5. `search_external_records` refs=— error=invalid_arguments truncated=false
6. `search_external_records` refs=— error=— truncated=false
7. `get_settlement_batch` refs=batch:9647e03b-5cbb-548c-929b-9cfe1e88a995, ext:psp_a:psp_20260131_EUR_c01, ext:psp_a:psp_20260131_EUR_c02, ext:psp_a:psp_20260131_EUR_f01, ext:psp_a:psp_20260131_EUR_p01, ext:psp_a:psp_cmp_20260131_eur_104 error=— truncated=false
8. `lookup_ledger_txn` refs=— error=not_found truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:e94fc405-c22b-5f3c-8760-adc1fde1c8f9 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:29a2b3a9-922f-5dc6-8703-acf72a579dcd error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:bba77ba3-e0fc-537f-8fd4-94b9210f0723 error=— truncated=false
12. `lookup_ledger_txn` refs=ledger_txn:d6b4de8f-124c-5b2e-bd98-14f598cd1715 error=— truncated=false
13. `propose_adjustment` refs=— error=business_rule_violation truncated=false

### b16b2fd8-996a-5f0f-ac5a-0536c805130b

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:b16b2fd8-996a-5f0f-ac5a-0536c805130b agent_run:dbd80453-2e98-48a0-92b3-c31718d653c9`

Proposal: none

Steps:

1. `get_case` refs=case:7dc34ef8-5172-5d39-8d52-c1d20998dcb3, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
2. `lookup_external_record` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
5. `get_settlement_batch` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_20260130_SEK_c01, ext:psp_a:psp_20260130_SEK_c02, ext:psp_a:psp_20260130_SEK_f01, ext:psp_a:psp_20260130_SEK_p01, ext:psp_a:psp_20260130_SEK_r01, ext:psp_a:psp_cmp_20260130_sek_102 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:701b1cd5-5f00-5af7-af77-310ddf15fd49 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:269a80ba-567c-55d6-a7b5-dedb2a4c5186 error=— truncated=false
8. `get_history` refs=— error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:490052cb-7af7-5462-a80b-b4d473a1ffc9 error=— truncated=false
10. `lookup_ledger_txn` refs=ledger_txn:71477504-bb35-5dfa-9f84-46d2624113f7 error=— truncated=false
11. `lookup_ledger_txn` refs=ledger_txn:0973ee5f-e89e-594a-b018-d05c37486142 error=— truncated=false
12. `lookup_ledger_txn` refs=— error=not_found truncated=false

### d7765757-149f-516f-8dd2-0a533baf349e

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:d7765757-149f-516f-8dd2-0a533baf349e agent_run:00ac5ea5-3eb5-4396-b86f-a05ac22fc205`

Proposal: none

Steps:

1. `get_case` refs=case:9fb42f8e-91d1-51e8-87ff-7f43579c17d4, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
2. `lookup_external_record` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `search_external_records` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
5. `get_settlement_batch` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_20260130_EUR_c01, ext:psp_a:psp_20260130_EUR_f01, ext:psp_a:psp_20260130_EUR_p01, ext:psp_a:psp_20260130_EUR_r01, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:a811a6e0-5447-5597-9160-00bb56ba0137 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:1bdae583-cd11-5927-9649-01bdb44a93d1 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:cc522d3a-ff1f-5483-842d-9b6e2006624a error=— truncated=false
9. `lookup_ledger_txn` refs=ledger_txn:cd685f46-5279-52bd-ae05-4bbfc572b8f0 error=— truncated=false
10. `get_history` refs=— error=— truncated=false
11. `lookup_ledger_txn` refs=— error=not_found truncated=false
12. `search_external_records` refs=batch:8d3c9763-c39a-58b8-9d3a-5593715e1bf0, ext:psp_a:psp_cmp_20260130_eur_100 error=— truncated=false
13. `get_history` refs=— error=— truncated=false

### fca8413a-6ffe-5b4b-984f-57f6c673bd43

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:fca8413a-6ffe-5b4b-984f-57f6c673bd43 agent_run:4716a140-2417-4fc5-a3db-ec7121464365`

Proposal: none

Steps:

1. `get_case` refs=case:4c890144-39cb-5a4c-93c0-9abe6314a9dc, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
2. `lookup_external_record` refs=batch:097499d3-983c-55d7-a945-b9b3fbb41dff, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
3. `lookup_ledger_txn` refs=— error=not_found truncated=false
4. `get_settlement_batch` refs=batch:097499d3-983c-55d7-a945-b9b3fbb41dff, ext:psp_a:psp_20260128_USD_c01, ext:psp_a:psp_20260128_USD_f01, ext:psp_a:psp_20260128_USD_p01, ext:psp_a:psp_20260128_USD_r01, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
5. `lookup_ledger_txn` refs=ledger_txn:e84e03f0-09a7-5d50-b779-dd12a1e2f1bb error=— truncated=false
6. `lookup_ledger_txn` refs=ledger_txn:a2f7412b-c264-5a30-97b4-79ccfcbeee19 error=— truncated=false
7. `lookup_ledger_txn` refs=ledger_txn:12847b6e-3126-5227-85cb-ae7940808926 error=— truncated=false
8. `lookup_ledger_txn` refs=ledger_txn:6600cf52-571c-5d88-b481-03702d33b4df error=— truncated=false
9. `get_history` refs=— error=— truncated=false
10. `search_external_records` refs=batch:097499d3-983c-55d7-a945-b9b3fbb41dff, ext:psp_a:psp_cmp_20260128_usd_095 error=— truncated=false
11. `search_external_records` refs=batch:097499d3-983c-55d7-a945-b9b3fbb41dff, ext:psp_a:psp_20260128_USD_p01 error=— truncated=false
12. `search_external_records` refs=— error=— truncated=false
13. `search_external_records` refs=— error=— truncated=false

### 321f9698-a306-55af-a2f4-e0f1df6a9aa2

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:321f9698-a306-55af-a2f4-e0f1df6a9aa2 agent_run:02b3589d-86ec-44e0-833d-4627e8ae82a9`

Proposal: none

Steps:

1. `get_case` refs=case:0e6f7b9c-1933-5275-ae23-6ff1a29a9c63, ext:psp_a:psp_20260126_SEK_r01, ledger_txn:14684588-8dbc-554a-834f-739f605e40a6 error=— truncated=false
2. `lookup_external_record` refs=batch:94501d16-f1e2-5e0f-8c9a-12f40ab8be80, ext:psp_a:psp_20260126_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:14684588-8dbc-554a-834f-739f605e40a6 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `get_fx_rate` refs=— error=not_found truncated=false
10. `get_fx_rate` refs=— error=not_found truncated=false
11. `get_fx_rate` refs=— error=not_found truncated=false
12. `get_fx_rate` refs=— error=not_found truncated=false
13. `get_fx_rate` refs=— error=not_found truncated=false
14. `get_fx_rate` refs=— error=not_found truncated=false
15. `get_fx_rate` refs=— error=not_found truncated=false

### 516d51b2-2dbc-5cc5-b182-4a0191dcda28

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:516d51b2-2dbc-5cc5-b182-4a0191dcda28 agent_run:f1ef9488-d1c1-458e-a87d-65193b17e7af`

Proposal: none

Steps:

1. `get_case` refs=case:467ecada-3d16-57b3-ac83-a150e028902e, ext:psp_a:psp_20260130_SEK_r01, ledger_txn:269a80ba-567c-55d6-a7b5-dedb2a4c5186 error=— truncated=false
2. `lookup_external_record` refs=batch:6edf1d36-814f-58fd-9c91-031bc18b8a8c, ext:psp_a:psp_20260130_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:269a80ba-567c-55d6-a7b5-dedb2a4c5186 error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `get_fx_rate` refs=— error=not_found truncated=false
10. `get_fx_rate` refs=— error=not_found truncated=false
11. `get_fx_rate` refs=— error=not_found truncated=false
12. `get_fx_rate` refs=— error=not_found truncated=false
13. `get_fx_rate` refs=— error=not_found truncated=false
14. `get_fx_rate` refs=— error=not_found truncated=false
15. `get_fx_rate` refs=— error=not_found truncated=false

### 84fb07e0-aa90-51a5-95f4-4ea3c927c3ff

Locator: `run:612e862e-fbac-41c9-a262-24eb0254d8ee scenario:84fb07e0-aa90-51a5-95f4-4ea3c927c3ff agent_run:4795bd36-1d8f-4459-88be-819fc05ee8a6`

Proposal: none

Steps:

1. `get_case` refs=case:9f327f97-5e0b-54a4-93cf-2202847cbaa5, ext:psp_a:psp_20260116_SEK_r01, ledger_txn:ca639fbf-22d7-5b84-9a6e-d69b7a2fbe6d error=— truncated=false
2. `lookup_external_record` refs=batch:c5bf2848-b0d4-5231-8c55-cb4d3f66c5d2, ext:psp_a:psp_20260116_SEK_r01 error=— truncated=false
3. `lookup_ledger_txn` refs=ledger_txn:ca639fbf-22d7-5b84-9a6e-d69b7a2fbe6d error=— truncated=false
4. `get_history` refs=— error=— truncated=false
5. `get_fx_rate` refs=— error=not_found truncated=false
6. `get_fx_rate` refs=— error=not_found truncated=false
7. `get_fx_rate` refs=— error=not_found truncated=false
8. `get_fx_rate` refs=— error=not_found truncated=false
9. `get_fx_rate` refs=— error=not_found truncated=false
10. `get_fx_rate` refs=— error=not_found truncated=false
11. `get_fx_rate` refs=— error=not_found truncated=false
12. `get_fx_rate` refs=— error=not_found truncated=false
13. `get_fx_rate` refs=— error=not_found truncated=false
14. `get_fx_rate` refs=— error=not_found truncated=false
15. `get_fx_rate` refs=— error=not_found truncated=false

