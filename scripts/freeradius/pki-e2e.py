#!/usr/bin/env python3
"""Certificates for network access, end to end against Testudo's
FreeRADIUS (docs/design/nac/adr-nac.md R11): a server certificate from the
internal CA, a client certificate signed from a request, EAP-TLS with it,
revocation, enrolment over EST and SCEP (scepclient) with one-time codes, the
endpoint binding
both ways, the session's identity from the e-mail SAN, the public CRL.
Run by pki-test.sh. Usage: pki-e2e.py <base-url> <password> <workdir> <container>"""
import base64, http.cookiejar, json, re, subprocess, sys, time, urllib.parse, urllib.request

base, pw, work, ctr = sys.argv[1:5]
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
for _ in range(30):
    try:
        op.open(base + "/login", urllib.parse.urlencode({"username": "testudo", "password": pw}).encode())
        break
    except Exception:
        time.sleep(1)
fails = 0


def check(ok, what):
    global fails
    print(("ok   " if ok else "FAIL ") + what)
    fails += 0 if ok else 1


def call(m, path, body=None):
    req = urllib.request.Request(base + path, method=m, data=json.dumps(body).encode() if body is not None else None,
                                 headers={"Content-Type": "application/json"})
    try:
        with op.open(req) as r:
            raw = r.read()
            return json.loads(raw) if raw else {}
    except urllib.error.HTTPError as e:
        sys.exit(f"{m} {path}: {e.code} {e.read().decode()[:400]}")


def confirm():
    try:
        op.open(urllib.request.Request(base + "/api/v1/apply/confirm", method="POST"))
    except urllib.error.HTTPError:
        pass


def make(path, body):
    o = call("POST", "/api/v1/" + path, body)
    confirm()
    return o


def sh(cmd):
    return subprocess.run(cmd, shell=True, capture_output=True, text=True)


def eap(conf, mac):
    r = sh(f"docker exec {ctr} eapol_test -c {conf} -a 127.0.0.1 -s pki-secret-0123456789 -M {mac} -r 0 -t 10")
    return "SUCCESS" in r.stdout


cert = make("certificates", {"name": "radius", **call("POST", "/api/v1/pki/issue", {"domains": ["radius.test"]})})
ca = make("certificate-authorities", {"name": "testudo-nac", "source": "testudo", "authority": "nac"})
secret = make("credentials", {"name": "sw", "type": "psk", "value": "pki-secret-0123456789"})
sw = make("radius-clients", {"name": "sw", "enabled": True, "addresses": ["127.0.0.1"], "secret": secret["id"], "vendor": "generic"})
zone = make("zones", {"name": "clients", "default_action": "drop"})
reg = make("zones", {"name": "registration", "default_action": "drop"})
corp = make("nac-roles", {"name": "Corporate", "zone": zone["id"], "vlans": [{"vid": 20}]})
make("nac-roles", {"name": "Registration", "zone": reg["id"], "vlans": [{"vid": 900}], "builtin": "registration"})
make("nac-settings", {"name": "pki", "enabled": True, "eap_tls": True, "mab": True, "server_certificate": cert["id"], "trusted_cas": [ca["id"]]})
make("nac-policies", {"name": "certificates", "enabled": True, "sequence": 1, "when": {"methods": ["eap-tls"], "issuers": [ca["id"]]}, "result": "role", "role": corp["id"]})
make("nac-scopes", {"name": "all", "applies": "switch", "mode": "enforce", "client": sw["id"]})


def conf(name, ident):
    open(f"{work}/{name}.conf", "w").write(f'network={{\n\tkey_mgmt=IEEE8021X\n\teap=TLS\n\tidentity="{ident}"\n\tclient_cert="/w/{name}.pem"\n\tprivate_key="/w/{name}.key"\n\teapol_flags=0\n}}\n')
    return f"/w/{name}.conf"


