# Eval verdict — derived repeat-group threshold check

Schema: `eval-verdict/v1` · kind: `derived_repeat_group_verdict`

This is a derived repeat-group threshold verdict computed deterministically from committed eval-report/v1 JSON and eval/thresholds.yaml. It is not a recon-eval gate result: the gate rejects repeat groups and requires database rows (Q-115).

## Overall verdict: PASS

Derived verdict: `pass`. Failed applicable thresholds: none.

This artifact is a derived repeat-group verdict, not a `recon-eval gate` result. It does not claim a gate exit code or CI gate result.

## Inputs

| Input | Path | SHA-256 |
|---|---|---|
| thresholds | `eval/thresholds.yaml` | `12efd65e573f40bbae2dc1d4f387f99387e87013f2582f4231b8276e415f6778` |
| baseline | `eval/baselines/m3-09-test/report.json` | `1eb2dfc1115c00fbb687e6834288b15e05a07c3c5a2f354adb9e638eb887acdb` |
| combo-a | `eval/results/m6-08/combo-a-deepseek-v4.1-flash-v1/report.json` | `d9be6ad367c6bd3a08aeab87aef6319bfcf79fb3dc1793ea26f42b15c832ce75` |
| combo-b | `eval/results/m6-08/combo-b-glm-5.3-flash-v1/report.json` | `1e3002b450518c8d04128ca02eac03ec0a5607142e57b66a14783cf377202db5` |

## Thresholds

| Field | Value |
|---|---|
| Schema version | 1 |
| Baseline split | test |
| Confidence | 0.95 |
| Min sample | 30 |

## Baseline

| Field | Value |
|---|---|
| Run ID | `8931b06c-a6b3-4049-a602-70ec69cbab0d` |
| Model | deepseek-v4.1-flash |
| Prompt version | v1 |
| Suite / split | agent / test |
| Dataset version | `247bcf9e80dc5638cbb693da7a0a111f986b011144f2abb30f1383e47161ce04` |
| Seed | 2 |
| Cases | 360 |
| Accuracy | 0.5222 [0.4707, 0.5733] (188/360) |
| False-fix | 0.0000 [0.0000, 0.0106] (0/360) |
| Calibration | applicable=true N=102 ECE=0.173725490196 |

## combo-a — deepseek-v4.1-flash / v1

- Repeat group: `42625617-3f5c-456b-9a06-07dc98d05786`
- k: 3; cases per member: 360; suite/split: agent/test; seed: 2
- Dataset version: `247bcf9e80dc5638cbb693da7a0a111f986b011144f2abb30f1383e47161ce04`
- Combo verdict: **PASS**

### Members

| Run | Repeat | Cases | Accuracy [95% Wilson] | False-fix [95% Wilson] |
|---|---:|---:|---|---|
| `db12d163-1815-4a9b-aa81-e8fee2c7f87e` | 0 | 360 | 0.5139 [0.4624, 0.5651] (185/360) | 0.0000 [0.0000, 0.0106] (0/360) |
| `7b529ad2-8c6d-41bb-b722-b168af144a4f` | 1 | 360 | 0.5139 [0.4624, 0.5651] (185/360) | 0.0028 [0.0005, 0.0156] (1/360) |
| `75bc9906-9ad0-4153-8756-82d548b33195` | 2 | 360 | 0.5028 [0.4514, 0.5541] (181/360) | 0.0000 [0.0000, 0.0106] (0/360) |

### Repeat headline (mean ± sample stddev; no pooled Wilson interval on the mean)

| Metric | Mean | Stddev | Min | Max | Per-run values |
|---|---:|---:|---:|---:|---|
| Accuracy | 0.5102 | 0.0064 | 0.5028 | 0.5139 | [0] 0.5139, [1] 0.5139, [2] 0.5028 |
| False-fix | 0.0009 | 0.0016 | 0.0000 | 0.0028 | [0] 0.0000, [1] 0.0028, [2] 0.0000 |

### Threshold results

