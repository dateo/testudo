#!/bin/sh
# Tries the appliance's way onto a box in QEMU, as on the FW6D
# (packaging/appliance/BOX-TEST.md, step 2), with no box:
#
#   sh scripts/appliance-vm.sh stick    [image]   an old Testudo stick (16 GB, USB) that has booted once
#   sh scripts/appliance-vm.sh install  [image]   Debian live + the image on USB, an empty 512 GB NVMe SSD
#   sh scripts/appliance-vm.sh boot               the SSD alone
#   sh scripts/appliance-vm.sh boot-stick         the SSD, and the old stick plugged in
#   sh scripts/appliance-vm.sh clean
#
# image: dist/appliance/testudo-fw6d_*.raw.zst (the newest by default).
# The Debian live image: LIVE_ISO, or the newest
# ~/Downloads/debian-live-13*-amd64-standard.iso. SAME_IMAGE=1 makes the
# stick a copy of the very image the SSD gets (same partition UUIDs:
# testudo-box-check has to fail); by default the stick gets UUIDs of its
# own, as a stick from an earlier build has.
#
# The network: the first card is port1, the uplink, behind QEMU's NAT
# (DHCP, the internet); the second is port2, the LAN, 192.168.1.0/24 with
# QEMU at 192.168.1.2 as a laptop on the cable. From this machine:
# https://localhost:8443 is the Web UI at 192.168.1.1, ssh -p 2222
# root@localhost is SSH (a key of ROOT_SSH_KEY).
#
# Needs qemu-system-x86_64, qemu-img, OVMF (apt install qemu-system-x86
# qemu-utils ovmf), zstd, sfdisk and mke2fs; KVM when /dev/kvm is usable.
# Everything lands in dist/appliance-vm, and takes room on this machine's
# disk: the stick is a raw file, and its first boot formats testudo-state
# over all of it, so it holds its full 16 GB after that boot (the stick
# command checks for 17 GB free first). The SSD is qcow2 on purpose: the
# same first boot leaves it at about 1 GB. Never make it a raw file of
# 512 GB; that boot fills this machine's disk.
#
# Everything else in dist/appliance-vm stays small.
#
# The VM has two e1000 cards, not the FW6D's six i211: no .link file
# matches them, and testudo-ports-up names them port1 and port2 by PCI
# order (testudo-box-check says FAIL for the driver and the missing
# port3 ... port6).
#
# The image's serial console (ttyS0) is this terminal: a login prompt
# there once the VM has booted (root), output to copy. Ctrl-a x stops the
# VM, Ctrl-a c switches to QEMU's monitor and back.
set -eu
cd "$(git rev-parse --show-toplevel)"
vm=dist/appliance-vm
mkdir -p "$vm"

image() {
	img=${1:-$(ls dist/appliance/testudo-fw6d_*.raw.zst 2>/dev/null | sort -V | tail -1)}
	[ -n "$img" ] && [ -f "$img" ] || { echo "appliance-vm: no image (scripts/build-appliance.sh, or name one)" >&2; exit 1; }
	echo "$img"
}

firmware() {
	for d in /usr/share/OVMF /usr/share/ovmf /usr/share/edk2/x64 /usr/share/qemu; do
		for c in OVMF_CODE_4M.fd OVMF_CODE.fd; do
			if [ -f "$d/$c" ]; then
				code=$d/$c
				vars=$d/$(echo "$c" | sed 's/CODE/VARS/')
				[ -f "$vars" ] && return 0
			fi
		done
	done
	echo "appliance-vm: no OVMF firmware (apt install ovmf)" >&2
	exit 1
}

# run <name> <qemu disk options...>: a UEFI machine with its own firmware
# variables (the boot entries it remembers), Secure Boot off as on the box.
run() {
	name=$1; shift
	firmware
	[ -f "$vm/$name.vars" ] || cp "$vars" "$vm/$name.vars"
	accel="-machine q35"
	if [ -r /dev/kvm ] && [ -w /dev/kvm ]; then accel="-machine q35,accel=kvm -cpu host"; else echo "appliance-vm: no /dev/kvm, emulating (slow)" >&2; fi
	# shellcheck disable=SC2086
	qemu-system-x86_64 $accel -m 4096 -smp 2 \
		-drive if=pflash,format=raw,readonly=on,file="$code" \
		-drive if=pflash,format=raw,file="$vm/$name.vars" \
		-device qemu-xhci,id=xhci \
		-netdev user,id=n1 -device e1000,netdev=n1 \
		-netdev user,id=n2,net=192.168.1.0/24,host=192.168.1.2,dhcpstart=192.168.1.250,hostfwd=tcp:127.0.0.1:8443-192.168.1.1:8443,hostfwd=tcp:127.0.0.1:2222-192.168.1.1:22 \
		-device e1000,netdev=n2 \
		-name "testudo $name" \
		-serial mon:stdio \
		"$@"
}

