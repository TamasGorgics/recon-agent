# Demo GIF provenance (M6-09)

`docs/assets/demo.gif` is a real local capture of the approval UI round trip,
not a mock-up or a fabricated terminal animation. Every terminal body line in
the frames is a verbatim line of captured command output from a disposable
Postgres database. Captions are separate and name the real approval channel.

## Artifact

| Field | Value |
|---|---|
| File | `docs/assets/demo.gif` |
| SHA-256 | `b295025304bd5fb3746c6b1861bd71c022d6bd64f4486a47e4a6b4cfcbc5cc9c` |
| Size | `147972` bytes (target ≤ 2,000,000; hard cap 5,000,000) |
| Canvas | 1000 × 620 px, palette-optimised GIF, loops forever |
| Frames / timing | 5 story frames; 6 GIF frames (the last is a 0.04 s hold duplicate); 12.00 s total |
| Source commit at capture | `b39c5e10e676efee1fa05dd9fbcc075910462cd6` |
| Capture date | 2026-12-30 (UTC) |
| Generator | `scripts/render-demo-gif.sh` (+ `scripts/demo-gif/render_frames.py`) |
| Captured inputs | `scripts/demo-gif/captured/*.txt` |

## Flow captured

A disposable database `recon_demo_gif_<pid>` was created in the local compose
Postgres container, migrated with `recon migrate up`, seeded with
`scripts/seed-ui-roundtrip.sql`, and served by `cmd/api` on a loopback-only
port (`UI_ENABLED=true UI_INSECURE_COOKIE=true API_ADDR=127.0.0.1:<free port>`)
with a random local `UI_API_KEY` generated in the process environment only.
The key was never printed or committed. `scripts/ui-roundtrip.sh` then ran
with `UI_ROUNDTRIP_SKIP_SEED=1`:

1. It logged in through the real `/ui/login` form, read `/ui/queue`, approved
   proposal `5eed0000-0000-4000-8000-0000000000d1`, rejected
   `5eed0000-0000-4000-8000-0000000000d2`, and asserted the database state,
   including `approvals.channel='ui'` and the human audit actor.
2. It replayed the approval to show idempotency (no duplicate approval or
   audit row).
3. `recon audit verify` verified the hash-chained audit log (exit 0, OK).
4. `psql` read the real approvals rows (`proposal|channel|decision|signature_valid`).

The disposable database and API process were removed after the capture; the
local `recon` demo database was not touched.

### Approval-channel disclosure

Decisions were recorded through the approval service's **UI channel**
(`approvals.channel='ui'`), which calls the same `approval.Service.Decide`
path as the Slack channel. **No Slack UI, chrome, or wordmark is shown, and no
Slack delivery occurred.** The proposals are the seeded synthetic
UI-roundtrip fixture; no live LLM call and no production data are involved.

## Story frames

| Frame | Hold | Caption | Captured body |
|---|---|---|---|
| 1 | 2.20 s | break → case context | `seed-ui-roundtrip.sql` output + seeded case rows (`01-seed.txt`, `01-cases.txt`) |
| 2 | 2.40 s | proposal awaiting human approval | seeded synthetic proposal rows + rationale (`02-proposals.txt`) |
| 3 | 2.40 s | approval UI — login & pending queue | `scripts/ui-roundtrip.sh`: login 200/303, queue decision forms (`03-ui-login-queue.txt`) |
| 4 | 2.40 s | human decisions recorded via UI channel | `scripts/ui-roundtrip.sh`: approve/reject 303, status/version, `approvals.channel='ui'` rows (`04-decisions.txt`) |
| 5 | 2.60 s | decision audit chain verified | decision audit actor lines, replay idempotency, `ui-roundtrip: OK`, `recon audit verify` OK, approvals rows via psql (`05-decision-audit.txt`, `06-audit-verify.txt`, `07-approval-channels.txt`) |

## Privacy and sanitisation

- The captured files are small verbatim excerpts of real output (line
  selections only; no invented lines, no ellipsis inside a line).
- The capture mode refuses to write anything if the generated `UI_API_KEY`,
  a `postgres://` DSN, a Slack token shape, `api_key`/`password`/`secret`
  wording, or a home path appears in the captured files.
- No raw logs, API keys, Slack tokens, DSNs, credentials, PANs, or home paths
  are committed. The frames contain only synthetic fixture UUIDs, fixed
  reasons, and aggregate audit-verify output.

## Reproduce

```sh
scripts/render-demo-gif.sh check    # verify magic/size/SHA-256 and re-render to compare
scripts/render-demo-gif.sh render   # re-render docs/assets/demo.gif from captured/*.txt
scripts/render-demo-gif.sh capture  # re-run the real flow, rewrite captured/*.txt, render
```

- `render`/`check` need `python3`, an SVG→PNG renderer (`resvg`, `rsvg-convert`,
  `magick`, or `convert`), `ffmpeg` with the `gif` encoder and
  `palettegen`/`paletteuse`, and `sha256sum` or `shasum`. No network, database,
  or keys.
- `capture` additionally needs Docker + Compose Postgres, the Go toolchain
  (module cache or network for `go build`), and `curl`. It creates and drops a
  disposable database and never touches the `recon` demo database.
- Rendering is byte-identical on the recorded toolchain (ffmpeg 8.1,
  resvg 0.47.0, Menlo on macOS; fixed frame inputs, `-map_metadata -1`,
  `-fflags +bitexact -flags:v +bitexact`, deterministic palette). Other
  ffmpeg/font versions may rasterise differently, in which case `check`
  reports a SHA-256 mismatch instead of silently passing.
