# Architecture Decision Records

One decision per file, named `NNNN-short-title.md`. Keep decisions small and
dated; change a decision only by adding a new record that supersedes it.

## Records

| ADR | Title | Status |
|---|---|---|
| [0001](0001-stack-pins-and-layout.md) | Stack pins and repository layout | Accepted |
| [0002](0002-postgres-and-tx.md) | Postgres, migrations, transaction helper, and test database | Accepted |
| [0003](0003-clock-config-logging.md) | Clock, configuration, logging, and domain time lint | Accepted |
| [0004](0004-m1-gate-thresholds.md) | M1 gate thresholds and measured baseline | Accepted |
| [0005](0005-roles-and-test-provisioning.md) | Database roles, grants, and test provisioning | Accepted |
| [0006](0006-opencode-inference-provider.md) | OpenCode Console Inference provider behind `llm.Client` | Accepted |
| [0007](0007-daily-reconciliation-report.md) | Daily reconciliation report | Accepted |
| [0008](0008-deterministic-core-proposals-only.md) | Deterministic core with proposals only | Accepted |
| [0009](0009-outbox-over-direct-calls.md) | Outbox over direct calls | Accepted |
| [0010](0010-verifiers-over-agent-confidence.md) | Verifiers over agent confidence | Accepted |
| [0011](0011-hub-and-spoke-reconciliation.md) | Hub-and-spoke reconciliation | Accepted |
| [0012](0012-cassette-based-ci.md) | Cassette-based CI | Accepted |
| [0013](0013-period-locking-by-posting-forward.md) | Period locking by posting forward | Accepted |

## Template

```markdown
# NNNN — Title

- **Status:** Proposed | Accepted | Superseded by NNNN
- **Date:** YYYY-MM-DD

## Context

What situation or constraint forced a decision?

## Decision

What was decided, precisely enough to implement and verify.

## Consequences

What becomes easier, harder, or forbidden as a result?
```