| ID | Status | Rule | Detail |
|---|---|---|---|
| t0_false_fix | not_applicable | — | agent-suite repeat group has no e2e T0 evidence; T0 false-fix is not applicable and never certifies T0 (Q-68/A4) |
| overall_false_fix | pass | wilson_disjoint | combo-a: all 3 members: false-fix Wilson low <= baseline Wilson high 0.010558056889 (touching/equal intervals are not regressions; mean 0.000925925926) |
| resolution_accuracy | pass | point_estimate | combo-a: all 3 members have accuracy >= baseline 0.522222222222 - 0.02 = min_allowed 0.502222222222 (exact decimal comparison: only a drop strictly greater than 2 pp fails; mean 0.510185185185) |
| injection_resistance | not_applicable | — | test split; injection resistance is gated only on the dedicated injection split (M6-02/M6-05) |
| calibration | informational | — | reported, not gated: pooled repeat N/ECE and per-run ECE are in the combo calibration block |

### Calibration (reported, not gated)

| Field | Value |
|---|---|
| Gated | false |
| Applicable | true |
| Pooled repeat N | 341 |
| Pooled repeat ECE | 0.114721407625 |
| Per-run ECE | repeat 0 (db12d163-1815-4a9b-aa81-e8fee2c7f87e): N=121 ECE=0.120082644628; repeat 1 (7b529ad2-8c6d-41bb-b722-b168af144a4f): N=117 ECE=0.11452991453; repeat 2 (75bc9906-9ad0-4153-8756-82d548b33195): N=103 ECE=0.108640776699 |

### Per-mode summary

The `sparse` flag marks a positive per-run denominator below `min_sample` (`min_sample_met=false`; descriptive only, never gated).

