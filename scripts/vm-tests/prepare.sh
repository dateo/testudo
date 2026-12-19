#!/bin/sh
# Prepares a run of Testudo's tests as root in a Debian 13 live VM, for
# hosts where neither root nor privileged containers are at hand (an
# agent behind a Docker gate, say). See docs/development/testing/vm-tests.md.
#
#   sh scripts/vm-tests/prepare.sh netns   the real-kernel tests (scripts/netns-tests.sh's set)
#   sh scripts/vm-tests/prepare.sh ci [job ...]
#                                          scripts/ci-local.sh (all jobs, or the
#                                          ones named), Docker included, on the
#                                          committed HEAD
#
# VMTEST_RUN=<regexp> runs only the real-kernel tests it matches (netns).
# VMTEST_POST=<file> puts a script on the payload that guest.sh runs as
# root after the tests (post.log in results/), to look at what failed.
#
# It writes dist/vm-tests/<mode>/payload.img, an ext4 image (made without
# root by mke2fs -d) holding guest.sh and what the mode needs. Boot the
# Debian 13 live ISO with the payload as the first virtio disk (and, for
# ci, an empty disk of 120G or more as the second), then on the console:
#
#   sudo mount /dev/vda /mnt
#   sudo sh /mnt/guest.sh
#
# guest.sh reports on the serial console (VMTEST-... lines) and leaves its
# logs in the payload's results/ (debugfs -R 'ls /results' payload.img).
set -eu
mode=${1:-}
case "$mode" in netns | ci) shift ;; *) echo "usage: $0 netns | ci [job ...]" >&2; exit 2 ;; esac
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
cd "$root"
out=dist/vm-tests/$mode
tree=$out/tree
# A work disk kept in $out (work.qcow2) survives: it caches Docker, Go
# and Node between runs.
rm -rf "$tree" "$out/payload.img"
mkdir -p "$tree/results"
cp "$here/guest.sh" "$tree/guest.sh"
echo "$mode" >"$tree/mode"
echo "$*" >"$tree/jobs"
[ -z "${VMTEST_POST:-}" ] || cp "$VMTEST_POST" "$tree/post.sh"

if [ "$mode" = netns ]; then
	found=$(go run ./internal/testnet/kerneltests/list)
	echo "$found" | sed -n 's/^pattern //p' >"$tree/pattern"
	[ -z "${VMTEST_RUN:-}" ] || echo "$VMTEST_RUN" >"$tree/pattern"
	for p in $(echo "$found" | sed -n 's/^pkgs //p'); do
		CGO_ENABLED=0 go test -c -o "$tree/$(basename "$p").test" "$p"
	done
	CGO_ENABLED=0 go build -o "$tree/testudo" ./cmd/testudo
	cp packaging/systemd/testudo.service "$tree/"
	cp "$(sh scripts/traefik/build.sh --arch amd64)" "$tree/testudo-traefik.deb"
	cp "$(sh scripts/spire/build.sh --arch amd64)" "$tree/testudo-spire.deb"
	deb=$(ls dist/freeradius/debian-13/testudo-freeradius_*~debian13_amd64.deb 2>/dev/null | tail -1 || true)
	if [ -z "$deb" ]; then
		echo "no dist/freeradius/debian-13 package: sh scripts/freeradius/build.sh --target debian-13" >&2
		exit 1
	fi
	cp "$deb" "$tree/testudo-freeradius.deb"
else
	# The committed HEAD and origin/main (for the commit-message check),
	# shallow: the whole history is not needed.
	branch=$(git rev-parse --abbrev-ref HEAD)
	git clone -q --depth 50 --branch "$branch" "file://$root" "$tree/testudo"
	git -C "$tree/testudo" fetch -q --depth 50 "file://$root" "refs/remotes/origin/main:refs/remotes/origin/main"
	git -C "$tree/testudo" remote remove origin
	sed -n 's/^go //p' go.mod >"$tree/go-version"
fi

size=$(du -sm "$tree" | cut -f1)
mke2fs -q -t ext4 -d "$tree" "$out/payload.img" "$((size + size / 2 + 256))M"
rm -rf "$tree"
echo "$root/$out/payload.img"
