#!/usr/bin/env python3
"""Run by unit-test.sh inside the systemd container: network access over the
console's API, then FreeRADIUS under its unit as its own user."""
import http.cookiejar, json, re, ssl, subprocess, sys, time, urllib.parse, urllib.request

fails = 0


def check(ok, what):
    global fails
    print(("ok   " if ok else "FAIL ") + what)
    fails += 0 if ok else 1


def sh(c):
    return subprocess.run(c, shell=True, capture_output=True, text=True)


pw = ""
for _ in range(60):
    m = re.search(r"password: (\S+)", sh("journalctl -u testudo --no-pager").stdout)
    if m:
        pw = m.group(1)
        break
    time.sleep(2)
if not pw:
    sys.exit("no first-run password in testudo's journal")
ctx = ssl.create_default_context()
ctx.check_hostname, ctx.verify_mode = False, ssl.CERT_NONE
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()), urllib.request.HTTPSHandler(context=ctx))
base = ""
for _ in range(60):
    for b in ("https://127.0.0.1:8443", "http://127.0.0.1:8443", "http://127.0.0.1:8080"):
        try:
            op.open(b + "/login", urllib.parse.urlencode({"username": "testudo", "password": pw}).encode(), timeout=5)
            base = b
            break
        except Exception:
            pass
    if base:
        break
    time.sleep(2)
if not base:
    sys.exit("the console does not answer")


def call(m, p, body=None, hdr=None):
    h = {"Content-Type": "application/json"}
    h.update(hdr or {})
    r = urllib.request.Request(base + "/api/v1/" + p, method=m, data=json.dumps(body).encode() if body is not None else None, headers=h)
    try:
        with op.open(r) as x:
            raw = x.read()
            return json.loads(raw) if raw else {}
    except urllib.error.HTTPError as e:
        sys.exit(f"{m} {p}: {e.code} {e.read().decode()[:300]}")


def make(p, body):
    o = call("POST", p, body)
    try:
        op.open(urllib.request.Request(base + "/api/v1/apply/confirm", method="POST"))
    except urllib.error.HTTPError:
        pass
    return o


sec = make("credentials", {"name": "sw", "type": "psk", "value": "unit-secret-0123456789"})
sw = make("radius-clients", {"name": "sw", "enabled": True, "addresses": ["127.0.0.1"], "secret": sec["id"], "vendor": "generic"})
z = {n: make("zones", {"name": n, "default_action": "drop"})["id"] for n in ["registration", "quarantine"]}
make("nac-roles", {"name": "Registration", "zone": z["registration"], "vlans": [{"vid": 900}], "builtin": "registration"})
make("nac-roles", {"name": "Quarantine", "zone": z["quarantine"], "vlans": [{"vid": 999}], "builtin": "quarantine"})
make("nac-settings", {"name": "unit", "enabled": True, "mab": True})
make("nac-policies", {"name": "quarantined", "enabled": True, "sequence": 1, "when": {"endpoint_state": "quarantined"}, "result": "quarantine"})
make("nac-policies", {"name": "others", "enabled": True, "sequence": 9, "result": "registration"})
make("nac-scopes", {"name": "sw", "applies": "switch", "mode": "enforce", "client": sw["id"]})


def mab(mac):
    u = mac.replace("-", "").lower()
    r = sh(f"""printf 'User-Name = "{u}", User-Password = "{u}", Calling-Station-Id = "{mac}", Service-Type = Call-Check, Message-Authenticator = 0x00\\n' |
        /usr/lib/testudo/freeradius/bin/radclient -x -t 3 -r 2 127.0.0.1:1812 auth unit-secret-0123456789""").stdout
    m = re.search(r'Tunnel-Private-Group-I[dD](?::\d+)? = "?(?:\d+:)?(\d+)', r)
    return m.group(1) if m and "Access-Accept" in r else ("reject" if "Access-Reject" in r else "no answer")


def wait(f, want, secs=60):
    got = None
    for _ in range(secs):
        got = f()
        if got == want:
            return got
        time.sleep(1)
    return got


check(wait(lambda: mab("02-AA-00-00-00-01"), "900") == "900", "MAB through FreeRADIUS under its unit: registration (VLAN 900)")
# Testudo decided it (the fallback table would answer the same VLAN): the
# decision API was reachable for the daemon's user.
decided = [x for x in call("GET", "nac/sessions") if x["request"].get("mac") == "02:aa:00:00:00:01"]
check(len(decided) == 1 and decided[0]["decision"].get("result") == "registration",
      "Testudo decided it over the decision socket (not the fallback table)")
pid = sh("systemctl show -p MainPID --value testudo-radius").stdout.strip()
user = sh(f"ps -o user= -p {pid}").stdout.strip()
check(user == "testudo-radius", f"radiusd runs as testudo-radius (pid {pid}, {user})")
check(sh("ls /var/log/testudo-radius/radius.log").returncode == 0, "radiusd writes its log")
# A quarantine: Testudo writes the list and sends a HUP (paced); FreeRADIUS
# keeps running with the same process.
make("nac-endpoints", {"name": "pi", "mac": "02:aa:00:00:00:66", "quarantined": True, "quarantine_reason": "unit test"})
check(wait(lambda: mab("02-AA-00-00-00-66"), "999") == "999", "a quarantined device: VLAN 999")
time.sleep(15)
check(sh("systemctl is-active testudo-radius").stdout.strip() == "active", "FreeRADIUS is still running after the HUP")
check(sh("systemctl show -p MainPID --value testudo-radius").stdout.strip() == pid, "the same process took the HUP (no restart)")
denied = sh("journalctl -k --no-pager | grep -c 'apparmor=\"DENIED\".*testudo-radiusd'").stdout.strip()
print(f"note AppArmor denials for testudo-radiusd: {denied or 0} (the profile is loaded only where the host's AppArmor is)")
# Testudo stopped: FreeRADIUS answers from its fallback table, which has the
# quarantine the HUP brought.
sh("systemctl stop testudo")
check(wait(lambda: mab("02-AA-00-00-00-66"), "999", 30) == "999", "Testudo stopped: the fallback table has the quarantine (VLAN 999)")
check(wait(lambda: mab("02-AA-00-00-00-02"), "900", 30) == "900", "Testudo stopped: an unknown device is registered by the fallback")
print("all passed" if not fails else f"{fails} failed")
if fails:
    print(sh("journalctl -u testudo-radius --no-pager -n 20; tail -20 /var/log/testudo-radius/radius.log").stdout)
sys.exit(1 if fails else 0)
