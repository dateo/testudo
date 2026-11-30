#!/bin/sh
# Prints each Ethernet port's name, PCI path, driver, MAC and link, then
# (with --blink) blinks them one after the other, so the mapping in
# packaging/appliance/mkosi.extra/usr/lib/systemd/network/10-fw6d-port*.link
# can be checked against the labels on the case. Run on the box as root.
set -eu

printf '%-10s %-22s %-8s %-18s %s\n' NAME PATH DRIVER MAC LINK
for dev in /sys/class/net/*; do
	[ -e "$dev/device" ] || continue
	name=${dev##*/}
	path=$(udevadm info -q property -p "$dev" | sed -n 's/^ID_PATH=//p')
	drv=$(basename "$(readlink -f "$dev/device/driver")")
	mac=$(cat "$dev/address")
	link=$(cat "$dev/operstate")
	printf '%-10s %-22s %-8s %-18s %s\n' "$name" "$path" "$drv" "$mac" "$link"
done

[ "${1:-}" = --blink ] || exit 0
for dev in /sys/class/net/*; do
	[ -e "$dev/device" ] || continue
	name=${dev##*/}
	printf 'blinking %s for 5 s ...\n' "$name"
	ethtool --identify "$name" 5 || echo "  $name: no identify support"
done
