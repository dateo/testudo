#!/bin/sh
# Builds Testudo's SPIRE package (ADR 0052):
#
#   dist/spire/testudo-spire_<v>-testudo<n>_<arch>.deb
#
# Debian does not package SPIRE. The package holds upstream's static musl
# release binaries for the version pinned in packaging/spire/SOURCES,
# under /usr/lib/testudo/spire, and the two units Testudo starts; the
# tarball must have the pinned SHA-256, or nothing is built. No docker:
# dpkg-deb only. The same SOURCES and REVISION give the same package, byte
# for byte.
#
# Usage: scripts/spire/build.sh [--arch amd64|arm64]
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
pkg="$root/packaging/spire"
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
*) echo "spire: no pinned checksum for $arch" >&2; exit 2 ;;
esac
command -v dpkg-deb >/dev/null || { echo "spire: dpkg-deb is not installed" >&2; exit 1; }

tarball="spire-${VERSION}-linux-${arch}-musl.tar.gz"
out="$root/dist/spire"
cache="$root/dist/spire-src"
mkdir -p "$out" "$cache"
work=$(mktemp -d "$root/dist/spire-work.XXXXXX")
trap 'rm -rf "$work"' EXIT

if [ ! -s "$cache/$tarball" ]; then
	curl -fsSL --retry 3 -o "$cache/$tarball.part" "$URL_BASE/$tarball"
	mv "$cache/$tarball.part" "$cache/$tarball"
fi
echo "$sum  $cache/$tarball" | sha256sum -c --quiet - || {
	rm -f "$cache/$tarball"
	echo "spire: $tarball does not have the pinned SHA-256 (packaging/spire/SOURCES)" >&2
	exit 1
}

top="spire-$VERSION"
pkgroot="$work/root"
lib="$pkgroot/usr/lib/testudo/spire"
doc="$pkgroot/usr/share/doc/testudo-spire"
units="$pkgroot/usr/lib/systemd/system"
mkdir -p "$work/x" "$pkgroot/DEBIAN" "$lib/bin" "$doc" "$units"
tar -xzf "$cache/$tarball" -C "$work/x" "$top/bin/spire-server" "$top/bin/spire-agent" "$top/LICENSE"
install -m 0755 "$work/x/$top/bin/spire-server" "$lib/bin/spire-server"
install -m 0755 "$work/x/$top/bin/spire-agent" "$lib/bin/spire-agent"
install -m 0644 "$work/x/$top/LICENSE" "$doc/LICENSE"
printf 'SPIRE %s, %s/%s (SHA-256 %s)\n' "$VERSION" "$URL_BASE" "$tarball" "$sum" >"$doc/SOURCE"
chmod 0644 "$doc/SOURCE"
for u in testudo-spire-server.service testudo-spire-agent.service; do
	install -m 0644 "$pkg/$u" "$units/$u"
done
install -m 0755 "$pkg/postinst" "$pkgroot/DEBIAN/postinst"
install -m 0755 "$pkg/postrm" "$pkgroot/DEBIAN/postrm"

pkgver="$VERSION-testudo$REVISION"
sed -e "s/@VERSION@/$pkgver/" -e "s/@ARCH@/$arch/" \
	-e "s/@SIZE@/$(du -sk --exclude=DEBIAN "$pkgroot" | cut -f1)/" "$pkg/control.in" >"$pkgroot/DEBIAN/control"
find "$pkgroot" -type d -exec chmod 0755 {} +
find "$pkgroot" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
deb="$out/testudo-spire_${pkgver}_$arch.deb"
SOURCE_DATE_EPOCH=$SOURCE_DATE_EPOCH dpkg-deb --root-owner-group -Zxz --build "$pkgroot" "$deb" >/dev/null
echo "$deb"
