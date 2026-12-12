#!/bin/sh
# Builds Testudo's guacd (docs/decisions/0046-managed-guacd.md):
#
#   dist/guacd/<target>/testudo-guacd_<v>-testudo<n>~<target>_<arch>.deb
#
# The upstream tarball is checked twice before anything is built: its
# SHA-256 and its signature by the pinned key of Apache Guacamole's KEYS.
# Any mismatch stops the build.
#
# Usage: scripts/guacd/build.sh [--target debian-13]
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
pkg="$root/packaging/guacd"
. "$pkg/SOURCES"
REVISION=$(cat "$pkg/REVISION")
target=debian-13
while [ $# -gt 0 ]; do
	case "$1" in
	--target) target=$2; shift ;;
	*) echo "unknown argument $1" >&2; exit 2 ;;
	esac
	shift
done
[ -f "$pkg/Dockerfile.build.$target" ] || { echo "unknown target $target" >&2; exit 2; }

out="$root/dist/guacd/$target"
cache="$root/dist/guacd-src"
mkdir -p "$out" "$cache"
# Inside the tree: Docker may mount only paths of the repository.
work=$(mktemp -d "$root/dist/guacd-work.XXXXXX")
# The logs of a failed build stay in dist/guacd/logs.
trap 'rc=$?; [ $rc = 0 ] || { mkdir -p "$root/dist/guacd/logs"; cp "$work/out/"*.log "$root/dist/guacd/logs/" 2>/dev/null; }; rm -rf "$work"' EXIT

fetch() { # url file
	[ -s "$2" ] && return 0
	curl -fsSL --retry 3 -o "$2.part" "$1" && mv "$2.part" "$2"
}
fetch "$URL" "$cache/$TARBALL" || fetch "$MIRROR" "$cache/$TARBALL"
fetch "$URL.asc" "$cache/$TARBALL.asc" || fetch "$MIRROR.asc" "$cache/$TARBALL.asc"

# 1. SHA-256.
echo "$SHA256  $cache/$TARBALL" | sha256sum -c --quiet - ||
	{ echo "guacd: $TARBALL does not have the pinned SHA-256" >&2; exit 1; }

# 2. Signature, against the pinned key only (never the user's keyring).
# Without gpg here the build image checks it (it has gpgv).
verify=gpgv
command -v gpg >/dev/null && command -v gpgv >/dev/null || verify=image
if [ "$verify" = gpgv ]; then
	mkdir -m 700 "$work/gnupg"
	gpg --homedir "$work/gnupg" --batch -q --import "$pkg/KEYS.asc" 2>/dev/null
	gpg --homedir "$work/gnupg" --batch --export "$SIGNING_KEY" >"$work/key.gpg"
	[ -s "$work/key.gpg" ] || { echo "guacd: KEYS.asc does not hold $SIGNING_KEY" >&2; exit 1; }
	gpgv --keyring "$work/key.gpg" "$cache/$TARBALL.asc" "$cache/$TARBALL" 2>"$work/gpgv.log" ||
		{ cat "$work/gpgv.log" >&2; echo "guacd: bad signature on $TARBALL" >&2; exit 1; }
fi

image="testudo-guacd-build:$target"
BUILDKIT_PROGRESS=plain docker build -t "$image" -f "$pkg/Dockerfile.build.$target" "$pkg" >"$work/image.log" 2>&1 ||
	{ grep -E '(E:|Err:|W:|error|ERROR)' "$work/image.log" | tail -40 >&2; tail -20 "$work/image.log" >&2
	  echo "guacd: building the $target image failed (apt output above)" >&2; exit 1; }
mkdir "$work/out"
docker run --rm --network none \
	-e VERSION="$VERSION" -e REVISION="$REVISION" -e SOURCE_DATE_EPOCH="$SOURCE_DATE_EPOCH" -e TARGET="$target" \
	-e SIGNING_KEY="$SIGNING_KEY" -e VERIFY="$verify" \
	-v "$cache/$TARBALL:/src/$TARBALL:ro" -v "$cache/$TARBALL.asc:/src/$TARBALL.asc:ro" \
	-v "$pkg:/pkg:ro" -v "$here:/scripts:ro" -v "$work/out:/out" \
	"$image" sh /scripts/inside.sh

cp "$work/out/"*.deb "$out/"
ls -l "$out" | sed 1d