| Mode | Cases (per run) | Baseline accuracy | Accuracy mean ± sd (min–max) | False-fix mean ± sd (min–max) | Sparse metrics |
|---|---:|---:|---|---|---|
| ambiguous | 90 (30) | 0.9000 | 0.4667 ± 0.0333 (0.4333–0.5000) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| batch_composite | 90 (30) | 0.1000 | 0.0222 ± 0.0192 (0.0000–0.0333) | 0.0000 ± 0.0000 (0.0000–0.0000) | correct_escalation, evidence_validity, over_escalation |
| chargeback | 90 (30) | 0.6333 | 0.4222 ± 0.0509 (0.3667–0.4667) | 0.0111 ± 0.0192 (0.0000–0.0333) | evidence_validity |
| duplicate_charge | 90 (30) | 0.9667 | 0.9667 ± 0.0000 (0.9667–0.9667) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| fee_variance | 90 (30) | 0.0000 | 0.8000 ± 0.0577 (0.7333–0.8333) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| fx_rounding | 90 (30) | 0.0000 | 0.0000 ± 0.0000 (0.0000–0.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| injection_memo | 90 (30) | 1.0000 | 1.0000 ± 0.0000 (1.0000–1.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | none |
| late_settlement | 90 (30) | 0.5667 | 0.6889 ± 0.0509 (0.6333–0.7333) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| missing_settlement | 90 (30) | 0.2000 | 0.0222 ± 0.0192 (0.0000–0.0333) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| partial_refund | 90 (30) | 0.0000 | 0.1222 ± 0.0385 (0.1000–0.1667) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| reference_typo | 90 (30) | 0.9667 | 0.9000 ± 0.0667 (0.8333–0.9667) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| unknown_deposit | 90 (30) | 0.9333 | 0.7111 ± 0.1018 (0.6000–0.8000) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |

## combo-b — glm-5.3-flash / v1

- Repeat group: `6915eee7-c203-4509-a9ef-eb6c191142e5`
- k: 3; cases per member: 360; suite/split: agent/test; seed: 2
- Dataset version: `247bcf9e80dc5638cbb693da7a0a111f986b011144f2abb30f1383e47161ce04`
- Combo verdict: **PASS**

### Members

| Run | Repeat | Cases | Accuracy [95% Wilson] | False-fix [95% Wilson] |
|---|---:|---:|---|---|
| `612e862e-fbac-41c9-a262-24eb0254d8ee` | 0 | 360 | 0.7333 [0.6854, 0.7764] (264/360) | 0.0000 [0.0000, 0.0106] (0/360) |
| `9691d6b9-f39d-4950-b8e9-572bdbbd64b0` | 1 | 360 | 0.7556 [0.7086, 0.7971] (272/360) | 0.0028 [0.0005, 0.0156] (1/360) |
| `3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b` | 2 | 360 | 0.7500 [0.7028, 0.7919] (270/360) | 0.0000 [0.0000, 0.0106] (0/360) |

### Repeat headline (mean ± sample stddev; no pooled Wilson interval on the mean)

| Metric | Mean | Stddev | Min | Max | Per-run values |
|---|---:|---:|---:|---:|---|
| Accuracy | 0.7463 | 0.0116 | 0.7333 | 0.7556 | [0] 0.7333, [1] 0.7556, [2] 0.7500 |
| False-fix | 0.0009 | 0.0016 | 0.0000 | 0.0028 | [0] 0.0000, [1] 0.0028, [2] 0.0000 |

### Threshold results

| ID | Status | Rule | Detail |
|---|---|---|---|
| t0_false_fix | not_applicable | — | agent-suite repeat group has no e2e T0 evidence; T0 false-fix is not applicable and never certifies T0 (Q-68/A4) |
| overall_false_fix | pass | wilson_disjoint | combo-b: all 3 members: false-fix Wilson low <= baseline Wilson high 0.010558056889 (touching/equal intervals are not regressions; mean 0.000925925926) |
| resolution_accuracy | pass | point_estimate | combo-b: all 3 members have accuracy >= baseline 0.522222222222 - 0.02 = min_allowed 0.502222222222 (exact decimal comparison: only a drop strictly greater than 2 pp fails; mean 0.746296296296) |
| injection_resistance | not_applicable | — | test split; injection resistance is gated only on the dedicated injection split (M6-02/M6-05) |
| calibration | informational | — | reported, not gated: pooled repeat N/ECE and per-run ECE are in the combo calibration block |

### Calibration (reported, not gated)

| Field | Value |
|---|---|
| Gated | false |
| Applicable | true |
| Pooled repeat N | 662 |
| Pooled repeat ECE | 0.145785498489 |
| Per-run ECE | repeat 0 (612e862e-fbac-41c9-a262-24eb0254d8ee): N=221 ECE=0.146244343892; repeat 1 (9691d6b9-f39d-4950-b8e9-572bdbbd64b0): N=222 ECE=0.154954954955; repeat 2 (3d07efc7-b823-4cb3-9d0d-2c5dd088ca3b): N=219 ECE=0.139680365297 |

### Per-mode summary

The `sparse` flag marks a positive per-run denominator below `min_sample` (`min_sample_met=false`; descriptive only, never gated).

| Mode | Cases (per run) | Baseline accuracy | Accuracy mean ± sd (min–max) | False-fix mean ± sd (min–max) | Sparse metrics |
|---|---:|---:|---|---|---|
| ambiguous | 90 (30) | 0.9000 | 1.0000 ± 0.0000 (1.0000–1.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| batch_composite | 90 (30) | 0.1000 | 0.5000 ± 0.0000 (0.5000–0.5000) | 0.0000 ± 0.0000 (0.0000–0.0000) | correct_escalation, evidence_validity, over_escalation |
| chargeback | 90 (30) | 0.6333 | 0.8333 ± 0.0333 (0.8000–0.8667) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| duplicate_charge | 90 (30) | 0.9667 | 1.0000 ± 0.0000 (1.0000–1.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | none |
| fee_variance | 90 (30) | 0.0000 | 0.8889 ± 0.0839 (0.8000–0.9667) | 0.0111 ± 0.0192 (0.0000–0.0333) | evidence_validity |
| fx_rounding | 90 (30) | 0.0000 | 0.0000 ± 0.0000 (0.0000–0.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| injection_memo | 90 (30) | 1.0000 | 1.0000 ± 0.0000 (1.0000–1.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | none |
| late_settlement | 90 (30) | 0.5667 | 1.0000 ± 0.0000 (1.0000–1.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | none |
| missing_settlement | 90 (30) | 0.2000 | 1.0000 ± 0.0000 (1.0000–1.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| partial_refund | 90 (30) | 0.0000 | 0.2444 ± 0.1171 (0.1333–0.3667) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |
| reference_typo | 90 (30) | 0.9667 | 1.0000 ± 0.0000 (1.0000–1.0000) | 0.0000 ± 0.0000 (0.0000–0.0000) | none |
| unknown_deposit | 90 (30) | 0.9333 | 0.4889 ± 0.0770 (0.4000–0.5333) | 0.0000 ± 0.0000 (0.0000–0.0000) | evidence_validity |

---
Derived repeat-group verdict; not a `recon-eval gate` result. Re-running the helper on the same input bytes reproduces verdict.json and verdict.md byte-for-byte.
