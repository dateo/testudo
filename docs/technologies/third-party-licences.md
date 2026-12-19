---
type: Reference
title: "Third-party software"
description: "Testudo itself is licensed under Apache-2.0 (see LICENSE and NOTICE)."
status: stable
tags: [technologies, reference]
timestamp: "2026-12-03T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-25T06:58:21Z }
---

# Third-party software

Testudo itself is licensed under Apache-2.0 (see `LICENSE` and `NOTICE`; the
branding terms are in `TRADEMARKS.md`).

Licenses below were checked against each project's repository on 2026-11-14 and, for the modules added since, against their LICENSE files on 2026-11-21.
Re-check before adding a dependency or reusing anything.

## Reference projects

Studied for architecture, feature scope and user experience. **No code has
been copied from any of them.**

| Project | License | Use | May code be reused in Testudo? |
| --- | --- | --- | --- |
| OPNsense (`opnsense/core`) | BSD-2-Clause | reference: rule model, aliases, apply and rollback | compatible with attribution; nothing reused |
| FRRouting | GPL-2.0-or-later for most files (per-file SPDX headers) | runtime dependency: separate daemon, driven through `vtysh` and `frr-reload.py` by the runner | no. Run as a separate program only; do not copy or link |
| Pangolin (`fosrl/pangolin`) | AGPL-3.0 for most files, a commercial license for marked files | reference: identity-aware access over WireGuard | no. Ideas only |
| WireGuard kernel module | GPL-2.0 | runtime: kernel data plane | not applicable (kernel) |
| wireguard-tools | GPL-2.0 | reference only; Testudo does not call `wg` or `wg-quick` | no |
| wireguard-go, wgctrl-go | MIT | `wgctrl` is an existing dependency | yes, with attribution |
| GoSNMP (`gosnmp/gosnmp`) | BSD-2-Clause | dependency: SNMP v2c and v3 (USM) client of the infrastructure discovery (ADR 0018) | yes, with attribution |
| IETF, IANA and IEEE MIB modules (SNMPv2, IF, IP, ENTITY, BRIDGE, Q-BRIDGE, RSTP, EtherLike, POWER-ETHERNET, LLDP, IEEE8023-LAG and their imports) | IETF Trust Legal Provisions (Simplified BSD for code components); IANA registries; IEEE 802.1 published MIB modules (IEEE copyright, owner to confirm) | test data in `internal/infra/mibs/` (see its README): OIDs the poller walks are checked against them; not in the binary | shipped unchanged with their notices; vendor MIBs are not shipped |
| libcap psx (`kernel.org/pub/linux/libs/security/libcap/psx`) | BSD-3-Clause (or GPL-2.0-only; used under BSD-3-Clause) | dependency: makes the engine's privilege drop a call on every thread, also in the cgo build | yes, with attribution |
| Traefik | MIT | runtime dependency: separate daemon, started by the runner and configured through files ([ADR 0001](../decisions/0001-managed-traefik-vs-native-proxy.md)); the upstream release binary of the version pinned in `packaging/traefik/SOURCES` (SHA-256 pinned), shipped unmodified as the package `testudo-traefik` with its licence in `/usr/share/doc/testudo-traefik` | yes, with attribution; nothing reused |
| hashicorp/raft, raft-boltdb | MPL-2.0 | Go dependency: consensus and its log store ([ADR 0002](../decisions/0002-raft-library.md)) | as a module |
| etcd-io/raft | Apache-2.0 | evaluated alternative | as a module |
| etcd-io/bbolt | MIT | Go dependency, through the Raft log store | as a module |
| Linux-PAM (`libpam.so.0`) | BSD-3-Clause or GPL (dual) | runtime, optional: linked dynamically when built with the `pam` tag; no binding library, the few functions used are declared in `internal/pamauth` | not applicable; nothing copied |
| A2UI (`a2ui-project/a2ui`) | Apache-2.0 | the protocol of the assistant's interface ([ADR 0034](../decisions/0034-ai-assistant.md)); its v1.0 JSON schemas are copied unchanged into `internal/a2ui/spec/` with the licence, and the tests check the messages against them. The renderer is Testudo's own | the schemas, with the licence; no code reused |
| Keycloak | Apache-2.0 | test only: the provider in `scripts/oidc-test` | no |
| nftables (`nft`) | GPL-2.0 | runtime dependency: executed by the nft runner to check and load rulesets | no. Run as a separate program only |
| keepalived | GPL-2.0 | runtime dependency: separate daemon | no |
| conntrack-tools (conntrackd) | GPL-2.0 | runtime dependency: separate daemon | no |
| strongSwan (charon) | GPL-2.0-or-later | runtime dependency: separate daemon, driven over its vici socket | no. Run as a separate program only |
| Unbound | BSD-3-Clause | runtime dependency: separate daemon (resolver and its response policy zone) | not applicable; nothing copied |
| Suricata | GPL-2.0 | runtime dependency: separate daemon (the IPS), configured through files and its command socket | no. Run as a separate program only |
| FreeRADIUS 3.2 (`FreeRADIUS/freeradius-server`, release 3.2.10) | GPL-2.0-or-later (libraries LGPL-2.1) | runtime dependency: separate daemon for network access (802.1X, MAB, RADIUS accounting), **built by Testudo** from the signed upstream release (`scripts/freeradius/build.sh`, docs/design/nac/adr-nac.md R1) and shipped as the package `testudo-freeradius` under `/usr/lib/testudo/freeradius`; configured through files Testudo renders and asking Testudo over a UNIX socket (rlm_rest). Each release publishes the corresponding source (`testudo-freeradius_<version>.source.tar`: upstream tarball and signature, build scripts, pinned build inputs) and a CycloneDX SBOM of the build and the libraries it links (OpenSSL, libcurl, talloc, json-c from the distribution). Its dictionaries are read from the build in tests, not copied into this tree | no. Run as a separate program only; never linked |
| Apache Guacamole server (guacd, `apache/guacamole-server`, release 1.6.0) | Apache-2.0 (links FreeRDP 3, Apache-2.0; libssh2, BSD-3-Clause; Cairo, LGPL-2.1 or MPL-1.1; from the distribution) | runtime dependency: separate daemon for console sessions of access grants ([ADR 0046](../decisions/0046-managed-guacd.md)), **built by Testudo** from the signed upstream release (`scripts/guacd/build.sh`) with SSH and RDP only, and shipped as the package `testudo-guacd` under `/usr/lib/testudo/guacd`; Testudo speaks its protocol over loopback (`internal/guacproto`, its own code) | no. Run as a separate program only; never linked |
| Apache Guacamole client, `guacamole-common-js` (release 1.6.0) | Apache-2.0 (`internal/web/assets/vendor/LICENSE-guacamole-common-js.txt`) | the console's session page: its modules from the signed source release, concatenated unmodified into `internal/web/assets/vendor/guacamole-common.js` (`scripts/vendor/guacamole-common-js.sh`, SHA-256 pinned) | shipped unchanged with the licence |
| SPIRE (`spiffe/spire`, release 1.16.1) | Apache-2.0 | runtime dependency: separate daemons for workload identities ([ADR 0052](../decisions/0052-spire-on-the-appliance.md)), upstream's static release binaries shipped unchanged as the package `testudo-spire` under `/usr/lib/testudo/spire` (`scripts/spire/build.sh`, SHA-256 pinned), with the licence; configured through files Testudo renders and its local API socket | shipped unchanged with the licence; run as separate programs |
| fence-agents | GPL-2.0+ and LGPL-2.0+ | optional runtime dependency: separate programs that power a node off (STONITH), options on standard input | no. Run as separate programs only |
| Siemens Software-Defined Systems | not software; published material | principle only | not applicable |

