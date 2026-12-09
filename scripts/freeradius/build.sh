#!/bin/sh
# Builds Testudo's FreeRADIUS (ADR R1 in docs/design/nac/adr-nac.md):
#
#   dist/freeradius/<target>/testudo-freeradius_<v>-testudo<n>~<target>_<arch>.deb
#   dist/freeradius/<target>/testudo-freeradius_<v>-testudo<n>.cdx.json   (SBOM)
#   dist/freeradius/<target>/testudo-freeradius_<v>-testudo<n>.manifest.json
#   dist/freeradius/<target>/testudo-freeradius_<v>-testudo<n>.source.tar  (GPL source)
#
# The upstream tarball is checked three ways before anything is built:
# its SHA-256, its signature by the pinned packages@freeradius.org key, and
# (with --check-tag, as CI does) its tree against the signed git tag.
# Any mismatch stops the build.
#
# Usage: scripts/freeradius/build.sh [--check-tag] [--target ubuntu-24.04|debian-12|debian-13]
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
pkg="$root/packaging/freeradius"
. "$pkg/SOURCES"
REVISION=$(cat "$pkg/REVISION")
check_tag=0
target=ubuntu-24.04
while [ $# -gt 0 ]; do
	case "$1" in
	--check-tag) check_tag=1 ;;
	--target) target=$2; shift ;;
	*) echo "unknown argument $1" >&2; exit 2 ;;
	esac
	shift
done
# Targets: Ubuntu 24.04 (the lab's), Debian 12 (Testudo's floor, the
# netns test image) and Debian 13 (the appliance's, packaging/appliance).
# Each has its build image, lock file and manifest.
[ -f "$pkg/Dockerfile.build.$target" ] || { echo "unknown target $target" >&2; exit 2; }

out="$root/dist/freeradius/$target"
cache="$root/dist/freeradius-src"
mkdir -p "$out" "$cache"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fetch() { # url file
	[ -s "$2" ] && return 0
	curl -fsSL --retry 3 -o "$2.part" "$1" && mv "$2.part" "$2"
}
fetch "$URL" "$cache/$TARBALL" || fetch "$MIRROR" "$cache/$TARBALL"
fetch "$URL.sig" "$cache/$TARBALL.sig"

# 1. SHA-256.
echo "$SHA256  $cache/$TARBALL" | sha256sum -c --quiet - ||
	{ echo "freeradius: $TARBALL does not have the pinned SHA-256" >&2; exit 1; }

# 2. Signature, against the pinned key only (never the user's keyring).
mkdir -m 700 "$work/gnupg"
gpg --homedir "$work/gnupg" --batch -q --import "$pkg/KEYS.asc" 2>/dev/null
fpr=$(gpg --homedir "$work/gnupg" --batch --with-colons --fingerprint | awk -F: '$1=="fpr"{print $10; exit}')
[ "$fpr" = "$SIGNING_KEY" ] ||
	{ echo "freeradius: KEYS.asc holds $fpr, SOURCES pins $SIGNING_KEY" >&2; exit 1; }
gpg --homedir "$work/gnupg" --batch --export "$SIGNING_KEY" >"$work/key.gpg"
gpgv --keyring "$work/key.gpg" "$cache/$TARBALL.sig" "$cache/$TARBALL" 2>"$work/gpgv.log" ||
	{ cat "$work/gpgv.log" >&2; echo "freeradius: bad signature on $TARBALL" >&2; exit 1; }

# 3. The tree against the signed tag (network; CI runs it).
if [ "$check_tag" = 1 ]; then
	git clone -q --depth 1 --branch "$TAG" https://github.com/FreeRADIUS/freeradius-server "$work/tag" 2>"$work/clone.log" ||
		{ cat "$work/clone.log" >&2; echo "freeradius: cannot clone tag $TAG (network?)" >&2; exit 1; }
	[ "$(git -C "$work/tag" rev-parse HEAD)" = "$COMMIT" ] ||
		{ echo "freeradius: tag $TAG is not commit $COMMIT" >&2; exit 1; }
	mkdir "$work/tar" && tar -xzf "$cache/$TARBALL" -C "$work/tar"
	diff -rq --exclude=.git "$work/tar/freeradius-server-$VERSION" "$work/tag" >"$work/diff" ||
		{ head "$work/diff" >&2; echo "freeradius: $TARBALL differs from tag $TAG" >&2; exit 1; }
fi

image="testudo-freeradius-build:$target"
# The build's output is kept: when apt fails, the last lines say why (a
# snapshot that does not answer, a package it does not have, held broken
# packages), which "exit code 100" alone does not.
BUILDKIT_PROGRESS=plain docker build -t "$image" -f "$pkg/Dockerfile.build.$target" "$pkg" >"$work/image.log" 2>&1 ||
	{ grep -E '(E:|Err:|W:|error|ERROR)' "$work/image.log" | tail -40 >&2; tail -20 "$work/image.log" >&2
	  echo "freeradius: building the $target image failed (apt output above)" >&2; exit 1; }
mkdir "$work/out"
docker run --rm --network none \
	-e VERSION="$VERSION" -e REVISION="$REVISION" -e SOURCE_DATE_EPOCH="$SOURCE_DATE_EPOCH" -e TARGET="$target" \
	-v "$cache/$TARBALL:/src/$TARBALL:ro" \
	-v "$pkg:/pkg:ro" -v "$here:/scripts:ro" -v "$work/out:/out" \
	"$image" sh /scripts/inside.sh

# The corresponding source (GPL-2.0 §3a): what was built and how.
name="testudo-freeradius_$VERSION-testudo$REVISION"
mkdir -p "$work/src/$name"
cp "$cache/$TARBALL" "$cache/$TARBALL.sig" "$work/src/$name/"
cp -r "$pkg" "$work/src/$name/packaging-freeradius"
cp -r "$here" "$work/src/$name/scripts-freeradius"
tar --sort=name --mtime="@$SOURCE_DATE_EPOCH" --owner=0 --group=0 --numeric-owner \
	-C "$work/src" -cf "$work/out/$name.source.tar" "$name"

cp "$work/out/"* "$out/"
# Testudo embeds the manifest of the build it ships (internal/radbuild):
# a rebuild that changes a file shows up in the tree.
cp "$out/$name.manifest.json" "$root/internal/radbuild/manifest-$target.json"
ls -l "$out" | sed 1d
