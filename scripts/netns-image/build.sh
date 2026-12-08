#!/bin/sh
# Builds the netns test image (testudo-netns:12) with Testudo's FreeRADIUS
# for Debian 12 in it. The package is built first when it is missing.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
deb=$(ls "$root"/dist/freeradius/debian-12/testudo-freeradius_*~debian12_*.deb 2>/dev/null | tail -1 || true)
if [ -z "$deb" ]; then
	"$root/scripts/freeradius/build.sh" --target debian-12 >/dev/null
	deb=$(ls "$root"/dist/freeradius/debian-12/testudo-freeradius_*~debian12_*.deb | tail -1)
fi
# The build context lies under dist/ (git-ignored), inside the repository,
# for a Docker daemon that reads only the repository's files.
mkdir -p "$root/dist"
ctx=$(mktemp -d "$root/dist/netns-image.XXXXXX")
trap 'rm -rf "$ctx"' EXIT
cp "$here/Dockerfile" "$ctx/"
cp "$deb" "$ctx/testudo-freeradius.deb"
docker build --target runtime -t "${1:-testudo-netns:12}" "$ctx"