ssd() { # the internal disk: NVMe, 512 GB as the box's
	echo "-drive if=none,id=ssd,file=$vm/ssd.qcow2,format=qcow2 -device nvme,serial=TESTUDO-SSD,drive=ssd,bootindex=$1"
}
usb() { # usb <id> <file> <bootindex> [readonly]
	ro=${4:+,readonly=on}
	echo "-drive if=none,id=$1,file=$2,format=raw$ro -device usb-storage,bus=xhci.0,drive=$1,removable=on,bootindex=$3"
}

# room <GB>: at least that much free on the disk of $vm, or stop.
room() {
	free=$(df -Pk "$vm" | awk 'NR==2 {print int($4 / 1048576)}')
	[ "$free" -ge "$1" ] || { echo "appliance-vm: needs $1 GB free for $vm, has $free GB" >&2; exit 1; }
}

case ${1:-} in
stick)
	img=$(image "${2:-}")
	rm -f "$vm/stick.raw"
	room 17 # the stick's 16 GB, all of it written by its first boot
	echo "appliance-vm: $vm/stick.raw from $img (16 GB)"
	zstd -dc "$img" >"$vm/stick.raw"
	truncate -s 15401484288 "$vm/stick.raw" # the SanDisk: 30081024 sectors
	sfdisk --relocate gpt-bak-std "$vm/stick.raw" >/dev/null 2>&1 || true
	if [ "${SAME_IMAGE:-0}" != 1 ]; then
		# Another build: partition UUIDs of its own.
		sfdisk --disk-id "$vm/stick.raw" "$(cat /proc/sys/kernel/random/uuid)" >/dev/null
		for n in $(sfdisk -l -o Device "$vm/stick.raw" | sed -n 's|.*raw\([0-9]*\)$|\1|p'); do
			sfdisk --part-uuid "$vm/stick.raw" "$n" "$(cat /proc/sys/kernel/random/uuid)" >/dev/null
		done
	fi
	rm -f "$vm/stick.vars"
	echo "appliance-vm: the stick boots alone, once: wait for the console (its first boot adds testudo-state), then close the window"
	# shellcheck disable=SC2046
	run stick $(usb stick "$vm/stick.raw" 0)
	;;
install)
	img=$(image "${2:-}")
	iso=${LIVE_ISO:-$(ls ~/Downloads/debian-live-13*-amd64-standard.iso 2>/dev/null | sort -V | tail -1)}
	[ -n "$iso" ] && [ -f "$iso" ] || { echo "appliance-vm: no Debian live image (LIVE_ISO=...)" >&2; exit 1; }
	# The image and install-to-disk on an ext4 stick labelled testudo-img,
	# as the third partition of the real stick.
	rm -rf "$vm/data" && mkdir -p "$vm/data"
	cp "$img" packaging/appliance/install-to-disk "$vm/data/"
	size=$(( $(du -sm "$vm/data" | cut -f1) + 128 ))
	rm -f "$vm/data.raw"
	mke2fs -q -t ext4 -L testudo-img -d "$vm/data" "$vm/data.raw" "${size}M"
	rm -f "$vm/ssd.qcow2" "$vm/ssd.vars"
	qemu-img create -q -f qcow2 "$vm/ssd.qcow2" 512110190592
	cat <<-EOF
	appliance-vm: Debian live boots from USB. In its menu "Live system (amd64)", then:
	  sudo mount /dev/disk/by-label/testudo-img /mnt
	  sh /mnt/install-to-disk
	It has to offer only nvme0n1 (512G). Then close the window and run: sh scripts/appliance-vm.sh boot
	EOF
	# shellcheck disable=SC2046
	run ssd $(usb live "$iso" 0 ro) $(usb data "$vm/data.raw" 2) $(ssd 1)
	;;
boot)
	[ -f "$vm/ssd.qcow2" ] || { echo "appliance-vm: no SSD yet (install)" >&2; exit 1; }
	# shellcheck disable=SC2046
	run ssd $(ssd 0)
	;;
boot-stick)
	[ -f "$vm/ssd.qcow2" ] && [ -f "$vm/stick.raw" ] || { echo "appliance-vm: needs stick and install first" >&2; exit 1; }
	# The firmware boots the SSD (as with the SSD first in the boot order);
	# the stick is plugged in.
	# shellcheck disable=SC2046
	run ssd $(ssd 0) $(usb stick "$vm/stick.raw" 1)
	;;
clean)
	rm -rf "$vm"
	;;
*)
	sed -n '2,42p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
	;;
esac
