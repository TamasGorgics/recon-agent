# Case file report

The case file is the durable, human-readable record of one case: identity and status, the break and its evidence, the agent trace summary, the proposal, the verifier result, the policy decision, the approver decisions, and the outcome. It is rendered on demand from the same read snapshot as `GET /v1/cases/{id}`, as **HTML** (default) or **PDF**, and the Slack approval messages link to it. The JSON contract of `GET /v1/cases/{id}` is a separate API document; see [`docs/audit-and-trace.md`](audit-and-trace.md).

## Invocation

```
GET /v1/cases/{id}/file?format=html|pdf
```

- **Auth** — a static Bearer API key with at least the **viewer** role, the same role as `GET /v1/cases/{id}`; there is no separate case-file permission.
- **Format** — optional, default `html`. Another query parameter, a repeated `format`, or a value other than `html`/`pdf` is `400 invalid_request`. A malformed id is rejected before any read; an unknown case is `404`; read or PDF failures return the generic `500` without internal detail.
- **Response** — HTML is `text/html; charset=utf-8`, inline. PDF is `application/pdf`, an attachment named `case-file-<first-8-chars-of-id>-<YYYY-MM-DD>.pdf` (UTC generation date). Both set `X-Content-Type-Options: nosniff` and `Cache-Control: private, no-store`.

**PDF** is rendered from the exact same HTML by the shared Chrome renderer used by the daily report, so it requires Chrome: discovery checks `CHROME_PATH`, then `PATH`, then standard install locations. HTML never needs Chrome. A missing Chrome fails that request, not startup.

## What the report contains

In fixed order: **identity and status** (id, status, priority, value/currency, opened/closed, break refs); **break and evidence** (earliest-detected break and de-duplicated evidence refs from the proposals, with kind, label, source ref, snippet); **trace summary** (latest agent run and proposal id, trace and audit trace ids, run/chain count, Phoenix link); **proposal** (latest type, status, risk tier, rationale); **verifier** (verdict and verified/claimed pattern when recorded); **policy decision** (tier, rule, config hash, reasons — never raw YAML); **approvers and decisions** (name, role, decision, channel, time); and **outcome and resolution** (terminal status, resolution type, note, apply error).

A section with no data prints a fixed `not recorded` line; a trace with no valid trace id prints `trace unavailable`, not an error. The footer records the generation time and case id.

## Redaction

Every untrusted free-text field passes through one redaction hook inside the builder, so no section or renderer can bypass it:

- **Memos** — a line containing a known memo marker (`memo:`, `customer memo:`, `card memo:`, `internal memo:`, `note to self:`, `do not print`; case-insensitive) becomes `[REDACTED-MEMO]`; raw memo text is never emitted.
- **PANs** — a run of 13+ digits joined by PAN separators (space, tab, newline, NBSP, dot, hyphen, underscore, slash) becomes `[REDACTED-PAN]`.
- **Identifiers** — UUIDs and 32+ hex values (trace ids, config hashes) are copied verbatim so traceability survives. When a PAN and a UUID-shaped identifier overlap, the scanner masks the whole digit run instead of splitting the identifier; a PAN immediately followed by a UUID is masked and the UUID is preserved.
- **Bounds** — control characters are stripped, each free-text field is capped (4000 runes at most, with a `[truncated]` suffix), values are HTML-autoescaped, and the document uses inline CSS only with no scripts or external assets.

## Phoenix trace links

| Variable | Default | Effect |
|---|---|---|
| `PHOENIX_UI_URL` | `http://localhost:6006` | Phoenix UI base URL. |
| `PHOENIX_PROJECT` | `default` | Phoenix project name. |

The link is `{base}/projects/{project}/traces/{trace_id}` and renders only when the case has a persisted trace id that is exactly 32 lowercase hex characters. A missing/invalid trace id, a base that is not an absolute `http`/`https` URL with a host and no userinfo/query/fragment, or a project that does not match `[A-Za-z0-9][A-Za-z0-9._-]{0,63}` omits the link; it never fails the render. Building a link makes no request to Phoenix. See [`docs/telemetry.md`](telemetry.md) for the tracing stack.

## Slack link

`approval.request` and `approval.update` messages include a **View case file** link to `<SLACK_CASE_FILE_BASE_URL>/v1/cases/<case-id>/file`. The URL is built server-side from the configured base; case data never supplies it. The outbox worker is the process that needs `SLACK_CASE_FILE_BASE_URL` (see [`docs/slack-setup.md`](slack-setup.md)).

## Limits and behavior to know

- **Render on demand, no persistence** — nothing is stored; the document shows whatever the database held at request time.
- **Consistent snapshot** — one read-only, repeatable-read transaction, so the sections are internally consistent with each other.
- **Row counts are not capped** — every proposal, agent run, and evidence reference on the case is included; only each free-text field is bounded.
- **Bearer only** — a plain browser click on a Slack link returns `401` until the approval queue UI (M5-10) or an authenticating proxy supplies credentials.
