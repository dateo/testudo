#!/bin/sh
# Runs inside the build image (scripts/guacd/build.sh starts it with no
# network): builds guacd with SSH and RDP only and packs the .deb.
set -eu
: "${VERSION:?}" "${REVISION:?}" "${SOURCE_DATE_EPOCH:?}" "${TARGET:?}"
export SOURCE_DATE_EPOCH TZ=UTC LC_ALL=C.UTF-8

prefix=/usr/lib/testudo/guacd
pkgver="$VERSION-testudo$REVISION~$(echo "$TARGET" | tr -d .-)"
arch=$(dpkg --print-architecture)
# /tmp: the container runs as the caller, not root.
build=/tmp/build/guacamole-server-$VERSION
root=/out/root

if [ "${VERIFY:-}" = image ]; then
	command -v gpgv >/dev/null || { echo "guacd: no gpgv to check the signature with" >&2; exit 1; }
	mkdir -m 700 /tmp/gnupg
	gpg --homedir /tmp/gnupg --batch -q --import /pkg/KEYS.asc 2>/dev/null
	gpg --homedir /tmp/gnupg --batch --export "$SIGNING_KEY" >/tmp/key.gpg
	gpgv --keyring /tmp/key.gpg "/src/guacamole-server-$VERSION.tar.gz.asc" "/src/guacamole-server-$VERSION.tar.gz" ||
		{ echo "guacd: bad signature" >&2; exit 1; }
fi

mkdir -p /tmp/build "$root"
tar -xzf "/src/guacamole-server-$VERSION.tar.gz" -C /tmp/build
cd "$build"

# FreeRDP 3.15's own headers use what they deprecate (codecs_free since
# 3.6): with configure's -Werror every feature check would fail on that
# warning, and guacd would be built against FreeRDP 2's API.
CFLAGS="-O2 -g0 -ffile-prefix-map=$build=. -fstack-protector-strong -D_FORTIFY_SOURCE=2 -Wno-deprecated-declarations" \
LDFLAGS="-Wl,-z,relro -Wl,-z,now -Wl,-rpath,$prefix/lib" \
./configure -q \
	--prefix="$prefix" \
	--with-guacd-conf=/var/lib/testudo/guacd/guacd.conf \
	--with-freerdp-plugin-dir="$prefix/lib/freerdp3" \
	--without-vnc --without-telnet --without-kubernetes --without-pulse \
	--without-vorbis --without-libavcodec --without-libavformat --without-libavutil \
	--without-libswscale --disable-guacenc --disable-guaclog --without-systemd \
	--disable-static >/out/configure.log 2>&1 || { tail -40 /out/configure.log >&2; exit 1; }
cp config.log /out/config.log
make -s -j"$(nproc)" >/out/make.log 2>&1 || { tail -60 /out/make.log >&2; exit 1; }
make -s install DESTDIR="$root" >>/out/make.log 2>&1 || { tail -60 /out/make.log >&2; exit 1; }
for p in ssh rdp; do
	[ -f "$root$prefix/lib/libguac-client-$p.so" ] || { echo "guacd: the $p protocol was not built" >&2; exit 1; }
done

rm -rf "$root$prefix/include" "$root$prefix/share/man" "$root$prefix/share/doc"
find "$root" -name '*.la' -o -name '*.a' | xargs -r rm -f
mkdir -p "$root/usr/share/doc/testudo-guacd"
cp LICENSE NOTICE "$root/usr/share/doc/testudo-guacd/"

mkdir -p /tmp/shl/debian && cd /tmp/shl
printf 'Source: testudo-guacd\n\nPackage: testudo-guacd\nArchitecture: any\n' >debian/control
elves=$(find "$root$prefix" -type f -exec sh -c 'file -b "$1" | grep -q ELF && echo "$1"' _ {} \;)
# Our own libguac has no package information; the others do.
dpkg-shlibdeps -O --ignore-missing-info -l"$root$prefix/lib" $elves 2>/out/shlibdeps.log | sed -n 's/^shlibs:Depends=//p' >/out/depends
[ -s /out/depends ] || { cat /out/shlibdeps.log >&2; exit 1; }

mkdir -p "$root/DEBIAN" "$root/lib/systemd/system"
sed -e "s/@VERSION@/$pkgver/" -e "s/@ARCH@/$arch/" \
	-e "s/@DEPENDS@/$(cat /out/depends)/" \
	-e "s/@SIZE@/$(du -sk --exclude=DEBIAN "$root" | cut -f1)/" /pkg/control.in >"$root/DEBIAN/control"
install -m 0755 /pkg/postinst "$root/DEBIAN/postinst"
install -m 0755 /pkg/postrm "$root/DEBIAN/postrm"
install -m 0644 /pkg/testudo-guacd.service "$root/lib/systemd/system/"
find "$root" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
dpkg-deb --root-owner-group -Zxz --build "$root" "/out/testudo-guacd_${pkgver}_$arch.deb" >/dev/null
rm -rf "$root"
