# Approval queue UI

The approval queue UI is an opt-in, server-rendered Go + htmx application served by the API
at `/ui`. It lists pending proposals, shows a case shell and the M5-08 case file, and
approves or rejects through the same approval service as Slack. It is disabled by default,
adds no migration or Go dependency, and is mounted outside the OpenAPI `routeTable`; `/v1`,
Slack, and the approval state machine are unchanged.

## Enablement

| Variable | Default | Meaning |
|---|---|---|
| `UI_ENABLED` | `false` | Mounts `/ui`. When false, every `/ui/...` path is a normal 404. |
| `UI_SESSION_TTL` | `8h` | Absolute session lifetime as a Go duration, 1m..24h; empty or `0` means 8h. |
| `UI_INSECURE_COOKIE` | `false` | Allows a non-`Secure` session cookie on loopback HTTP only. |
| `API_ADDR` | `:8080` | Must be an explicit loopback host when `UI_INSECURE_COOKIE=true`. |

Example — local development over HTTP, loopback only:

```
UI_ENABLED=true UI_SESSION_TTL=8h UI_INSECURE_COOKIE=true API_ADDR=127.0.0.1:8080 go run ./cmd/api
```

`UI_INSECURE_COOKIE=true` is rejected at config load unless `API_ADDR` is exactly
`127.0.0.1`, `::1`, or `localhost` with a port; the wildcard default is not accepted. At
request time the cookie is `Secure` unless the request Host is loopback and the flag is set,
and a non-loopback login under an insecure configuration is rejected before the API key is
checked. Leave the flag off in any shared or production deployment.

### TLS requirement

The Origin check compares a present `Origin` header with the request scheme (`https` only
when the API itself terminated TLS) and the request `Host`. It fails closed. Terminate TLS
at the API, or use a trusted proxy that preserves the external host and a matching scheme.
A proxy that rewrites `Host`, or forwards TLS-terminated requests as plain HTTP so the API
sees `http` while the browser sent `https`, makes valid browser logins and decisions return
403. `X-Forwarded-Proto` is not read.

## Authentication and sessions

- The login form accepts an API key at `/ui/login`. A valid key creates an opaque session
  and redirects to `/ui/queue`; an invalid or empty key returns the same generic 401.
- The cookie `recon_ui_session` is `HttpOnly`, `SameSite=Lax`, `Path=/`,
  `Max-Age=<UI_SESSION_TTL seconds>`, and `Secure` as described above. Only the SHA-256
  digest of the random 32-byte token is stored in the process-local map; the raw token is
  never stored. Login always issues a fresh token (no fixation).
- Session CSRF is a per-session synchronizer token rendered as `_csrf` in decision and
  logout forms and compared in constant time. Login uses double submit: the
  `recon_ui_login_csrf` cookie (5 minutes, `Path=/ui`, deliberately not `HttpOnly`) must
  match the hidden `_csrf` field, and it is checked before any API-key lookup.
- Mutations reject a present `Origin` that does not match scheme/host and a present
  `Sec-Fetch-Site` other than `same-origin`. Absent headers are allowed for command-line
  clients. All CSRF/origin failures return the same generic 403 and never echo a token.
- Roles come from the API key at login. `viewer` can read the queue, case shell, and case
  file but gets no decision forms; `approver` and `admin` can decide. The approval service
  remains authoritative on active approver rows, co-maker rules, expiry, and races, so a
  direct viewer POST is 403 without any service call.
- `POST /ui/logout` exists (session CSRF required) and deletes the session and cookie. The
  layout does not currently render a logout button; until one is added, log out by posting
  the session CSRF, or wait for the TTL / restart the API.

## Routes

| Method | Path | Behavior |
|---|---|---|
| GET | `/ui/login` | Login form; issues the short-lived login-CSRF cookie. |
| POST | `/ui/login` | Login CSRF plus API key; creates the session; 303 `/ui/queue`. |
| POST | `/ui/logout` | Session CSRF; deletes the session and cookie; 303 `/ui/login`. |
| GET | `/ui/queue` | Pending queue, empty state, role-aware forms. |
| GET | `/ui/cases/{id}` | Case shell: metadata, pending forms, case-file link. |
| GET | `/ui/cases/{id}/file` | M5-08 case-file HTML, cookie authenticated. |
| POST | `/ui/proposals/{id}/decision` | Approve/reject through the approval service. |
| GET | `/ui/static/htmx.min.js` | Embedded pinned htmx asset. |

Invalid UUIDs are 400 before the session check; valid unknown IDs are 404. Only POST
mutates; wrong methods are 405. UI form POSTs must be
`application/x-www-form-urlencoded` (otherwise 415) and are bounded at 64 KiB (otherwise
413). Every HTML response is `no-store`; redirects are relative `/ui/...` targets only.

## Queue, case, and decision

- **Queue** — `pending_approval` only, oldest first by `(created_at, id)`, capped at 100
  with no pagination. It shows short proposal id, case link, type, risk tier (`unset` when
  null), confidence as a percentage, age, expiry (or an `expired` badge), and rationale
  redacted by the M5-08 `RedactText` helper and truncated to 160 runes. Only summary
  columns are read; proposal payload and evidence are not fetched for the queue.
- **Expired pending rows** stay visible with the badge and no forms; a direct decision POST
  still returns 409 from the service.
