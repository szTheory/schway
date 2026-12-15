#!/bin/sh
# Run one shard of the Go suite and record its evidence.
#
# usage: shard-go-tests.sh MODE INDEX COUNT OUTDIR
#   MODE   test or race
#   INDEX  1-based shard number, 1 <= INDEX <= COUNT
#   COUNT  number of shards
#   OUTDIR directory outside the repository that receives the artifacts
#
# Assignment: every listed session test and every non-session package is one
# item with a weight in milliseconds. Items are dealt heaviest first, each to the
# shard with the lowest load so far (ties: test before package, then name in byte
# order, then the lowest shard index); pinned names (NAME:SHARD words in
# SHARD_PINS, default none) are placed first and count toward their shard's load.
# Weights come from the weights file, SHARD_WEIGHTS when set, else
# scripts/ci/shard-weights-MODE.txt. One entry per line, blanks and # comments
# ignored:
#   test NAME SECONDS | package REL SECONDS | default test SECONDS |
#   default package SECONDS | package_factor F
# Defaults: test 0.2, package 5, package_factor 0.6 (packages share cores, so a
# package weighs factor times its seconds). Names that are not listed are ignored.
# With SHARD_PLAN_ONLY set, only the assignment is computed and written.
# scripts/check-go-shards.sh reads the artifacts and refuses any run that
# dropped, doubled or newly skipped a test.
set -eu

session_rel=internal/compiler/session

# Hand pins; weighted dealing replaces the single pin the sorted-position deal needed.
pins=${SHARD_PINS-}

refuse() {
	echo "shard run: status=fail reason=$1" >&2
	[ "$#" -lt 2 ] || echo "shard run: detail=$2" >&2
	exit 1
}

[ "$#" -eq 4 ] || refuse bad_usage "usage: shard-go-tests.sh MODE INDEX COUNT OUTDIR"
mode=$1
index=$2
count=$3
outdir=$4

case "$mode" in
	test | race) ;;
	*) refuse bad_mode "$mode" ;;
esac
case "$index" in
	'' | *[!0-9]*) refuse bad_index "$index" ;;
esac
case "$count" in
	'' | *[!0-9]*) refuse bad_count "$count" ;;
esac
[ "$count" -ge 1 ] && [ "$index" -ge 1 ] && [ "$index" -le "$count" ] ||
	refuse bad_index "index $index of count $count"

