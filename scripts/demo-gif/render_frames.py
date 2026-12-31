#!/usr/bin/env python3
"""Render the demo GIF frame SVGs from captured, real command output.

Usage: render_frames.py <captured_dir> <out_dir>

Reads the small, sanitised captured-output files under <captured_dir> and
writes terminal-style SVG frames (<out_dir>/frame-01.svg, ...) plus an ffmpeg
concat list (<out_dir>/list.txt). The terminal body lines are verbatim lines
from the captured files; captions are separate and name the real approval
channel. Standard library only; no network, database, or keys.
"""

import os
import sys

WIDTH = 1000
HEIGHT = 620
BODY_X = 46
BODY_FIRST_Y = 178
LINE_HEIGHT = 23
WRAP_COLS = 96
BODY_FONT_SIZE = 15

# Per-frame hold times in seconds. The final 0.04 s comes from the duplicated
# last concat entry that ffmpeg needs to keep the last frame's delay, giving a
# total duration of exactly 12.00 s.
FRAMES = [
    {
        "name": "frame-01",
        "duration": "2.20",
        "title": "1/5 \u00b7 break \u2192 case context",
        "subtitle": "Seeded synthetic UI-roundtrip fixture on a disposable Postgres DB \u2014 no production data",
        "blocks": [
            ("label", "psql \u2014 scripts/seed-ui-roundtrip.sql output"),
            ("file", "01-seed.txt"),
            ("label", "psql \u2014 seeded case rows"),
            ("file", "01-cases.txt"),
        ],
    },
    {
        "name": "frame-02",
        "duration": "2.40",
        "title": "2/5 \u00b7 proposal awaiting human approval",
        "subtitle": "Seeded synthetic UI-roundtrip proposal (duplicate / write_off); no live LLM call",
        "blocks": [
            ("label", "psql \u2014 seeded proposal rows"),
            ("file", "02-proposals.txt"),
        ],
    },
    {
        "name": "frame-03",
        "duration": "2.40",
        "title": "3/5 \u00b7 approval UI \u2014 login & pending queue",
        "subtitle": "Approval service \u2014 UI channel (same decide path as Slack). No Slack delivery occurred.",
        "blocks": [
            ("cmd", "scripts/ui-roundtrip.sh"),
            ("file", "03-ui-login-queue.txt"),
        ],
    },
    {
        "name": "frame-04",
        "duration": "2.40",
        "title": "4/5 \u00b7 human decisions recorded via UI channel",
        "subtitle": "Approval service \u2014 UI channel (same decide path as Slack); approvals row channel='ui'.",
        "blocks": [
            ("label", "scripts/ui-roundtrip.sh output (continued)"),
            ("file", "04-decisions.txt"),
        ],
    },
    {
        "name": "frame-05",
        "duration": "2.56",
        "title": "5/5 \u00b7 decision audit chain verified",
        "subtitle": "Approvals stored with channel='ui' (same decide path as Slack); hash-chained audit verify OK",
        "blocks": [
            ("label", "scripts/ui-roundtrip.sh output (continued)"),
            ("file", "05-decision-audit.txt"),
            ("cmd", "recon audit verify"),
            ("file", "06-audit-verify.txt"),
            ("label", "psql \u2014 approvals rows (proposal|channel|decision|signature_valid)"),
            ("file", "07-approval-channels.txt"),
        ],
    },
]


def xml_escape(text):
    return (
        text.replace("&", "&amp;")
        .replace("<", "&lt;")
        .replace(">", "&gt;")
        .replace('"', "&quot;")
    )


def wrap_line(text, cols=WRAP_COLS):
    """Greedy word wrap; continuation lines are indented four spaces."""
    if len(text) <= cols:
        return [text]
    out = []
    current = ""
    for word in text.split(" "):
        candidate = word if not current else current + " " + word
        if len(candidate) <= cols:
            current = candidate
            continue
        if current:
            out.append(current)
        current = "    " + word
        while len(current) > cols:
            # Extremely long token: hard-split (not expected for captured lines).
            out.append(current[:cols])
            current = "    " + current[cols:]
    if current:
        out.append(current)
    return out


def line_color(line):
    if line.startswith("$ "):
        return "#79c0ff"
    if line.startswith("# "):
        return "#8b949e"
    if line.startswith("== "):
        return "#79c0ff"
    if line.startswith("PASS "):
        return "#7ee787"
    if line.startswith("ui-roundtrip: OK") or line.startswith("audit verify: OK"):
        return "#7ee787"
    if "|ui|" in line:
        return "#7ee787"
    return "#e6edf3"


