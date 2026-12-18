#!/bin/sh
# Builds dist/testudo_<version>_<arch>.deb: the binary with PAM support,
# the systemd unit, the PAM service, /etc/default/testudo and the docs.
# The build runs offline in a Debian 12 image with Go and a C compiler,
# against the host's module cache.
#
# Environment:
#   TESTUDO_GO_IMAGE   build image (default: git config testudo.goImage,
#                      then golang:1.26-bookworm). Not pulled implicitly.
#   VERSION            package version (default: from git describe)
#   MAINTAINER         Maintainer field (default: Testudo maintainers)
set -eu

cd "$(git rev-parse --show-toplevel)"
image=${TESTUDO_GO_IMAGE:-$(git config --get testudo.goImage 2>/dev/null || echo golang:1.26-bookworm)}
if ! docker image inspect "$image" >/dev/null 2>&1; then
	echo "build-deb: image $image is not here; docker pull it or set TESTUDO_GO_IMAGE" >&2
	exit 1
fi
if [ -z "${VERSION:-}" ]; then
	VERSION=$(git describe --tags --match 'v[0-9]*' 2>/dev/null | sed 's/^v//; s/-/+/g') ||
		VERSION=0.0.0+git$(git log -1 --format=%cd --date=format:%Y%m%d).$(git rev-parse --short=12 HEAD)
	[ -n "$VERSION" ] || VERSION=0.0.0+git$(git rev-parse --short=12 HEAD)
fi
MAINTAINER=${MAINTAINER:-Testudo maintainers <maintainers@testudo.invalid>}
mkdir -p dist
# The build has no network and the cache is read-only in it: every module
# must be here first (a fresh CI runner has only what earlier steps
# fetched). Nothing to do where the cache is complete.
go mod download

docker run --rm --network none \
	-v "$PWD:/src:ro" -v "$PWD/dist:/dist" -v "$(go env GOMODCACHE):/go/pkg/mod:ro" \
	-e GOPROXY=off -e GOFLAGS=-mod=mod -e GOTOOLCHAIN=local -e CGO_ENABLED=1 -e 'CGO_LDFLAGS_ALLOW=-l:libpam\.so\.0' \
	-e VERSION="$VERSION" -e MAINTAINER="$MAINTAINER" -e HOST_UID="$(id -u)" -e HOST_GID="$(id -g)" \
	-w /src "$image" sh -ec '
		export GOCACHE=/tmp/gocache
		arch=$(dpkg --print-architecture)
		root=/tmp/pkg
		install -d $root/DEBIAN $root/usr/bin $root/lib/systemd/system $root/etc/pam.d $root/etc/default $root/usr/share/doc/testudo
		go build -buildvcs=false -trimpath -tags pam -ldflags "-s -w -X github.com/dateo/testudo/internal/engine.Version=$VERSION" -o $root/usr/bin/testudo ./cmd/testudo
		install -m 0644 packaging/systemd/testudo.service packaging/systemd/testudo-dhcp@.service packaging/systemd/testudo-dhcpcd@.service packaging/systemd/testudo-pppoe@.service packaging/systemd/testudo-hostapd@.service packaging/systemd/testudo-dhcpcd6@.service packaging/systemd/testudo-ipsec.service packaging/systemd/testudo-ips.service packaging/systemd/testudo-kea-dhcp4.service packaging/systemd/testudo-kea-dhcp6.service $root/lib/systemd/system/
		install -m 0644 packaging/pam.d/testudo $root/etc/pam.d/testudo
		install -d $root/etc/apparmor.d/testudo
		install -m 0644 packaging/apparmor/* $root/etc/apparmor.d/testudo/
		install -m 0644 packaging/default/testudo $root/etc/default/testudo
		# copyright: the NOTICE (holder, attributions), then the Apache-2.0 text.
		{ cat NOTICE; printf "\n"; cat LICENSE; } > $root/usr/share/doc/testudo/copyright
		chmod 0644 $root/usr/share/doc/testudo/copyright
		install -m 0644 README.md NOTICE TRADEMARKS.md $root/usr/share/doc/testudo/
		# The operating guide and the how-tos, as their concepts (docs/operations, docs/how-to).
		cp -R docs/operations docs/how-to $root/usr/share/doc/testudo/ && chmod -R u=rwX,go=rX $root/usr/share/doc/testudo
		install -m 0644 packaging/debian/conffiles $root/DEBIAN/
		install -m 0755 packaging/debian/postinst packaging/debian/prerm packaging/debian/postrm $root/DEBIAN/
		size=$(du -sk --exclude=DEBIAN $root | cut -f1)
		sed -e "s/@VERSION@/$VERSION/" -e "s/@ARCH@/$arch/" -e "s/@SIZE@/$size/" -e "s|@MAINTAINER@|$MAINTAINER|" \
			packaging/debian/control.in > $root/DEBIAN/control
		out=/dist/testudo_${VERSION}_${arch}.deb
		dpkg-deb --root-owner-group -Zxz --build $root "$out" >/dev/null
		chown "$HOST_UID:$HOST_GID" "$out"
		echo "$out"
	' | sed "s|^/dist/|dist/|"
