# ADR: network access control with FreeRADIUS 3.2 (prompt 13, step 2)

Status: **answered 2026-11-24** (Q1–Q5 and two corrections, see "Answers"
at the end; R4, R5, R9 and R11 rewritten accordingly). Context: the audit
[audit.md](audit.md) and the drafts beside this file. The decisions fixed
by the brief (engine 3.2.10, no 4.0 yet, own build, separate GPL process,
HA follows the firewall role, PEAP opt-in, Off / Monitor / Enforce) are
recorded as given; the fixed "fail mode reject" was changed by Noah into a
per-site setting (R4).

## R1. Build and supply chain

**Source.** `freeradius-server-3.2.10.tar.gz` from freeradius.org, checked
three ways before anything is built:

1. its detached `.sig` against the packages@freeradius.org key, whose
   fingerprint is pinned in `packaging/freeradius/KEYS` (taken once from
   two independent places: freeradius.org and keys.openpgp.org);
2. its SHA-256, pinned in `packaging/freeradius/SOURCES`;
3. its tree against the git tag `release_3_2_10` (commit `9071ea04`,
   tag signed by `A5C5 E99D FB9B 5C1F 70A7 A2FF D9B9 33C1 2AED 74F0`).

Any mismatch stops the build.

**Build.** `scripts/freeradius/build.sh` runs in a build image pinned by
digest (Debian 12, the floor Testudo's `.deb` already targets), with the
toolchain and `-dev` packages pinned by version in
`packaging/freeradius/build-deps.lock`. `SOURCE_DATE_EPOCH`, fixed paths
and `-ffile-prefix-map` make it reproducible; CI builds twice and compares
hashes.

**Modules.** Only what Testudo renders: `rlm_eap` with `tls`, `ttls`,
`peap`, `mschapv2`; `rlm_mschap` (only for PEAP, through `ntlm_auth`,
Q2); `rlm_rest`, `rlm_linelog`, `rlm_detail` (buffers accounting while
Testudo cannot take it, R4), `rlm_files` (the fallback table, R4),
`rlm_always`, `rlm_attr_filter`, `rlm_utf8`; OCSP support in the EAP TLS
code (R11). Built without SQL, LDAP, Perl, Python, Kerberos, Redis, unix,
pap/chap outside a tunnel, and with `udpfromto` (replies leave from the
address the request came to: R6). A test lists the installed `rlm_*.so`
against this allow-list.

**Layout and identity.** Binaries, libraries and dictionaries under
`/usr/lib/testudo/freeradius/`; configuration rendered into
`/var/lib/testudo/radius/` (never `/etc/freeradius`); runs as the system
user `testudo-radius` under `testudo-radius.service` (hardened like
`testudo-ips.service`, `CapabilityBoundingSet=` empty: every RADIUS port
is above 1024), with an AppArmor profile in `packaging/apparmor/`.

**Packaging.** A separate binary package `testudo-freeradius`
(`3.2.10-testudoN`, GPL-2.0) from the same pipeline; `testudo` Recommends
it. Keeping it separate keeps the licences apart and lets a FreeRADIUS or
OpenSSL fix ship without a Testudo change. Each release publishes the
source package (upstream tarball, our build scripts, any patches, the
lock files): GPL §3 by shipping the source next to the binary.
`docs/THIRD_PARTY.md` gets the FreeRADIUS row and the libraries.

**SBOM and advisories.** The build writes a CycloneDX SBOM (FreeRADIUS,
its configure flags, every library it links, with versions from the build
image's package database), shipped in the package and attached to the
release. A scheduled CI job watches FreeRADIUS releases and security
notices and the Debian security tracker for the linked libraries.
Response time: critical and high within 7 days as a Testudo patch
release; others with the next release. Documented in `docs/operations.md`.

**Runtime check.** The build writes a manifest (version, SHA-256 of
`radiusd` and each shared object). Testudo embeds the manifest of the
build it was released with and refuses to set any scope to Monitor or
Enforce when the installed files do not match. Health then says so in
words ("FreeRADIUS is not the build shipped with Testudo 1.6.0: radiusd
differs"). The same check runs before each reload.

## R2. Renderer interface and the 4.0 path

`internal/radrender` defines a version-neutral input (clients, listeners,
EAP settings, certificate paths, the decision socket, dictionaries in use)
and an interface `Renderer{ Version() string; Render(Input) (Files, error) }`.
`internal/radrender/v3` is the only implementation: pure and
deterministic, with golden files per vendor and per method under
`v3/testdata/` (`go test ./internal/radrender/... -update`). Nothing
outside `v3` knows unlang or 3.2 file names. `radrender/v4` is added only
after 4.0.0 is stable, has EAP-TLS/PEAP/TTLS/CoA/RadSec parity, one 4.0.x
maintenance release is out and our own 4.0 build passes the same tests;
the stage picks the renderer from the installed build's manifest.

Rendered: `radiusd.conf` (security block R10, no proxying, thread pool),
`clients.conf`, `mods-enabled/{eap,rest,linelog,…}`, sites `default`,
`inner-tunnel`, `check-eap-tls`, `status`, `control-socket`, `tls`
(RadSec), dictionaries of the vendors in use.

## R3. Data model and the `radius` tag

New kinds, all relationships `Ref[T]` with roles so they show in
References:

| Kind | Fields (short) | Refs (role) |
| --- | --- | --- |
| `radius_client` | source addresses, vendor (`cisco`, `aruba-cx`, `unifi`, `generic`), CoA on/port (3799), RadSec on, site, accounting only | `Ref[NetworkDevice]` (`authenticates`), `Ref[Credential]` secret (`authenticates_with`), `Ref[Site]` |
| `nac_scope` | kind (`site`, `zone`, `ssid`, `switch`, `ports`), port range, SSID, **mode** Off/Monitor/Enforce, monitor until, **default role** (what Monitor and Off-with-checks hand out; empty: the port's own VLAN), note | `Ref[Zone]`, `Ref[radius_client]`, `Ref[Site]`, `Ref[nac_role]` (`applies_to`) |
| `nac_settings` (per site) | methods (EAP-TLS on, MAB on, PEAP off, TTLS off; unprotected never), TLS minimum version, re-authentication interval, **fail mode** `defaults` (default) / `reject` / `no_answer` (R4), default mode for traffic no scope covers (Off) | `Ref[Certificate]` server, `[]Ref[CertificateAuthority]` trusted for clients (R11), `Ref[Site]` |
| `nac_role` | name, VLAN choice per site and per client (R3a), session and idle timeout, ACL / filter id per vendor, bind into identity map; built-ins Registration and Quarantine | `Ref[Zone]` (`assigns_zone`) |
| `certificate_authority` (R11) | source `testudo` (a named CA of `internal/pki`) or `external` (imported chain), revocation (CRL URLs, OCSP URL, refresh, what a stale CRL means), use for client authentication | — |
| `nac_policy` | sequence (first match wins), conditions (method, users/groups, certificate fields, host, host group, device kind, OUI, endpoint state, client, device, port, SSID, site, schedule), result (role, reject, registration, quarantine) | refs for each condition and `Ref[nac_role]` (`assigns`) |
| `nac_endpoint` | MAC, owner, device kind, registration (by, until), quarantine (reason, since, by), certificate binding, note | `Ref[User]`, `Ref[Host]` |

**`nac_endpoint` holds only what is durable and decided** (registration,
quarantine, owner, binding). It is written through the cluster's leader
like an `access_grant`. First/last seen, current session and the decisions
are **run-time records** (R6), shown on the endpoint but not stored in the
model: an unknown MAC never creates a model object, and accounting never
writes the model. Registration and quarantine change no rendered file, so
under ADR 0017 they apply without a countdown.

**R3a. Role → VLAN when a zone spans several VLANs.** A zone can hold
several VLANs (one per interface or site, or several on one node). The
VLAN a role hands out is resolved per request:

1. the role's choice for that `radius_client`, if set;
2. else the role's choice for the site, if set;
3. else the zone's VLANs on the site's nodes (`vlan` → `interface.zone`),
   narrowed to those the switch carries (its VLAN table from SNMP);
   exactly one left → that one.

Several left, or none, is a **finding** on the role ("Corporate: zone
Clients has VLANs 20 and 21 on sw-core-01; choose one") and blocks
setting a scope that uses the role to Enforce; a request that still
meets it is answered by the fail mode (R4). The other direction (port →
zone, for zone scopes) is many-to-one and needs no choice. Where a vendor
takes VLAN names (EXOS netlogin), the VLAN's name is sent instead of its
number.

**The `radius` tag** sits on the reply struct the decision API fills:

```go
type Reply struct {
	VLAN    string `radius:"Tunnel-Type=VLAN;Tunnel-Medium-Type=IEEE-802;Tunnel-Private-Group-Id={value}"`
	Session int    `radius:"Session-Timeout={value};Termination-Action=RADIUS-Request"`
	Idle    int    `radius:"Idle-Timeout={value}"`
	ACL     string `radius:"Filter-Id={value}" radius_cisco:"Cisco-AVPair=ACS:CiscoSecure-Defined-ACL={value}" radius_aruba:"Aruba-User-Role={value}"`
}
```

`radius_<vendor>` replaces the generic attributes for that vendor. A test
parses every tag and checks each attribute name and enumerated value
against the dictionaries of our build (copied into testdata by the build).

## R4. The decision API over a UNIX socket

* Served by the Testudo engine (unprivileged) on
  `/run/testudo/radius/decide.sock`; directory `0750 testudo:testudo-radius`,
  socket `0660`. No TCP port. rlm_rest with `connect_uri_socket`, HTTP/1.1,
  JSON bodies in rlm_rest's attribute format.
* Calls: `authorize` (MAB, and the scope lookup for EAP), `post-auth`
  (after EAP: method, identity, client certificate fields; answers the
  role's reply attributes), `accounting` (start/interim/stop), and
  `check-eap-tls` (certificate binding and revocation during the
  handshake).
* Answers: **200** with attributes (accept and these attributes), **401**
  (reject, with a reason the log keeps). An explicit 401 always rejects.
  Anything else, a timeout (`connect_timeout = 0.1`, `timeout = 1.0`) or
  a refused connection (engine stopped) is `fail`, and the rendered unlang
  applies the **site's fail mode** (`nac_settings.fail_mode`, Q1):

  | Fail mode | When Testudo gives no decision |
  | --- | --- |
  | `defaults` (default) | FreeRADIUS answers from a **fallback table** rendered into its configuration (`rlm_files`): quarantined MACs → Quarantine; per scope its fallback role (Enforce: EAP-TLS with a certificate valid against a trusted authority → the scope's default role, MAB → Registration; Monitor: as Monitor; Off: as Off). Every fallback answer is marked and counted, and raises an alert |
  | `reject` | Access-Reject |
  | `no_answer` | `do_not_respond`: the switch treats the server as dead and applies its own default (critical VLAN, fail-open) |

  The fallback table holds only what is decidable from the request:
  client, port range, SSID, site, MAC; zone scopes are expanded into
  ports from the latest device data and refreshed with a HUP when that
  data changes (no commit). Accounting during an outage is written to a
  `detail` file and replayed to Testudo when it answers again.
* Evaluation is in memory: policies compiled at each model change,
  endpoints indexed by MAC, directory groups from the cache (last known
  membership kept up to 24 h; older than that the condition cannot be
  decided and the request is rejected with "directory unreachable").
  Budget 20 ms p99, measured by a benchmark in CI and by a histogram in
  Health.
* Every decision is recorded with the policy and the conditions that
  matched, in the new log category `nac` (R8), and in Monitor also the
  decision Enforce would have made.
* **Commit-confirm.** The stage artifact includes a digest of the compiled
  policies, roles, scopes and their modes, so a change to Enforce or to a
  role starts the countdown (ADR 0017). New requests get the new policy
  at once; **CoA to sessions already up is sent only after the change is
  confirmed**, so a rollback never has to undo re-authentications.

## R5. Modes and how they render per vendor

Scope precedence, most specific first: port range → switch → SSID → zone →
site; nothing matching falls to the site's default (Off). Two scopes of
the same specificity covering the same port are a finding, and the lower
mode of the two applies (Off < Monitor < Enforce) so an overlap never locks
anyone out by surprise. A request's zone is the zone of the port's
untagged VLAN as read by SNMP (audit §5); without device data a zone scope
cannot be matched and the switch or site scope applies.

| Mode | What Testudo answers |
| --- | --- |
| **Off, whole switch or site** | the switch is not rendered as a RADIUS client at all; requests from it are dropped and raise a finding ("sw-lab-01 sends requests but network access is Off for it") |
| **Off, zone / SSID / ports on a client** | MAB: accept, no attributes (Cisco IOS-XE, Aruba CX and UniFi keep the port's configured VLAN). EAP: the method runs (it has to, to finish), the result is accepted without a role; no policy is evaluated |
| **Monitor** | policies are evaluated and recorded; the answer is accept with the scope's default role (or no attributes); "would have" is logged and counted |
| **Enforce** | the policy result: role attributes, registration, quarantine or reject |

Vendor flavours (dictionary, VLAN attribute, CoA, ACL attribute) are
tested against the **c9s scan lab** (950-flux `apps/scan-lab-c9s`, Q4):
**Extreme EXOS 33.6** (netlogin dot1x and MAC, `Extreme-Netlogin-*`),
**Extreme VOSS 9.4** (EAPoL with EAP and NEAP) and **MikroTik RouterOS
7.24** (`/interface dot1x server`, `/radius incoming` for CoA/Disconnect):
two vendors with real NOS images. CoA support is verified per NOS in the
lab; where re-authenticate is missing, Disconnect is used. The lab has
**no wireless controller**: the wireless flavour is tested with
`hostapd` as an authenticator that sends what an access point sends
(SSID in `Called-Station-Id`), and UniFi, Cisco IOS-XE and Aruba AOS-CX
stay covered by golden files only until hardware exists. `generic` uses
RFC attributes only.

## R6. HA: answering only on the active node

* Both nodes render the same configuration and run `radiusd`. It listens
  on `*` for 1812/1813 (2083/TCP for RadSec). The firewall renders an
  input rule that admits RADIUS **only from the `radius_client` addresses
  and only to the pair's shared address**. The shared address exists only
  on the active node, so the standby never receives a request; no restart
  on failover. `udpfromto` makes replies leave from the shared address.
  A node outside a pair admits RADIUS to its own addresses.
* Health shows the engine as Active or Standby from `hastage.Active`, in
  step with the firewall role.
* State: `nac_endpoint` through Raft (R3); sessions and recent decisions
  are run-time records kept in the node's SQLite and handed to the HA
  partner the way identity entries are (`/cluster/v1/lanid` pattern), so a
  failover keeps sessions; the next interim update confirms them.
* CoA and Disconnect leave from the shared address, so only the active
  node sends them.

## R7. CoA and Disconnect from Go

Sent by the engine with `layeh.com/radius` (already a dependency,
MPL-2.0), with Message-Authenticator, to the client's CoA port, when a
policy, role, registration or quarantine changes (after confirm, R4) or an
admin clicks Re-authenticate / Disconnect. Per vendor: Cisco
`subscriber:command=reauthenticate` (and `bounce-host-port` for a VLAN
change on MAB), Aruba CX re-authenticate VSA, UniFi and generic
Disconnect-Request (RFC 5176). Switchable per `radius_client`. Each is
audited with the actor and the rule or event that caused it; a NAK or no
answer is shown on the session and raised in Alerts.

## R8. Identity map, accounting and the console

* **Accounting** feeds `lanid` with the new sources `802.1X` and `MAB`
  (confidence: session). The address comes from `Framed-IP-Address` when
  sent, else from Testudo's own view of the MAC (neighbour table, Kea
  leases on the zone's interface); until then the session is known by MAC
  only and user rules do not yet apply to it (shown as "waiting for an
  address").
* **Console** per the drafts: Policy › Network access with Overview,
  Policies, Roles, Endpoints, Sessions, RADIUS clients, Settings (seven);
  a Logs category "Network access" (`nac`); the wizard; cross-links on the
  network device and port pages, FrontPanel colour "access role",
  topology overlay "access role", the user's Access tab, hosts/devices →
  endpoint, portal pages, Certificates & credentials, Health, dashboard
  attention. **Divergence from the drafts:** the Policy group keeps
  Zero-trust access and Guest access (the drafts leave them out), six
  entries.
* Vocabulary additions: Network access, Endpoint, Role, Registration,
  Quarantine, RADIUS client, Off / Monitor / Enforce. FreeRADIUS terms only
  in Diagnostics.

## R9. One RADIUS server: the Go accounting listener goes

FreeRADIUS takes all RADIUS traffic, accounting included; the Go listener
in `internal/lanid/accounting.go` is removed (Noah's correction: no
second RADIUS server beside FreeRADIUS).

* A schema migration (next `SchemaVersion` in `confstore`) turns each
  `radius_accounting` into `radius_client` objects with *accounting
  only*: one per client network, its credential, and the accounting
  options carried over (group attribute Class/Filter-Id, directory for
  group lookup, session timeout). A non-standard listen port becomes an
  extra accounting listener in the rendered config. `radius_accounting`
  is then read only by the migration.
* The accounting handler of the decision API takes over the listener's
  behaviour and tests (identity-map source `radius` for accounting-only
  clients; `802.1X` / `MAB` for NAC sessions).
* Accounting-only clients need FreeRADIUS but no NAC scope: the engine
  runs as soon as any `radius_client` exists. Without the
  `testudo-freeradius` package they report "n/a here: FreeRADIUS is not
  installed" (ADR 0013) instead of silently not listening.

## R10. Security

`security { require_message_authenticator = yes; limit_proxy_state = yes }`
and the same per client (BlastRADIUS); no proxying configured; RadSec on
2083/TCP offered per client; weak methods neither built nor rendered,
PEAP only after an explicit switch with the warning from the draft; TLS
1.2 minimum (1.3 selectable); rendered secrets and keys `0640
root:testudo-radius`, written through the privileged helper and redacted
in the artifact (`Redact`); decision socket as in R4; every decision,
CoA, registration and quarantine audited with the rule that caused it.

## R11. Certificates: Testudo's CAs and existing PKIs

All four parts are in this prompt (Q5).

**Trust: a `certificate_authority` kind.** Today CA certificates are PEM
text fields on several kinds (LDAP, OIDC, controller, ACME). NAC gets a
real object instead: source `testudo` (a named CA of `internal/pki`) or
`external` (an imported chain: AD CS, the lab's dc1 CA, any enterprise
root and its issuing CAs). The older PEM fields stay as they are; moving
them onto this kind is a later step, not part of this prompt.

**Revocation of external CAs.** CRLs are fetched from the URLs in the CA
object (default: the certificates' CRL distribution points), refreshed on
their `nextUpdate` (at most every hour), rendered into a hashed CA/CRL
directory for FreeRADIUS (`check_crl = yes`) and taken with a HUP, not a
commit. OCSP through FreeRADIUS's own `ocsp { }` block (URL from AIA or
the object, nonce on, `softfail = no`). A CRL past its `nextUpdate` that
cannot be refreshed means "cannot decide": the site's fail mode applies
and Health says which authority is stale.

**Testudo's own CAs.** The RADIUS server certificate can come from the
internal CA; client certificates from a second named CA (`nac`). Revoked
serials are refused at once by the decision API's `check-eap-tls` call,
and the CA's CRL is published (HTTP on the console port) and rendered for
FreeRADIUS too.

**Certificate fields in policies.** Issuing authority (a
`Ref[CertificateAuthority]`), subject CN, SAN (UPN, DNS, e-mail), the
Microsoft template OID (`1.3.6.1.4.1.311.21.7`), and clientAuth in the EKU
(required).

**ACME.** The server certificate may be a `certificate` with
`source: acme` against an internal ACME CA (step-ca; Pebble in the lab),
reusing ADR 0019; renewal reloads FreeRADIUS with a HUP.

**Enrolment.** Testudo serves **EST** (RFC 7030, `globalsign/est`,
BSD-2-Clause) and **SCEP** (RFC 8894, `smallstep/scep`, MIT) on the
console's HTTPS port, issuing from the `nac` CA. An enrolment is
authorised by a one-time code bound to an endpoint or user (created in
the endpoint inspector or the wizard, shown once). Keys are made on the
device; Testudo only signs. Browser-made CSRs stay as the manual path.
For an external CA, EST requests can be **proxied** to that CA's EST
service (configured on the `certificate_authority`); AD CS is enrolled
directly through its own NDES/SCEP and only trusted here.

## Order of work (after approval)

As in the brief: build + SBOM + signature check → kinds and tags →
`radrender/v3` + golden files → `radstage` (`radiusd -XC`, atomic swap,
HUP, ADR 0013 status) → decision API → modes → MAB and registration →
accounting into the identity map, with the migration of
`radius_accounting` and removal of the Go listener (R9) → fail modes and
the fallback table (R4) → CoA and quarantine → `certificate_authority`,
EAP-TLS with the Testudo CA and external CAs, CRL/OCSP → ACME server
certificate → EST/SCEP enrolment (then the EST proxy) → PEAP opt-in via
`ntlm_auth` → HA → console and cross-links → Logs category → wizard.

Tests: reproducible build and signature check; golden files per vendor
(EXOS, VOSS, RouterOS, UniFi, Cisco, Aruba CX, generic); `radclient` and
`eapol_test` in the netns image (MAB, EAP-TLS with Testudo and external
CA, revoked by CRL and by OCSP, PEAP when on, reject, Monitor, Off, each
fail mode with the engine stopped); EST/SCEP enrolment with a client
(`estclient`, `sscep`); CoA against a test NAS (Go); accounting into the
identity map and the migration from `radius_accounting`; HA failover with
sessions kept (3-node cluster test); certificate renewal; Playwright walk
`scripts/ui-nac.mjs` against the drafts.

**Lab (c9s, 950-flux, branch + MR only, Noah merges).** A stage
`feat/scan-lab-tdo-nac`: EXOS, VOSS and RouterOS get 802.1X/MAB ports
towards the Testudo pair's shared address; supplicants are netnode
containers with `wpa_supplicant` (wired) and `eapol_test`, and `hostapd`
for the wireless flavour (a new netnode tag with a dot, e.g. `3.3`, for
Harbor's retention); the dc1 CA as the external PKI, Pebble for ACME; a
`nactest.sh` beside the existing suites, run live, then `failover.sh`.

## Answers (2026-11-24)

* **Port clash (correction).** No Go accounting listener beside
  FreeRADIUS: it is migrated and removed (R9).
* **Zones span VLANs (correction).** A zone can hold several VLANs; the
  role's VLAN is resolved per client and site (R3a).
* **Q1 Engine down.** Configurable per site: `nac_settings.fail_mode` =
  `defaults` (default; fallback table in FreeRADIUS), `reject` or
  `no_answer` (switch defaults). An explicit reject from Testudo always
  rejects (R4). This replaces the brief's fixed "reject".
* **Q2 PEAP.** As recommended: `ntlm_auth` (Samba winbind, node joined to
  the domain), optional, only when PEAP is on; TTLS/PAP through Testudo's
  LDAP bind.
* **Q3 Libraries.** As recommended: distribution OpenSSL, libcurl, talloc,
  json-c, pinned in the build image, listed in the SBOM.
* **Q4 Hardware.** The c9s scan lab in 950-flux: EXOS, VOSS, RouterOS;
  hostapd for the wireless flavour (R5).
* **Q5 PKIs.** All four: external CAs with CRL/OCSP, Testudo's own CAs,
  ACME-issued server certificates, EST/SCEP enrolment with an EST proxy
  to external CAs (R11).

## As built (in progress, 2026-11-24)

Branch `feat/nac`.

**Done**

* **R1 build.** `scripts/freeradius/build.sh` checks the tarball three
  ways (pinned SHA-256; signature against the pinned packages@freeradius.org
  key `BF23 84EC 6938 B974 4B03 E2A6 20E3 7C25 995B 4F85`, found identical at
  freeradius.org, keys.openpgp.org and keyserver.ubuntu.com; with
  `--check-tag`, the tree equals tag `release_3_2_10`, commit `9071ea04`:
  2452 identical files), then builds in Ubuntu 24.04 pinned by digest with
  packages from the archive snapshot `20261124T000000Z`
  (`packaging/freeradius/build-deps.ubuntu-24.04.lock` is compared on every
  build). Output: `testudo-freeradius_3.2.10-testudo1_amd64.deb` (14
  modules, exactly `modules.allow`; `proto_*` removed), CycloneDX SBOM (31
  components), manifest (SHA-256 per file), GPL source bundle.
  `scripts/freeradius/repro.sh` builds twice: byte-identical. The package
  installs on a clean Ubuntu 24.04 (user `testudo-radius`, directories,
  hardened `testudo-radius.service` with an empty capability set).
  Ubuntu 24.04 is the first target because the lab's Testudo VM is noble.
* **R3 kinds** in `internal/model/nac.go` (`radius_client`, `nac_scope`,
  `nac_settings`, `nac_role` with VLAN choices, `nac_policy`, `nac_endpoint`,
  `certificate_authority`), new reference roles, schema regenerated. Until
  the stage and decision API read them they are "stored only" (ADR 0013)
  with that reason.
* **R2 renderer** `internal/radrender` (version-neutral input) and
  `internal/radrender/v3`: golden files for three cases, determinism,
  secrets marked, and two Docker tests against our own build
  (`TESTUDO_FREERADIUS_IMAGE`, image from `scripts/freeradius/run-image.sh`):
  `radiusd -XC` accepts every case; and real MAB requests with `radclient`
  against a fake decision API on a UNIX socket: accept with VLAN, refusal,
  each fail mode (defaults: registration VLAN and quarantine from the
  fallback table; reject; no answer), accounting buffered in the detail
  file while the API fails and replayed when it answers.

**Found while building (decision API contract, R4)**

* In `post-auth`, `accounting` and `preacct` rlm_rest maps every **4xx to
  `invalid`** and only 5xx and transport errors to `fail`; 401 → `reject`
  holds only in `authorize`/`authenticate`. The API answers refusals with
  401 everywhere; the rendered unlang treats `invalid` as Testudo's refusal
  and `fail` as "no decision".
* The REST pool starts with **no connection** and retries after 1 s:
  otherwise FreeRADIUS would not start while Testudo is down (exactly when
  the fail mode matters), and would wait 30 s to reconnect.
* The fallback's quarantine lookup runs in post-auth, so it is
  `postauth_usersfile`; every accepting fallback branch ends in `ok` so it
  outranks the failed REST call.
* EXOS takes `Extreme-Netlogin-Vlan` (name) or `Extreme-Netlogin-Vlan-Tag`;
  the dictionary check of the `radius` tags (R3) is still to be written.

**Second round (2026-11-24, "continue")**

* **Paths changed from R1:** the engine runs as root without
  capabilities, and `/var/lib/testudo` is `0700`, so the daemon could not
  reach `/var/lib/testudo/radius`. FreeRADIUS lives in
  `/var/lib/testudo-radius` (`root:testudo-radius`, setgid: what the engine
  writes is readable by the daemon without a chown) with the decision
  socket there (`decide.sock`, `0660`), logs in `/var/log/testudo-radius`
  (setgid root, `UMask=0027`: the engine reads them). `testudo.service`
  may write the directory.
* **Two build targets:** Ubuntu 24.04 (lab, appliance) and Debian 12
  (Testudo's floor, the netns image); package versions
  `3.2.10-testudo1~ubuntu2404` / `~debian12`; both reproducible; one
  embedded manifest per target (`internal/radbuild`), checked against the
  installed one before every check and apply.
* **`radstage`** (`internal/radstage`): each configuration is rendered into
  `conf-<hash of its input>`, checked there with `radiusd -XC`, and
  `active` is swapped to it by rename; restart on a new generation
  (FreeRADIUS 3 re-reads clients and sites only on restart), HUP for
  run-time files. The quarantine list is a run-time file (Refresh): a
  quarantine or registration changes no artifact and starts no countdown;
  a change of policy, role, scope or mode does (the plan's digest is in the
  artifact). Two generations are kept. Without systemd (tests) the
  privileged helper starts radiusd itself.
* **`internal/nac`:** `Plan` (compiled per model change), R3a VLAN
  resolution, `Decide` (scope and mode, first-match policies with every
  condition recorded for "Why this role", Monitor's would-have), the
  `radius` tag `Reply` with vendor variants checked against the build's
  dictionaries, the decision API (`/v1/post-auth`, `/v1/authenticate`,
  `/v1/accounting`, `/v1/cert`), CoA/Disconnect with Message-Authenticator
  (accepted by FreeRADIUS itself as a NAS requiring it).
* **R9 done:** `confstore.MigrateRADIUSAccounting` (at start, after the
  secrets move) turns `radius_accounting` into accounting-only
  `radius_client`s with their IDs; new `radius_accounting` objects are
  refused; the Go listener is gone (`lanid.Accounting.Apply` keeps its
  logic); `TestLANIdentityEndToEnd` now sends accounting to the real
  FreeRADIUS in the netns image and passes.
* **Firewall:** the input chain admits RADIUS per client (1812 only for
  clients that may ask, 1813 and a client's own port, 2083 for RadSec),
  only to the pair's shared addresses on HA (`radius_client:<id>:radius`).
* **Engine:** stage after the services, decision API started when the
  directory exists, decisions logged in the new log category `nac`,
  sessions kept per MAC, accounting into the identity map (`802.1X`; MAB
  sessions are devices and bind no user), CoA after a confirmed change only
  for sessions whose answer changes (`nacImpact`, also the preview), on
  quarantine and registration, and from the console. API:
  `GET /api/v1/nac/sessions`, `GET /api/v1/nac/engine`,
  `POST /api/v1/nac/sessions/{mac}/reauthenticate|disconnect`; operators
  get `nac:write`.
* **Tests:** `scripts/freeradius/tests.sh` (all Docker-backed NAC tests:
  `radiusd -XC`, MAB fail modes, EAP-TLS with eapol_test end to end, CoA,
  dictionaries); `scripts/netns-image/build.sh` puts the Debian package
  into the netns image.
* **Decision contract detail:** FreeRADIUS reports the client certificate
  (`TLS-Client-Cert-*`) in post-auth; the e2e test sees the identity
  `j.schmidt@corp.example` from the certificate's e-mail SAN.
* **Model names** are objnames (no spaces): the drafts' policy names
  ("Company laptops with certificate") become the description shown in
  the console.

**Third round: the console (2026-11-24)**

* Policy › Network access with the seven tabs of the drafts: Overview (an
  OverviewPage definition `nac` with its own sources: attention, the four
  KPIs, where network access applies, by method, Monitor's would-have,
  recent rejects), Policies (sentences, conditions as pills, Then, the
  sessions each holds now; roles beside them with their VLAN), Roles,
  Endpoints and RADIUS clients (the model's tables), Sessions with the
  endpoint inspector (Why this role with every policy evaluated, the
  endpoint, port, scope and firewall consequence; Re-authenticate,
  Quarantine, Disconnect), Settings (scopes with Off / Monitor / Enforce,
  methods with the PEAP warning, the engine). Authorities are a tab of
  Certificates & credentials. Logs has the category "Network access".
  FreeRADIUS is in System › Health (failed with the reason, Active or
  Standby as the hint). The wizard "Set up network access" makes the
  shared secret, clients, roles, settings, the first policies and a
  Monitor scope per switch as one change.
* **Divergences from the drafts:** Sessions comes after RADIUS clients (live
  views sit before or after the model's tabs); object names are words
  without spaces, shown as "Printers by mac" with the description as the
  sentence; the Policies column "24 h" shows the sessions each policy
  holds now; the impact preview and the per-endpoint decision history are
  not in the console yet (the latter links to Logs).
* **Found in the walk:** decisions did not know which host groups a MAC is
  in (`Env.HostOf`, fixed: the printer got registration instead of its
  role); the request and CoA result had no JSON names (fixed).
* `scripts/ui-nac.mjs` (23 checks, light and dark screenshots into
  `docs/design/nac/screenshots`), run by `scripts/freeradius/ui-walk.sh`
  against a console in the netns image with real sessions.

**Fourth round: cross-links (2026-11-24)**

* Network device page: a Network access card (its RADIUS client by the
  network device it names or by its management address, changes of
  authorization, sessions by role); FrontPanel "Colour by: Access role"
  (each role a chart colour, Quarantine and Registration their tones);
  the port: its session, Re-authenticate, Disconnect, a link to the
  inspector. Port and session meet by NAS-Port-Id against the port's name
  or alias, else by the trailing number (Gi1/0/13 = GigabitEthernet1/0/13).
* Topology: Show › Access roles puts a switch's sessions by role on its
  second line.
* A user's Access tab lists their network access sessions; a host with a
  MAC and an endpoint have a Network access tab (endpoint, state, session,
  decisions in Logs).
* The home dashboard's attention line takes the network access items.
* Impact preview: `GET /api/v1/nac/impact` (the sessions the plan now in
  force answers differently) and a banner on Policies and Settings while a
  change waits: "Confirming re-authenticates N sessions".
* Registration: a device network access sent to registration that signs
  in at the captive portal becomes a registered endpoint (by the portal
  user, until the sign-in ends), as the actor system; the wizard adds the
  policy "Registered endpoints → Corporate" when it makes that role.
* 802.1X sessions without Framed-IP-Address get their addresses from the
  node's neighbour table, so user rules apply to them.
* Walk: 26 checks, all passed (impact preview and the host tab added).
  Not walked (no switches the console knows in the test container): the
  device and port pages, Colour by Access role and the topology overlay;
  registration at the portal is not tested end to end yet.

**Fifth round: certificates (2026-11-24)**

* The server certificate, its key and the trusted authorities with their
  CRLs are run-time files of the stage, like the quarantine list: the
  artifact and its generation are computed with placeholders, so an ACME
  renewal or a new CRL starts no countdown; Refresh writes them and
  restarts FreeRADIUS (which reads them only at its start). Whether
  FreeRADIUS checks CRLs follows the model (every trusted authority has a
  CRL source: Testudo's, configured URLs or distribution points), not
  whether a CRL is at hand yet.
* External authorities: their CRLs are fetched from the configured URLs or
  the distribution points, accepted only when one of the authority's
  certificates signed them, again at their nextUpdate (at most hourly; the
  last good one is kept on errors).
* Testudo's own client authority (`internal/pki`, name `nac`): revoked
  serials in the secret store (replicated), a CRL made again only when the
  list changes or after a day, published unauthenticated at
  `/pki/<name>.crl` while a certificate authority object uses it;
  `POST /api/v1/nac/certificates` signs a request (the key stays on the
  device; e-mail SANs are kept: the person in decisions),
  `.../{serial}/revoke` revokes at once (the handshake check) and in the
  CRL.
* Handshake check (`/v1/cert`): revoked serials of Testudo's authority and
  certificate bindings both ways (another certificate on a bound endpoint,
  a bound certificate from another MAC) are refused.
* EST (RFC 7030): `GET /.well-known/est/cacerts`,
  `POST /.well-known/est/simpleenroll` with a one-time code (made in the
  endpoint's Network access tab or `POST /api/v1/nac/enrolment-codes`,
  stored by its hash, spent before signing); the endpoint is bound to the
  certificate; a code for an external authority is passed on to its EST
  service with its account (the proxy). PKCS#7 certs-only is encoded in
  `internal/pki` (checked with openssl).
* SCEP (RFC 8894, `smallstep/scep`): `/cgi-bin/pkiclient.exe` and `/scep`
  answer GetCACaps, GetCACert (the registration authority and the
  authority) and PKIOperation by POST or GET; the one-time code is the
  challenge password, spent before signing; refusals are signed CertReps
  (badRequest). The authority is ECDSA, so requests are encrypted to an
  RSA registration authority it issued (`<name>-scep-ra-*` in the secret
  store, renewed 30 days before it expires). Clients that encrypt to every
  certificate of GetCACert instead of the RA (micromdm's `scepclient`
  without `-ca-fingerprint`) fail on the ECDSA authority; they need the
  RA's fingerprint. A code for an external authority goes to its EST
  service like EST's.
* PEAP-MSCHAPv2 (Q2): `rlm_mschap` runs Samba's `ntlm_auth` with the
  domain the user typed (`DOMAIN\user`); without one winbind takes the
  domain it is joined to. `ntlm_auth` needs winbind's privileged pipe:
  the package puts `testudo-radius` in `winbindd_priv` at installation
  and, through a dpkg file trigger on `/usr/bin/ntlm_auth`, when winbind
  arrives later (package revision 2; the binaries and manifests are
  unchanged). **Found by running it under the unit:** `ntlm_auth` lists
  the interfaces with `getifaddrs()`, which needs `AF_NETLINK`; the unit
  refused it and PEAP would have rejected every password on a systemd
  host. The unit now allows `AF_NETLINK`; checked by running `ntlm_auth`
  under the unit's `[Service]` properties in a systemd container
  (works with the group, fails without it). Health has an entry
  "network access: PEAP (winbind)" while PEAP is on: `ntlm_auth`
  missing, winbind not running, or the daemon not in the group.
* Directory groups in decisions: a policy's group condition takes the
  user's Testudo groups (its own, those mapped at sign-in, and the groups
  those are in) and the groups the directory's groups map to (group
  mappings with source `ldap`). The enabled LDAP directories are asked in
  their order, as at a console sign-in, through a cache
  (`internal/nac/dircache.go`): an answer is asked again after 10 min in
  the background; a decision waits at most 600 ms for one it does not
  have (FreeRADIUS gives the call a second) and the lookup goes on for
  the next request; while the directory cannot be asked the last answer
  is used up to `stale_groups` (24 h), after that the condition is
  undecidable and the request refused, but only when every other
  condition of that policy is met; a failed lookup is not repeated for
  30 s; EAP-TLS starts the lookup at the handshake check. A change to a
  directory empties the cache.
* Zone scopes from the switches' polls: each RADIUS client's switch is
  the network device it names (LLDP chassis id or address), else the
  polled device with one of its addresses; its ports' access VLANs (PVID,
  else the one untagged VLAN) and its VLANs are indexed after every model
  change and every configuration poll. Decisions: a request's
  NAS-Port-Id is matched to a port by any of its names (ifName, ifDescr,
  ifAlias), else by the part vendors agree on (`1/0/13`) when that is
  unambiguous; the zone scope applies when the port's VLAN is one of the
  zone's. The VLANs a switch carries now reach decisions too (R3a; they
  were never set). The fallback: the ports of each zone scope go to a
  run-time file (`fallback/zone-ports`, `files testudo_zones` keyed by
  client and NAS-Port-Id); the scope's condition in the artifact names
  the scope, so a poll changes no generation and starts no countdown. The
  fallback's replies still assume every VLAN is carried: the artifact
  must not follow polls.
* **Found with the real FreeRADIUS: run-time files did not reload.**
  FreeRADIUS 3.2 acts on a HUP only when a file its parser read changed
  ("HUP - No files changed. Ignoring"), ignores a HUP within 5 s of the
  last, silently skips a module loaded less than 2 s before, and ignores
  HUPs in debug mode (-X). The quarantine list written while Testudo is
  down therefore never reached the fallback. The stage now touches
  `radiusd.conf` before each HUP and paces HUPs 7 s apart (one that comes
  sooner waits, several are one); the stage's Docker test sends real HUPs
  (quarantine and a port leaving its zone, answered by the fallback alone).
* The captive portal's quarantine page ("Quarantine · remediation page
  only"): a device whose endpoint is in quarantine (its MAC from the
  node's neighbour table) is shown why, since when, its MAC and the
  portal's "What to do in quarantine" text, and a button to ask for a
  check (a line in Logs › Network access and an alert, at most every ten
  minutes per device); it is offered no sign-in, and every sign-in it
  sends is refused. A finding names the quarantine role when no captive
  portal serves its zone.
* Tested end to end in the real-kernel suite (`TestNACPortalEndToEnd`,
  Testudo's FreeRADIUS, MAB with a Message-Authenticator): unknown →
  registration VLAN; a voucher at the portal registers the endpoint →
  the registered devices' role; quarantined → the page, a refused
  sign-in, one request for a check in the log, the quarantine VLAN.
* Device pages with a recorded switch: `scripts/freeradius/ui-walk.sh`
  starts the scan lab's snmpsim image beside the console as a recorded
  ArubaOS-CX 6300M, the RADIUS client's network device; the walk checks
  the device's Network access card, Colour by Access role and port
  1/1/7's session with Re-authenticate and Disconnect (35 checks). The
  recordings stay in that image (not in this repository).
* **Found by these tests:** the logs API refused the categories `nac`,
  `netdev` and `identity` (no permission area for them), so the Logs
  viewer's Network access, Network devices and Identity tabs were empty;
  and the device pages' History tab was `function history`, which hid
  `window.history`, so every tab switch, Colour by, port selection and
  filter on a device page threw. Both fixed, each with a test.
* HA hand-over of sessions (R6): each node sends its own sessions to its
  HA partner (`POST /cluster/v1/nac-sessions`, member-authenticated like
  `/cluster/v1/lanid`) within seconds of a new decision or a Stop, and all
  of them every two minutes; the partner replaces what it had from that
  node. Lookups (the console, accounting's identity, CoA, registration at
  the portal) take this node's session or the partner's, the newer when
  both have one. **Divergence from R6:** sessions are kept in memory and
  on the partner, not in SQLite, like the identity map: a node that
  restarts gets them back from its partner within two minutes. Sessions
  now also end: a Stop, the switch's Accounting-On/Off, or a day without
  a decision or report (they used to stay until the MAC was decided
  again). The failover itself (shared address, FreeRADIUS on both nodes)
  is tested in the lab stage on the tdo1/tdo2 pair.
* AppArmor (R10): the package installs and loads
  `/etc/apparmor.d/usr.lib.testudo.freeradius.sbin.radiusd` (profile
  `testudo-radiusd`, enforce): the build read only, the configuration
  read only, writes to its state, logs and run directory, the decision
  socket, network; `ntlm_auth` in a child profile that reaches winbind's
  pipes. It compiles with the parsers of both targets; whether it denies
  nothing FreeRADIUS needs is checked on the lab's Ubuntu VMs.
* CI (`.github/workflows/ci.yml`): both packages built from the signed
  release, checked against the signed tag, and compared with the
  committed manifests; the FreeRADIUS tests and the profile's compile on
  the Ubuntu leg; the real-kernel tests now run in the netns image with
  the Debian package, as on a developer's machine (on the runner the
  package's unit would start FreeRADIUS outside the tests' namespaces).
  `freeradius-watch.yml` runs `scripts/freeradius/advisories.sh` weekly:
  red while a newer 3.2 release exists, a note for 4.x (R2).
* The lab stage (950-flux MR !177, branch `feat/scan-lab-tdo-nac`): tdo-nas,
  a real 802.1X authenticator (hostapd, wired driver) on the Testudo
  segment's LAN with tdo-sup (wpa_supplicant) on its port, RADIUS to the
  pair's shared LAN address; the node image carries `testudo-freeradius`;
  the model has the RADIUS client, the roles, EAP-TLS with Testudo's
  authority, MAB and an ACME server certificate from the lab's Pebble.
  `nactest.sh` checks the engines (Active, Standby), MAB, EAP-TLS with a
  certificate enrolled over EST, quarantine through a Disconnect into
  hostapd's DAS, and with `failover` the partner's hand-over and answer.
  The same hostapd configuration was rehearsed against this FreeRADIUS
  (EAP-TLS, the Disconnect, the quarantine role on the next
  authentication). PEAP against the lab's dc1: both nodes join its domain
  (winbind; Noah agreed to the two computer accounts), the policy
  `domain-admins` gives the AD's Domain Admins the LAN through the
  directory's groups, and `nactest.sh` checks Administrator by PEAP and a
  wrong password.
* **Found in the lab (the pair got no model at all):** the stage refused
  to render while the EAP server certificate was missing (ACME had not
  issued it; or it was created by the same change, since the lookup read
  the committed state). Now EAP waits: MAB and the rest render, a finding
  on the settings says why, and Refresh (every 30 s) applies the
  generation with EAP once the certificate is there (same decision
  digest: no commit needed). The certificate is looked up in the state
  being rendered. And `testudo.service` creates `/var/lib/testudo-radius`
  before its sandbox: a ReadWritePaths entry missing at start stays read
  only, so the decision socket could not be made when the FreeRADIUS
  package came after Testudo. An ACME certificate was ordered only for a
  load-balancer router that uses it: now the proxy (`lbrender`) gives the
  EAP server certificate a router of its own on the first HTTPS service,
  answering nothing (`noop@internal`), so it is ordered, copied to the
  partner and renewed like the others; without an HTTPS service the
  finding says what it needs.
* **Found in the lab: FreeRADIUS never ran under its unit.** Every test
  ran radiusd as root. As `testudo-radius` it could not read its
  configuration (Testudo writes it as root without capabilities and with
  umask 0077; its chmod of a new directory drops the setgid bit, so the
  files were root's alone): the package now sets a default ACL for the
  group. And the unit's syscall filter killed it: FreeRADIUS probes for a
  debugger with ptrace at its start (the child was killed, the parent
  waited forever) and asks for executable memory for regular
  expressions; with `SystemCallErrorNumber=EPERM` those calls fail and it
  goes on. `scripts/freeradius/unit-test.sh` (CI) installs both packages
  in an Ubuntu 24.04 container with systemd and checks radiusd as its own
  user under the unit: MAB, a quarantine through a HUP, the fallback
  with Testudo stopped; it failed on revision 2 and passes on 3.
* **The lab's results (testudo-vm 758, package revision 5):** the
  engines Active and Standby, MAB, EAP-TLS through hostapd with a
  certificate enrolled over EST (Corporate, VLAN 80; the server
  certificate ACME's), quarantine and its lifting on the next
  authentication, and the failover: the partner takes the address, has
  the session already, decides the next authentication itself, MAB goes
  through it, the stopped node comes back as standby. No AppArmor denial
  for radiusd on either node. Found on the way: AppArmor refused the
  connect to the decision socket (a disconnected path; the profile is
  `attach_disconnected`), and a change of authorization left from the
  pair's first address (the transit's) instead of the one in the
  switch's network, so hostapd ignored the Disconnect; it leaves from
  the shared address that contains the switch's address now. PEAP waits
  for the lab's dc1 (the domain join fails on its side).
* **Regression found and fixed:** the migration (R9) kept
  `radius_client.directory`, but accounting no longer asked it: users
  of accounting-only clients without Class/Filter-Id got no groups in
  the identity map. Accounting asks the client's directory again, and
  sessions network access decided ask the decisions' directories, both
  through the cache.
* Tested end to end against Testudo's FreeRADIUS
  (`scripts/freeradius/pki-test.sh`, 16 checks, all passed): server certificate from the internal CA, client
  certificate from a CSR, over EST and over SCEP (Debian's `scepclient`),
  each code once, EAP-TLS → Corporate VLAN 20,
  revoked → refused, the bound certificate from another MAC → refused, the
  session's identity from the e-mail SAN; PEAP-MSCHAPv2 through
  `ntlm_auth` and winbind (a standalone Samba) with and without
  `DOMAIN\`, a wrong password refused, the session alice's with the
  Corporate role, the package trigger. Directory groups against an LDAPS
  server (gldap) in `TestNACDirectoryGroups`. Walk: 27 checks.

* **The lab on testudo-vm 759 (Testudo a18b5ff):** PEAP-MSCHAPv2 against
  the lab's Samba AD (dc1): Administrator authenticates through hostapd,
  Domain Admins by the directory gives Corporate, VLAN 80, a wrong
  password leaves the port shut. An AD DC takes only NTLMv2 by default and
  refuses MSCHAPv2 with WRONG_PASSWORD (ntlm_auth says 0xc000006d); it
  needs `ntlm auth = mschapv2-and-ntlmv2-only` (Docs: say so where PEAP
  against AD is set up). The Disconnect into hostapd's DAS now works (the
  CoA source fix). Found on the way: the CRL of Testudo's own authority
  was cached by the number of revocations only; a node that made it
  before the cluster's secret store brought the cluster's authority kept
  the first authority's CRL, and FreeRADIUS refused every client
  certificate ("unable to get certificate CRL"). The cache follows the
  authority's certificate now (`TestNACOwnCRLFollowsTheAuthority`).
  Then, with the Disconnect working: a Stop ended the MAC's session
  whatever session it was for, and hostapd's Stop of the session the
  Disconnect ended came after the device's new decision, so the
  Quarantine session was gone. A Stop now ends only the session of its
  Acct-Session-Id; before the new session's Start, one within 5 s of the
  decision is taken for the session before (`TestNACStopOfAnEarlierSession`).
* **The lab on testudo-vm 761 (Testudo 325a39a):** nactest 18 of 18 with
  tdo1 answering: MAB, EAP-TLS over EST with the ACME server certificate,
  the quarantine's Disconnect, its role and its lifting, PEAP against dc1.
  hostapd's DAS shuts the port at once but drops the station 5 s later
  with a second Stop of the same Acct-Session-Id (the wired station keeps
  it), so the test waits for the station to go before it authenticates
  again. An endpoint change re-evaluates when it applies and again when
  it is confirmed; the second sent the same session a second Disconnect,
  which hostapd refused (a failed `nac.coa` row). A re-evaluation now
  leaves a session alone for 30 s that an acknowledged change already
  sent toward the same answer (`TestNACChangeOnce`).

* **Who makes network access's authorities:** outside a cluster the node,
  on first use; in a cluster only the leader (`pki.CA.MayCreate`, the
  engine's `ca`). The key and the certificate are two replicated entries,
  and two members making the authority at once could leave one's key
  beside the other's certificate. The others answer `pki.ErrNotYet` until
  the leader's arrive (EAP waits with a finding, as for a missing server
  certificate); the SCEP RA follows the same rule, and a follower keeps an
  RA that is due rather than renewing it. The leader makes every
  authority the model names every 30 s, whether its own plan uses it or
  not (`TestMayCreate`). The authority for published services is still
  made on request (`IssueCertificate`), by one caller.
* **The lab on testudo-vm 764 (Testudo 0e68f2f):** nactest 18 of 18 with
  tdo1 answering. The quarantine and its lifting each sent one
  Disconnect-Request, both acknowledged (one `nac.coa` row per change,
  none failed); EAP-TLS used the `nac` authority the leader made.
