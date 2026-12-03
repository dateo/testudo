---
type: Reference
title: "Audit: network access control with FreeRADIUS 3.2 (prompt 13, step 1)"
description: "Audit: network access control with FreeRADIUS 3.2 (prompt 13, step 1)."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T19:41:28Z"
generated: { by: docs-agent/1, at: 2026-11-24T19:41:28Z }
---

# Audit: network access control with FreeRADIUS 3.2 (prompt 13, step 1)

Date: 2026-11-24. No code changed. Drafts exported beside this file from
the canvas (boards 48–51: `NAC-Overview`, `NAC-Policies`, `NAC-Endpoint`,
`NAC-Settings`; trimmed index in `canvas.json`). Screenshots are rendered
at build time for the Review gate (not done in this step).

## 1. Upstream, checked against the source

| Claim in the brief | Checked | Result |
| --- | --- | --- |
| `release_3_2_10` is the latest 3.2 release | `git ls-remote` | yes: tag `release_3_2_10`, commit `9071ea04`, 2026-06-03; no later `release_3_2_*` tag |
| Releases are signed | tag object, freeradius.org | the **git tag** is signed by Matthew Newton (RSA `A5C5 E99D FB9B 5C1F 70A7 A2FF D9B9 33C1 2AED 74F0`); the **tarball** `freeradius-server-3.2.10.tar.gz` (5 767 637 B) has a detached `.sig` on freeradius.org (the packages@freeradius.org key). Both are checked (R1) |
| rlm_rest can talk over a UNIX socket | `raddb/mods-available/rest`, `rlm_rest/rest.c:417` | yes: `connect_uri_socket` (libcurl `CURLOPT_UNIX_SOCKET_PATH`), also an abstract-socket switch |
| rlm_rest return codes | `rlm_rest.c:379-434` | 200 + body → updated, 204 → ok, 401 → reject, 403 → userlock, 404/410 → notfound, anything else or a timeout → **fail**. Default `connect_timeout` and `timeout` are 4 s: far too long for our budget, set explicitly |
| `require_message_authenticator`, `limit_proxy_state` | `radiusd.conf.in:840`, `clients.conf:160,176` | yes, global `security { }` plus per client |
| Sites used | `raddb/sites-available` | `default`, `inner-tunnel`, `check-eap-tls`, `status`, `control-socket`, `tls` all present |
| EAP TLS versions | `mods-available/eap:522` | `tls_min_version` / `tls_max_version` (default max 1.2 in the shipped file; 1.3 is opt-in in 3.2) |
| "capabilities only for binding the RADIUS ports" | port numbers | 1812, 1813, 3799 and 2083 are all above 1024: **no capability is needed**; the unit runs with an empty bounding set |

## 2. How managed daemons work today (pattern to copy)

* **Stage interface** `internal/confapply/engine.go:32`: `Name`, `Render(*confstore.State) []byte`, `Check` (dry run, must not change the system), `Apply` (atomic), `Healthy`; optional `Redact` for artifacts with secrets and `Kinds()` for ADR 0013. Stages run in the order given to `confapply.New` and roll back in reverse.
* **Impact** (ADR 0017, `engine.go:127-151`): a commit gets the 60 s countdown when any stage's rendered artifact differs, or an access kind changes. A NAC policy whose effect is decided at request time does **not** change FreeRADIUS files, so the stage artifact must carry a digest of the compiled policy set (R4) or mode changes would slip past the countdown.
* **Closest relative: Suricata** (`internal/ipsstage/stage.go`): renders into a temp dir, `suricata -T` against it (`:338`), writes only changed files, reloads over its socket, runs under its own systemd unit `testudo-ips.service` started through the daemon table in `internal/netops/daemons.go:138` (`unit:` field, `systemctl start|reload|restart`). FRR uses `frr-reload.py` via the runner (`frrstage/stage.go:143`).
* **Daemon table** `internal/netops/daemons.go:103-187`: fixed command lines per daemon (`paths`, `conf`, `args`, `hup`, `unit`); requests name only daemon, mode (`ensure|restart|reload|stop|status`), config file and listed options. FreeRADIUS gets one entry (`radiusd`, unit `testudo-radius`, path `/usr/lib/testudo/freeradius/sbin/radiusd`), plus `radiusd -XC -d <dir>` as its check.
* **Third-party binaries today all come from the distribution** (`packaging/debian/control.in:8-10`: Depends nftables; Recommends frr, keepalived, kea, unbound, strongswan…; Suggests suricata). FreeRADIUS is the **first binary Testudo builds itself**: there is no build pipeline, SBOM or advisory watch for third-party code yet (`scripts/build-deb.sh`, `.github/workflows/ci.yml`; no SBOM tooling anywhere in the tree).
* **AppArmor**: `packaging/apparmor/` holds profiles for charon, chronyd, kea, swanctl, unbound, installed under `/etc/apparmor.d/testudo/` (conffiles) and hooked by `postinst` through `local/` includes. Suricata has a hardened unit but no profile. A FreeRADIUS profile is new (`usr.lib.testudo.freeradius.sbin.radiusd`).
* **Licences**: `docs/THIRD_PARTY.md` already lists GPL daemons run as separate programs (FRR, Suricata, strongSwan, keepalived). `layeh.com/radius` (MPL-2.0) is already a direct dependency.

## 3. RADIUS code that exists — and collides

