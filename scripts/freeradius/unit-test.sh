#!/bin/sh
# Testudo's FreeRADIUS as an appliance runs it: an Ubuntu 24.04 container
# with systemd as PID 1, Testudo's package and testudo-freeradius installed
# with apt, network access configured over the console's API. FreeRADIUS
# must run as its own user under its unit (testudo-radius.service) and read
# the configuration Testudo wrote (root without capabilities, umask 0077),
# answer MAB, take a quarantine (a HUP) and keep running, and answer from
# its fallback table once Testudo is stopped. The other tests run radiusd
# as root, where none of this shows (the scan lab found it).
#
# Needs Docker (privileged, cgroup v2), dist/testudo_*.deb
# (scripts/build-deb.sh) and dist/freeradius/ubuntu-24.04/*.deb
# (scripts/freeradius/build.sh). The image's apt has no AppArmor parser, so
# the profile is not loaded here; the lab's VMs check it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
name=testudo-unit-test
tdeb=$(ls -t "$root"/dist/testudo_*_amd64.deb | head -1)
fdeb=${TESTUDO_FREERADIUS_DEB:-$(ls -t "$root"/dist/freeradius/ubuntu-24.04/testudo-freeradius_*~ubuntu2404_amd64.deb | head -1)}
trap 'docker rm -f "$name" >/dev/null 2>&1' EXIT
docker rm -f "$name" >/dev/null 2>&1 || true
docker run -d --name "$name" --privileged --cgroupns=host -v /sys/fs/cgroup:/sys/fs/cgroup:rw --tmpfs /run --tmpfs /run/lock \
	ubuntu:24.04 sh -c 'apt-get update -qq >/dev/null 2>&1 && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq systemd systemd-sysv nftables iproute2 python3 >/dev/null 2>&1 && exec /sbin/init' >/dev/null
# Up to 10 minutes: a slow mirror makes the first apt-get take several.
for i in $(seq 1 300); do
	s=$(docker exec "$name" systemctl is-system-running 2>/dev/null || true)
	case "$s" in running|degraded) break ;; esac
	sleep 2
done
# The container installs systemd from Ubuntu's archive first; without it
# (no network, a mirror mid-sync) nothing below can work.
case "$s" in running|degraded) ;; *)
	echo "unit-test: the container's systemd did not come up (${s:-not running}): apt-get in ubuntu:24.04 failed, network?" >&2
	exit 1 ;;
esac
docker cp "$tdeb" "$name:/tmp/testudo.deb"
docker cp "$fdeb" "$name:/tmp/testudo-freeradius.deb"
docker exec "$name" sh -c 'DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends /tmp/testudo.deb /tmp/testudo-freeradius.deb >/tmp/apt.log 2>&1 || { tail -5 /tmp/apt.log; exit 1; }'
docker cp "$here/unit-e2e.py" "$name:/tmp/unit-e2e.py"
docker exec "$name" python3 -u -I /tmp/unit-e2e.py
