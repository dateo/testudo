#!/bin/sh
# Runs inside the Debian 13 live VM as root, from the payload that
# scripts/vm-tests/prepare.sh made (mounted on /mnt). Reports on the serial
# console as VMTEST-... lines; logs go to /mnt/results.
#
#   netns  the real-kernel tests, as scripts/netns-tests.sh runs them in
#          its container, but on the VM itself
#   ci     scripts/ci-local.sh on the payload's checkout, Docker included;
#          the second virtio disk (/dev/vdb) holds Docker, Go, Node and the
#          checkout
set -u
P=/mnt
R=$P/results
mkdir -p "$R"
exec >/dev/ttyS0 2>&1
say() { echo "VMTEST-$*"; }
mode=$(cat "$P/mode")
say "START $mode $(date -u +%FT%TZ) $(uname -r)"
post() {
	[ -f "$P/post.sh" ] || return 0
	say "POST"
	sh "$P/post.sh" 2>&1 | tee "$R/post.log"
}
export DEBIAN_FRONTEND=noninteractive
apt-get update -q >"$R/apt.log" 2>&1 || { say "FAILED apt-get update (no network?)"; exit 1; }

if [ "$mode" = netns ]; then
	# The tools of the netns image (scripts/netns-image/Dockerfile).
	pkgs="nftables iproute2 frr frr-pythontools procps ca-certificates keepalived conntrackd conntrack
		kea-dhcp4-server kea-dhcp6-server unbound dns-root-data chrony radvd isc-dhcp-client bind9-dnsutils
		util-linux ppp pppoe dnsmasq-base dhcpcd-base snmpd snmp strongswan-charon strongswan-swanctl
		libstrongswan-standard-plugins iputils-ping suricata"
	# shellcheck disable=SC2086
	apt-get install -y -q --no-install-recommends $pkgs >>"$R/apt.log" 2>&1 || say "FAILED apt-get install (see results/apt.log)"
	apt-get install -y -q --no-install-recommends "$P/testudo-traefik.deb" "$P/testudo-freeradius.deb" >>"$R/apt.log" 2>&1 ||
		say "FAILED installing the Traefik and FreeRADIUS packages"
	# SPIRE's binaries only, not its units: with the units the daemons
	# would run under systemd, outside the tests' network namespaces.
	dpkg-deb --fsys-tarfile "$P/testudo-spire.deb" | tar -x -C / ./usr/lib/testudo/spire ||
		say "FAILED unpacking the SPIRE binaries"
	# What the test container does not have and the VM does:
	# - AppArmor confines Kea, chronyd, unbound and charon to the
	#   distribution's paths, not the tests' temporary ones.
	aa-teardown >/dev/null 2>&1
	# - With systemd running and the package's unit present, netops starts
	#   radiusd as that unit, outside the test's network namespace.
	rm -f /lib/systemd/system/testudo-radius.service /usr/lib/systemd/system/testudo-radius.service
	systemctl daemon-reload
	# - The packages start their own daemons (charon holds /run/charon.pid).
	for s in 'strongswan*' frr keepalived conntrackd 'kea-*' unbound chrony radvd snmpd suricata 'testudo-*'; do
		systemctl disable --now "$s" >/dev/null 2>&1
	done
	# Mask strongSwan's units so nothing starts charon again, and wait for
	# it to exit before its pid file goes: removed while charon still
	# stops, it is written again (ipsecstage: "charon already running").
	systemctl mask --now strongswan.service strongswan-starter.service >/dev/null 2>&1
	pkill -x charon
	i=0
	while pgrep -x charon >/dev/null && [ $i -lt 20 ]; do sleep 0.5; i=$((i + 1)); done
	rm -f /run/charon.pid /var/run/charon.pid
	say "READY"
	mkdir -p /root/t && cp "$P"/*.test "$P/testudo" "$P/testudo.service" /root/t/ && chmod +x /root/t/*
	pattern=$(cat "$P/pattern")
	failed=0
	cd /
	for bin in /root/t/*.test; do
		n=$(basename "$bin" .test)
		start=$(date +%s)
		TESTUDO_REQUIRE_NETNS=1 TESTUDO_E2E_BIN=/root/t/testudo TESTUDO_SERVICE_UNIT=/root/t/testudo.service \
			"$bin" -test.run "$pattern" -test.count=1 -test.v -test.timeout 45m >"$R/$n.log" 2>&1
		rc=$?
		[ $rc -eq 0 ] || failed=$((failed + 1))
		say "RESULT $n rc=$rc $(($(date +%s) - start))s pass=$(grep -c '^--- PASS' "$R/$n.log") fail=$(grep -c '^--- FAIL' "$R/$n.log") skip=$(grep -c '^--- SKIP' "$R/$n.log")"
		grep -E '^--- (FAIL|SKIP)' "$R/$n.log"
		sync
	done
	post
	say "DONE failed=$failed"
	sync
	exit 0
fi

# ci: everything on the work disk; the live system lives in memory.
W=/work
mkdir -p $W
if ! blkid /dev/vdb >/dev/null 2>&1; then
	mkfs.ext4 -q -F /dev/vdb || { say "FAILED no work disk on /dev/vdb"; exit 1; }
fi
mount /dev/vdb $W || { say "FAILED mounting /dev/vdb"; exit 1; }
mkdir -p /etc/docker $W/docker $W/home
# Debian's docker.io leaves containers an open-files limit of about 2^30;
# FRR sizes its poll tables by it (watchfrr asks for 8 GiB and aborts).
# Cap it where Docker's own packages and the CI runners leave it.
cat >/etc/docker/daemon.json <<EOF
{"data-root": "$W/docker",
 "default-ulimits": {"nofile": {"Name": "nofile", "Soft": 1048576, "Hard": 1048576}}}
EOF
# Debian 13 splits the client (docker-cli) and BuildKit (docker-buildx)
# from docker.io, as recommends.
apt-get install -y -q --no-install-recommends docker.io docker-cli docker-buildx git curl ca-certificates python3 \
	xz-utils make >>"$R/apt.log" 2>&1 || { say "FAILED apt-get install (see results/apt.log)"; exit 1; }
systemctl restart docker
docker version >/dev/null 2>&1 || { say "FAILED docker does not answer"; exit 1; }
# Go as go.mod names it, checked against go.dev's published SHA-256.
gov=$(cat "$P/go-version")
if [ ! -x $W/go/bin/go ] || [ "$($W/go/bin/go env GOVERSION)" != "go$gov" ]; then
	sum=$(curl -fsSL 'https://go.dev/dl/?mode=json&include=all' | python3 -c "
import json, sys
for r in json.load(sys.stdin):
    for f in r['files']:
        if f['filename'] == 'go$gov.linux-amd64.tar.gz':
            print(f['sha256'])" | head -1)
	curl -fsSL -o /tmp/go.tgz "https://go.dev/dl/go$gov.linux-amd64.tar.gz"
	echo "$sum  /tmp/go.tgz" | sha256sum -c --quiet || { say "FAILED Go $gov checksum"; exit 1; }
	rm -rf $W/go && tar -C $W -xzf /tmp/go.tgz
fi
# Node 22 (ci.yml), checked against nodejs.org's SHASUMS256.txt.
if [ ! -x $W/node/bin/node ]; then
	base=https://nodejs.org/dist/latest-v22.x
	curl -fsSL -o /tmp/SHASUMS256.txt $base/SHASUMS256.txt
	f=$(grep -o 'node-v[0-9.]*-linux-x64.tar.xz' /tmp/SHASUMS256.txt | head -1)
	curl -fsSL -o "/tmp/$f" "$base/$f"
	(cd /tmp && grep " $f\$" SHASUMS256.txt | sha256sum -c --quiet) || { say "FAILED Node checksum"; exit 1; }
	mkdir -p $W/node && tar -C $W/node --strip-components=1 -xJf "/tmp/$f"
fi
# AppArmor additions as ci.yml gives the runner, for profiles that exist.
for f in "$P"/testudo/packaging/apparmor/*; do
	p=$(basename "$f")
	[ -f "/etc/apparmor.d/$p" ] || continue
	install -d /etc/apparmor.d/testudo /etc/apparmor.d/local
	install -m 0644 "$f" /etc/apparmor.d/testudo/
	line="include if exists <testudo/$p>"
	grep -qxF "$line" "/etc/apparmor.d/local/$p" 2>/dev/null || echo "$line" >>"/etc/apparmor.d/local/$p"
	apparmor_parser -r -T -W "/etc/apparmor.d/$p"
done
# GitHub's runners do not let a user make a user namespace (AppArmor's
# restriction on Ubuntu), so the real-kernel tests skip in test-unit and
# run in test-netns's privileged containers. Debian allows it; switch it
# off the same way, or they run unprivileged where eBPF maps are refused.
sysctl -qw kernel.unprivileged_userns_clone=0
# ci-local runs as a user (user, the live system's) in the docker group.
usermod -aG docker user
rm -rf $W/testudo && cp -a "$P/testudo" $W/testudo
chown -R user:user $W/testudo $W/home
say "READY go=$($W/go/bin/go env GOVERSION) node=$($W/node/bin/node --version) docker=$(docker version -f '{{.Server.Version}}')"
cd $W/testudo
sudo -u user env HOME=$W/home PATH="$W/go/bin:$W/node/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin" \
	GOPATH=$W/home/go GOFLAGS=-modcacherw sh scripts/ci-local.sh $(cat "$P/jobs") 2>&1 | tee "$R/ci-local.out"
rc=$(tail -40 "$R/ci-local.out" | grep -c '^FAIL ')
cp -r dist/ci-local "$R/" 2>/dev/null
post
say "DONE failed=$rc"
sync
