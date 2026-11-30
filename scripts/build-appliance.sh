#!/bin/sh
# Builds the appliance image for the Protectli Vault FW6D
# (packaging/appliance/README.md):
#
#   dist/appliance/testudo-fw6d_<version>.raw.zst
#
# Debian 13 with the Testudo package of this tree, Testudo's FreeRADIUS
# for Debian 13 and the daemons Testudo drives. Needs docker (the two
# packages) and mkosi 25 or newer; mkosi builds in its default tools tree,
# so the host's distribution does not matter.
#
# Environment:
#   VERSION        image and package version (default: as scripts/build-deb.sh)
#   ROOT_PASSWORD  root's password in this image (a test box; default: none,
#                  root cannot log in)
#   ROOT_SSH_KEY   a public key file root accepts over SSH (a test box)
set -eu

cd "$(git rev-parse --show-toplevel)"
root=$PWD
command -v mkosi >/dev/null || { echo "build-appliance: mkosi is not installed (25 or newer; packaging/appliance/BOX-TEST.md says how)" >&2; exit 1; }
mv=$(mkosi --version 2>/dev/null | grep -o '[0-9][0-9]*' | head -1)
[ "${mv:-0}" -ge 25 ] || { echo "build-appliance: mkosi ${mv:-?} is too old; 25 or newer (packaging/appliance/BOX-TEST.md)" >&2; exit 1; }

debs="$root/dist/appliance/debs"
rm -rf "$debs" && mkdir -p "$debs"

deb=$(sh scripts/build-deb.sh | tail -1)
cp "$deb" "$debs/"
version=$(dpkg-deb -f "$deb" Version 2>/dev/null || basename "$deb" | sed 's/^testudo_//; s/_[^_]*\.deb$//')

sh scripts/freeradius/build.sh --target debian-13 >/dev/null
cp "$(ls dist/freeradius/debian-13/testudo-freeradius_*~debian13_*.deb | tail -1)" "$debs/"

# An image version may not hold "+" or "~" (it ends up in file names and
# the os-release IMAGE_VERSION).
imgver=$(echo "$version" | tr '+~' '..')
# A way in for testing (packaging/appliance/BOX-TEST.md): the shipped image
# has neither, so root cannot log in.
set --
if [ -n "${ROOT_PASSWORD:-}" ]; then
	set -- "$@" --root-password="$ROOT_PASSWORD"
fi
if [ -n "${ROOT_SSH_KEY:-}" ]; then
	keys="$root/dist/appliance/root-ssh"
	rm -rf "$keys" && install -d -m 0700 "$keys/root/.ssh"
	install -m 0600 "$ROOT_SSH_KEY" "$keys/root/.ssh/authorized_keys"
	set -- "$@" --extra-tree="$keys"
fi
mkosi -C packaging/appliance \
	--tools-tree=default \
	--package-directory="$debs" \
	--image-version="$imgver" \
	--output-directory="$root/dist/appliance" \
	"$@" --force build
ls -l dist/appliance | sed 1d
