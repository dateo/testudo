#!/bin/sh
# Builds Testudo's FreeRADIUS twice and fails unless both builds are
# byte-identical (ADR R1): the package, its manifest and its SBOM.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
target=ubuntu-24.04
prev=
for a in "$@"; do case "$prev:$a" in --target:*) target=$a ;; esac; prev=$a; done
out=$(cd "$here/../.." && pwd)/dist/freeradius/$target
sums() { (cd "$out" && sha256sum ./*.deb ./*.manifest.json ./*.cdx.json ./*.source.tar); }
"$here/build.sh" "$@" >/dev/null
a=$(sums)
"$here/build.sh" "$@" >/dev/null
b=$(sums)
if [ "$a" != "$b" ]; then
	echo "freeradius: the two builds differ" >&2
	printf '%s\n---\n%s\n' "$a" "$b" >&2
	exit 1
fi
echo "$a"
echo "reproducible"
