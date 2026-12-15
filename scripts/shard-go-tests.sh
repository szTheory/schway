#!/bin/sh
# Run one shard of the Go suite and record its evidence.
#
# usage: shard-go-tests.sh MODE INDEX COUNT OUTDIR
#   MODE   test or race
#   INDEX  1-based shard number, 1 <= INDEX <= COUNT
#   COUNT  number of shards
#   OUTDIR directory outside the repository that receives the artifacts
#
# The session package is split by sorted position of its top-level tests, after
# the pinned names (NAME:SHARD words in pins below, or in SHARD_PINS when set,
# an empty value meaning no pins) are placed on their shard. Every
# other package is dealt to exactly one shard (heavy packages to shard 1, the
# rest round-robin over shards 2..COUNT). scripts/check-go-shards.sh reads the
# artifacts and refuses any run that dropped, doubled or newly skipped a test.
set -eu

session_rel=internal/compiler/session

# Measured in 43-PROFILE.md: the slowest session test, pinned to the lighter half.
pins=${SHARD_PINS-TestPhase36EngineCallMutationControls:1}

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

# (2) this shard's session names: pinned names first, the rest by 1-based
# sorted position among the unpinned names.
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
awk -v n="$count" -v i="$index" -v pf="$out/pinned.txt" '
	FILENAME == pf { pin[$1] = $2; next }
	($1 in pin) { if (pin[$1] == i) print $1; next }
	{ if (k++ % n == i - 1) print $1 }
' "$out/pinned.txt" "$out/list.txt" >"$out/assigned.txt"

# (3) package partition, total by construction.
go list ./... >"$out/all-packages.txt"
: >"$out/packages.txt"
q=0
while IFS= read -r pkg; do
	[ -n "$pkg" ] || continue
	[ "$pkg" != "$session_pkg" ] || continue
	case "$pkg" in
		"$module/cmd/schway" | "$module/internal/compiler/syntax" | "$module/internal/compiler/check")
			target=1
			;;
		*)
			if [ "$count" -eq 1 ]; then
				target=1
			else
				target=$((2 + q % (count - 1)))
				q=$((q + 1))
			fi
			;;
	esac
	if [ "$target" -eq "$index" ]; then
		printf '%s\n' "$pkg" >>"$out/packages.txt"
	fi
done <"$out/all-packages.txt"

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
