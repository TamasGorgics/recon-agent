#!/bin/sh
# Offline, deterministic doc-contract checker for
# docs/what-the-agent-must-not-do.md (M6-04).
#
# It statically verifies that:
#   - every check referenced by the document is registered on a top-level
#     invocation line of scripts/must-not.sh (check_script/check_unit/
#     check_integration), with valid unique IDs, existing scripts, and
#     registered tests declared directly in the package directory;
#   - every backticked Test* citation (or file-linked Markdown link whose text
#     contains a backticked Test*) resolves in the lexically filtered Go test
#     index and is covered by a registry marker (exact for a subtest citation);
#   - the document has no fenced code blocks, headings are exempt, and every
#     table is exactly Claim | Check with a valid separator and non-empty cells;
#   - every Check cell names at least one check reference and uses only
#     registered check IDs or valid test citations in backticks;
#   - every prose sentence containing an ASCII letter names a check reference
#     (lists are parsed as sentence chunks);
#   - every Markdown inline link is repo-relative from docs/, existing, does
#     not escape the repository root (including via symlink), and .md anchors
#     match a GitHub-style heading slug.
#
# Exit 0 on pass (one summary line on stdout), 1 on validation failure or a
# missing document/registry (diagnostics on stderr), 2 on usage/IO error. No
# database, network, Go toolchain, or API key is used.
set -eu

usage() {
	printf 'usage: %s [ROOT]\n' "$0" >&2
}

if [ "$#" -gt 1 ]; then
	usage
	exit 2
fi

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
DEFAULT_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
ROOT_ARG=${1:-$DEFAULT_ROOT}
if [ ! -d "$ROOT_ARG" ]; then
	printf 'must-not-check: root is not a directory: %s\n' "$ROOT_ARG" >&2
	exit 2
fi
ROOT=$(CDPATH= cd -- "$ROOT_ARG" && pwd)
ROOT_PHYS=$(CDPATH= cd -- "$ROOT_ARG" && pwd -P)
DOC_REL=docs/what-the-agent-must-not-do.md
REG_REL=scripts/must-not.sh
DOC="$ROOT/$DOC_REL"
REG="$ROOT/$REG_REL"

if [ ! -e "$REG" ]; then
	printf '%s:0: missing registry script\n' "$REG_REL" >&2
	exit 1
fi
if [ ! -f "$REG" ] || [ ! -r "$REG" ]; then
	printf 'must-not-check: cannot read %s\n' "$REG" >&2
	exit 2
fi
if [ ! -e "$DOC" ]; then
	printf '%s:0: missing document\n' "$DOC_REL" >&2
	exit 1
fi
if [ ! -f "$DOC" ] || [ ! -r "$DOC" ]; then
	printf 'must-not-check: cannot read %s\n' "$DOC" >&2
	exit 2
fi

TMP=$(mktemp -d "${TMPDIR:-/tmp}/recon-must-not-check.XXXXXX") || {
	printf 'must-not-check: cannot create temporary directory\n' >&2
	exit 2
}
cleanup() {
	rm -rf "$TMP"
}
trap cleanup EXIT INT TERM

TAB=$(printf '\t')
INDEX="$TMP/index.tsv"
COUNTS="$TMP/counts.tsv"
REG_ROWS="$TMP/reg_rows.tsv"
REG_ERRORS="$TMP/reg_errors.tsv"
REG_IDS="$TMP/reg_ids.txt"
REG_MARKERS="$TMP/reg_markers.txt"
DOC_ERRORS="$TMP/doc_errors.tsv"
LINKS="$TMP/links.tsv"
LINKED_TESTS="$TMP/linked_tests.tsv"
BARE_TESTS="$TMP/bare_tests.tsv"
CITATIONS="$TMP/citations.tsv"
STATS="$TMP/stats.tsv"
ERRORS="$TMP/errors.tsv"
: > "$REG_ROWS"
: > "$REG_ERRORS"
: > "$REG_IDS"
: > "$REG_MARKERS"
: > "$DOC_ERRORS"
: > "$LINKS"
: > "$LINKED_TESTS"
: > "$BARE_TESTS"
: > "$CITATIONS"
: > "$STATS"
: > "$ERRORS"

