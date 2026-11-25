#!/bin/sh
# Runs inside the build image (scripts/freeradius/build.sh starts it with no
# network): builds FreeRADIUS, keeps only the modules in modules.allow,
# writes the manifest Testudo checks at run time, the SBOM and the .deb.
set -eu
: "${VERSION:?}" "${REVISION:?}" "${SOURCE_DATE_EPOCH:?}" "${TARGET:?}"
export SOURCE_DATE_EPOCH TZ=UTC LC_ALL=C.UTF-8

prefix=/usr/lib/testudo/freeradius
name="testudo-freeradius_$VERSION-testudo$REVISION"
# The package version names the target, so the two builds never pass for
# each other: 3.2.10-testudo1~ubuntu2404, 3.2.10-testudo1~debian12.
pkgver="$VERSION-testudo$REVISION~$(echo "$TARGET" | tr -d .-)"
arch=$(dpkg --print-architecture)
build=/build/freeradius-server-$VERSION # a fixed path: part of reproducibility
root=/out/root

mkdir -p /build "$root"
tar -xzf "/src/freeradius-server-$VERSION.tar.gz" -C /build
cd "$build"

# The installed packages must be the ones recorded for this target.
dpkg-query -W -f '${Package}=${Version}\n' | sort >/out/build-deps.lock
if [ -f "/pkg/build-deps.$TARGET.lock" ]; then
	diff -u "/pkg/build-deps.$TARGET.lock" /out/build-deps.lock >&2 ||
		{ echo "freeradius: the build image differs from build-deps.$TARGET.lock" >&2; exit 1; }
fi

CFLAGS="-O2 -g0 -ffile-prefix-map=$build=. -fstack-protector-strong -D_FORTIFY_SOURCE=2 -fPIE" \
LDFLAGS="-Wl,-z,relro -Wl,-z,now -pie" \
./configure -q \
	--prefix="$prefix" \
	--sysconfdir=/var/lib/testudo-radius \
	--with-raddbdir=/var/lib/testudo-radius/active \
	--localstatedir=/var/lib/testudo-radius/state \
	--with-logdir=/var/log/testudo-radius \
	--with-radacctdir=/var/lib/testudo-radius/state/detail \
	--enable-reproducible-builds \
	--with-udpfromto \
	--without-dhcp --without-vmps --without-ascend-binary \
	--without-systemd --without-pcap --without-collectdclient \
	--without-rlm_sql --without-rlm_ldap --without-rlm_perl --without-rlm_python \
	--without-rlm_python3 --without-rlm_ruby --without-rlm_krb5 --without-rlm_redis \
	--without-rlm_rediswho --without-rlm_couchbase --without-rlm_kafka --without-rlm_pam \
	--without-rlm_unbound --without-rlm_securid --without-rlm_yubikey --without-rlm_idn \
	--without-rlm_opendirectory --without-rlm_eap_pwd >/out/configure.log 2>&1 ||
	{ tail -40 /out/configure.log >&2; exit 1; }
make -s -j"$(nproc)" >/out/make.log 2>&1 || { tail -60 /out/make.log >&2; exit 1; }
make -s install R="$root" >>/out/make.log 2>&1 || { tail -60 /out/make.log >&2; exit 1; }

# Testudo renders the configuration: the upstream raddb, state and log
# directories, man pages and developer files are not shipped.
rm -rf "$root/var" "$root$prefix/share/man" "$root$prefix/include" "$root$prefix/share/doc"
find "$root" -name '*.la' -o -name '*.a' | xargs -r rm -f
# Tools: the daemon, radmin (its control socket) and radclient (diagnostics).
for f in "$root$prefix/bin/"* "$root$prefix/sbin/"*; do
	case "$(basename "$f")" in radiusd | radmin | radclient) ;; *) rm -f "$f" ;; esac
done
# Modules: exactly modules.allow.
allow=$(grep -v '^#' /pkg/modules.allow | grep .)
for so in "$root$prefix/lib/"*.so; do
	m=$(basename "$so" .so)
	case "$m" in libfreeradius-*) continue ;; esac
	echo "$allow" | grep -qx "$m" || rm -f "$so" # also proto_* (DHCP, VMPS)
done
for m in $allow; do
	[ -f "$root$prefix/lib/$m.so" ] || { echo "freeradius: module $m was not built" >&2; exit 1; }
done
ls "$root$prefix/lib/" | grep '^rlm_' | sed 's/\.so$//' | sort >/out/modules.built

# Licence and source offer next to the binaries.
mkdir -p "$root/usr/share/doc/testudo-freeradius"
cp COPYRIGHT LICENSE "$root/usr/share/doc/testudo-freeradius/"
cp /pkg/SOURCE-OFFER "$root/usr/share/doc/testudo-freeradius/"

# Every file gets the release's time; the manifest is their hashes.
find "$root" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
python3 /scripts/manifest.py "$root" "$prefix" "$VERSION" "$REVISION" "$TARGET" >"$root$prefix/manifest.json"
cp "$root$prefix/manifest.json" "/out/$name.manifest.json"

# Dependencies from the libraries the ELF files need.
mkdir -p /tmp/shl/debian && cd /tmp/shl
printf 'Source: testudo-freeradius\n\nPackage: testudo-freeradius\nArchitecture: any\n' >debian/control
elves=$(find "$root$prefix" -type f -exec sh -c 'file -b "$1" | grep -q ELF && echo "$1"' _ {} \;)
dpkg-shlibdeps -O -l"$root$prefix/lib" $elves 2>/dev/null | sed -n 's/^shlibs:Depends=//p' >/out/depends
python3 /scripts/sbom.py "$root" "$prefix" "$VERSION" "$REVISION" $elves >"/out/$name.cdx.json"

# The package.
mkdir -p "$root/DEBIAN"
sed -e "s/@VERSION@/$pkgver/" -e "s/@ARCH@/$arch/" \
	-e "s/@DEPENDS@/$(cat /out/depends)/" \
	-e "s/@SIZE@/$(du -sk --exclude=DEBIAN "$root" | cut -f1)/" /pkg/control.in >"$root/DEBIAN/control"
install -m 0755 /pkg/postinst "$root/DEBIAN/postinst"
install -m 0755 /pkg/postrm "$root/DEBIAN/postrm"
install -m 0644 /pkg/triggers "$root/DEBIAN/triggers"
mkdir -p "$root/etc/apparmor.d"
install -m 0644 /pkg/apparmor "$root/etc/apparmor.d/usr.lib.testudo.freeradius.sbin.radiusd"
echo /etc/apparmor.d/usr.lib.testudo.freeradius.sbin.radiusd >"$root/DEBIAN/conffiles"
mkdir -p "$root/lib/systemd/system"
install -m 0644 /pkg/testudo-radius.service "$root/lib/systemd/system/"
find "$root" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
dpkg-deb --root-owner-group -Zxz --build "$root" "/out/testudo-freeradius_${pkgver}_$arch.deb" >/dev/null
rm -rf "$root"