root=$(CDPATH= cd "$(dirname "$0")/.." && pwd -P)
mkdir -p "$outdir"
out=$(CDPATH= cd "$outdir" && pwd -P)
case "$out" in
	"$root" | "$root"/*) refuse outdir_inside_repo "$out" ;;
esac
cd "$root"
checker="$root/scripts/check-go-shards.sh"

module=$(go list -m)
session_pkg=$(go list "./$session_rel")

# (1) discovery: the Go tool's own listing, identifiers only, byte-sorted. A
# name may be listed twice because the package and its external test package
# (session_test) each define it; one -run selector runs both, and the checker
# keeps a failure of either, so the name is dealt once (sort -u).
go test -list . "./$session_rel" >"$out/raw-list.txt"
grep -E '^(Test|Fuzz|Example)[A-Za-z0-9_]*$' "$out/raw-list.txt" | LC_ALL=C sort -u >"$out/list.txt" || true
[ -s "$out/list.txt" ] || refuse empty_list "no tests listed for $session_rel"

# (2) pins.
: >"$out/pinned.txt"
for pin in $pins; do
	pin_name=${pin%%:*}
	pin_shard=${pin#*:}
	case "$pin_shard" in
		'' | *[!0-9]* | "$pin") refuse bad_pin "$pin" ;;
	esac
	[ "$pin_shard" -ge 1 ] && [ "$pin_shard" -le "$count" ] || refuse bad_pin "$pin"
	grep -qx "$pin_name" "$out/list.txt" || refuse unknown_pin "$pin_name"
	printf '%s %s\n' "$pin_name" "$pin_shard" >>"$out/pinned.txt"
done

# (3) weights, then the deal. Every shard computes the full assignment and keeps
# its own part, so the parts are disjoint and total by construction.
weights=${SHARD_WEIGHTS-}
[ -n "$weights" ] || weights="$root/scripts/ci/shard-weights-$mode.txt"
[ -f "$weights" ] && [ -r "$weights" ] || refuse weights_missing "$weights"
awk -v f="$weights" '
	function bad(n) { printf "%s:%d\n", f, n > "/dev/stderr"; exit 1 }
	function num(s) { return s ~ /^[0-9]+(\.[0-9]+)?$/ }
	function ms(s) { return int(s * 1000 + 0.5) }
	{
		line = $0
		sub(/^[ \t]+/, "", line)
		sub(/[ \t\r]+$/, "", line)
		if (line == "" || line ~ /^#/) next
		c = split(line, w, /[ \t]+/)
		if (w[1] == "package_factor") {
			if (c != 2 || !num(w[2]) || ("factor" in seen)) bad(FNR)
			seen["factor"] = 1
			print "factor", w[2]
		} else if (w[1] == "default") {
			if (c != 3 || (w[2] != "test" && w[2] != "package") || !num(w[3])) bad(FNR)
			k = "default " w[2]
			if (k in seen) bad(FNR)
			seen[k] = 1
			print "default", w[2], ms(w[3])
		} else if (w[1] == "test" || w[1] == "package") {
			if (c != 3 || !num(w[3])) bad(FNR)
			k = w[1] " " w[2]
			if (k in seen) bad(FNR)
			seen[k] = 1
			print w[1], w[2], ms(w[3])
		} else bad(FNR)
	}
' "$weights" >"$out/weights.norm" 2>"$out/weights.err" || refuse bad_weights "$(cat "$out/weights.err")"

go list ./... >"$out/all-packages.txt"

# items: weight(ms) kind(0 test, 1 package) name; heaviest first.
awk -v module="$module" -v session="$session_pkg" -v nf="$out/weights.norm" -v lf="$out/list.txt" '
	FILENAME == nf {
		if ($1 == "factor") factor = $2
		else if ($1 == "default") def[$2] = $3
		else wt[$1 SUBSEP $2] = $3
		next
	}
	FILENAME == lf {
		w = (("test" SUBSEP $1) in wt) ? wt["test" SUBSEP $1] : ("test" in def ? def["test"] : 200)
		printf "%012d 0 %s\n", w, $1
		next
	}
	{
		if ($1 == "" || $1 == session) next
		rel = ($1 == module) ? "." : substr($1, length(module) + 2)
		w = (("package" SUBSEP rel) in wt) ? wt["package" SUBSEP rel] : ("package" in def ? def["package"] : 5000)
		f = (factor == "") ? 0.6 : factor + 0
		printf "%012d 1 %s\n", int(w * f + 0.5), $1
	}
' "$out/weights.norm" "$out/list.txt" "$out/all-packages.txt" | LC_ALL=C sort -k1,1r -k2,2 -k3,3 >"$out/items.txt"

awk -v n="$count" -v i="$index" -v pf="$out/pinned.txt" -v ta="$out/assigned.raw" -v tp="$out/packages.raw" '
	FILENAME == pf { pin[$1] = $2; next }
	{ m++; w[m] = $1 + 0; kind[m] = $2; name[m] = $3 }
	END {
		printf "" > ta
		printf "" > tp
		for (s = 1; s <= n; s++) load[s] = 0
		for (k = 1; k <= m; k++)
			if (kind[k] == 0 && (name[k] in pin)) { owner[k] = pin[name[k]]; load[owner[k]] += w[k] }
		for (k = 1; k <= m; k++) {
			if (k in owner) continue
			best = 1
			for (s = 2; s <= n; s++) if (load[s] < load[best]) best = s
			owner[k] = best
			load[best] += w[k]
		}
		for (k = 1; k <= m; k++)
			if (owner[k] == i) print name[k] > (kind[k] == 0 ? ta : tp)
	}
' "$out/pinned.txt" "$out/items.txt"
LC_ALL=C sort "$out/assigned.raw" >"$out/assigned.txt"
LC_ALL=C sort "$out/packages.raw" >"$out/packages.txt"
[ -s "$out/assigned.txt" ] || refuse empty_assignment "shard $index of $count holds no session test"

if [ -n "${SHARD_PLAN_ONLY-}" ]; then
	echo "shard plan: mode=$mode shard=$index/$count tests=$(wc -l <"$out/assigned.txt" | tr -d ' ') packages=$(wc -l <"$out/packages.txt" | tr -d ' ') weights=$weights"
	exit 0
fi

# (4) mode flags.
if [ "$mode" = test ]; then
	GOFLAGS=-timeout=20m
	export GOFLAGS
	set -- -count=1 -json
else
	set -- -race -timeout=30m -count=1 -json
fi

# (5) run. Never pipe go test: each status is kept and both runs always happen.
pattern=$(paste -sd'|' - <"$out/assigned.txt")
session_exit=0
go test "$@" -run "^($pattern)\$" "./$session_rel" >"$out/session.jsonl" 2>"$out/session.stderr" || session_exit=$?
packages_exit=0
: >"$out/packages.jsonl"
: >"$out/packages.stderr"
if [ -s "$out/packages.txt" ]; then
	packages=$(cat "$out/packages.txt")
	# shellcheck disable=SC2086
	go test "$@" $packages >"$out/packages.jsonl" 2>"$out/packages.stderr" || packages_exit=$?
fi

# (6) short human summary and stderr tails.
sh "$checker" summarize "$out/session.jsonl" "$out/packages.jsonl" || true
for name in session.stderr packages.stderr; do
	if [ -s "$out/$name" ]; then
		echo "--- $name (tail) ---"
		tail -n 40 "$out/$name"
	fi
done

# (7) meta.json
case "$(uname -s)" in
	Linux) host=linux ;;
	Darwin) host=macos ;;
	*) host=$(uname -s | tr 'A-Z' 'a-z') ;;
esac
sha=$(git -C "$root" rev-parse HEAD 2>/dev/null || true)
printf '{"os":"%s","mode":"%s","index":%s,"count":%s,"module":"%s","sha":"%s","session_exit":%s,"packages_exit":%s}\n' \
	"$host" "$mode" "$index" "$count" "$module" "$sha" "$session_exit" "$packages_exit" >"$out/meta.json"

if [ "$session_exit" -ne 0 ] || [ "$packages_exit" -ne 0 ]; then
	echo "shard run: status=fail reason=go_test_failed detail=session_exit=$session_exit packages_exit=$packages_exit" >&2
	exit 1
fi
echo "shard run: status=pass os=$host mode=$mode shard=$index/$count tests=$(wc -l <"$out/assigned.txt" | tr -d ' ') packages=$(wc -l <"$out/packages.txt" | tr -d ' ')"
