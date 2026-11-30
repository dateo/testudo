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
#   VERSION   image and package version (default: as scripts/build-deb.sh)
set -eu

cd "$(git rev-parse --show-toplevel)"
root=$PWD
command -v mkosi >/dev/null || { echo "build-appliance: mkosi is not installed (version 25 or newer: https://github.com/systemd/mkosi)" >&2; exit 1; }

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
mkosi -C packaging/appliance \
	--tools-tree=default \
	--package-directory="$debs" \
	--image-version="$imgver" \
	--output-directory="$root/dist/appliance" \
	--force build
ls -l dist/appliance | sed 1d
