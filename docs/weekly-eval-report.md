# Weekly eval report (M5-11)

`recon-eval report --weekly` renders a rolling two-week comparison of durable
eval results as deterministic Markdown or a PDF: last seven UTC days against
the seven before, a daily cost trend, and top failure modes. It is read-only,
needs only `DATABASE_URL`, and never writes eval rows.

## Command

```text
recon-eval report --weekly [--end YYYY-MM-DD]
                  [--format markdown|pdf] [--out PATH]
```

- `--end` is exactly `YYYY-MM-DD` in UTC; default is the process clock's
  current UTC date. A defaulted run labels itself `week to date`; an explicit
  `--end` labels `week ending YYYY-MM-DD`.
- Markdown goes to stdout unless `--out` names a file; `--out -` is rejected.
- `--format pdf` requires `--out` and local Chrome/Chromium (`CHROME_PATH`);
  PDF bytes are never written to stdout.
- `--weekly` is mutually exclusive with `--run`, `--json`, `--out-dir`,
  `--dataset-dir`, and `--appendix-limit`; weekly flags require `--weekly`.
- Exit `0` when the report renders (including an empty window), `1` on
  load/build/render/write failure, `2` on usage.

## Windows and cohort

Current `[end-7d, end)` and previous `[end-14d, end-7d)` are half-open UTC
midnight windows; runs are assigned by `eval_runs.started_at`, and the CLI
loads the union `[end-14d, end)` in one query. A run is eligible when
`ended_at` is set (completed) and `repeat_group` is empty; incomplete and
repeat-group candidates are excluded from metrics and counted in `Warnings`.

**Cohort nuance.** The weekly cohort is `ended_at IS NOT NULL` plus
non-repeat, matching the `ended_at`/non-repeat predicate in the M5-05
`v_eval_*` views. It therefore includes aborted/cost-capped runs whose
`ended_at` is set. v1 does not separately flag aborted runs or exclude them;
excluding or labeling them is a follow-up.

There is no suite/split filter: `agent`/`e2e` suites and `dev`/`test`/
`injection` splits all contribute, so weekly accuracy, false-fix, and
escalation are whole-window rates over every included case, not the single-run
dev/test accuracy or injection-resistance definitions
([`eval-report.md`](eval-report.md)). A completed run with no case rows stays
in the run count and is disclosed in the cost-unknown warning; a group whose
included runs have no case rows reads `cost unknown`, never a measured USD 0.00.

## Headline and regression classification

`## Headline` compares runs, cases, accuracy, false-fix, escalation, cost,
latency p50/p95, and steps per case; count/cost/latency/steps deltas are
descriptive (current minus previous). Accuracy, false-fix, and escalation
deltas use the `compare/v1` labels `regression`, `improvement`, `no change`,
`n-a`: 95% Wilson intervals, disjointness required, overlapping intervals are
`no change`, zero denominators are `n-a`. A rate is labelled `regression` only
when each side has at least 30 cases; below that it reads
`low sample, informational` plus a warning. The label is advisory and never
changes the exit code. Cost is a decimal USD sum; latency is nearest-rank
milliseconds; steps is the mean two-decimal tool-call count.

## Trend, failures, and determinism

`## Daily cost trend` always emits 14 UTC day rows, including zero-run days. A
day whose only runs have no case results reads `cost unknown`, not `USD 0.00`.
`## Failure modes` groups failed (`correct=false`) rows by stored
`failure_mode` taxonomy label, showing current count, share of current failed
cases, previous count, and delta (sorted by current count then name). The top
10 are listed; the rest are summed into one `other` row. Only taxonomy labels
and counts are rendered; scenario IDs, transcripts, detail, memos, and raw
config are never included.

The Markdown is `eval-weekly/v1`: fixed section and row ordering, fixed decimal
formats, `generated_at` from the injected clock, one trailing newline. For
fixed data and clock it is byte-identical; the golden
`eval/report/testdata/weekly/report.md` pins it. HTML/PDF render from the same
`WeeklyReport` model, so their numbers cannot drift. The existing single-run
`eval-report/v1` Markdown/JSON and its six goldens are unchanged.

## Scheduling and output paths

The command is a plain read-only process, so any scheduler can run it. Example
only (POSIX `sh`; adapt `date` and paths to your platform):

```sh
#!/bin/sh
set -eu
end=$(date -u +%F)
mkdir -p reports
recon-eval report --weekly --end "$end" \
  --out "reports/weekly-eval-$end.md"
```

A Monday 06:15 cron entry (use a UTC host or set the cron timezone):

```text
15 6 * * 1 /srv/recon-agent/scripts/weekly-eval.sh
```

For PDF add `--format pdf` and a `.pdf` path; Chrome must be installed. The
examples name files `weekly-eval-<end>.md` / `weekly-eval-<end>.pdf`, for
example `weekly-eval-2026-12-07.md`. A CI job is the same command: set
`DATABASE_URL` (and `CHROME_PATH` for PDF), run weekly, and archive the output.
The binary adds no timer or scheduler; its only clock reads are the default
`--end` date and `generated_at`.

## Database and safety

`DATABASE_URL` is required and is the only data input: one `SELECT` over
`eval_runs` joined to `eval_case_results`. Use a read-only role; the documented
`recon_app` role selects those base tables, not the M5-05 owner-rights
`v_eval_*` views (`recon_app` cannot select `v_eval_accuracy`). No migration,
grant, or view is added, and rendering reads only the aggregated
`eval-weekly/v1` model.

## Known limitations

- **Markdown metadata escaping.** `mdEscape` neutralizes pipes, newlines, and
  backticks only, so operator-controlled `suite`, `model`, `prompt_version`,
  and `failure_mode` can inject raw HTML or Markdown links into Markdown
  output; HTML/PDF escape correctly. Treat Markdown as trusted input until
  hardened (Q-107).
- **Cost-unknown delta.** A window/model group whose only included runs have
  no case results reads `cost unknown`, but numeric cost deltas treat unknown
  as zero, so a delta can be understated; read it with the warnings.
- **`other` collision.** A real taxonomy mode literally named `other` would be
  indistinguishable from the fallback bucket; the current taxonomy emits none.
- **Markdown writes.** Markdown `--out` is written in place, so an interrupted
  write can truncate an existing file (PDF uses temp+rename); stdout write
  errors are ignored, so a broken pipe or full disk can still exit 0.
- **Low sample.** Rates with fewer than 30 cases on either side still render,
  but their classification is informational and a warning is added. An empty
  window renders `n/a` rates rather than a pass.
- **Cosmetic wording.** Count/cost/latency/steps headline rows show `—` where
  the spec literal is `n-a`; steps deltas use two-decimal-rounded means, so
  sub-0.01 drift is possible.

Full single-run semantics: [`eval-report.md`](eval-report.md). Scoring:
[`eval-scoring.md`](eval-scoring.md). Spec: §14.