- **Case page** (`/ui/cases/{id}`) — case id, status, value, created time, pending proposal
  rows for that case, one form per proposal when the role may decide, and a link to the
  separate case-file document. It never embeds the case file.
- **Case file** (`/ui/cases/{id}/file`) — the M5-08 HTML report, rebuilt through the same
  redaction and escaping pipeline and served as its own document under cookie
  authentication; invalid UUID 400, unknown case 404.
- **Decision** (`POST /ui/proposals/{id}/decision`) — `decision=approved|rejected`,
  optional `reason` (trimmed; the service enforces the 2000-rune bound), required `_csrf`.
  Order: UUID → session → role → form → CSRF/origin → proposal summary pre-read → decision
  enum → service. The service call uses source `"ui"`; the approval row stores
  `channel='ui'` and the reason is persisted. Replay is idempotent and not an error.
- **htmx** requests (`HX-Request: true`) get 200 result fragments for expected domain
  errors, success, and replay. Plain forms get the real status page and a 303 to
  `/ui/cases/{case_id}?recorded=1` on success or replay. CSRF and role failures stay 403 for
  htmx too. Full-page statuses: 404 unknown proposal, 409 not pending/expired/conflict/
  co-maker, 403 approver inactive/not found/wrong role, 400 invalid request, 500
  unexpected; htmx gets 200 fragments for the 400/403/404/409 classes and 500 for
  unexpected.

## Headers, htmx, and CSP

Every UI-authored HTML response sets `text/html; charset=utf-8`, `Cache-Control: no-store`,
`X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`,
`X-Frame-Options: SAMEORIGIN`, and CSP `default-src 'none'; script-src 'self';
style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-src 'self';
frame-ancestors 'self'; base-uri 'none'; form-action 'self'; object-src 'none'`. The
case-file response alone relaxes `style-src` to `'self' 'unsafe-inline'` because the M5-08
report emits an inline `<style>` block; scripts remain `'self'` there too. There are no
external scripts, styles, fonts, images, CDNs, or inline handlers; templates use
`html/template`.

htmx 2.0.4 is vendored under `internal/api/static/` and embedded, then served at
`/ui/static/htmx.min.js` with `text/javascript; charset=utf-8`, `nosniff`, and
`Cache-Control: public, max-age=3600` (unhashed URL, not `immutable`). The asset is
byte-identical to upstream; its SHA-256 is
`e209dda5c8235479f3166defc7750e1dbcd5a5c1808b7792fc2e6733768fb447`, recorded with the
source URL and Zero-Clause BSD license in `internal/api/static/VENDORED.md`. Plain forms
work without JavaScript.

## Manual confirmation and round trip

Handler tests and real-Postgres integration cover login, queue, case, decision, CSRF, roles,
and replay. A human visual confirmation of the rendered pages is still a release condition.

`scripts/ui-roundtrip.sh` is the recorded approve/reject round trip: it logs in with a
cookie jar, reads the queue, approves one seeded proposal, rejects the other, asserts DB
status, `approvals.channel='ui'`, the approver and audit actor/reason, then replays without
a duplicate row. Example prerequisites (local toolchain example):

```
make db-up
make migrate
UI_API_KEY=<approver key in API_KEYS> UI_API_KEY_ID=dev-approver \
  DATABASE_URL=postgres://recon:recon@localhost:5432/recon?sslmode=disable \
  API_BASE_URL=http://127.0.0.1:8080 scripts/ui-roundtrip.sh
```

The API process must already be running with `UI_ENABLED=true`,
`UI_INSECURE_COOKIE=true`, and a loopback `API_ADDR`; the script does not start it. The
seed (`scripts/seed-ui-roundtrip.sql`) is one-shot and demo-only: it upserts a
`dev-approver` row, so reset the demo database before rerunning and do not point it at data
you care about. This delivery's transcript is
`.team/runs/mxd9eocx-m5-10/ui-roundtrip-transcript.txt`.

## Known limitations

- **Process-local sessions.** The session map lives in one API process (cap 1024, absolute
  TTL, earliest-expiring eviction). A restart logs everyone out; multiple replicas need
  sticky sessions or a shared store. An authenticated viewer can also evict approver
  sessions by creating sessions, because eviction is by earliest expiry.
- **No login or decision rate limiting.** Generic errors, the 5-minute login CSRF, and
  API-key entropy are the mitigations; brute-force and authenticated DoS remain residual
  risks.
- **Queue cap 100.** Pending proposals beyond 100 are not shown and there is no pagination;
  queue-depth metrics are the operational signal.
- **No logout button** in the layout (the route exists); see above.
- **`channel='ui'` is new.** Dashboards or reports that group approvals by channel should
  account for `ui` alongside `slack`.
- **Case-file CSP exception** is the only relaxation; keep `script-src 'self'` and do not
  add inline scripts to UI pages.
- **Trust assumption.** Origin/scheme checks assume TLS at the API or a scheme-preserving
  trusted proxy; they fail closed, never open.

## Rollback

Set `UI_ENABLED=false` and restart the API; `/ui` disappears (404) and sessions vanish
because the store is in-process. No schema change, route-table change, or dependency was
added, so reverting the M5-10 commit removes the feature without a migration rollback.

## Related

[`docs/case-file.md`](case-file.md) · [`docs/slack-setup.md`](slack-setup.md) ·
[`docs/state-machine.md`](state-machine.md) · [`docs/ROADMAP.md`](ROADMAP.md)
