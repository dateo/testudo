#!/bin/sh
# Builds Testudo's Traefik package (issue #184):
#
#   dist/traefik/testudo-traefik_<v>-testudo<n>_<arch>.deb
#
# Debian does not package Traefik. The package holds upstream's release
# binary for the version pinned in packaging/traefik/SOURCES; the tarball
# must have the pinned SHA-256, or nothing is built. No docker: dpkg-deb
# only. The same SOURCES and REVISION give the same package, byte for byte.
#
# Usage: scripts/traefik/build.sh [--arch amd64|arm64]
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
pkg="$root/packaging/traefik"
. "$pkg/SOURCES"
REVISION=$(cat "$pkg/REVISION")
arch=amd64
while [ $# -gt 0 ]; do
	case "$1" in
	--arch) arch=$2; shift ;;
	*) echo "unknown argument $1" >&2; exit 2 ;;
	esac
	shift
done
case "$arch" in
amd64) sum=$SHA256_amd64 ;;
arm64) sum=$SHA256_arm64 ;;
*) echo "traefik: no pinned checksum for $arch" >&2; exit 2 ;;
esac
command -v dpkg-deb >/dev/null || { echo "traefik: dpkg-deb is not installed" >&2; exit 1; }

tarball="traefik_v${VERSION}_linux_${arch}.tar.gz"
out="$root/dist/traefik"
cache="$root/dist/traefik-src"
mkdir -p "$out" "$cache"
work=$(mktemp -d "$root/dist/traefik-work.XXXXXX")
trap 'rm -rf "$work"' EXIT

if [ ! -s "$cache/$tarball" ]; then
	curl -fsSL --retry 3 -o "$cache/$tarball.part" "$URL_BASE/$tarball"
	mv "$cache/$tarball.part" "$cache/$tarball"
fi
echo "$sum  $cache/$tarball" | sha256sum -c --quiet - || {
	rm -f "$cache/$tarball"
	echo "traefik: $tarball does not have the pinned SHA-256 (packaging/traefik/SOURCES)" >&2
	exit 1
}

pkgroot="$work/root"
mkdir -p "$work/x" "$pkgroot/DEBIAN" "$pkgroot/usr/bin" "$pkgroot/usr/share/doc/testudo-traefik"
tar -xzf "$cache/$tarball" -C "$work/x" traefik LICENSE.md
install -m 0755 "$work/x/traefik" "$pkgroot/usr/bin/traefik"
install -m 0644 "$work/x/LICENSE.md" "$pkgroot/usr/share/doc/testudo-traefik/LICENSE.md"
printf 'Traefik %s, %s/%s (SHA-256 %s)\n' "$VERSION" "$URL_BASE" "$tarball" "$sum" \
	>"$pkgroot/usr/share/doc/testudo-traefik/SOURCE"
chmod 0644 "$pkgroot/usr/share/doc/testudo-traefik/SOURCE"

pkgver="$VERSION-testudo$REVISION"
sed -e "s/@VERSION@/$pkgver/" -e "s/@ARCH@/$arch/" \
	-e "s/@SIZE@/$(du -sk --exclude=DEBIAN "$pkgroot" | cut -f1)/" "$pkg/control.in" >"$pkgroot/DEBIAN/control"
find "$pkgroot" -type d -exec chmod 0755 {} +
find "$pkgroot" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
deb="$out/testudo-traefik_${pkgver}_$arch.deb"
SOURCE_DATE_EPOCH=$SOURCE_DATE_EPOCH dpkg-deb --root-owner-group -Zxz --build "$pkgroot" "$deb" >/dev/null
echo "$deb"