# ---------------------------------------------------------------------------
# Go test index: top-level func Test... declared in any *_test.go, build tags
# ignored, lexical filter ignoring comments and raw/interpreted strings.
# Skip VCS metadata and local team-run artifact checkouts (not part of the Go
# module). Index rows are: name, repo-relative file, directory.
# ---------------------------------------------------------------------------
find "$ROOT" -type d \( -name .git -o -name .team \) -prune -o \
	-type f -name '*_test.go' -print |
	LC_ALL=C sort |
	while IFS= read -r file; do
		rel=${file#"$ROOT"/}
		awk -v rel="$rel" '
			BEGIN {
				in_block = 0
				in_raw = 0
				dq = sprintf("%c", 34)
				sq = sprintf("%c", 39)
				bs = sprintf("%c", 92)
				bt = sprintf("%c", 96)
			}
			{
				line = $0
				sub(/\r$/, "", line)
				n = length(line)
				clean = ""
				i = 1
				while (i <= n) {
					c = substr(line, i, 1)
					if (in_block) {
						if (c == "*" && i < n && substr(line, i + 1, 1) == "/") {
							in_block = 0
							i += 2
						} else {
							i++
						}
						continue
					}
					if (in_raw) {
						if (c == bt) in_raw = 0
						i++
						continue
					}
					if (c == "/" && i < n) {
						nc = substr(line, i + 1, 1)
						if (nc == "/") break
						if (nc == "*") {
							in_block = 1
							clean = clean " "
							i += 2
							continue
						}
					}
					if (c == bt) {
						in_raw = 1
						clean = clean " "
						i++
						continue
					}
					if (c == dq) {
						clean = clean " "
						i++
						while (i <= n) {
							d = substr(line, i, 1)
							if (d == bs) { i += 2; continue }
							i++
							if (d == dq) break
						}
						continue
					}
					if (c == sq) {
						clean = clean " "
						i++
						while (i <= n) {
							d = substr(line, i, 1)
							if (d == bs) { i += 2; continue }
							i++
							if (d == sq) break
						}
						continue
					}
					clean = clean c
					i++
				}
				if (clean ~ /^func[[:space:]]+Test[A-Za-z0-9_]+[[:space:]]*\(/) {
					name = clean
					sub(/^func[[:space:]]+/, "", name)
					sub(/[[:space:]]*\(.*$/, "", name)
					dir = rel
					if (index(dir, "/") > 0) sub(/\/[^\/]*$/, "", dir)
					else dir = "."
					printf "%s\t%s\t%s\n", name, rel, dir
				}
			}
		' "$file"
	done > "$INDEX"

if [ -s "$INDEX" ]; then
	awk -F '\t' '{ count[$1]++ } END {
		for (name in count) printf "%s\t%d\n", name, count[name]
	}' "$INDEX" | LC_ALL=C sort > "$COUNTS"
else
	printf '__no_tests__\t0\n' > "$COUNTS"
fi

# ---------------------------------------------------------------------------
# Registry parser: only uncommented column-0 invocation lines in
# scripts/must-not.sh are registry entries. Helper definitions and comments do
# not match.
# ---------------------------------------------------------------------------
awk -v rows="$REG_ROWS" -v errs="$REG_ERRORS" '
	function adderr(line, msg) {
		gsub(/\t/, " ", msg)
		printf "1\t%d\t%s\n", line, msg >> errs
	}
	{
		raw = $0
		sub(/\r$/, "", raw)
		if (raw !~ /^check_(script|unit|integration)[ \t]/) next
		line = raw
		sub(/[[:space:]]+$/, "", line)
		n = split(line, f, /[ \t]+/)
		kind = f[1]
		id = f[2]
		if (id == "") {
			adderr(NR, "malformed " kind " line")
			next
		}
		if (id !~ /^[a-z][a-z0-9-]*$/) adderr(NR, "invalid check ID " id)
		if (id in seen) adderr(NR, "duplicate check ID " id)
		seen[id] = 1
		if (kind == "check_script") {
			if (n != 3) {
				adderr(NR, "malformed check_script line (want: check_script <id> <script>)")
				next
			}
			printf "%s\t%s\t%s\t-\t%d\n", kind, id, f[3], NR >> rows
			next
		}
		if (n < 4) {
			adderr(NR, "malformed " kind " line (want: " kind " <id> <pkg> <Test>...)")
			next
		}
		tests = f[4]
		for (k = 5; k <= n; k++) tests = tests " " f[k]
		has_sub = 0
		for (k = 4; k <= n; k++) {
			if (f[k] ~ /^Test[A-Za-z0-9_]+(\/[A-Za-z0-9_]+)?$/) {
				if (index(f[k], "/") > 0) has_sub = 1
			} else {
				adderr(NR, "invalid test name " f[k])
			}
		}
		if (has_sub && n - 3 > 1) {
			adderr(NR, "subtest entry must be the only test entry in its registry row")
		}
		printf "%s\t%s\t%s\t%s\t%d\n", kind, id, f[3], tests, NR >> rows
	}
' "$REG"

awk -F '\t' '$2 != "" { print $2 }' "$REG_ROWS" | LC_ALL=C sort -u > "$REG_IDS"
awk -F '\t' '$1 != "check_script" && $4 != "-" && $4 != "" {
	n = split($4, a, " ")
	for (i = 1; i <= n; i++) print a[i]
}' "$REG_ROWS" | LC_ALL=C sort -u > "$REG_MARKERS"
if [ ! -s "$REG_MARKERS" ]; then
	printf '__no_marker__\n' > "$REG_MARKERS"
fi

# Validate registry script existence and test declarations against the index.
while IFS="$TAB" read -r kind id target tests lineno; do
	[ -n "$kind" ] || continue
	if [ "$kind" = "check_script" ]; then
		if [ ! -e "$ROOT/$target" ]; then
			printf '1\t%s\t%s\n' "$lineno" \
				"check_script $id references missing script $target" >> "$REG_ERRORS"
		fi
		continue
	fi
	pkg_dir=$target
	case "$pkg_dir" in
	./*) pkg_dir=${pkg_dir#./} ;;
	esac
	for t in $tests; do
		top=${t%%/*}
		if ! awk -F '\t' -v n="$top" -v d="$pkg_dir" \
			'$1 == n && $3 == d { found = 1 } END { exit(found ? 0 : 1) }' "$INDEX"; then
			printf '1\t%s\t%s\n' "$lineno" \
				"test $top is not declared in package $pkg_dir" >> "$REG_ERRORS"
		fi
	done
done < "$REG_ROWS"

# ---------------------------------------------------------------------------
# Parse the document once with awk: validate fences, tables, Check cells and
# prose sentences; collect links and citations.
# ---------------------------------------------------------------------------
cat > "$TMP/parse.awk" <<'AWK'
BEGIN {
	named_n = split("nonbreakingspace nbsp ensp emsp thinsp newline tab quot apos amp lt gt", named_list, " ")
	TEST_CODE_RE = "^`Test[A-Za-z0-9_]+(/[A-Za-z0-9_]+)?`$"
	TEST_TOKEN_RE = "^Test[A-Za-z0-9_]+(/[A-Za-z0-9_]+)?$"
	while ((getline line < ids) > 0) {
		if (line != "") is_id[line] = 1
	}
	close(ids)
}

function trim(s) {
	sub(/^[[:space:]]+/, "", s)
	sub(/[[:space:]]+$/, "", s)
	return s
}

function fence_marker(s,    t) {
	t = s
	sub(/^[[:space:]]+/, "", t)
	return (substr(t, 1, 3) == "```" || substr(t, 1, 3) == "~~~")
}

function is_heading(s,    h) {
	if (substr(s, 1, 1) != "#") return 0
	h = 0
	while (substr(s, h + 1, 1) == "#") h++
	if (h < 1 || h > 6) return 0
	if (h < length(s) && substr(s, h + 1, 1) ~ /[[:space:]]/) return 1
	return 0
}

function is_list_item(s) {
	return (s ~ /^[[:space:]]*([-*+]|[0-9]+[.)])[[:space:]]/)
}

function adderr(line, msg,    m) {
	m = msg
	gsub(/\t/, " ", m)
	printf "0\t%d\t%s\n", line, m >> errors
}

function replace_all(s, pat, rep,    out, p) {
	out = ""
	while ((p = index(s, pat)) > 0) {
		out = out substr(s, 1, p - 1) rep
		s = substr(s, p + length(pat))
	}
	return out s
}

function entity_is_space(code) {
	return (code == 9 || code == 10 || code == 11 || code == 12 ||
		code == 13 || code == 32 || code == 133 || code == 160 ||
		code == 5760 || (code >= 8192 && code <= 8202) ||
		code == 8232 || code == 8233 || code == 8239 ||
		code == 8287 || code == 12288)
}

function named_entity(low) {
	if (low == "amp") return "&"
	if (low == "lt") return "<"
	if (low == "gt") return ">"
	if (low == "quot") return "\""
	if (low == "apos") return "'"
	if (low == "nbsp" || low == "nonbreakingspace" || low == "ensp" ||
	    low == "emsp" || low == "thinsp" || low == "tab" ||
	    low == "newline") return " "
	return ""
}

function decode_entities(s,    out, i, n, rest, low_rest, j, hex, ch, v, code, digits, semi, ent, rep, k, nm, nextc, decoded) {
	out = ""
	i = 1
	n = length(s)
	while (i <= n) {
		if (substr(s, i, 1) != "&") {
			out = out substr(s, i, 1)
			i++
			continue
		}
		if (i < n && substr(s, i + 1, 1) == "#") {
			j = i + 2
			hex = 0
			if (j <= n && tolower(substr(s, j, 1)) == "x") {
				hex = 1
				j++
			}
			code = 0
			digits = 0
			while (j <= n) {
				ch = tolower(substr(s, j, 1))
				if (hex) {
					v = index("0123456789abcdef", ch) - 1
					if (v < 0) break
					code = code * 16 + v
				} else {
					if (ch !~ /[0-9]/) break
					code = code * 10 + (ch + 0)
				}
				digits++
				j++
			}
			if (digits > 0) {
				if (entity_is_space(code)) out = out " "
				else if (code > 0 && code <= 127) out = out sprintf("%c", code)
				else out = out "?"
				if (j <= n && substr(s, j, 1) == ";") j++
				i = j
				continue
			}
		}
		rest = substr(s, i + 1)
		low_rest = tolower(rest)
		semi = index(rest, ";")
		if (semi >= 2 && semi <= 12) {
			ent = substr(rest, 1, semi - 1)
			rep = named_entity(tolower(ent))
			if (rep != "") {
				out = out rep
				i += semi + 1
				continue
			}
		}
		decoded = 0
		for (k = 1; k <= named_n; k++) {
			nm = named_list[k]
			if (substr(low_rest, 1, length(nm)) == nm) {
				nextc = substr(low_rest, length(nm) + 1, 1)
				if (nextc == "" || nextc !~ /[A-Za-z0-9]/) {
					rep = named_entity(nm)
					if (rep != "") {
						out = out rep
						i += 1 + length(nm)
						if (substr(s, i, 1) == ";") i++
						decoded = 1
						break
					}
				}
			}
		}
		if (decoded) continue
		out = out "&"
		i++
	}
	return out
}

function norm_cell(s,    d) {
	d = decode_entities(s)
	d = replace_all(d, "\302\240", " ")
	sub(/^[[:space:]]+/, "", d)
	sub(/[[:space:]]+$/, "", d)
	return d
}

function leading_pipe_row(s,    t) {
	t = s
	sub(/^[[:space:]]+/, "", t)
	return (substr(t, 1, 1) == "|")
}

function stops_table(s,    t) {
	t = s
	sub(/^[[:space:]]+/, "", t)
	if (t == "") return 1
	if (substr(t, 1, 3) == "```" || substr(t, 1, 3) == "~~~") return 1
	if (substr(t, 1, 1) == "#" || substr(t, 1, 1) == ">" ||
	    substr(t, 1, 1) == "<") return 1
	if (t ~ /^[-*+][[:space:]]/) return 1
	if (t ~ /^[0-9]+[.)][[:space:]]/) return 1
	if (t ~ /^(---|\*\*\*|___)[[:space:]]*$/) return 1
	return 0
}

function has_table_pipe(s,    t, n, i, c, run, code_delim) {
	t = s
	sub(/^[[:space:]]+/, "", t)
	if (substr(t, 1, 1) == "|") return 1
	n = length(t)
	code_delim = 0
	i = 1
	while (i <= n) {
		c = substr(t, i, 1)
		if (code_delim == 0) {
			if (c == "\\" && i < n) {
				i += 2
				continue
			}
			if (c == "`") {
				run = 0
				while (i + run <= n && substr(t, i + run, 1) == "`") run++
				code_delim = run
				i += run
				continue
			}
			if (c == "|") return 1
			i++
			continue
		}
		if (c == "`") {
			run = 0
			while (i + run <= n && substr(t, i + run, 1) == "`") run++
			if (run == code_delim) code_delim = 0
			i += run
			continue
		}
		i++
	}
	return 0
}

function split_cells(s, arr,    t, n, i, c, nc, cur, ncell, code_delim, run, bs, j) {
	t = trim(s)
	n = length(t)
	if (substr(t, 1, 1) == "|") {
		t = substr(t, 2)
		n = length(t)
	}
	if (n > 0 && substr(t, n, 1) == "|") {
		bs = 0
		j = n - 1
		while (j >= 1 && substr(t, j, 1) == "\\") {
			bs++
			j--
		}
		if (bs % 2 == 0) {
			t = substr(t, 1, n - 1)
			n--
		}
	}
	ncell = 0
	cur = ""
	code_delim = 0
	i = 1
	while (i <= n) {
		c = substr(t, i, 1)
		if (code_delim == 0) {
			if (c == "\\" && i < n) {
				nc = substr(t, i + 1, 1)
				if (nc == "|") cur = cur "|"
				else cur = cur c nc
				i += 2
				continue
			}
			if (c == "`") {
				run = 0
				while (i + run <= n && substr(t, i + run, 1) == "`") run++
				cur = cur substr(t, i, run)
				code_delim = run
				i += run
				continue
			}
			if (c == "|") {
				arr[++ncell] = trim(cur)
				cur = ""
				i++
				continue
			}
			cur = cur c
			i++
			continue
		}
		if (c == "\\" && i < n && substr(t, i + 1, 1) == "|") {
			cur = cur "|"
			i += 2
			continue
		}
		if (c == "`") {
			run = 0
			while (i + run <= n && substr(t, i + run, 1) == "`") run++
			cur = cur substr(t, i, run)
			if (run == code_delim) code_delim = 0
			i += run
			continue
		}
		cur = cur c
		i++
	}
	arr[++ncell] = trim(cur)
	return ncell
}

function scan_code_tokens(s, lineno,    rest, code, name) {
	rest = s
	while (match(rest, /`[^`]*`/)) {
		code = substr(rest, RSTART, RLENGTH)
		rest = substr(rest, RSTART + RLENGTH)
		name = substr(code, 2, length(code) - 2)
		if (name ~ TEST_TOKEN_RE) print lineno "\t" name >> bare
	}
}

function extract_link_tests(text, lineno, target,    rest, code, name) {
	rest = text
	while (match(rest, /`[^`]*`/)) {
		code = substr(rest, RSTART, RLENGTH)
		rest = substr(rest, RSTART + RLENGTH)
		if (code ~ TEST_CODE_RE) {
			name = substr(code, 2, length(code) - 2)
			print lineno "\t" name "\t" target >> linked
		}
	}
}

function extract_links(line, lineno,    rest, link, p, text, target) {
	rest = line
	while (match(rest, /\[[^]]*\]\([^)]*\)/)) {
		link = substr(rest, RSTART, RLENGTH)
		rest = substr(rest, RSTART + RLENGTH)
		p = index(link, "](")
		text = substr(link, 2, p - 2)
		target = substr(link, p + 2, length(link) - p - 2)
		target = trim(target)
		if (length(target) >= 2 && substr(target, 1, 1) == "<" &&
		    substr(target, length(target), 1) == ">") {
			target = substr(target, 2, length(target) - 2)
		}
		print lineno "\t" target >> links
		extract_link_tests(text, lineno, target)
	}
}

function validate_check_cell(lineno, cell,    rest, code, tok, refs) {
	refs = 0
	rest = cell
	while (match(rest, /`[^`]*`/)) {
		code = substr(rest, RSTART, RLENGTH)
		rest = substr(rest, RSTART + RLENGTH)
		tok = substr(code, 2, length(code) - 2)
		if (tok in is_id) {
			refs++
			continue
		}
		if (tok ~ TEST_TOKEN_RE) {
			refs++
			continue
		}
		if (tok ~ /^[a-z][a-z0-9-]*$/) {
			adderr(lineno, "unknown check ID " tok)
		} else {
			adderr(lineno, "Check cell contains non-check token " tok)
		}
	}
	if (refs == 0) adderr(lineno, "Check cell has no check reference")
}

function check_sentence(lineno, sent,    rest, code, tok, has_ref) {
	if (sent !~ /[A-Za-z]/) return
	has_ref = 0
	rest = sent
	while (match(rest, /`[^`]*`/)) {
		code = substr(rest, RSTART, RLENGTH)
		rest = substr(rest, RSTART + RLENGTH)
		tok = substr(code, 2, length(code) - 2)
		if (tok in is_id) { has_ref = 1; break }
		if (tok ~ TEST_TOKEN_RE) { has_ref = 1; break }
	}
	if (!has_ref) adderr(lineno, "sentence has no check reference")
}

function check_prose_chunk(lineno, text,    n, i, c, nx, cur) {
	n = length(text)
	cur = ""
	for (i = 1; i <= n; i++) {
		c = substr(text, i, 1)
		cur = cur c
		if (c == "." || c == "!" || c == "?") {
			nx = (i < n) ? substr(text, i + 1, 1) : ""
			if (nx == "" || nx ~ /[[:space:]]/) {
				check_sentence(lineno, cur)
				cur = ""
			}
		}
	}
	if (trim(cur) != "") check_sentence(lineno, cur)
}

{
	lines[NR] = $0
}

END {
	# Mark fenced code lines; fenced code blocks are rejected (fail closed).
	in_fence = 0
	for (i = 1; i <= NR; i++) {
		if (fence_marker(lines[i])) {
			skipped[i] = 1
			if (!in_fence) {
				adderr(i, "fenced code blocks are not allowed")
				in_fence = 1
			} else {
				in_fence = 0
			}
			continue
		}
		if (in_fence) skipped[i] = 1
	}

	# Extract all Markdown links and bare backticked Test* tokens.
	for (i = 1; i <= NR; i++) {
		if (skipped[i]) continue
		line = lines[i]
		extract_links(line, i)
		stripped = line
		gsub(/\[[^]]*\]\([^)]*\)/, "", stripped)
		scan_code_tokens(stripped, i)
	}

	# Tables: every table must be Claim | Check with exactly two columns,
	# a valid separator, and non-empty cells.
	tables = 0
	claims = 0
	i = 1
	while (i <= NR) {
		if (skipped[i]) { i++; continue }
		line = lines[i]
		if (!has_table_pipe(line)) { i++; continue }
		start = i
		j = i
		while (j + 1 <= NR && !skipped[j + 1] && has_table_pipe(lines[j + 1])) j++
		if (j == start && !leading_pipe_row(lines[start])) {
			i = j + 1
			continue
		}
		while (j + 1 <= NR && !skipped[j + 1] && !stops_table(lines[j + 1])) j++
		tables++
		for (k = start; k <= j; k++) is_table[k] = 1

		hn = split_cells(lines[start], hcell)
		if (hn == 2 && tolower(norm_cell(hcell[1])) == "claim" &&
		    tolower(norm_cell(hcell[2])) == "check") {
			# header ok
		} else {
			adderr(start, "table header must be Claim | Check")
		}

		sep_ok = 0
		if (start + 1 <= j) {
			sn = split_cells(lines[start + 1], scell)
			if (sn == hn) {
				sep_ok = 1
				for (c = 1; c <= sn; c++) {
					if (scell[c] !~ /^:?-+:?$/) {
						sep_ok = 0
						break
					}
				}
			}
			if (!sep_ok) adderr(start + 1, "table separator row is missing or invalid")
		} else {
			adderr(start, "table separator row is missing or invalid")
		}

		for (r = start + 2; r <= j; r++) {
			rn = split_cells(lines[r], rcell)
			claims++
			if (rn != 2) adderr(r, sprintf("table row has %d columns, expected 2", rn))
			claim = (rn >= 1) ? norm_cell(rcell[1]) : ""
			check = (rn >= 2) ? norm_cell(rcell[2]) : ""
			if (claim == "") adderr(r, "empty Claim cell")
			if (rn >= 2 && check == "") {
				adderr(r, "empty Check cell")
			} else if (rn >= 2) {
				validate_check_cell(r, rcell[2])
			}
		}
		i = j + 1
	}

	# Prose: every sentence containing an ASCII letter must name a check.
	block = ""
	block_start = 0
	for (i = 1; i <= NR; i++) {
		if (skipped[i] || is_table[i]) {
			if (block != "") {
				check_prose_chunk(block_start, block)
				block = ""
				block_start = 0
			}
			continue
		}
		line = lines[i]
		if (trim(line) == "" || is_heading(line)) {
			if (block != "") {
				check_prose_chunk(block_start, block)
				block = ""
				block_start = 0
			}
			continue
		}
		if (is_list_item(line)) {
			if (block != "") {
				check_prose_chunk(block_start, block)
				block = ""
				block_start = 0
			}
			check_prose_chunk(i, line)
			continue
		}
		if (block == "") {
			block = line
			block_start = i
		} else {
			block = block " " line
		}
	}
	if (block != "") check_prose_chunk(block_start, block)

	printf "%d\n", claims >> stats
}
AWK

if ! awk -v links="$LINKS" -v linked="$LINKED_TESTS" -v bare="$BARE_TESTS" \
	-v errors="$DOC_ERRORS" -v stats="$STATS" -v ids="$REG_IDS" \
	-f "$TMP/parse.awk" "$DOC" >/dev/null; then
	printf 'must-not-check: failed to parse %s\n' "$DOC" >&2
	exit 2
fi

add_doc_error() {
	printf '0\t%s\t%s\n' "$1" "$2" >> "$DOC_ERRORS"
}

# Normalize a path relative to docs/ into a repo-relative path. Prints "!" when
# the path escapes the repository root or resolves to nothing.
normalize_repo_path() {
	printf 'docs/%s\n' "$1" | awk -F/ '
		{
			n = 0
			esc = 0
			for (i = 1; i <= NF; i++) {
				p = $i
				if (p == "" || p == ".") continue
				if (p == "..") {
					if (n == 0) {
						esc = 1
						break
					}
					n--
					continue
				}
				stack[++n] = p
			}
			if (esc || n == 0) {
				print "!"
				exit
			}
			out = ""
			for (i = 1; i <= n; i++) {
				out = (i == 1) ? stack[i] : out "/" stack[i]
			}
			print out
		}
	'
}

# Resolve a path physically (following directory symlinks via cd/pwd -P and
# file symlinks via readlink). Prints nothing and returns 1 on failure.
physical_path() {
	phys_target=$1
	phys_dir=$(dirname -- "$phys_target")
	phys_dir=$(CDPATH= cd -- "$phys_dir" 2>/dev/null && pwd -P) || return 1
	phys_base=$(basename -- "$phys_target")
	phys="$phys_dir/$phys_base"
	hops=0
	while [ -L "$phys" ]; do
		hops=$((hops + 1))
		if [ "$hops" -gt 40 ]; then
			return 1
		fi
		link_target=$(readlink "$phys" 2>/dev/null) || return 1
		case "$link_target" in
		/*) phys="$link_target" ;;
		*) phys="$phys_dir/$link_target" ;;
		esac
		phys_dir=$(dirname -- "$phys")
		phys_base=$(basename -- "$phys")
		phys_dir=$(CDPATH= cd -- "$phys_dir" 2>/dev/null && pwd -P) || return 1
		phys="$phys_dir/$phys_base"
	done
	printf '%s\n' "$phys"
}

path_within_root() {
	case "$1" in
	"$ROOT_PHYS"/*) return 0 ;;
	*) return 1 ;;
	esac
}

# GitHub-style heading slug check. Strips link targets, inline code/emphasis
# markers, punctuation, lowercases, and converts spaces to hyphens.
md_has_slug() {
	awk -v want="$2" '
		function trim(s) {
			sub(/^[[:space:]]+/, "", s)
			sub(/[[:space:]]+$/, "", s)
			return s
		}
		function slugify(s,    low, out, i, n, c) {
			gsub(/\]\([^)]*\)/, "", s)
			gsub(/`/, "", s)
			gsub(/\*/, "", s)
			gsub(/~/, "", s)
			gsub(/\[/, "", s)
			gsub(/\]/, "", s)
			low = tolower(s)
			out = ""
			n = length(low)
			for (i = 1; i <= n; i++) {
				c = substr(low, i, 1)
				if (c ~ /[a-z0-9 _-]/) out = out c
			}
			gsub(/ /, "-", out)
			return out
		}
		{
			line = $0
			sub(/\r$/, "", line)
			t = line
			sub(/^[[:space:]]+/, "", t)
			if (substr(t, 1, 3) == "```" || substr(t, 1, 3) == "~~~") {
				fence = !fence
				next
			}
			if (fence) next
			if (substr(line, 1, 1) != "#") next
			h = 0
			while (substr(line, h + 1, 1) == "#") h++
			if (h < 1 || h > 6) next
			rest = substr(line, h + 1)
			if (rest !~ /^[[:space:]]+/) next
			rest = trim(rest)
			sub(/[[:space:]]+#+[[:space:]]*$/, "", rest)
			rest = trim(rest)
			if (slugify(rest) == want) {
				found = 1
				exit
			}
		}
		END { exit(found ? 0 : 1) }
	' "$1"
}

