#!/bin/sh
# Builds the netns test image (testudo-netns:12) with Testudo's FreeRADIUS
# for Debian 12, Testudo's Traefik and Testudo's SPIRE in it. FreeRADIUS is
# built first when it is missing; Traefik and SPIRE always (they are only
# checked and packed).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
deb=$(ls "$root"/dist/freeradius/debian-12/testudo-freeradius_*~debian12_*.deb 2>/dev/null | tail -1 || true)
if [ -z "$deb" ]; then
	"$root/scripts/freeradius/build.sh" --target debian-12 >/dev/null
	deb=$(ls "$root"/dist/freeradius/debian-12/testudo-freeradius_*~debian12_*.deb | tail -1)
fi
ctx=$(mktemp -d)
trap 'rm -rf "$ctx"' EXIT
cp "$here/Dockerfile" "$ctx/"
cp "$deb" "$ctx/testudo-freeradius.deb"
cp "$("$root/scripts/traefik/build.sh" --arch amd64)" "$ctx/testudo-traefik.deb"
cp "$("$root/scripts/spire/build.sh" --arch amd64)" "$ctx/testudo-spire.deb"
docker build --target runtime -t "${1:-testudo-netns:12}" "$ctx"
