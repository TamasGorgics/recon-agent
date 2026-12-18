#!/bin/sh
# Offline, deterministic checker for docs/threat-model.md (M6-03).
#
# It statically verifies that:
#   - every top-level Test* citation resolves to a real `func Test...(`
#     declaration (bare names only when globally unique; file-linked citations
#     must resolve in the linked *_test.go file);
#   - every Markdown inline link is repo-relative from docs/, targets an
#     existing file, and .md anchors match a GitHub-style heading slug;
#   - every mitigation table has a valid separator, consistent columns,
#     non-empty Threat/Mitigation cells, and at least one resolved test citation
#     per data row.
#
# Exit 0 on pass (one summary line on stdout), 1 on validation failure or a
# missing document (diagnostics on stderr as docs/threat-model.md:<line>: ...),
# 2 on usage/IO error. No database, network, Go toolchain, or API key is used.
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
	printf 'threat-model-check: root is not a directory: %s\n' "$ROOT_ARG" >&2
	exit 2
fi
ROOT=$(CDPATH= cd -- "$ROOT_ARG" && pwd)
ROOT_PHYS=$(CDPATH= cd -- "$ROOT_ARG" && pwd -P)
DOC="$ROOT/docs/threat-model.md"
if [ ! -e "$DOC" ]; then
	printf 'docs/threat-model.md:0: missing document\n' >&2
	exit 1
fi
if [ ! -f "$DOC" ] || [ ! -r "$DOC" ]; then
	printf 'threat-model-check: cannot read %s\n' "$DOC" >&2
	exit 2
fi

TMP=$(mktemp -d "${TMPDIR:-/tmp}/recon-threat-model-check.XXXXXX") || {
	printf 'threat-model-check: cannot create temporary directory\n' >&2
	exit 2
}
cleanup() {
	rm -rf "$TMP"
}
trap cleanup EXIT INT TERM

TAB=$(printf '\t')
INDEX="$TMP/index.tsv"
COUNTS="$TMP/counts.tsv"
LINKS="$TMP/links.tsv"
LINKED_TESTS="$TMP/linked_tests.tsv"
BARE_TESTS="$TMP/bare_tests.tsv"
MIT_ROWS="$TMP/mit_rows.tsv"
RESOLVED="$TMP/resolved_lines.tsv"
ERRORS="$TMP/errors.tsv"
STATS="$TMP/stats.tsv"
: > "$LINKS"
: > "$LINKED_TESTS"
: > "$BARE_TESTS"
: > "$MIT_ROWS"
: > "$ERRORS"
# Sentinel line 0 keeps the resolved file non-empty for FNR==NR joins.
printf '0\n' > "$RESOLVED"

# ---------------------------------------------------------------------------
# Test index: top-level func Test... in any *_test.go, build tags ignored.
# Skip VCS metadata and local team-run artifact checkouts (untracked, not part
# of the Go module).
# ---------------------------------------------------------------------------
find "$ROOT" -type d \( -name .git -o -name .team \) -prune -o \
	-type f -name '*_test.go' -print |
	LC_ALL=C sort |
	while IFS= read -r file; do
		rel=${file#"$ROOT"/}
		awk -v rel="$rel" '
			BEGIN {
				# Lexical state carried across lines: block comment / raw string.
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
					printf "%s\t%s\n", name, rel
				}
			}
		' "$file"
	done | LC_ALL=C sort > "$INDEX"

if [ -s "$INDEX" ]; then
	awk -F '\t' '{ count[$1]++ } END {
		for (name in count) printf "%s\t%d\n", name, count[name]
	}' "$INDEX" | LC_ALL=C sort > "$COUNTS"
else
	printf '__no_tests__\t0\n' > "$COUNTS"
fi

# ---------------------------------------------------------------------------
# Parse the document once with awk: collect links, citations, table rows,
# structural diagnostics, and table counts.
# ---------------------------------------------------------------------------
cat > "$TMP/parse.awk" <<'AWK'
BEGIN {
	named_n = split("nonbreakingspace nbsp ensp emsp thinsp newline tab quot apos amp lt gt", named_list, " ")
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
		# Numeric character references (decimal or hex, semicolon optional).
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
		# Named character references with a semicolon.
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
		# Legacy named references without a semicolon (e.g. &nbsp at the end
		# of a cell), only when not followed by an alphanumeric character.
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
		if (code ~ /^`Test[A-Za-z0-9_]+`$/) {
			name = substr(code, 2, length(code) - 2)
			print lineno "\t" name >> bare
		}
	}
}