# 1. Signed from a request, EAP-TLS, revoked.
sh(f"openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout {work}/a.key -out {work}/a.csr -subj /CN=LT-0391 -addext subjectAltName=email:j.schmidt@corp.example")
issued = call("POST", "/api/v1/nac/certificates", {"csr": open(f"{work}/a.csr").read()})
open(f"{work}/a.pem", "w").write(issued["chain_pem"])
ca_conf = conf("a", "LT-0391")
# 2. Over EST with a one-time code, bound to its endpoint.
ep = make("nac-endpoints", {"name": "lt-0392", "mac": "3c:7c:3f:12:aa:92"})
code = call("POST", "/api/v1/nac/enrolment-codes", {"endpoint": ep["id"], "cn": "LT-0392"})["code"]
sh(f"openssl req -new -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -keyout {work}/b.key -outform DER -out {work}/b.der -subj /CN=device -addext subjectAltName=email:a.meyer@corp.example")


def enrol(c):
    req = urllib.request.Request(base + "/.well-known/est/simpleenroll", method="POST", data=base64.b64encode(open(f"{work}/b.der", "rb").read()),
                                 headers={"Content-Type": "application/pkcs10", "Authorization": "Basic " + base64.b64encode(f"device:{c}".encode()).decode()})
    try:
        return urllib.request.urlopen(req).read()
    except urllib.error.HTTPError as e:
        return e.code


p7 = enrol(code)
open(f"{work}/b.p7", "wb").write(base64.b64decode(p7))
sh(f"openssl pkcs7 -inform DER -in {work}/b.p7 -print_certs -out {work}/b.pem")
check(enrol(code) == 401, "EST: a code works once")
b_conf = conf("b", "LT-0392")
sh(f"docker exec {ctr} mkdir -p /w; docker cp {work}/. {ctr}:/w")
# 3. Over SCEP with scepclient (Debian's scep), the code as challenge password.
ep_c = make("nac-endpoints", {"name": "lt-0393", "mac": "3c:7c:3f:12:aa:93"})
code_c = call("POST", "/api/v1/nac/enrolment-codes", {"endpoint": ep_c["id"], "cn": "LT-0393"})["code"]
scep_url = "http://127.0.0.1:" + base.rsplit(":", 1)[1] + "/cgi-bin/pkiclient.exe"


# GetCACert answers the RA and the authority; the request is encrypted to
# the RA (the one that is no CA). scepclient encrypts to every certificate
# unless told the RA's fingerprint, and cannot encrypt to an ECDSA authority.
open(f"{work}/scep.p7", "wb").write(urllib.request.urlopen(base + "/cgi-bin/pkiclient.exe?operation=GetCACert").read())
sh(f"openssl pkcs7 -inform DER -in {work}/scep.p7 -print_certs -out {work}/scep-certs.pem")
ra_fp = ""
for i, blk in enumerate(open(f"{work}/scep-certs.pem").read().split("-----END CERTIFICATE-----")[:-1]):
    pem = blk[blk.index("-----BEGIN"):] + "-----END CERTIFICATE-----\n"
    open(f"{work}/scep-{i}.pem", "w").write(pem)
    if "CA:TRUE" not in sh(f"openssl x509 -in {work}/scep-{i}.pem -noout -text").stdout:
        ra_fp = sh(f"openssl x509 -in {work}/scep-{i}.pem -noout -fingerprint -sha256").stdout.split("=")[1].strip().replace(":", "").lower()
check(ra_fp != "", "SCEP: GetCACert answers an RA beside the authority")


def scep(c, n):
    sh(f"docker exec {ctr} rm -f /w/{n}.key /w/{n}.pem")
    r = sh(f"docker exec {ctr} scepclient -server-url {scep_url} -ca-fingerprint {ra_fp} -challenge {c} -cn LT-0393 -private-key /w/{n}.key -certificate /w/{n}.pem")
    ok = sh(f"docker exec {ctr} test -s /w/{n}.pem").returncode == 0
    if not ok and n == "c":
        print("\n".join((r.stdout + r.stderr).splitlines()[-8:]))
    return ok