# ---------------------------------------------------------------------------
# Validate Markdown inline links.
# ---------------------------------------------------------------------------
while IFS="$TAB" read -r row; do
	[ -n "$row" ] || continue
	lineno=${row%%"$TAB"*}
	target=${row#*"$TAB"}
	if [ -z "$target" ]; then
		add_doc_error "$lineno" "empty link target"
		continue
	fi
	case "$target" in
	/*)
		add_doc_error "$lineno" "link target must be repo-relative: $target"
		continue
		;;
	esac
	if printf '%s\n' "$target" | grep -Eq '^[A-Za-z][A-Za-z0-9+.-]*:'; then
		add_doc_error "$lineno" "link target must be repo-relative: $target"
		continue
	fi

	has_frag=0
	path_part=$target
	fragment=""
	case "$target" in
	*"#"*)
		has_frag=1
		path_part=${target%%#*}
		fragment=${target#*#}
		;;
	esac
	if [ -z "$path_part" ]; then
		add_doc_error "$lineno" "link target must include a file path: $target"
		continue
	fi

	is_md=0
	case "$path_part" in
	*.md) is_md=1 ;;
	esac
	if [ "$is_md" -eq 0 ] && [ "$has_frag" -eq 1 ]; then
		add_doc_error "$lineno" "fragment not allowed on non-markdown link: $target"
		continue
	fi

	norm=$(normalize_repo_path "$path_part")
	if [ "$norm" = "!" ]; then
		add_doc_error "$lineno" "link target escapes repository root: $target"
		continue
	fi
	full="$ROOT/$norm"
	if [ ! -e "$full" ]; then
		add_doc_error "$lineno" "missing link target: $path_part"
		continue
	fi
	if [ ! -f "$full" ]; then
		add_doc_error "$lineno" "link target is not a file: $path_part"
		continue
	fi
	if ! phys=$(physical_path "$full"); then
		add_doc_error "$lineno" "link target cannot be resolved: $path_part"
		continue
	fi
	if ! path_within_root "$phys"; then
		add_doc_error "$lineno" "link target escapes repository root via symlink: $target"
		continue
	fi
	if [ "$is_md" -eq 1 ] && [ "$has_frag" -eq 1 ]; then
		if [ -z "$fragment" ]; then
			add_doc_error "$lineno" "empty anchor in $path_part"
			continue
		fi
		if ! md_has_slug "$full" "$fragment"; then
			add_doc_error "$lineno" "broken anchor #$fragment in $path_part"
		fi
	fi
done < "$LINKS"

# ---------------------------------------------------------------------------
# Validate file-linked test citations.
# ---------------------------------------------------------------------------
while IFS="$TAB" read -r row; do
	[ -n "$row" ] || continue
	lineno=${row%%"$TAB"*}
	rest=${row#*"$TAB"}
	name=${rest%%"$TAB"*}
	target=${rest#*"$TAB"}

	case "$target" in
	*"#"*)
		add_doc_error "$lineno" "file-linked test citation must not have a fragment: $target"
		continue
		;;
	esac
	case "$target" in
	/*)
		add_doc_error "$lineno" "file-linked test citation must be repo-relative: $target"
		continue
		;;
	esac
	if printf '%s\n' "$target" | grep -Eq '^[A-Za-z][A-Za-z0-9+.-]*:'; then
		add_doc_error "$lineno" "file-linked test citation must be repo-relative: $target"
		continue
	fi
	if [ -z "$target" ]; then
		add_doc_error "$lineno" "file-linked test citation has an empty target"
		continue
	fi
	norm=$(normalize_repo_path "$target")
	if [ "$norm" = "!" ]; then
		add_doc_error "$lineno" "file-linked test citation escapes repository root: $target"
		continue
	fi
	case "$norm" in
	*_test.go) ;;
	*)
		add_doc_error "$lineno" "file-linked test citation must target a *_test.go file: $target"
		continue
		;;
	esac
	if [ ! -f "$ROOT/$norm" ]; then
		add_doc_error "$lineno" "linked test file not found: $norm"
		continue
	fi
	if ! phys=$(physical_path "$ROOT/$norm"); then
		add_doc_error "$lineno" "file-linked test citation cannot be resolved: $norm"
		continue
	fi
	if ! path_within_root "$phys"; then
		add_doc_error "$lineno" "file-linked test citation escapes repository root via symlink: $target"
		continue
	fi
	top=${name%%/*}
	if ! awk -F '\t' -v n="$top" -v f="$norm" \
		'$1 == n && $2 == f { found = 1 } END { exit(found ? 0 : 1) }' "$INDEX"; then
		add_doc_error "$lineno" "test $name is not declared in $norm"
	fi
done < "$LINKED_TESTS"

# ---------------------------------------------------------------------------
# Validate bare backticked Test* citations against the Go test index.
# ---------------------------------------------------------------------------
if [ -s "$BARE_TESTS" ]; then
	awk -F '\t' -v errors="$DOC_ERRORS" '
		FNR == NR { count[$1] = $2; next }
		{
			line = $1
			name = $2
			top = name
			sub(/\/.*/, "", top)
			c = count[top] + 0
			if (c == 0) {
				printf "0\t%s\t%s\n", line, "unresolved test name " name >> errors
			} else if (c > 1) {
				printf "0\t%s\t%s\n", line, "ambiguous bare test name " name " (declared " c " times; use a file-linked citation)" >> errors
			}
		}
	' "$COUNTS" "$BARE_TESTS"