Separate daemons under GPL or AGPL are executed and configured, never linked
or copied, so their terms do not extend to Testudo's source.

## Direct Go dependencies today

| Module | Version | License |
| --- | --- | --- |
| `github.com/charmbracelet/bubbletea` | v1.3.10 | MIT |
| `github.com/charmbracelet/lipgloss` | v1.1.0 | MIT |
| `github.com/charmbracelet/x/ansi` | v0.10.1 | MIT |
| `github.com/cilium/ebpf` | v0.22.0 | MIT (the early-drop XDP program) |
| `github.com/coreos/go-oidc/v3` | v3.11.0 | Apache-2.0 |
| `github.com/crewjam/saml` | v0.6.3 | BSD-2-Clause (brings `github.com/russellhaering/goxmldsig`, Apache-2.0; `github.com/beevik/etree`, BSD-2-Clause; `github.com/golang-jwt/jwt/v5`, MIT) |
| `github.com/endobit/oui` | v0.7.0 | Apache-2.0 |
| `github.com/getsentry/sentry-go` | v0.46.2 | MIT |
| `github.com/go-jose/go-jose/v4` | v4.0.2 | Apache-2.0 (used by go-oidc; directly only in tests) |
| `github.com/go-ldap/ldap/v3` | v3.4.14 | MIT |
| `github.com/go-playground/validator/v10` | v10.27.0 | MIT |
| `github.com/google/gopacket` | v1.1.19 | BSD-3-Clause |
| `github.com/google/nftables` | v0.3.0 | Apache-2.0 |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause |
| `github.com/hashicorp/go-hclog` | v1.6.3 | MIT |
| `github.com/hashicorp/raft` | v1.7.1 | MPL-2.0 |
| `github.com/hashicorp/raft-boltdb/v2` | v2.3.0 | MPL-2.0 (brings `go.etcd.io/bbolt` v1.3.5, MIT) |
| `github.com/jimlambrt/gldap` | v0.1.14 | MIT (tests only: the LDAP server) |
| `github.com/maxmind/mmdbwriter` | v1.0.0 | Apache-2.0 or MIT (tests only: MMDB fixtures) |
| `github.com/mdlayher/netlink` | v1.8.0 | MIT |
| `github.com/mdlayher/wifi` | v0.7.2 | MIT |
| `github.com/miekg/dns` | v1.1.72 | BSD-3-Clause (dynamic DNS: RFC 2136 updates with TSIG) |
| `github.com/nwaples/tacplus` | v0.0.3 | BSD-2-Clause |
| `github.com/oschwald/geoip2-golang` | v1.13.0 | ISC |
| `github.com/oschwald/maxminddb-golang` | v1.13.0 | ISC |
| `github.com/smallstep/pkcs7` | v0.2.3 | MIT |
| `github.com/smallstep/scep` | v0.1.0 | MIT |
| `github.com/spiffe/go-spiffe/v2` | v2.11.0 | Apache-2.0 (SPIFFE IDs and SVIDs; later the Workload API, which brings `google.golang.org/grpc` and `google.golang.org/protobuf`, Apache-2.0 and BSD-3-Clause) |
| `github.com/spiffe/spire-api-sdk` | v1.16.1 | Apache-2.0 (the SPIRE server API's client) |
| `github.com/strongswan/govici` | v0.8.2 | MIT |
| `github.com/vishvananda/netlink` | v1.3.1 | Apache-2.0 |
| `golang.org/x/crypto` | v0.57.0 | BSD-3-Clause |
| `golang.org/x/net` | v0.60.0 | BSD-3-Clause |
| `golang.org/x/oauth2` | v0.36.0 | BSD-3-Clause |
| `golang.org/x/sys` | v0.49.0 | BSD-3-Clause |
| `google.golang.org/grpc` | v1.85.1 | Apache-2.0 (local SPIRE APIs only; brings `google.golang.org/protobuf`, BSD-3-Clause) |
| `golang.zx2c4.com/wireguard/wgctrl` | v0.0.0-20241231184526-a9ab2273dd10 | MIT |
| `gopkg.in/yaml.v3` | v3.0.1 | MIT |
| `kernel.org/pub/linux/libs/security/libcap/psx` | v1.2.78 | BSD-3-Clause or GPL-2.0-only |
| `layeh.com/radius` | v0.0.0-20231213012653-1006025d24f8 | MPL-2.0 |
| `modernc.org/sqlite` | v1.50.1 | BSD-3-Clause |
| `software.sslmate.com/src/go-pkcs12` | v0.7.2 | BSD-3-Clause (Enterprise Wi-Fi: a device's certificate and key in PKCS#12) |

The Web UI vendors d3-sankey (BSD-3-Clause), a QR code library (MIT),
Cytoscape.js 3.30.2 (MIT) for the topology and uPlot 1.6.31 (MIT) for live
time series under `internal/web/assets/vendor/`, each with its licence; see
the README in that directory and [ADR 0005](../decisions/0005-console-libraries.md).
Its icons are Lucide 1.70.0 (ISC; `vendor/lucide/`, a sprite of the icons
the design guide's catalogue names), and its type is IBM Plex Sans and IBM
Plex Mono from Fontsource (SIL Open Font License 1.1; `assets/fonts/`). The
Testudo and dateo logos in `assets/brand/` are the project's own, from the
design guide (`docs/design/`).
