#!/bin/sh
# Builds the published container image (issue #38): testudo, statically
# linked, on the netns test image's runtime (scripts/netns-image/Dockerfile,
# stage "testudo"), so it carries the daemons the stages drive and
# Testudo's FreeRADIUS. linux/amd64: the FreeRADIUS package and Traefik in
# the runtime are amd64 builds.
#
#   scripts/container-image/build.sh <image:tag> [<image:tag> ...]
#
# The version stamped into the binary is TESTUDO_VERSION (default: the
# exact tag of HEAD, else "sha-<short commit>").
set -eu
[ $# -ge 1 ] || { echo "usage: $0 <image:tag> [<image:tag> ...]" >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
rev=$(git -C "$root" rev-parse HEAD)
version=${TESTUDO_VERSION:-$(git -C "$root" describe --tags --exact-match 2>/dev/null || echo "sha-$(git -C "$root" rev-parse --short=12 HEAD)")}

deb=$(ls "$root"/dist/freeradius/debian-12/testudo-freeradius_*~debian12_*.deb 2>/dev/null | tail -1 || true)
if [ -z "$deb" ]; then
	"$root/scripts/freeradius/build.sh" --target debian-12 >/dev/null
	deb=$(ls "$root"/dist/freeradius/debian-12/testudo-freeradius_*~debian12_*.deb | tail -1)
fi
# TESTUDO_BUILD_TMP: where the build context is made (a Docker that reads
# only some folders needs one of them).
ctx=$(mktemp -d "${TESTUDO_BUILD_TMP:-${TMPDIR:-/tmp}}/testudo-image.XXXXXX")
trap 'rm -rf "$ctx"' EXIT
cp "$root/scripts/netns-image/Dockerfile" "$ctx/"
cp "$deb" "$ctx/testudo-freeradius.deb"
cp "$("$root/scripts/traefik/build.sh" --arch amd64)" "$ctx/testudo-traefik.deb"
(cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false \
	-ldflags "-s -w -X github.com/dateo/testudo/internal/engine.Version=$version" -o "$ctx/testudo" ./cmd/testudo)
tags=""
for t in "$@"; do tags="$tags -t $t"; done
# shellcheck disable=SC2086 # tags are words
docker build --target testudo --platform linux/amd64 \
	--build-arg TESTUDO_VERSION="$version" --build-arg TESTUDO_REVISION="$rev" $tags "$ctx"
# The static binary on its own (the workflow keeps it as an artifact).
if [ -n "${TESTUDO_BINARY_OUT:-}" ]; then
	cp "$ctx/testudo" "$TESTUDO_BINARY_OUT"
fi