fi

# ---------------------------------------------------------------------------
# Registry coverage: every cited test must be covered by a registered marker
# (exact for a Test/subtest citation; exact or <name>/ prefix for top-level).
# ---------------------------------------------------------------------------
cat "$BARE_TESTS" "$LINKED_TESTS" | awk -F '\t' 'NF >= 2 { print $1 "\t" $2 }' > "$CITATIONS"
if [ -s "$CITATIONS" ]; then
	awk -F '\t' -v errors="$DOC_ERRORS" '
		FNR == NR { marker[$1] = 1; next }
		{
			line = $1
			name = $2
			if (index(name, "/") > 0) {
				if (!(name in marker)) {
					printf "0\t%s\t%s\n", line, "subtest citation " name " requires an exact registry marker" >> errors
				}
			} else {
				found = 0
				prefix = name "/"
				for (m in marker) {
					if (m == name || index(m, prefix) == 1) {
						found = 1
						break
					}
				}
				if (!found) {
					printf "0\t%s\t%s\n", line, "test citation " name " is not covered by scripts/must-not.sh" >> errors
				}
			}
		}
	' "$REG_MARKERS" "$CITATIONS"
fi

# ---------------------------------------------------------------------------
# Report diagnostics or a single summary line.
# ---------------------------------------------------------------------------
cat "$DOC_ERRORS" "$REG_ERRORS" > "$ERRORS"
if [ -s "$ERRORS" ]; then
	LC_ALL=C sort -t "$TAB" -k1,1n -k2,2n -k3,3 "$ERRORS" | uniq |
		awk -F '\t' -v doc="$DOC_REL" -v reg="$REG_REL" '{
			if ($1 == "0") printf "%s:%s: %s\n", doc, $2, $3
			else printf "%s:%s: %s\n", reg, $2, $3
		}' >&2
	exit 1
fi

claims=$(cat "$STATS")
check_ids=$(wc -l < "$REG_IDS" | tr -d ' ')
link_count=$(wc -l < "$LINKS" | tr -d ' ')
linked_count=$(wc -l < "$LINKED_TESTS" | tr -d ' ')
bare_count=$(wc -l < "$BARE_TESTS" | tr -d ' ')
citations=$((linked_count + bare_count))
indexed=$(wc -l < "$INDEX" | tr -d ' ')
printf 'must-not-check: OK claims=%s check_ids=%s test_citations=%s links=%s indexed_tests=%s\n' \
	"$claims" "$check_ids" "$citations" "$link_count" "$indexed"
