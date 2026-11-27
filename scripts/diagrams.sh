#!/bin/sh
# Validates every Archify source of docs/diagrams (<name>.<type>.json) and
# fails when its rendered page docs/diagrams/rendered/<name>.html is not
# what the source renders to now. With --render it writes the pages.
# With --delta REF it writes, for every architecture source changed since
# REF, Archify's Architecture Delta (before, delta, after) to
# docs/diagrams/rendered/delta/, for the review of a change.
# Archify comes from scripts/docs-deps.sh (make docs-deps).
set -eu
cd "$(git rev-parse --show-toplevel)"
archify=tests/docs/archify/bin/archify.mjs
[ -f "$archify" ] || { echo "diagrams: Archify missing; run make docs-deps" >&2; exit 1; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
if [ "${1:-}" = --delta ]; then
	ref=${2:?--delta needs a git ref}
	mkdir -p docs/diagrams/rendered/delta
	for src in $(git diff --name-only "$ref" -- 'docs/diagrams/*.architecture.json'); do
		[ -e "$src" ] || continue
		name=$(basename "$src" .architecture.json)
		if git show "$ref:$src" >"$tmp/base.json" 2>/dev/null; then
			node "$archify" compare architecture "$tmp/base.json" "$src" "docs/diagrams/rendered/delta/$name.html" --json >/dev/null
			echo "diagrams: delta of $name in docs/diagrams/rendered/delta/$name.html"
		fi
	done
	exit 0
fi
bad=0
for src in docs/diagrams/*.*.json; do
	[ -e "$src" ] || continue
	base=$(basename "$src" .json)
	name=${base%.*}
	type=${base##*.}
	node "$archify" validate "$type" "$src" --json >"$tmp/v.json" 2>&1 || { cat "$tmp/v.json" >&2; echo "diagrams: $src does not validate" >&2; bad=1; continue; }
	node "$archify" render "$type" "$src" "$tmp/$name.html" >/dev/null
	if [ "${1:-}" = --render ]; then
		cp "$tmp/$name.html" "docs/diagrams/rendered/$name.html"
	elif ! cmp -s "$tmp/$name.html" "docs/diagrams/rendered/$name.html"; then
		echo "diagrams: docs/diagrams/rendered/$name.html is not current: run make diagrams" >&2
		bad=1
	fi
done
[ $bad = 0 ] && echo "diagrams: ok"
exit $bad