def render_frame(captured_dir, out_dir, index, frame):
    lines = []
    for kind, value in frame["blocks"]:
        if kind == "label":
            lines.append("# " + value)
        elif kind == "cmd":
            lines.append("$ " + value)
        elif kind == "file":
            path = os.path.join(captured_dir, value)
            if not os.path.isfile(path):
                raise SystemExit(
                    "render_frames: missing captured file %s; run "
                    "'scripts/render-demo-gif.sh capture' first" % path
                )
            with open(path, "r", encoding="utf-8") as handle:
                file_lines = handle.read().splitlines()
            if not file_lines:
                raise SystemExit("render_frames: captured file %s is empty" % path)
            lines.extend(file_lines)
        else:
            raise SystemExit("render_frames: unknown block kind %r" % kind)

    wrapped = []
    for line in lines:
        wrapped.extend(wrap_line(line))

    svg = []
    svg.append(
        '<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" '
        'viewBox="0 0 %d %d">' % (WIDTH, HEIGHT, WIDTH, HEIGHT)
    )
    svg.append("<defs>")
    svg.append(
        '<linearGradient id="bg" x1="0" y1="0" x2="0" y2="1">'
        '<stop offset="0" stop-color="#0d1117"/>'
        '<stop offset="1" stop-color="#090d12"/>'
        "</linearGradient>"
    )
    svg.append("</defs>")
    svg.append('<rect width="%d" height="%d" fill="url(#bg)"/>' % (WIDTH, HEIGHT))

    # Header bar.
    svg.append('<rect x="0" y="0" width="%d" height="48" fill="#161b22"/>' % WIDTH)
    svg.append('<line x1="0" y1="48" x2="%d" y2="48" stroke="#30363d" stroke-width="1"/>' % WIDTH)
    svg.append(
        '<text x="28" y="30" font-family="Menlo, DejaVu Sans Mono, Liberation Mono, monospace" font-size="15" font-weight="bold" '
        'fill="#c9d1d9">recon-agent \u00b7 approval UI round trip \u00b7 real local capture</text>'
    )
    svg.append(
        '<text x="%d" y="30" font-family="Menlo, DejaVu Sans Mono, Liberation Mono, monospace" font-size="13" fill="#8b949e" '
        'text-anchor="end">capture 2026-12-30 \u00b7 source b39c5e10</text>' % (WIDTH - 28)
    )

    # Caption band.
    svg.append('<rect x="28" y="64" width="4" height="50" rx="2" fill="#58a6ff"/>')
    svg.append(
        '<text x="48" y="86" font-family="Menlo, DejaVu Sans Mono, Liberation Mono, monospace" font-size="21" font-weight="bold" '
        'fill="#f0f6fc">%s</text>' % xml_escape(frame["title"])
    )
    svg.append(
        '<text x="48" y="110" font-family="Menlo, DejaVu Sans Mono, Liberation Mono, monospace" font-size="14" '
        'fill="#9fb3c8">%s</text>' % xml_escape(frame["subtitle"])
    )

    # Terminal panel.
    svg.append(
        '<rect x="24" y="138" width="%d" height="446" rx="12" fill="#010409" '
        'stroke="#30363d" stroke-width="1"/>' % (WIDTH - 48)
    )
    svg.append(
        '<line x1="24" y1="142" x2="%d" y2="142" stroke="#21262d" stroke-width="1"/>'
        % (WIDTH - 24)
    )

    for i, line in enumerate(wrapped):
        y = BODY_FIRST_Y + i * LINE_HEIGHT
        if y > 138 + 446 - 14:
            raise SystemExit(
                "render_frames: %s exceeds the terminal body (%d lines); "
                "reduce the frame content" % (frame["name"], len(wrapped))
            )
        svg.append(
            '<text x="%d" y="%d" font-family="Menlo, DejaVu Sans Mono, Liberation Mono, monospace" font-size="%d" fill="%s" '
            'xml:space="preserve">%s</text>'
            % (
                BODY_X,
                y,
                BODY_FONT_SIZE,
                line_color(line),
                xml_escape(line),
            )
        )

    # Footer.
    svg.append(
        '<text x="28" y="606" font-family="Menlo, DejaVu Sans Mono, Liberation Mono, monospace" font-size="11.5" fill="#6e7681">'
        'generated by scripts/render-demo-gif.sh \u00b7 provenance docs/assets/README.md</text>'
    )
    svg.append(
        '<text x="%d" y="606" font-family="Menlo, DejaVu Sans Mono, Liberation Mono, monospace" font-size="11.5" fill="#6e7681" '
        'text-anchor="end">M6-09 \u00b7 docs/assets/demo.gif</text>' % (WIDTH - 28)
    )
    svg.append("</svg>")

    out_path = os.path.join(out_dir, frame["name"] + ".svg")
    with open(out_path, "w", encoding="utf-8") as handle:
        handle.write("\n".join(svg) + "\n")
    return out_path


def main(argv):
    if len(argv) != 3:
        raise SystemExit("usage: render_frames.py <captured_dir> <out_dir>")
    captured_dir, out_dir = argv[1], argv[2]
    if not os.path.isdir(captured_dir):
        raise SystemExit("render_frames: captured dir does not exist: %s" % captured_dir)
    os.makedirs(out_dir, exist_ok=True)

    for index, frame in enumerate(FRAMES):
        render_frame(captured_dir, out_dir, index, frame)

    # ffmpeg concat list; the last frame is listed twice so its delay is kept.
    concat = []
    for frame in FRAMES:
        png_path = os.path.join(out_dir, frame["name"] + ".png")
        quoted = png_path.replace("'", "'\\''")
        concat.append("file '%s'" % quoted)
        concat.append("duration %s" % frame["duration"])
    last_png = os.path.join(out_dir, FRAMES[-1]["name"] + ".png").replace("'", "'\\''")
    concat.append("file '%s'" % last_png)
    with open(os.path.join(out_dir, "list.txt"), "w", encoding="utf-8") as handle:
        handle.write("\n".join(concat) + "\n")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