function extract_link_tests(text, lineno, target,    rest, code, name) {
	rest = text
	while (match(rest, /`[^`]*`/)) {
		code = substr(rest, RSTART, RLENGTH)
		rest = substr(rest, RSTART + RLENGTH)
		if (code ~ /^`Test[A-Za-z0-9_]+`$/) {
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
		# Any link text containing backticked Test* names must resolve
		# every named test in the linked file (suffixes/prose allowed).
		extract_link_tests(text, lineno, target)
	}
}

{
	lines[NR] = $0
}

END {
	in_fence = 0
	for (i = 1; i <= NR; i++) {
		line = lines[i]
		if (fence_marker(line)) {
			in_fence = !in_fence
			scan_code_tokens(line, i)
			continue
		}
		if (!in_fence) extract_links(line, i)
		stripped = line
		gsub(/\[[^]]*\]\([^)]*\)/, "", stripped)
		scan_code_tokens(stripped, i)
	}

	tables = 0
	mit_tables = 0
	mit_row_count = 0
	in_fence = 0
	i = 1
	while (i <= NR) {
		line = lines[i]
		if (fence_marker(line)) {
			in_fence = !in_fence
			i++
			continue
		}
		if (in_fence || !has_table_pipe(line)) {
			i++
			continue
		}
		start = i
		j = i
		while (j + 1 <= NR && !fence_marker(lines[j + 1]) && has_table_pipe(lines[j + 1])) {
			j++
		}
		# A single pipe-less line is prose, not a table; a lone row that
		# starts with a leading pipe is still a malformed table.
		if (j == start && !leading_pipe_row(lines[start])) {
			i = j + 1
			continue
		}
		# GFM table rows continue until a blank line or a new block-level
		# construct, even when a malformed row omits its pipes.
		while (j + 1 <= NR && !fence_marker(lines[j + 1]) && !stops_table(lines[j + 1])) {
			j++
		}
		tables++
		hn = split_cells(lines[start], hcell)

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
			if (!sep_ok) {
				printf "%d\ttable separator row is missing or invalid\n", start + 1 >> errors
			}
		} else {
			printf "%d\ttable separator row is missing or invalid\n", start >> errors
		}

		mit_idx = 0
		threat_idx = 0
		for (c = 1; c <= hn; c++) {
			lc = tolower(norm_cell(hcell[c]))
			if (mit_idx == 0 && index(lc, "mitigation") > 0) mit_idx = c
			if (threat_idx == 0 && index(lc, "threat") > 0) threat_idx = c
		}
		is_mit = (mit_idx > 0)
		if (is_mit) {
			mit_tables++
			if (threat_idx == 0) {
				printf "%d\tmitigation table has no Threat header\n", start >> errors
			}
		}

		for (r = start + 2; r <= j; r++) {
			rn = split_cells(lines[r], rcell)
			if (rn != hn) {
				printf "%d\ttable row has %d columns, expected %d\n", r, rn, hn >> errors
			}
			if (is_mit) {
				mit_row_count++
				print r >> mit_rows
				if (threat_idx > 0 && (threat_idx > rn || norm_cell(rcell[threat_idx]) == "")) {
					printf "%d\tempty Threat cell\n", r >> errors
				}
				if (mit_idx > rn || norm_cell(rcell[mit_idx]) == "") {
					printf "%d\tempty Mitigation cell\n", r >> errors
				}
			}
		}
		i = j + 1
	}

	printf "%d\t%d\t%d\n", tables, mit_tables, mit_row_count >> stats
}
AWK

if ! awk -v links="$LINKS" -v linked="$LINKED_TESTS" -v bare="$BARE_TESTS" \
	-v mit_rows="$MIT_ROWS" -v errors="$ERRORS" -v stats="$STATS" \
	-f "$TMP/parse.awk" "$DOC" >/dev/null; then
	printf 'threat-model-check: failed to parse %s\n' "$DOC" >&2
	exit 2
fi

add_error() {
	printf '%s\t%s\n' "$1" "$2" >> "$ERRORS"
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
while IFS= read -r row; do
	[ -n "$row" ] || continue
	lineno=${row%%"$TAB"*}
	target=${row#*"$TAB"}
	if [ -z "$target" ]; then
		add_error "$lineno" "empty link target"
		continue
	fi
	case "$target" in
	/*)
		add_error "$lineno" "link target must be repo-relative: $target"
		continue
		;;
	esac
	if printf '%s\n' "$target" | grep -Eq '^[A-Za-z][A-Za-z0-9+.-]*:'; then
		add_error "$lineno" "link target must be repo-relative: $target"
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
		add_error "$lineno" "link target must include a file path: $target"
		continue
	fi

	is_md=0
	case "$path_part" in
	*.md) is_md=1 ;;
	esac
	if [ "$is_md" -eq 0 ] && [ "$has_frag" -eq 1 ]; then
		add_error "$lineno" "fragment not allowed on non-markdown link: $target"
		continue
	fi

	norm=$(normalize_repo_path "$path_part")
	if [ "$norm" = "!" ]; then
		add_error "$lineno" "link target escapes repository root: $target"
		continue
	fi
	full="$ROOT/$norm"
	if [ ! -e "$full" ]; then
		add_error "$lineno" "missing link target: $path_part"
		continue
	fi
	if [ ! -f "$full" ]; then
		add_error "$lineno" "link target is not a file: $path_part"
		continue
	fi
	if ! phys=$(physical_path "$full"); then
		add_error "$lineno" "link target cannot be resolved: $path_part"
		continue
	fi
	if ! path_within_root "$phys"; then
		add_error "$lineno" "link target escapes repository root via symlink: $target"
		continue
	fi
	if [ "$is_md" -eq 1 ] && [ "$has_frag" -eq 1 ]; then
		if [ -z "$fragment" ]; then
			add_error "$lineno" "empty anchor in $path_part"
			continue
		fi
		if ! md_has_slug "$full" "$fragment"; then
			add_error "$lineno" "broken anchor #$fragment in $path_part"
		fi
	fi
done < "$LINKS"

# ---------------------------------------------------------------------------
# Validate file-linked test citations.
# ---------------------------------------------------------------------------
while IFS= read -r row; do
	[ -n "$row" ] || continue
	lineno=${row%%"$TAB"*}
	rest=${row#*"$TAB"}
	name=${rest%%"$TAB"*}
	target=${rest#*"$TAB"}

	case "$target" in
	*"#"*)
		add_error "$lineno" "file-linked test citation must not have a fragment: $target"
		continue
		;;
	esac
	case "$target" in
	/*)
		add_error "$lineno" "file-linked test citation must be repo-relative: $target"
		continue
		;;
	esac
	if printf '%s\n' "$target" | grep -Eq '^[A-Za-z][A-Za-z0-9+.-]*:'; then
		add_error "$lineno" "file-linked test citation must be repo-relative: $target"
		continue
	fi
	if [ -z "$target" ]; then
		add_error "$lineno" "file-linked test citation has an empty target"
		continue
	fi
	norm=$(normalize_repo_path "$target")
	if [ "$norm" = "!" ]; then
		add_error "$lineno" "file-linked test citation escapes repository root: $target"
		continue
	fi
	case "$norm" in
	*_test.go) ;;
	*)
		add_error "$lineno" "file-linked test citation must target a *_test.go file: $target"
		continue
		;;
	esac
	if [ ! -f "$ROOT/$norm" ]; then
		add_error "$lineno" "linked test file not found: $norm"
		continue
	fi
	if ! phys=$(physical_path "$ROOT/$norm"); then
		add_error "$lineno" "file-linked test citation cannot be resolved: $norm"
		continue
	fi
	if ! path_within_root "$phys"; then
		add_error "$lineno" "file-linked test citation escapes repository root via symlink: $target"
		continue
	fi
	if awk -F '\t' -v n="$name" -v f="$norm" '
		$1 == n && $2 == f { found = 1 }
		END { exit(found ? 0 : 1) }
	' "$INDEX"; then
		printf '%s\n' "$lineno" >> "$RESOLVED"
	else
		add_error "$lineno" "test $name is not declared in $norm"
	fi
done < "$LINKED_TESTS"

# ---------------------------------------------------------------------------
# Validate bare backticked Test* tokens (unique names only).
# ---------------------------------------------------------------------------
if [ -s "$BARE_TESTS" ]; then
	awk -F '\t' -v errors="$ERRORS" -v resolved="$RESOLVED" '
		FNR == NR { count[$1] = $2; next }
		{
			line = $1
			name = $2
			c = count[name] + 0
			if (c == 0) {
				print line "\tunresolved test name " name >> errors
			} else if (c > 1) {
				print line "\tambiguous bare test name " name " (declared " c " times; use a file-linked citation)" >> errors
			} else {
				print line >> resolved
			}
		}
	' "$COUNTS" "$BARE_TESTS"
fi

# ---------------------------------------------------------------------------
# Every mitigation data row needs at least one resolved test citation.
# ---------------------------------------------------------------------------
if [ -s "$MIT_ROWS" ]; then
	awk -F '\t' -v errors="$ERRORS" '
		FNR == NR { ok[$1] = 1; next }
		{
			if (!($1 in ok)) {
				printf "%d\tmitigation row has no resolved test citation\n", $1 >> errors
			}
		}
	' "$RESOLVED" "$MIT_ROWS"
fi

# ---------------------------------------------------------------------------
# Report diagnostics or a single summary line.
# ---------------------------------------------------------------------------
if [ -s "$ERRORS" ]; then
	LC_ALL=C sort -t "$TAB" -k1,1n -k2,2 "$ERRORS" | uniq |
		awk -F '\t' '{ printf "docs/threat-model.md:%s: %s\n", $1, $2 }' >&2
	exit 1
fi

stats_row=$(cat "$STATS")
tables=$(printf '%s\n' "$stats_row" | awk -F '\t' '{ print $1 + 0 }')
mit_tables=$(printf '%s\n' "$stats_row" | awk -F '\t' '{ print $2 + 0 }')
mit_rows=$(printf '%s\n' "$stats_row" | awk -F '\t' '{ print $3 + 0 }')
link_count=$(wc -l < "$LINKS" | tr -d ' ')
linked_count=$(wc -l < "$LINKED_TESTS" | tr -d ' ')
bare_count=$(wc -l < "$BARE_TESTS" | tr -d ' ')
indexed=$(wc -l < "$INDEX" | tr -d ' ')
citations=$((linked_count + bare_count))
printf 'threat-model-check: OK tables=%s mitigation_tables=%s mitigation_rows=%s links=%s test_citations=%s indexed_tests=%s\n' \
	"$tables" "$mit_tables" "$mit_rows" "$link_count" "$citations" "$indexed"
