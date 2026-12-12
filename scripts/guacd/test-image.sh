#!/bin/sh
# Builds testudo-guacd-test:<version>: Debian 13 with the package from
# dist/guacd and an OpenSSH server (packaging/guacd/Dockerfile.test). The
# remote session test (scripts/guacd/session-test.sh) runs on top of it:
#
#   sh scripts/guacd/session-test.sh
set -eu
root=$(cd "$(dirname "$0")/../.." && pwd)
. "$root/packaging/guacd/SOURCES"
rev=$(cat "$root/packaging/guacd/REVISION")
deb=$(ls "$root"/dist/guacd/debian-13/testudo-guacd_"$VERSION"-testudo"$rev"~debian13_*.deb 2>/dev/null | tail -1)
[ -n "$deb" ] || { sh "$root/scripts/guacd/build.sh" --target debian-13 >/dev/null; deb=$(ls "$root"/dist/guacd/debian-13/testudo-guacd_*.deb | tail -1); }
# Inside the tree: Docker reads build contexts from the repository only.
ctx=$(mktemp -d "$root/dist/guacd-test.XXXXXX")
trap 'rm -rf "$ctx"' EXIT
cp "$deb" "$ctx/testudo-guacd.deb"
cp "$root/packaging/guacd/Dockerfile.test" "$ctx/Dockerfile"
docker build -q -t "testudo-guacd-test:$VERSION-$rev" "$ctx" >/dev/null
echo "testudo-guacd-test:$VERSION-$rev"
