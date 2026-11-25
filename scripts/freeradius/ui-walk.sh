#!/bin/sh
# Runs scripts/ui-nac.mjs against a console with Testudo's FreeRADIUS: the
# console in the netns image (Debian 12 with the package, privileged so its
# helper runs FreeRADIUS), a RADIUS client on the loopback, and real
# sessions from radclient (a printer by MAC, an unknown device, a
# quarantined one). Needs Docker, the image (scripts/netns-image/build.sh)
# and Playwright as for the other walks (TESTUDO_CHROMIUM, run from a
# directory with playwright in node_modules: TESTUDO_PLAYWRIGHT_DIR).
#
# The switch's device pages need a polled switch: with an snmpsim image
# that holds recordings of real devices (TESTUDO_SNMPSIM_IMAGE, default the
# scan lab's), a recorded ArubaOS-CX 6300M answers SNMP beside the console
# and is the RADIUS client's network device; its port 1/1/7 carries the
# sessions. Without the image the device page checks are skipped.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
port=${TESTUDO_NAC_PORT:-18490}
name=testudo-nac-walk
tmp=$(mktemp -d)
trap 'docker rm -f "$name" "$name-sim" >/dev/null 2>&1; rm -rf "$tmp"' EXIT
(cd "$root" && CGO_ENABLED=0 go build -o "$tmp/testudo" ./cmd/testudo)
chmod -R a+rX "$tmp"
docker rm -f "$name" >/dev/null 2>&1 || true
docker run -d --name "$name" --privileged -p "127.0.0.1:$port:$port" -v "$tmp:/t:ro" testudo-netns:12 \
	/t/testudo web --listen "0.0.0.0:$port" --storage /var/lib/testudo --db /var/lib/testudo/testudo.db --allow-netops-write >/dev/null
pw=
for i in $(seq 1 30); do
	pw=$(docker logs "$name" 2>&1 | sed -n 's/.*password: \([^ ]*\).*/\1/p' | head -1)
	[ -n "$pw" ] && break
	sleep 1
done
[ -n "$pw" ] || { echo "the console did not start" >&2; exit 1; }
sim=${TESTUDO_SNMPSIM_IMAGE:-harbor.test.internal.exanio.net/exanio/scan-lab/snmpsim:1.0}
recorded=
if docker image inspect "$sim" >/dev/null 2>&1; then
	# snmpsim serves each recording to the v2c community named after it.
	docker rm -f "$name-sim" >/dev/null 2>&1 || true
	docker run -d --name "$name-sim" --network "container:$name" "$sim" snmpsim-command-responder --data-dir=/recordings \
		--agent-udpv4-endpoint=127.0.0.2:1161 --process-user=nobody --process-group=nogroup --cache-dir=/tmp/cache >/dev/null
	recorded=arubaos-cx_6300m
else
	echo "ui-walk: no snmpsim image ($sim): the device page checks are skipped" >&2
fi
# A switch on the loopback, the drafts' roles and policies, then sessions.
python3 -I - "http://127.0.0.1:$port" "$pw" "$recorded" <<'EOF'
import http.cookiejar, json, sys, time, urllib.parse, urllib.request
base, pw, recorded = sys.argv[1], sys.argv[2], sys.argv[3]
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
for _ in range(30):
    try:
        op.open(base + "/login", urllib.parse.urlencode({"username": "testudo", "password": pw}).encode()); break
    except Exception:
        time.sleep(1)
def make(path, body):
    try:
        r = op.open(urllib.request.Request(base + "/api/v1/" + path, method="POST", data=json.dumps(body).encode(), headers={"Content-Type": "application/json"}))
    except urllib.error.HTTPError as e:
        sys.exit(f"{path} {body.get('name')}: {e.code} {e.read().decode()[:500]}")
    o = json.load(r)
    try: op.open(urllib.request.Request(base + "/api/v1/apply/confirm", method="POST"))
    except urllib.error.HTTPError: pass
    return o["id"]
secret = make("credentials", {"name": "walk-secret", "type": "psk", "value": "walk-secret-0123456789"})
client = {"name": "sw-core-01", "enabled": True, "addresses": ["127.0.0.1"], "secret": secret, "vendor": "voss", "coa": True}
if recorded:
    # The recorded switch is the client's network device.
    comm = make("credentials", {"name": "sim-community", "type": "password", "value": recorded})
    prof = make("snmp-profiles", {"name": "sim-v2c", "version": "v2c", "community_credential": comm, "port": 1161})
    client["device"] = make("network-devices", {"name": "core-6300", "match": "127.0.0.2", "address": "127.0.0.2", "profile": prof,
                                                "allow_v2c": True, "role": "access"})
sw = make("radius-clients", client)
z = {n: make("zones", {"name": n, "default_action": "drop"}) for n in ["printers", "registration", "quarantine"]}
prn = make("nac-roles", {"name": "Printers", "zone": z["printers"], "vlans": [{"vid": 30}], "filter": "printing-only"})
make("nac-roles", {"name": "Registration", "zone": z["registration"], "vlans": [{"vid": 900}], "builtin": "registration"})
make("nac-roles", {"name": "Quarantine", "zone": z["quarantine"], "vlans": [{"vid": 999}], "builtin": "quarantine"})
host = make("hosts", {"name": "print-01", "mac": "00:17:c8:00:00:19", "addresses": ["10.0.30.19"]})
make("nac-settings", {"name": "walk", "enabled": True, "mab": True})
make("nac-policies", {"name": "quarantined-endpoints", "enabled": True, "sequence": 1, "when": {"endpoint_state": "quarantined"}, "result": "quarantine"})
make("nac-policies", {"name": "printers-by-mac", "enabled": True, "sequence": 4, "when": {"methods": ["mab"], "hosts": [host]}, "result": "role", "role": prn})
make("nac-policies", {"name": "everything-else", "enabled": True, "sequence": 9, "when": {}, "result": "registration"})
make("nac-scopes", {"name": "core", "applies": "switch", "mode": "enforce", "client": sw})
make("nac-endpoints", {"name": "pi-lab", "mac": "b8:27:eb:44:10:c2", "quarantined": True, "quarantine_reason": "walk"})
EOF
docker exec "$name" sh -c '
for m in 00-17-C8-00-00-19 AA-BB-CC-00-00-01 B8-27-EB-44-10-C2; do u=$(echo $m | tr -d - | tr A-F a-f)
echo "User-Name = \"$u\", User-Password = \"$u\", Calling-Station-Id = \"$m\", NAS-Port-Id = \"1/1/7\", NAS-IP-Address = 127.0.0.1, Message-Authenticator = 0x00" |
	/usr/lib/testudo/freeradius/bin/radclient -t 2 -r 3 127.0.0.1:1812 auth walk-secret-0123456789 >/dev/null
done'
cd "${TESTUDO_PLAYWRIGHT_DIR:-.}"
TESTUDO_RECORDED="$recorded" TESTUDO_URL="http://127.0.0.1:$port" TESTUDO_PASSWORD="$pw" TESTUDO_SHOTS="${TESTUDO_SHOTS:-$root/docs/design/nac/screenshots}" node "$root/scripts/ui-nac.mjs"
