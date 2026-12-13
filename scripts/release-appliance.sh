#!/bin/sh
# Writes the release of an appliance image for updates
# (docs/decisions/0047-appliance-updates.md), unsigned:
#
#   dist/appliance/release/<version>/
#     testudo-fw6d_<version>.root.raw.xz    the root file system (slot A or B)
#     testudo-fw6d_<version>.efi            the UKI, naming that root
#     testudo_<deb version>_amd64.deb        for boxes without slot B
#     release.json, SHA256SUMS
#
# Sign it where the key is, and add it to a channel:
#
#   testudo update sign --key release.key dist/appliance/release/<version>/SHA256SUMS
#   testudo update index --key release.key --channel stable <source>
#
# Usage: scripts/release-appliance.sh <image version> <testudo .deb> [notes]
set -eu
cd "$(git rev-parse --show-toplevel)"
v=${1:?usage: release-appliance.sh <image version> <deb> [notes]}
deb=${2:?usage: release-appliance.sh <image version> <deb> [notes]}
notes=${3:-}
a=dist/appliance
out=$a/release/$v
rm -rf "$out" && mkdir -p "$out"
# mkosi's split artifacts: the root partition and the UKI.
root=$(ls "$a"/testudo-fw6d_"$v".root-*.raw* 2>/dev/null | head -1)
uki=$(ls "$a"/testudo-fw6d_"$v".efi 2>/dev/null | head -1)
[ -n "$root" ] && [ -n "$uki" ] || { echo "release-appliance: no split root partition or UKI of $v in $a (build with --split-artifacts)" >&2; exit 1; }
# xz, not zstd: systemd-sysupdate (systemd-import, 257) unpacks xz and
# gzip into a slot, and would write a zstd file into it as it is.
case "$root" in
*.zst) zstd -q -dc "$root" | xz -q -T0 -6 > "$out/testudo-fw6d_$v.root.raw.xz" ;;
*.xz) cp "$root" "$out/testudo-fw6d_$v.root.raw.xz" ;;
*) xz -q -T0 -6 -c "$root" > "$out/testudo-fw6d_$v.root.raw.xz" ;;
esac
cp "$uki" "$out/testudo-fw6d_$v.efi"
cp "$deb" "$out/"
date=$(date -u +%Y-%m-%dT%H:%M:%SZ)
python3 - "$out/release.json" "$v" "$date" "$notes" "testudo-fw6d_$v.root.raw.xz" "testudo-fw6d_$v.efi" "$(basename "$deb")" <<'PY'
import json, sys
p, v, d, n, img, uki, pkg = sys.argv[1:]
json.dump({"version": v, "date": d, "notes": n, "image": img, "uki": uki, "package": pkg}, open(p, "w"), indent=1)
PY
(cd "$out" && sha256sum -- * | grep -v ' SHA256SUMS$' >SHA256SUMS)
echo "$out"