* `internal/lanid/accounting.go`: a Go RADIUS **accounting listener**, default **`:1813`**, configured by the model kind `radius_accounting` (`model/entities.go:1607`: listen, client networks, `Ref[Credential]` secret, group attribute Class/Filter-Id, `Ref[LDAPDirectory]` for group lookup, session timeout). It writes identity-map entries with source `radius`. **FreeRADIUS needs 1813 on the same node**: both cannot run. Decided in R9.
* `internal/dirauth/radius.go`: RADIUS as a *client* (sign-in to the console against an external RADIUS server). No port collision; keep.

## 4. Identity map, portal, directory

* `internal/lanid` is the one identity map (address → user, groups, source, confidence). Runtime entries are **not** in Raft: a member hands what it learned to its **HA partner** over the member API (`engine/lanid.go:245-288`, `POST /cluster/v1/lanid`, `Via` marks partner entries). NAC sessions follow the same path.
* Wired 802.1X accounting rarely carries `Framed-IP-Address` (Cisco only with device tracking). The map is keyed by address, so a NAC session needs MAC → IP from what Testudo sees itself (neighbour table, Kea leases): R6.
* Captive portal (`engine/portal.go`): sign-ins are identity-map entries with source `portal`, shared with the HA partner; vouchers in the secret store. It serves per-zone pages; registration and quarantine pages are two more page kinds on the same server.
* Directory groups: `dirauth` LDAP lookups, already cached 10 min for accounting (`lanid/accounting.go:47`). Usable at decision time only from cache (an LDAP round trip does not fit 20 ms p99).

## 5. Model facts for the new kinds

* Kinds are Go structs with `json/yaml/validate/ui` tags (`model/entities.go`), `Ref[T]` with `role=` in the `ui` tag (ADR 0008), registered in `model` and generated into `internal/model/schema` (`go generate`).
* **A zone has no VLAN id.** VLANs are `vlan` objects (`VID`, `Parent Ref[Interface]`) and a zone is reached through the `interface` object whose `Device` is the VLAN's device (`engine/infrachecks.go:53-81` already joins them). "Role → zone → VLAN per site" resolves through that join, per node of the site; a switch-specific override covers sites where the switch's VLAN id differs.
* Certificates: `certificate` (`source: acme|import|internal_ca`, chain, key in the secret store). `internal/pki` is a named CA in the secret store with `Issue` (server) and `SignRequest` (CSR, returns serial for revocation; used by the cluster). No CRL publication, no client-certificate enrolment for endpoints yet.
* Credentials: `Ref[Credential]` (ADR 0007) already used for the accounting secret.
* Network devices: `network_device` (`model/infra.go:117`: match, management address, site, SNMP profile, role, building/floor, adapter `generic|cisco|aruba-cx`). SNMP gives ports (ifName/ifDescr, ifIndex), VLAN membership, MAC tables, LLDP; `internal/wlc` reads UniFi (APs, SSIDs, clients). `NAS-IP-Address` maps to `network_device.address`, `NAS-Port-Id` to the port's ifName/ifDescr.
* Hosts carry `mac` (`model/objects.go:23`); vendor from OUI (`endobit/oui`).
* Audit: `Engine.Audit(actor, op, args, err)` (`engine/firewall.go:378`) into SQLite; PAM keeps a hash-chained access-event log (`internal/pam`).

## 6. HA and cluster

* keepalived holds the pair's virtual addresses; `hastage.Active(virtualIPs)` (`hastage/stage.go:200`) says whether this node holds all of them; `Engine.haRuntime` reports `role: active|standby` to Health. become-active/standby scripts exist (`harender/render.go:40`) but only drive conntrackd.
* IPsec "answers only" by not initiating; it receives on the shared address because only the active node has it. Nothing uses `ip_nonlocal_bind` or `IP_FREEBIND`.
* Raft carries model records, secrets, results, members (`cluster/command.go:30-38`). High-churn runtime state (identity, portal sessions) goes partner-to-partner, not through Raft.

## 7. Web UI

* Sidebar `internal/web/assets/index.html:45-52`: Policy has **five** entries today (Firewall rules, NAT & port forwarding, Threat prevention, Zero-trust access, Guest access). The drafts show four (they leave out the last two). Adding Network access makes six; Miller's limit is seven.
* Overviews are JSON definitions in `internal/overview/defs/*.json` served by `internal/web/overview_areas.go`; a `nac.json` is added.
* Log categories: `logstore.Categories` (`internal/logstore/logstore.go:33`) = traffic, threat, alert, system, audit, netdev, identity; add `nac` shown as "Network access".
* FrontPanel colour modes in `netdev.js:57-139` (`colourBy`: status, vlan, speed, traffic): add `role`. Topology view modes in `topology.js`: add an "access role" overlay.
* Rules: at most 7 page tabs and 4 SideSheet tabs (`UX-laws.md:21`). The endpoint inspector's four tabs fit.

## 8. Gaps the brief does not mention

1. **Port 1813 collision** with `radius_accounting` (§3).
2. **PEAP-MSCHAPv2 against AD** cannot be checked with an LDAP bind: it needs either `ntlm_auth` (Samba winbind, node joined to the domain) or NT hashes, which AD does not hand out and Testudo does not keep. EAP-TTLS/PAP can use Testudo's LDAP bind. Question Q2.
3. **No MAC → IP on wired sessions** without help (§4).
4. **No client-certificate enrolment** for endpoints and no CRL (§5). Question Q5.
5. **Commit-confirm does not see request-time policy changes** unless the stage artifact includes a policy digest (§2).
6. **Testudo down, FreeRADIUS up** rejects every request on re-authentication (the fixed fail mode), while a switch's critical VLAN only helps when the server does not answer. Question Q1.
7. **Build chain**: Testudo has never built a C dependency. Question Q3 (distribution libraries vs. our own OpenSSL and friends).
