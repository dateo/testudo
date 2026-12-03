#!/bin/sh
# Downloads the Go modules (docgen reads their licences from the module
# cache for the technology concepts), then fetches Archify
# (https://github.com/tt-a1i/archify, Apache-2.0) at a pinned commit into
# tests/docs/archify for scripts/diagrams.sh. The npm package named
# "archify" is another project; this one is not on npm.
set -eu
cd "$(git rev-parse --show-toplevel)"
go mod download
commit=d6b0f71f25a3337ed2fcd09c973cacf67be7baba
dir=tests/docs/archify
[ -f "$dir/.commit" ] && [ "$(cat "$dir/.commit")" = "$commit" ] && exit 0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://codeload.github.com/tt-a1i/archify/tar.gz/$commit" | tar -xz -C "$tmp"
rm -rf "$dir"
mkdir -p "$(dirname "$dir")"
mv "$tmp"/archify-*/archify "$dir"
echo "$commit" > "$dir/.commit"
node "$dir/bin/archify.mjs" doctor >/dev/null
echo "archify $commit in $dir"
