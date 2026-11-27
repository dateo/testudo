#!/bin/sh
# Coverage of the unit tests, merged with the real-kernel suite's when it
# ran with TESTUDO_COVERDIR (scripts/netns-tests.sh), checked against
# docs/development/testing/coverage-gates.txt (docs/testing/adr-testing.md, T3).
#
#   scripts/coverage-gate.sh            run the unit tests, merge, check
#   scripts/coverage-gate.sh --record   also write today's figures into the
#                                       recorded column
#   COVERAGE_OUT=dir                    keep the data and the profile there
#   COVERAGE_SKIP_UNIT=1                reuse COVERAGE_OUT/unit
set -eu
cd "$(git rev-parse --show-toplevel)"
record=""
[ "${1:-}" = "--record" ] && record=1
out=${COVERAGE_OUT:-$(mktemp -d)}
mkdir -p "$out/unit"
mod=$(go list -m)

if [ -z "${COVERAGE_SKIP_UNIT:-}" ]; then
	rm -rf "$out/unit" && mkdir -p "$out/unit"
	go test -count=1 -cover ./... -args -test.gocoverdir="$out/unit" >"$out/unit.log" 2>&1 || {
		tail -40 "$out/unit.log" >&2
		echo "coverage-gate: the unit tests failed" >&2
		exit 1
	}
fi
inputs="$out/unit"
if [ -n "${TESTUDO_COVERDIR:-}" ] && [ -d "$TESTUDO_COVERDIR" ] && [ -n "$(ls -A "$TESTUDO_COVERDIR" 2>/dev/null)" ]; then
	inputs="$inputs,$TESTUDO_COVERDIR"
	echo "coverage-gate: merging the real-kernel suite's coverage ($TESTUDO_COVERDIR)"
fi

# Per package, and the total over the merged profile.
go tool covdata percent -i="$inputs" | sed "s#^\t*$mod/##; s#^$mod/##" >"$out/packages.txt"
go tool covdata textfmt -i="$inputs" -o "$out/coverage.out"
total=$(go tool cover -func="$out/coverage.out" | awk '/^total:/ { sub("%", "", $3); print $3 }')
echo "total $total %"

fail=0
tmp=$(mktemp)
while IFS= read -r line; do
	case "$line" in '#'* | '') echo "$line" >>"$tmp"; continue ;; esac
	set -- $line
	what=$1 gate=$2 mode=$3 rec=$4
	if [ "$what" = total ]; then
		got=$total
	else
		got=$(awk -v p="$what" '$1 == p { for (i = 1; i <= NF; i++) if ($i ~ /%$/) { sub("%", "", $i); print $i } }' "$out/packages.txt" | head -1)
		[ -n "$got" ] || got=0.0
	fi
	verdict=$(awk -v g="$got" -v gate="$gate" -v mode="$mode" -v rec="$rec" 'BEGIN {
		if (mode == "enforced") { print (g + 0 >= gate + 0) ? "ok" : "FAIL"; exit }
		if (g + 0 < rec - 1) { print "FAIL"; exit }
		print (g + 0 >= gate + 0) ? "met" : "ok" }')
	case "$verdict" in
	FAIL) fail=1; echo "FAIL $what: $got % (gate $gate %, $mode, recorded $rec %)" ;;
	met) echo "met  $what: $got % reaches the gate of $gate %: switch it to enforced" ;;
	*) echo "ok   $what: $got % (gate $gate %, $mode)" ;;
	esac
	if [ -n "$record" ]; then printf '%-28s %3s  %-8s  %s\n' "$what" "$gate" "$mode" "$got" >>"$tmp"; else echo "$line" >>"$tmp"; fi
done <docs/development/testing/coverage-gates.txt
[ -n "$record" ] && cp "$tmp" docs/development/testing/coverage-gates.txt
rm -f "$tmp"
echo "coverage-gate: profile $out/coverage.out, per package $out/packages.txt"
exit $fail