check(scep(code_c, "c"), "SCEP: scepclient enrols with the one-time code")
check(not scep(code_c, "c2"), "SCEP: the code works once")
open(f"{work}/c.conf", "w").write('network={\n\tkey_mgmt=IEEE8021X\n\teap=TLS\n\tidentity="LT-0393"\n\tclient_cert="/w/c.pem"\n\tprivate_key="/w/c.key"\n\teapol_flags=0\n}\n')
sh(f"docker cp {work}/c.conf {ctr}:/w/c.conf")
c_conf = "/w/c.conf"
time.sleep(5)
check(eap(ca_conf, "3c:7c:3f:12:aa:91"), "EAP-TLS with a certificate Testudo signed")
check(eap(b_conf, "3c:7c:3f:12:aa:92"), "EAP-TLS with a certificate enrolled over EST")
check(eap(c_conf, "3c:7c:3f:12:aa:93"), "EAP-TLS with a certificate enrolled over SCEP")
check(not eap(b_conf, "3c:7c:3f:12:aa:99"), "the bound certificate is refused from another MAC")
ids = [x["decision"]["identity"] for x in call("GET", "/api/v1/nac/sessions") if x["request"]["mac"] == "3c:7c:3f:12:aa:92"]
check(ids == ["a.meyer@corp.example"], "the session's person comes from the e-mail SAN: " + str(ids))
call("POST", f"/api/v1/nac/certificates/{issued['serial']}/revoke", {"reason": "lost laptop"})
time.sleep(5)
check(not eap(ca_conf, "3c:7c:3f:12:aa:91"), "a revoked certificate is refused")
crl = urllib.request.urlopen(base + "/pki/nac.crl").read()
open(f"{work}/nac.crl", "wb").write(crl)
check(issued["serial"].upper().lstrip("0") in sh(f"openssl crl -in {work}/nac.crl -noout -text").stdout.upper(), "the public CRL lists the revoked serial")

# 4. PEAP-MSCHAPv2 through ntlm_auth and winbind (pki-test.sh made a
# standalone Samba, NetBIOS name NACTEST, with the user alice).
check("winbindd_priv" in sh(f"docker exec {ctr} id -nG testudo-radius").stdout.split(),
      "installing winbind after the package put testudo-radius in winbindd_priv (the trigger)")
st = next(x for x in call("GET", "/api/v1/nac-settings") if x["name"] == "pki")
st["peap"] = True
req = urllib.request.Request(base + "/api/v1/nac-settings/" + st["id"], method="PUT", data=json.dumps(st).encode(),
                             headers={"Content-Type": "application/json", "If-Match": f'"{st["version"]}"'})
op.open(req).read()
confirm()
make("nac-policies", {"name": "passwords", "enabled": True, "sequence": 2, "when": {"methods": ["peap"]}, "result": "role", "role": corp["id"]})
chain = call("GET", "/api/v1/certificates/" + cert["id"]).get("chain_pem", "")
blocks = re.findall(r"-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----", chain, re.S)
open(f"{work}/peap-ca.pem", "w").write(blocks[-1] + "\n")


def peap(name, ident, password):
    open(f"{work}/{name}.conf", "w").write(f'network={{\n\tkey_mgmt=IEEE8021X\n\teap=PEAP\n\tidentity="{ident}"\n\tpassword="{password}"\n'
                                           f'\tca_cert="/w/peap-ca.pem"\n\tphase2="auth=MSCHAPV2"\n\teapol_flags=0\n}}\n')
    return f"/w/{name}.conf"


confs = [peap("p1", "alice", "Secret-123"), peap("p2", "NACTEST\\alice", "Secret-123"), peap("p3", "alice", "wrong")]
sh(f"docker cp {work}/peap-ca.pem {ctr}:/w/; for f in p1 p2 p3; do docker cp {work}/$f.conf {ctr}:/w/; done")
time.sleep(5)
check(eap(confs[0], "3c:7c:3f:12:aa:94"), "PEAP-MSCHAPv2 through ntlm_auth: alice")
check(eap(confs[1], "3c:7c:3f:12:aa:95"), "PEAP-MSCHAPv2 with DOMAIN\\user")
check(not eap(confs[2], "3c:7c:3f:12:aa:96"), "PEAP with a wrong password is refused")
d = [x["decision"] for x in call("GET", "/api/v1/nac/sessions") if x["request"]["mac"] == "3c:7c:3f:12:aa:94"]
check(len(d) == 1 and d[0].get("identity") == "alice" and d[0].get("role") == "Corporate", "the PEAP session is alice's, role Corporate: " + json.dumps(d)[:300])
print("all passed" if not fails else f"{fails} failed")
sys.exit(1 if fails else 0)
