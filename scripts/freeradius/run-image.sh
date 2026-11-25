#!/bin/sh
# Builds testudo-freeradius-run:<version>: Ubuntu 24.04 with the package
# from dist/freeradius installed. The radrender check test uses it
# (TESTUDO_FREERADIUS_IMAGE).
set -eu
target=${1:-ubuntu-24.04}
root=$(cd "$(dirname "$0")/../.." && pwd)
. "$root/packaging/freeradius/SOURCES"
rev=$(cat "$root/packaging/freeradius/REVISION")
deb=$(ls "$root"/dist/freeradius/"$target"/testudo-freeradius_"$VERSION"-testudo"$rev"~*_*.deb)
ctx=$(mktemp -d)
trap 'rm -rf "$ctx"' EXIT
cp "$deb" "$ctx/testudo-freeradius.deb"
cp "$root/packaging/freeradius/Dockerfile.run" "$ctx/Dockerfile"
docker build -q -t "testudo-freeradius-run:$VERSION-$rev" "$ctx" >/dev/null
echo "testudo-freeradius-run:$VERSION-$rev"
