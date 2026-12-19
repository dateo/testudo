---
type: Architecture Decision
title: "ADR: SPIFFE and SPIRE for zero-trust access; analysis and options"
description: "An evidence-based analysis of how SPIFFE workload identity and SPIRE could be integrated into Testudo, with the current state of trust between nodes, components, users and the data plane, the options per area, a threat model, a recommended architecture, a phased roadmap and the decisions the maintainers have to take."
status: draft
tags: [spiffe, spire, ztna, identity, pki, cluster, decisions]
sources:
  - id: manager
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/manager.go"
    title: "Cluster manager: member TLS, join, renewal, member API"
  - id: node
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/node.go"
    title: "Raft node and its TLS stream layer"
  - id: fsm
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/fsm.go"
    title: "Replicated state: members, revocations, sealed secrets"
  - id: seal
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/seal.go"
    title: "Sealing replicated secrets"
  - id: pki
    resource: "https://github.com/dateo/testudo/blob/main/internal/pki/pki.go"
    title: "The certificate authorities"
  - id: secrets
    resource: "https://github.com/dateo/testudo/blob/main/internal/secrets/secrets.go"
    title: "The secret store"
  - id: sshca
    resource: "https://github.com/dateo/testudo/blob/main/internal/sshca/sshca.go"
    title: "SSH user and host CA"
  - id: confapply
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go"
    title: "Commit-confirm and rollback"
  - id: webconfig
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/config.go"
    title: "Identities forwarded between members"
  - id: webtls
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/tls.go"
    title: "The console's TLS certificate"
  - id: control
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/control.go"
    title: "The control socket"
  - id: session
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/session.go"
    title: "Sessions and bearer tokens"
  - id: tokens
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapi/auth.go"
    title: "API tokens"
  - id: entities
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "Model kinds"
  - id: identity
    resource: "https://github.com/dateo/testudo/blob/main/internal/identity/identity.go"
    title: "Principals and their permissions"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
    title: "One decision for every permission"
  - id: privsep
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/spawn_linux.go"
    title: "Spawning the privileged helper"
  - id: privsock
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/socket_linux.go"
    title: "The helper's socket and peer check"
  - id: helpercmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/helper_cmd.go"
    title: "The helper command"
  - id: unit
    resource: "https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo.service"
    title: "The main systemd unit"
  - id: daemons
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go"
    title: "Managed daemons started by the runner"
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "Traefik configuration renderer"
  - id: access
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/access.go"
    title: "Forward-auth for https resources"
  - id: dnstap
    resource: "https://github.com/dateo/testudo/blob/main/internal/dnstap/dnstap.go"
    title: "The dnstap listener"
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "Firewall renderer"
  - id: lanid
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/lanid.go"
    title: "The identity map in the engine"
  - id: bindings
    resource: "https://github.com/dateo/testudo/blob/main/internal/lanid/bindings.go"
    title: "Identity bindings and confidence"
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Just-in-time access"
  - id: gate
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/gate.go"
    title: "Gate sets and re-checks during access"
  - id: vici
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/ipsec_vici.go"
    title: "strongSwan connections over vici"
  - id: nacpki
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/nac_pki.go"
    title: "NAC certificate authority, CRL and handshake check"
  - id: pamstore
    resource: "https://github.com/dateo/testudo/blob/main/internal/storage/pam.go"
    title: "The hash-chained access-event log"
  - id: flowattr
    resource: "https://github.com/dateo/testudo/blob/main/internal/flowattr/flowattr.go"
    title: "Flow attribution"
  - id: traefiksrc
    resource: "https://github.com/dateo/testudo/blob/main/packaging/traefik/SOURCES"
    title: "The pinned Traefik release"
  - id: adr0002
    resource: "0002-raft-library.md"
    title: "ADR 0002: hashicorp/raft"
  - id: adr0004
    resource: "0004-ha-pairs-as-raft-members.md"
    title: "ADR 0004: HA pairs as Raft members"
  - id: adr0007
    resource: "0007-credentials.md"
    title: "ADR 0007: credentials"
  - id: adr0017
    resource: "0017-commit-confirm-by-impact.md"
    title: "ADR 0017: commit-confirm by impact"
  - id: adr0023
    resource: "0023-identity-rules.md"
    title: "ADR: firewall rules for users and groups"
  - id: adr0042
    resource: "0042-ios-app.md"
    title: "ADR: the iOS app"
  - id: adr0043
    resource: "0043-access-workflows-and-device-posture.md"
    title: "ADR: access workflows and device posture"
  - id: adr0047
    resource: "0047-appliance-updates.md"
    title: "ADR: appliance updates"
  - id: adr0048
    resource: "0048-nat-traversal.md"
    title: "ADR: NAT traversal"
  - id: spire-server
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_server.md"
    title: "SPIRE Server configuration reference (v1.16.1)"
  - id: spire-agent
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_agent.md"
    title: "SPIRE Agent configuration reference (v1.16.1)"
  - id: spire-changelog
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md"
    title: "SPIRE changelog"
  - id: spire-scaling
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/scaling_spire.md"
    title: "Scaling SPIRE"
  - id: spire-sql
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_datastore_sql.md"
    title: "SPIRE SQL datastore plugin"
  - id: spire-devid
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_tpm_devid.md"
    title: "SPIRE tpm_devid node attestor"
  - id: spire-systemd
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_agent_workloadattestor_systemd.md"
    title: "SPIRE systemd workload attestor"
  - id: spire-unix
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_agent_workloadattestor_unix.md"
    title: "SPIRE unix workload attestor"
  - id: spire-release
    resource: "https://github.com/spiffe/spire/releases/tag/v1.16.1"
    title: "SPIRE v1.16.1 release"
  - id: gospiffe
    resource: "https://github.com/spiffe/go-spiffe/releases/tag/v2.11.0"
    title: "go-spiffe v2.11.0"
  - id: spiffe-id
    resource: "https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE-ID.md"
    title: "The SPIFFE ID standard"
  - id: x509svid
    resource: "https://github.com/spiffe/spiffe/blob/main/standards/X509-SVID.md"
    title: "The X509-SVID standard"
  - id: traefik-spiffe
    resource: "https://doc.traefik.io/traefik/reference/install-configuration/tls/spiffe/"
    title: "Traefik: SPIFFE"
  - id: strongswan-id
    resource: "https://docs.strongswan.org/docs/latest/config/identityParsing.html"
    title: "strongSwan identity parsing"
  - id: fr-dict
    resource: "https://github.com/FreeRADIUS/freeradius-server/blob/v3.2.x/share/dictionary.freeradius.internal"
    title: "FreeRADIUS internal dictionary (TLS-Client-Cert-Subject-Alt-Name-Uri)"
  - id: step-ssh
    resource: "https://github.com/spiffe/spiffe-step-ssh"
    title: "spiffe-step-ssh"
  - id: nist
    resource: "https://csrc.nist.gov/pubs/sp/800/207/final"
    title: "NIST SP 800-207, Zero Trust Architecture"
timestamp: "2026-12-18T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-18T00:00:00Z }
---

# ADR: SPIFFE and SPIRE for zero-trust access; analysis and options

Status: **analysis, proposed 2026-12-18.** Nothing in this document is
decided, and nothing in the code changed for it. It answers one
question for the maintainers: *what would SPIFFE (the workload identity
standard) and SPIRE (its reference implementation) add to Testudo's
zero-trust access, and in what order?* Its last section lists the
decisions to take as ADR candidates (Z1–Z14).

**How to read it.** Sections 1 and 2 are **facts**: the current code at
`origin/main` 34bb24ee, cited as `path:line`, and the upstream projects
as of 2026-12-18. Sections 3 to 7 are **proposals**. Where the code
could not settle something, the text says *unverified* or *unclear*.
Section 8 lists security findings the investigation turned up that
stand on their own, whether or not SPIFFE is adopted.

## Contents

1. Upstream: SPIFFE, SPIRE and go-spiffe today
2. Current state: how identity and trust work in Testudo
3. Integration options, area by area
4. Threat model and failure modes
5. Recommended architecture
6. Roadmap
7. Test strategy
8. Findings that stand on their own
9. ADR candidates

## 1. Upstream: SPIFFE, SPIRE and go-spiffe today

Checked against the primary sources on 2026-12-18.[^spire-release][^gospiffe]

| Item | Fact |
| --- | --- |
| SPIRE | v1.16.1, released 2026-12-14 (v1.16.0 on 2026-11-05). Apache-2.0. CNCF graduated (2022). Shipped as tarballs (`spire-1.16.1-linux-{amd64,arm64}-musl.tar.gz`) and container images; **no official `.deb`**. |
| go-spiffe | `github.com/spiffe/go-spiffe/v2` v2.11.0 (2026-12-15), Apache-2.0, `go 1.26`. Packages: `spiffeid`, `workloadapi`, `spiffetls`, `spiffetls/tlsconfig`, `svid/x509svid`, `svid/jwtsvid`, `bundle/{x509bundle,jwtbundle,spiffebundle}`, `federation`, `spiffegrpc/grpccredentials`, `mtls` (new in 2.11). |
| Embedding SPIRE | Not documented as a library; `pkg/{agent,server,common}` carries no stability promise. The supported programmatic surfaces are `spire-api-sdk` (gRPC) and `spire-plugin-sdk`. SPIRE's `go.mod` says `go 1.27.5`; Testudo's says `go 1.25.6`. |
| Server datastore and HA | `sql` plugin with `sqlite3`, `postgres` or `mysql`. HA = several servers sharing **one** SQL database, each with its own signing CA. **No built-in consensus.**[^spire-scaling][^spire-sql] SQLite needs cgo. |
| Key managers | `disk`, `memory`, `aws_kms`, `gcp_kms`, `azure_key_vault`, `hashicorp_vault`, `kmip` (1.16.0). No TPM key manager. |
| Upstream authorities | `disk`, `aws_pca`, `awssecret`, `gcp_cas`, `vault`, `spire` (nested), `cert-manager`, `ejbca`. |
| Default lifetimes | `ca_ttl` 24 h, `default_x509_svid_ttl` 1 h, `default_jwt_svid_ttl` 5 min. The next CA is prepared and activated at 1/6 of its life left. The agent renews X.509-SVIDs at 1/2 of their life, or by `availability_target` (≥ 24 h).[^spire-server][^spire-agent] |
| Node attestors | `join_token`, `x509pop`, `sshpop`, `tpm_devid`, `http_challenge`, `k8s_psat`, `aws_iid`, `gcp_iit`, `azure_msi`, `azure_imds`. Reattest-to-renew is the default since 1.10; TOFU attestors (`join_token`) cannot reattest. `tpm_devid` needs a provisioned LDevID certificate and the TPM vendors' endorsement CAs.[^spire-devid] The third-party Bloomberg TPM plugin is archived. |
| Workload attestors | `unix` (uid, gid, user, group; path and sha256 with `discover_workload_path`), `systemd` (`systemd:id:<unit>`, `systemd:fragment_path:<path>`; since 1.6.4), `docker`, `k8s`, `slurm`, `windows`.[^spire-systemd][^spire-unix] |
| Revocation | **No CRL and no OCSP for SVIDs**; short TTLs instead.[^x509svid] Agents can be evicted (`agent evict`) and banned (`agent ban`). Authorities are rotated and withdrawn with `spire-server localauthority {x509,jwt} {prepare,activate,taint,revoke}` (since 1.11.0).[^spire-changelog] |
| Federation | Bundle endpoint profiles `https_web` and `https_spiffe`; `federates_with` per foreign trust domain; responses over 4 MiB are refused (1.16.1). Trust domain names are lowercase `[a-z0-9.-_]`; path segments `[a-zA-Z0-9.-_]`.[^spiffe-id] |
| Agent defaults | Workload API at `/tmp/spire-agent/public/api.sock` (configurable); admin socket off by default; Envoy SDS on the same socket. Without a server it keeps serving cached SVIDs; the docs do not state outright that it serves them until they expire (*unverified*). |
| Traefik | Native SPIFFE since v3.0, **only for Traefik → backend mTLS** (`spiffe.workloadAPIAddr`; ServersTransport `spiffe.ids`, `spiffe.trustDomain`). No SPIFFE for incoming client certificates.[^traefik-spiffe] Testudo pins 3.3.4.[^traefiksrc] |
| strongSwan | No SPIFFE support; the identity parser has no URI type, so a SPIFFE ID cannot be the IKE identity directly.[^strongswan-id] |
| FreeRADIUS 3.2 | Exposes `TLS-Client-Cert-Subject-Alt-Name-Uri`, so a policy can match a SPIFFE ID; nothing is built in.[^fr-dict] |
| OpenSSH | `spiffe/spiffe-step-ssh` (v0.3.0, "Development") issues SSH **host** certificates from a SPIRE identity. No SPIFFE tooling for SSH **user** certificates was found.[^step-ssh] |
| WireGuard | No SPIFFE integration was found. |

## 2. Current state: how identity and trust work in Testudo

A repository-wide search for `spiffe`, `spire`, `svid`, `workload api`
and `tpm` finds nothing relevant. The words "zero trust" name only the
console's privileged-access area (ADRs 0040–0046).

### 2.1 Cluster nodes

**Transport.** Raft (hashicorp/raft 1.7.1, ADR 0002[^adr0002]) runs over a
custom stream layer that wraps `tls.NewListener` and `tls.DialWithDialer`
(`internal/cluster/node.go:116-141,188-201`). The stream layer falls back
to plain TCP only when no TLS config is given, "for tests only"
(`node.go:55-57`).[^node]

- `serverTLS` sets TLS 1.3. It uses `RequireAnyClientCert` for Raft and
  `RequestClientCert` for the member API, so that the join path can come
  in without a certificate (`internal/cluster/manager.go:252-266`).
- `clientTLS` sets `InsecureSkipVerify: true` and verifies the peer
  itself (`manager.go:268-278`).[^manager]

**Peer verification** (`verifyPeer`, `manager.go:226-250`) does three
things: it checks the chain against this cluster's CA, checks the EKU,
and looks the serial up in the replicated `State.Revoked`. It does not
compare names or addresses on purpose ("what identifies one is the
authority's signature over its id"). The member API takes the peer
identity from `leaf.Subject.CommonName`. **The Raft `ServerID` in an RPC
is not bound to the certificate**; nothing in `node.go` checks the two
against each other.

**Ports.** Raft and the member API listen on `--cluster-raft` and
`--cluster-api`; packaging uses 7400 and 7401. The firewall opens both
"from every zone, whatever the policy" (`internal/engine/firewall.go:74-90`),
so mTLS is the only gate.

**Join.**
- `Manager.Init` creates a 32-byte cluster key and a self-signed cluster
  CA (ECDSA P-256, 10 years, `internal/pki/pki.go:30,111-113`). Shared
  secrets replicate through Raft, sealed with AES-256-GCM
  (`internal/cluster/seal.go`).[^pki][^seal] How the CA's key material is
  distributed is the subject of a private security advisory (§8).
- A join token is `tdj1.` plus the API address, the SHA-256 of the CA
  certificate and a 32-byte secret. Only the secret's hash is
  replicated. Tokens last 1–1440 minutes and are single-use
  (`manager.go:428-457`).
- The joining node generates its own key and CSR (CN = node ID) and pins
  the CA by fingerprint (`manager.go:489-568`).
- The leader checks the token, forces the CN, **copies the CSR's SANs
  without validating them** (`pki.go:263-270`) and returns the chain
  (`manager.go:1020-1077`).
- The node proves nothing but possession of the token; there is no
  attestation.

**Lifecycle.**
- Member certificates last 90 days (`CertValidity`, `manager.go:49`)
  and renew at a third of their validity left, with a new key
  (`manager.go:1253`).
- **The old serial is not revoked on renewal** (`manager.go:1136-1145`).
  Both certificates stay valid until the old one expires.
- `Node.Remove` revokes the current serial (`node.go:574-595`).
  `State.Revoked` is never pruned (`fsm.go:151-158`).[^fsm] There is no
  CRL or OCSP for the cluster CA.
- The cluster CA itself is never rotated.

**What members may propose.** The member API lets a member report and
announce for itself; records, rollouts and revocations are the
leader's (`manager.go:1084-1112`). The limits of that filter are the
subject of a private security advisory (§8).

**Forwarded identities.** Console calls are forwarded to the leader with
the user in `X-Testudo-Identity` (`manager.go:793-823`).
- The leader resolves logins and tokens again, but finds a token by
  **owner and name**, not by its hash (`internal/web/config.go:252-263`).[^webconfig]
- How the leader treats forwarded `system` and break-glass principals is
  the subject of a private security advisory (§8).

**HA pairs** (ADR 0004[^adr0004]). The partner is a full Raft non-voter.
VRRP has no `auth_type` (`internal/harender/render.go:146-191`), and
conntrackd and the Kea HA hook sync in clear on the sync link.

**Commit-confirm** (60 s, `confapply.DefaultWindow`,
`internal/confapply/engine.go:67`; ADR 0017[^adr0017][^confapply]) covers
**model records only**. Cluster certificates, the CA, the cluster key,
TLS settings and listener addresses are secret-store entries or flags.
They change through Raft and the store directly, with no confirm and no
rollback. A change that cuts a member off cannot be reverted *on that
member* through Raft. The only local escapes are the break-glass
`Override` and `testudo cluster recover --unsafe`.

### 2.2 Components on one node

Everything Testudo runs is root, except FreeRADIUS (`testudo-radius`)
and guacd (`testudo-guacd`). Trust between local parts rests on inherited
file descriptors, filesystem permissions and loopback, not on
cryptographic identity.

- **Privileged helper.** The helper is the same binary, re-executed with
  `__helper` on one end of an unnamed `socketpair` (fd 3)
  (`internal/privsep/spawn_linux.go:30-48`).[^privsep] The engine then
  drops every capability but stays uid 0
  (`internal/privsep/drop_linux.go:38-55`). Three weaknesses:
  - The helper's SO_PEERCRED check **fails open** if the peer uid cannot
    be read (`internal/privsep/socket_linux.go:145-146`).[^privsock]
  - Seccomp errors are ignored (`spawn_linux.go:90`), and the filter
    exists only on amd64.
  - The `--allow-netops-write` gate is enforced on the **engine side**
    only. The helper builds its own writer with `AllowWrites: true`
    (`cmd/testudo/helper_cmd.go:100`).[^helpercmd] This contradicts
    `docs/architecture/security-model.md:50-51`. The packaged unit
    always passes the flag (`packaging/systemd/testudo.service:21`).[^unit]

  The audit row's `actor` is a claim the engine stamps on the request;
  the helper does not verify it.
- **The `__nft-runner`** is reached over a pipe that only the helper
  holds. It runs dry runs (`nft -c`, `vtysh -C`) and starts daemons
  against fixed specs (`internal/netops/daemons.go:118-240,310`).[^daemons]
- **`<storage>/control.sock`** (mode 0600, directory 0700) accepts uid 0
  or the daemon's own uid and gives the caller **break-glass admin**
  `host-root` over the whole web mux (`internal/web/control.go:26-83`).[^control]
- **Collectors, bus and engine** all run in one process: goroutines
  connected by channels. No IPC and nothing to authenticate.

**Every local channel.**

| Channel | Transport | Peer authentication today |
| --- | --- | --- |
| engine ↔ helper | unnamed SEQPACKET socketpair | inherited fd; uid check, fail-open |
| helper ↔ `__nft-runner` | pipe | inherited pipe |
| `control.sock` | Unix, HTTP | 0600 + SO_PEERCRED uid → `host-root` |
| FreeRADIUS → `decide.sock` | Unix, HTTP | 0660 + group ACL + AppArmor; no peercred |
| Unbound → `dnstap.sock` | Unix, Frame Streams | **none: chmod 0666** (`internal/dnstap/dnstap.go:252`)[^dnstap] |
| engine → Traefik API `127.0.0.1:18089` | TCP, HTTP | **none: `api.insecure: true`** (`internal/lbrender/render.go:794`)[^lbrender] |
| Traefik → forward-auth `127.0.0.1:18090` | TCP, HTTP | none for the caller; the cookie or ticket decides (`internal/web/access.go:109-185`)[^access] |
| engine → guacd (loopback TCP) | guac protocol | **none**; any local process can drive SSH/RDP sessions |
| engine → Kea, Unbound, Suricata, hostapd, vici | Unix sockets | directory permissions only |
| Kea → engine `127.0.0.1:53001` | UDP | none (payload ignored; it only wakes a loop) |

**Unauthenticated network inputs:**
- the IPFIX collector, on every address with no exporter allowlist
  (`internal/ipfix/collector.go:278`);
- the fabric NAT-discovery ports.

### 2.3 Users, devices, machines and API clients

- **Users** are model objects (`user`, `group`, `role`; sources local,
  pam, oidc, saml, ldap, radius, tacacs). `identity.Resolve` turns a
  login into a `Principal` with flattened permissions
  (`internal/identity/identity.go:224-295`).[^identity]
- **Permissions:** `<resource>:<action>[groups]@<scope>`, decided by
  `authz.Decide` (`internal/authz/authz.go:168-189`).[^authz] Every web
  route needs an entry in `routeNeeds`, or it is refused.
- **Sessions:** `testudo_sid`, 8 h absolute, replicated in the secret
  store. A session is re-resolved when the model changes, so a disabled
  user or a removed role ends it on the next request
  (`internal/web/session.go:100-118`).[^session]
  - Changing a password does not end existing sessions.
  - TOTP has no replay protection.
- **Machine-to-machine:** `tdo_` API tokens (`internal/confapi/auth.go`).[^tokens]
  - A token is 32 random bytes.
  - It is stored as an unsalted SHA-256 **in the model**
    (`internal/model/entities.go:1024-1031`).[^entities]
  - Its TTL may be 0, meaning **never expires**.
  - `Owner` is free text, so **a token survives its owner being disabled
    or deleted**.
  - There is no rotation endpoint and no last-used tracking.
  - There is **no service-account kind** and **no mTLS client
    authentication on the console listener**.
- **Paired phones** (ADR 0042[^adr0042]) are the one place where a
  device key is the credential.
  - The key is a Secure Enclave P-256 key.
  - The phone signs `testudo-mobile-token\n<id>\n<unix>` to get a
    15-minute `tmd_` token.
- **Console TLS** is either an operator certificate or a self-signed
  P-256 certificate **valid 10 years**, with no rotation and no ACME for
  the console (`internal/web/tls.go:22-65`).[^webtls] The listener runs
  `net/http` directly; Traefik is not in front of it.

### 2.4 How identity reaches the data plane

Every identity decision ends as **a source address in an nftables set**.
The packet filter never sees a cryptographic identity.

- **Identity rules.** `FilterRule.FromIdentities` (users, groups,
  `wg_peer`) renders `ip saddr @id4_<hash>` (`internal/fwrender/render.go:1521-1527`).[^fwrender]
  The engine fills these sets at runtime from `internal/lanid`, the one
  address → user map of ADR 0023[^adr0023] (`internal/engine/lanid.go:39-86,200-252`).[^lanid]
- **Binding sources and their confidence** (`internal/lanid/bindings.go:21-44`):[^bindings]
  - a WireGuard peer bound to a user: *exact*;
  - captive portal and RADIUS accounting: *session*;
  - directory events: *hint*.
- **Two gaps in bindings:**
  - A peer counts as bound whenever it is enabled; its handshake is not
    checked.
  - **A binding that ends does not flush conntrack**: `startLANIdentity`
    only reloads the sets. Established flows are accepted before the
    identity rules (`render.go:696,795`), so sign-out or a RADIUS Stop
    does not cut live connections.
- **JIT grants** (`internal/pam/pam.go`).[^pam]
  - An `access_grant` object renders forward rules from the requester's
    WireGuard peer addresses to the resource.
  - Expiry and teardown run every 10 s, plus a 5 s `grantLoop` on every
    member. Both kill flows through conntrack.
  - ADR 0043[^adr0043] added **re-checks during access**: gate sets
    `gs4_`/`gs6_` filled from fresh posture reports, MDM state and time
    windows. A failing step *pauses* the access and cuts its flows
    (`internal/engine/gate.go:27-67,106-190`).[^gate] This is the
    continuous-verification loop a SPIFFE integration should plug into.
- **SSH CA** (`internal/sshca`).[^sshca]
  - Two Ed25519 keys, for users and hosts.
  - User certificates are valid exactly for the grant window and carry a
    `source-address` restriction.
  - **No KRL**: "nothing to revoke afterwards" (`sshca.go:1-7`). A grant
    revoked early leaves a certificate valid until the original end;
    only the firewall cuts it.
  - Brokered SSH via guacd uses an ephemeral key with **no**
    `source-address`.
- **WireGuard.**
  - Peers are model objects with `User`, `Device`, `Groups` and
    `ExpiresAt`; expiry is enforced at render time.
  - Phones generate their own key; console-made client keys are
    generated server-side and returned once.
  - No key rotation.
  - The relay of ADR 0048[^adr0048] (`internal/wgrelay`) is not on
    `main`; it exists on branch `feat/wg-relay`.
- **IPsec** is **PSK only**: the vici config hard-codes `auth psk`
  (`internal/netops/ipsec_vici.go:68-69`).[^vici] The model's hint "empty
  when certificates authenticate it" has no implementation.
- **NAC.**
  - FreeRADIUS 3.2 with EAP-TLS/PEAP/TTLS/MAB.
  - Testudo's own NAC CA issues client certificates: 365 days through
    CSR, EST or SCEP; portal onboarding issues 90-day certificates with
    a server-side RSA key.
  - It keeps a CRL (7 days, rebuilt daily) and can check OCSP for
    external CAs.
  - A handshake check refuses revoked certificates, disabled users and
    MAC mismatches (`internal/engine/nac_pki.go:57-82,211-245`).[^nacpki]
  - CoA is supported.
  - Quarantine is a manual flag.
  - Posture does not feed 802.1X.
- **Traefik** (3.3.4) renders host and path routes, TLS termination or
  passthrough, ACME and middlewares, including `forwardAuth` for https
  access resources. It renders **no client-certificate option**.
- **Detection does not enforce anything.** Anomalies and incidents never
  revoke, pause or send CoA.
- **Flows** carry `User` and per-end `DeviceID`/`User`/`NACRole`,
  resolved from WireGuard peers and lanid (`internal/flowattr/flowattr.go:321-342`).[^flowattr]
  Process attribution covers only the appliance's own sockets.

### 2.5 The certificate authorities

| Authority | Key / lifetime | Issues | Rotation | Revocation |
| --- | --- | --- | --- | --- |
| Cluster CA (`cluster`) | P-256, 10 y; replicated (see §8) | member certs, 90 d | members renew at ⅓ left; the CA itself never | serial list in Raft; old serial kept valid on renewal; no CRL |
| Internal CA (`internal-ca-*`) | P-256, 10 y; replicated | service and portal leaves, 397 d | none automated | none found |
| NAC CA (`nac` or named) | P-256, 10 y; replicated | EAP-TLS clients 365 d, onboarding 90 d, SCEP RA 2 y | RA re-issued within 30 d | CRL 7 d, OCSP optional |
| Console self-signed | P-256, 10 y | itself | none | n/a |
| ACME (Traefik) | Let's Encrypt etc. | published services | Traefik renews | upstream |
| SSH user/host CA | Ed25519; replicated | user certs = grant window; host certs 365 d | none | **none (no KRL)** |
| Update signing | Ed25519 keys in `/usr/share/testudo/update-keys` | images (ADR 0047[^adr0047]) | with the package | n/a |

Every authority but ACME is a `pki.CA` keyed by name in the secret store.
The secret store is **plaintext files, mode 0600**, in a 0700 directory
(`internal/secrets/secrets.go:1-66`).[^secrets] Entries are sealed only
in transit through Raft. Backups are sealed with a passphrase.

### 2.6 Audit

- `audit_log` (SQLite): op, args, `peer_uid`, `actor`, result. It is
  not chained.
- `access_events`: hash-chained per member,
  `sha256(prev\0ts\0actor\0action\0grant\0detail)`
  (`internal/storage/pam.go:418-431`).[^pamstore] The leader verifies
  every chain about hourly.
  - The hash is **unkeyed and anchored nowhere outside the member**.
    Someone with write access to the database can rewrite the chain or
    cut its tail.
  - Actors are free-text names, not stable principal IDs.

### 2.7 Gaps against NIST SP 800-207

Measured against the tenets of SP 800-207.[^nist]

| Tenet | Where Testudo stands | Gap |
| --- | --- | --- |
| All communication is secured regardless of location | Inter-node: mTLS. Local: loopback and filesystem. HA sync: clear. | Loopback HTTP without auth (Traefik API, forward-auth caller, guacd); dnstap 0666; VRRP, conntrackd and Kea HA unauthenticated; cluster ports open from every zone |
| Access granted per session, least privilege | JIT grants per resource; identity sets; gate sets | Standing identity bindings do not cut flows when they end; an early-revoked SSH certificate stays valid; API tokens may never expire |
| Dynamic policy (identity, device state, behaviour) | ADR 0043 steps: who, how signed in, posture, approval, time | No workload or service identity at all; anomalies never feed policy; NAC ignores posture |
| Integrity and posture of all assets monitored | Phone posture (signed); NAC endpoint state | Appliance's own integrity not attested (no TPM, no measured boot claim); members are trusted as a whole once they hold a certificate |
| Authentication and authorization strictly enforced before access | Users: strong (MFA, OIDC, SAML). Members: mTLS. | Join = bearer token, no attestation; member identity = any CA-signed cert; Raft ID not bound to cert; `actor` in helper audit is a claim; control.sock = root by uid |
| Short-lived credentials, collected telemetry | Grants, `tmd_` tokens (15 min) | Member certs 90 d, overlapping; CAs 10 y, never rotated; console cert 10 y; NAC client certs 365 d; WireGuard keys never rotate |

## 3. Integration options, area by area

Each area gives the design, the code it touches, its benefits, its risks
and an effort: **S** (≤ 2 person-weeks), **M** (2–6), **L** (> 6).

### 3.1 Deployment model

| Option | Design | Benefits | Risks | Effort |
| --- | --- | --- | --- | --- |
| **A. SPIRE as packaged daemons** | `testudo-spire` package built from the upstream musl tarballs, pinned and checked like `testudo-traefik` (`packaging/traefik/SOURCES`, `scripts/traefik/build.sh`). `spire-server` and `spire-agent` as systemd units started by the runner (`internal/netops/daemons.go`). Config rendered from the model by a new `spirerender` and applied by `spirestage`; registration entries pushed through the server API. | Upstream-maintained attestation, rotation and federation; Envoy SDS; known to auditors | **HA**: SPIRE needs a shared SQL database, and the appliance ships none. A second state store beside Raft. ~2 extra Go binaries (~100 MB). One more daemon to harden and upgrade. | L |
| **B. Embed SPIRE** | Link `github.com/spiffe/spire/pkg/server` | One binary | Unsupported API surface; drags SPIRE's dependency tree and its Go version (`go 1.27.5`) into Testudo; cgo SQLite | **Not recommended** |
| **C. SPIFFE-native issuer in Testudo** | Testudo's own Raft-replicated PKI issues X.509-SVIDs (URI SAN `spiffe://…`) for Testudo's *own* identities; go-spiffe for parsing, bundles, `tlsconfig` authorizers and federation. No SPIRE for nodes. | HA comes from Raft for free; no second state store; small diff; keeps "one model" | Testudo does node "attestation" itself (join, later TPM); no workload attestation for third-party hosts | M |
| **D. External SPIRE only** | Customers run SPIRE; Testudo federates and trusts their bundles | Zero operational cost on the box; fits Kubernetes and mesh shops | Useless for customers without SPIRE; nothing for Testudo's own trust | S–M |

**SPIRE HA on an appliance cluster (option A).** SPIRE's HA model is
several servers sharing one PostgreSQL or MySQL database.[^spire-scaling]
That contradicts "one appliance, self-contained, offline" (principles 1
and 8). There are three ways to place a bundled server:

1. **One server per cluster, on the Raft leader, with SQLite, and its
   state treated as derived.**
   - Registration entries are rendered from the model, so a new leader
     re-creates them.
   - The server's signing CA is an **intermediate under Testudo's
     authority**, delivered through the `disk` UpstreamAuthority. A
     plugin built with `spire-plugin-sdk` is the cleaner long-term
     form. SVIDs therefore stay valid across a failover.
   - Agents attested with `x509pop` (§3.3) reattest automatically.
   - Cost: a failover makes every agent reattest (§4.5), and JWT signing
     keys change, which is harmless with 5-minute JWT-SVIDs and bundle
     refresh.
2. **One server per HA pair, sharing a database over the sync link.**
   This needs Postgres on the appliance. Rejected for the appliance;
   possible with a customer-supplied database.
3. **Nested SPIRE**: one server per site under a root server. This
   gives per-site failure domains, at the cost of a SPIRE topology
   beside Raft's.

Option 1 is the one that keeps Raft as the only source of truth. That
property matters more than SPIRE's own HA.

**Relation to Raft.** SPIRE does not and cannot use Testudo's Raft. The
model replicates *what should exist* (trust domain, entries, federation
relationships). Each SPIRE server's datastore is a cache of it plus
agent state, which can be rebuilt.

**Licensing.** SPIRE, go-spiffe, `spire-api-sdk` and `spire-plugin-sdk`
are Apache-2.0, the same as Testudo (`LICENSE`). Shipping SPIRE as a
separate executed daemon matches the policy in
`docs/technologies/third-party-licences.md`. go-spiffe as a Go module
needs a Technology concept and a licence row; `make docs-check` fails
without them. Its transitive dependencies (`go-jose/v4` is already in
`go.mod`, plus gRPC and protobuf) must be re-checked when added.

### 3.2 Trust domain design

**Naming.**
- One trust domain per **Testudo cluster**, named after a DNS name the
  organisation controls, for example `spiffe://fw.example.com`.
- It is set once, at `cluster init`, and stored as a server-owned
  `trust_domain` record.
- Renaming it means a new trust domain and a migration. It is not an
  edit (see Z2).

**SPIFFE ID schema.** IDs carry only immutable identifiers. Site, zone
and role stay in the model, where they can change, never in the path.
This follows the SPIFFE guidance against encoding mutable attributes.

| Subject | SPIFFE ID | Issued by |
| --- | --- | --- |
| Cluster member | `spiffe://<td>/testudo/node/<node-uuid>` | Testudo authority (§3.5) |
| A Testudo component that speaks TLS to something else | `spiffe://<td>/testudo/node/<node-uuid>/<component>`; components: `engine`, `proxy` (Traefik), `radius`, `guacd`, `relay` | Testudo authority, or the node's SPIRE agent |
| External workload registered in the model | `spiffe://<td>/workload/<workload-uuid>` (display name in the model) | bundled SPIRE, or a federated domain's own ID |
| SPIRE agent on an external host | `spiffe://<td>/spire/agent/x509pop/<fingerprint>` (SPIRE's form) | bundled SPIRE |
| Paired device (optional, Phase 3) | `spiffe://<td>/device/<mobile_device-uuid>` | Testudo authority, from a Secure Enclave CSR |
| Humans | **none**. SPIFFE is workload identity; people stay OIDC, SAML, LDAP or local, with sessions. A JWT-SVID never stands for a person. | |

**Single or per-site trust domains.** Use **one per cluster**. Sites are
already scopes in the model and the permission language (`@site:`), and
one Raft log is one authority of truth. Per-site domains only make sense
for separately administered clusters, which then **federate** (§3.8).
Sharing one CA root across several trust domains is rejected: X.509
path validation does not constrain URI SANs, so any domain could mint
another's IDs.

### 3.3 Node attestation for appliances and HA pairs

| Method | How it would work in Testudo | Strength | Effort |
| --- | --- | --- | --- |
| **Join token (today)** | `tdj1.` bearer, 30 min, single-use, CA pinned | Proves possession of a secret only; TOFU | — |
| **x509pop with Testudo-issued node certificates** | The member's SVID from §3.5 *is* the x509pop credential for a SPIRE agent on the node; SPIRE's `x509pop` server attestor trusts the Testudo authority bundle | Reattestable; no second enrolment; revocation follows Testudo membership | S (once §3.5 exists) |
| **x509pop for external hosts** | Hosts get an x509pop certificate through Testudo's **existing EST endpoint** (`internal/engine/nac_est.go`, one-time code) from a dedicated `spire-nodes` authority | Reuses EST, one-time codes and audit | M |
| **join_token for external hosts** | `spire-server token generate` driven by the model | Simple; not reattestable, so hosts must re-enrol after a long outage | S |
| **tpm_devid** | Hardware appliances get an LDevID in manufacturing; the server holds dateo's DevID CA and the TPM vendors' endorsement CAs | Hardware-bound, reattestable; real proof of *this box* | L (manufacturing, vendor CA collection, field replacement) |
| **Cloud attestors** (`aws_iid`, `gcp_iit`, `azure_imds`) | For the container image and cloud deployments | Strong where they apply | S each, once SPIRE ships |

**Bootstrap and enrolment UX.** Keep today's flow (*Cluster → Token for a
voter*, paste the token) and strengthen what it proves:

1. The token keeps its CA pin and gains the **trust domain name**.
2. The joining node sends a CSR for `spiffe://<td>/testudo/node/<uuid>`.
   It gets back an X.509-SVID plus the bundle, not the CA key (§3.5).
3. On hardware with a TPM and an LDevID, the join also carries a TPM
   quote. The console shows "attested by TPM (DevID serial …)" next to
   the member, or "token only".
4. The TUI's first-run screen (`testudo console`, tty1) shows the node's
   SPIFFE ID and the bundle fingerprint, to compare out of band.

Enrolling external hosts is a console page, *Identity → Workload hosts →
Enrol*. It shows a one-time EST code, or a SPIRE join token, and the
commands to install `spire-agent`.

### 3.4 Workload attestation for Testudo's own components

**Assessment: low value inside the box.** The engine, collectors, bus
and helper are **one binary**:
- goroutines connected by channels;
- a helper on an inherited socketpair;
- a runner on a pipe.

Most of them are uid 0. A SPIRE agent can only tell processes apart by
uid, gid, path, hash and systemd unit. It cannot authenticate a
goroutine, and for a helper on an unnamed socketpair it adds nothing:
only the parent can reach it. Putting SVIDs and mTLS on these channels
would add moving parts without removing any trust.

Workload identity does pay off where **a separate process speaks TLS or
HTTP to something it should authenticate**:

| Channel | Today | Proposal |
| --- | --- | --- |
| Traefik ↔ backends (published services) | plain or server-auth TLS | Traefik's native `spiffe` ServersTransport, with the Workload API from the node's SPIRE agent (`systemd:id:testudo.service`-scoped entry for the proxy child) or an SVID file Testudo writes. Backends that hold SVIDs are authenticated by ID. |
| Traefik → forward-auth (`127.0.0.1:18090`) | unauthenticated caller | Move to a Unix socket with SO_PEERCRED (Traefik supports Unix-socket forward-auth only through a proxy, *unverified*); otherwise mTLS with the proxy's SVID and `tlsconfig.AuthorizeID(.../proxy)` |
| engine → Traefik API (`18089`, `api.insecure`) | unauthenticated | Prefer **no API**: the file provider already carries the config; read status from logs and metrics. Otherwise bind the API to a Unix socket. SPIFFE is not needed. |
| engine → guacd (loopback TCP) | unauthenticated | guacd supports TLS (`guacd -C/-K`, *version to verify*). Give guacd an SVID (`systemd:id:testudo-guacd.service` entry) and make the engine require its ID; the engine authenticates with its own SVID through an stunnel-style wrapper or a Unix socket |
| FreeRADIUS → `decide.sock` | 0660 + ACL, no peercred | Add a SO_PEERCRED check (uid `testudo-radius`); SPIFFE not needed |
| Unbound → `dnstap.sock` | 0666 | 0660, group `unbound`, plus a SO_PEERCRED check |
| helper, runner, `control.sock` | inherited fd / pipe / uid | Unchanged, but make the uid check **fail closed** and stop ignoring seccomp errors |

**go-spiffe use.**
- Where Testudo is the TLS client or server, use
  `spiffetls/tlsconfig.MTLSServerConfig` or `MTLSClientConfig` with an
  `x509svid.Source`.
- The source is either `workloadapi.X509Source` (from a SPIRE agent) or
  a small in-process source over Testudo's own authority.
- Authorizers come from `tlsconfig.AuthorizeID`, `AuthorizeOneOf` and
  `AuthorizeMemberOf`, plus a Testudo authorizer that checks the model
  (member exists and is not removed).

**Effort:**
- The non-SPIFFE fixes in the table: **S**.
- SVIDs for Traefik backends and guacd: **M**.

### 3.5 Intra-cluster security

**Design.**

1. **Member certificates become X.509-SVIDs.**
   - URI SAN `spiffe://<td>/testudo/node/<uuid>`; the CN is kept for
     the transition.
   - Verification moves to go-spiffe with a custom authorizer. The
     authorizer requires the ID's UUID to be a current member in
     `State.Members` and the serial not to be revoked. Raft RPCs
     **bind the `ServerID` to the SVID** (reject an
     `AppendEntries`/`RequestVote` whose leader or candidate ID differs
     from the peer's SVID UUID).
2. **Per-voter signing authorities.** Each **voter** holds its own signing
   authority. This is the model SPIRE itself uses for HA servers, each
   with its own CA.
   - The **trust bundle is the set of the voters' authorities**,
     replicated through Raft as a server-owned record.
   - The leader signs with *its own* authority.
   - Removing a member **drops its authority from the bundle**, which
     every member applies at once. That is revocation without CRLs.
   - Non-voters (HA partners) get an authority when promoted.
3. **Short lifetimes and clean rotation.**
   - Member SVIDs last **72 h** and renew at ½. The old serial is
     marked superseded, which fixes today's overlap.
   - Authorities last 90 days and roll with the SPIRE sequence:
     *prepare* (add the next authority to the bundle), *activate* once
     every member has acknowledged the bundle version, *taint*, then
     *revoke* (drop it).
4. **Member API hardening.** What a member may propose and which
   principals it may claim when forwarding are bound to its SVID. The
   details belong to the private security advisories of §8.
5. **Bundle endpoint.** Serve `GET /cluster/v1/bundle` in the SPIFFE
   bundle format, using the `https_spiffe` profile. It is used by
   federation (§3.8) and by SPIRE's x509pop attestor (§3.3).

**Effect on the 60-second confirm and rollback.**
- **Rotation never goes through commit-confirm.** It is not a change of
  intent, and the overlap (prepare → activate) gives the same safety.
- **Turning SVID verification on is a transport change.** Commit-confirm
  cannot protect it: a member it cuts off never sees the revert.
  Instead:
  - **Dual-accept**: accept legacy CN certificates *and* SVIDs.
  - Every member reports the mode it supports in its `Member`
    announcement.
  - The leader offers "require SVIDs" only when all members support
    it. That is a separate, explicitly confirmed step with its own
    rollback timer on *every* member: each member watches whether it
    can still reach the leader and reverts locally if not, as the
    break-glass `Override` path does today.
- ADR 0017's list of "access kinds" (always confirmed) gains
  `trust_domain`, `federation` and `workload_identity`.

**Code touched:**
- `internal/cluster/manager.go` (`verifyPeer`, `serverTLS`,
  `clientTLS`, `Init`, `Join`, `handleJoin`, `Renew`, member-API
  proposal filter);
- `internal/cluster/node.go` (stream layer, ID binding);
- `internal/cluster/fsm.go` (bundle record);
- `internal/pki` (SVID templates, per-authority signing);
- `internal/web/config.go` (forwarded principals);
- `internal/confapply/cluster.go` (transport-mode step).

**Benefits:**
- A stolen member key is worth 72 h, not 90 days.
- One compromised member can sign only until its authority is dropped.
- Removal really revokes.
- Raft identity is authenticated.

**Risks:**
- Rolling upgrades need the dual-accept phase.
- Clock skew matters more with 72 h certificates (§4.4).
- The lost-quorum `cluster recover --unsafe` path must work without a
  reachable leader: it keeps the node's own authority.

**Effort: L.**

### 3.6 ZTNA data plane (main focus)

#### 3.6.1 Identity-aware firewall policy

**Can SPIFFE IDs be first-class objects in the model and rule
language?** Yes. They fit the existing shapes. Three new kinds:

- `trust_domain`: the local one (server-owned), plus federated ones with
  `bundle_endpoint_url`, `profile` and `endpoint_spiffe_id`.
- `workload_identity`: a **matcher**. It is an exact SPIFFE ID or a path
  prefix (`spiffe://partner.example/ns/payments/*`), with a trust domain
  `Ref`, `groups` (`Ref[Group]`), and optionally the SPIRE selectors to
  register it with (when Testudo's SPIRE issues it).
- `service_account`: a machine principal for the API (§3.9) that refers
  to one or more `workload_identity` objects and holds roles.

`FilterRule.FromIdentities` already takes users, groups and peers as
`ObjRef` (`internal/model/entities.go:210`). It would accept
`workload_identity` too. Access policies' `who` step (ADR 0043) would
accept workload identities, so a workload can hold a JIT grant like a
person.

**How does an identity reach nftables?** nftables matches packets, not
certificates. An SVID has to become an **address binding**, as a user
does today, or the traffic has to go **through a proxy** that checks
the SVID itself. There are three ways, by strength:

| Mechanism | How | Confidence | When |
| --- | --- | --- | --- |
| **P1. Proxy (L7/L4 TLS)** | Traefik terminates mTLS and authorizes the SPIFFE ID per route (§3.6.2). nftables only allows the client to reach the proxy. | Per connection, cryptographic | HTTP(S) and TLS services: the default ZTNA path |
| **P2. WireGuard peer bound to an SVID** | A workload enrols a WireGuard key over mTLS with its SVID (§3.6.3). The peer's /32 is an *exact* binding to the workload identity. | Exact, while the peer is live | Host-to-site and non-TLS protocols |
| **P3. Identity check-in** | A workload on the LAN calls `POST /api/v1/workload/checkin` over mTLS. The engine binds the **source address seen on the TCP connection** for `min(SVID expiry, 15 min)`, renewed on each check-in, and only when the address is directly attached (no NAT in between: the address must be in a local zone's subnet). | *session* | Legacy protocols on flat LANs; weakest; opt-in per zone |

In every case:
- The binding goes into `internal/lanid` as a new source `spiffe`, with
  its confidence.
- `fwrender` renders `id4_`/`id6_` sets for `workload_identity`
  selections, exactly as for users (`internal/fwrender/locations.go:78-133`).
- The engine fills them in `runtimeElements` (`internal/engine/lanid.go:39-86`).
- **The unbind path must also flush conntrack.** It does not today,
  which is a prerequisite fix (H6).

**Effort:** kinds and lanid source **M**; P1 **M**; P2 **M**; P3 **S**
on top of the others.

#### 3.6.2 Traefik as an identity-aware access proxy

**Facts.** Traefik 3.x does SPIFFE **only toward backends**.[^traefik-spiffe]
Incoming client certificates use Traefik's ordinary TLS options (`tls.options`
with `clientAuth.caFiles` and `RequireAndVerifyClientCert`). These are not
rendered today.

**Design.**
- **Ingress mTLS with SPIFFE IDs.**
  - `lbrender` renders a `tls.options.<route>` whose `caFiles` holds the
    local and federated **X.509 bundles**. Testudo writes them as files
    and rewrites them on every bundle change; the file provider
    reloads.
  - It adds a `passTLSClientCert` middleware (SANs included) and a
    `forwardAuth` to the engine.
  - The handler (`internal/web/access.go`) parses the URI SAN with
    `x509svid` and matches it against the route's authorized
    `workload_identity` objects.
  - It writes the decision to the access log, and returns
    `X-Forwarded-Workload: spiffe://…` upstream.
  - Per-route authorization stays in Testudo, where policy, grants and
    continuous checks already live. Traefik only proves possession of
    the key.
  - *To verify in Phase 0:* that `passTLSClientCert` forwards URI SANs
    in 3.3.4.
- **JWT-SVID.**
  - The same forward-auth accepts `Authorization: Bearer <JWT-SVID>`.
  - It validates the token with `jwtsvid.ParseAndValidate` against the
    JWT bundles, with **audience = the route's URL**, and rejects
    tokens whose audience is anything else.
  - This serves workloads that cannot do mTLS (serverless, behind TLS
    interception).
- **Backend mTLS.** Use Traefik's native `spiffe` ServersTransport with
  `spiffe.ids`, so the proxy proves itself to SPIFFE-aware backends and
  pins their IDs.

**Code touched:**
- `internal/lbrender/render.go` (TLS options, middleware,
  ServersTransport, static `spiffe.workloadAPIAddr`);
- `internal/lbstage` (bundle files);
- `internal/web/access.go`;
- `internal/model` (`load_balancer` route gains `authorized_workloads`).

**Benefits.** This is the core ZTNA path: per-request identity at L7,
with no address trust. It also works across NAT and through the relay.

**Risks:**
- Bundle-file reload latency.
- Large federated bundles. SPIRE now refuses anything over 4 MiB; the
  same cap applies here.
- A Traefik upgrade path, since 3.3.4 is old against 3.8.x.

**Effort: M.**

#### 3.6.3 WireGuard and strongSwan

**WireGuard has no certificates, so the SVID authenticates the
enrolment of a key.**
- A workload host holding an SVID calls
  `POST /api/v1/workload/wg-peer` over mTLS with its WireGuard public
  key.
- Testudo creates or updates a `wg_peer` with:
  - `Workload` (a `Ref[WorkloadIdentity]`);
  - `ExpiresAt` set to the SVID's expiry, capped at 24 h.
- Renewing the SVID renews the peer. `wgrender` already drops expired
  peers and schedules the next expiry (`internal/wgrender/render.go:99-106`).
- **Short-lived VPN credentials come for free.** When a workload stops
  renewing (evicted or banned agent, revoked authority), its peer
  expires within a day at the latest, or at once on an explicit unbind.
- **Same pattern for people.** Phones can keep their Secure Enclave key
  and use a device SVID instead of `tmd_` for this call (Phase 3).
- **Effort: M.**

**strongSwan.**
- IPsec is **PSK only** today. Certificate authentication is a
  prerequisite: model fields, `IPsecConn` and vici `auth pubkey` with
  `certs`/`cacerts`. **Effort: M**, needed regardless of SPIFFE.
- SVIDs can then authenticate **site-to-site** tunnels between Testudo
  nodes and external gateways. strongSwan cannot use a URI SAN as an
  identity,[^strongswan-id] so:
  - SVIDs meant for IKE also carry a DNS SAN (SPIRE entry `-dns`; for
    members, the node's FQDN), and IKE IDs use that;
  - the CA constraint is `remote.cacerts` = the trust bundle;
  - the peer's SPIFFE ID is checked by Testudo after the SA is up
    (vici `list-sas` gives the peer certificate). A mismatch tears the
    SA down.
- Lifetimes of 1–72 h are fine for IKE.
- `charon` must reload certificates on rotation (`load-cert` over vici
  from the helper).
- **Effort: M** on top of certificate authentication.

#### 3.6.4 FreeRADIUS and EAP-TLS

**Can SVIDs serve device identity for 802.1X?**

- **Partly, and only for Linux hosts that run a SPIRE agent.**
  - Supplicants (wpa_supplicant, Windows, macOS, iOS, printers) read
    certificates from files or OS stores, not from the Workload API.
  - A helper such as `spiffe-helper` can write the SVID to files and
    signal wpa_supplicant, but a 1-hour SVID means frequent re-auth.
  - For laptops, phones and IoT, **Testudo's NAC CA with EST/SCEP stays
    the right tool**.
- **Useful and cheap: SPIFFE IDs as a NAC policy condition.**
  - FreeRADIUS exposes `TLS-Client-Cert-Subject-Alt-Name-Uri`.[^fr-dict]
  - Pass it through `rlm_rest` to `decide.sock`.
  - Add a `workload_identities` condition to `nac_policy`, and accept
    the local and federated X.509 bundles as additional NAC trust
    anchors.
  - The 802.1X identity then becomes a `spiffe` binding in lanid
    (accounting Start/Stop already feeds lanid,
    `internal/engine/nac.go:520-546`).
  - Watch a known FreeRADIUS limitation: the attribute is missing in
    post-auth for proxied requests.
- **Revocation.** SVIDs have no CRL. The NAC handshake check
  (`nacCertCheck`) would refuse SVIDs from an authority that was
  dropped from the bundle. Short TTLs plus CoA on bundle changes cover
  the rest.
- **Effort: S–M.** A "SPIRE-backed NAC CA" for general devices is
  **not recommended**.

#### 3.6.5 PAM and JIT access

**Workloads as requesters.**
- An `access_grant` whose subject is a `workload_identity` or
  `service_account`, requested over the API with an SVID.
- Approved by a person (separation of duties is unchanged: a workload
  never approves).
- Enforced through P1 or P2. This covers automation that needs
  temporary access, such as a deploy job reaching a database, without a
  standing rule.
- **Effort: M.**

**Tie grants to SVIDs.** The grant's effective end is
`min(grant.Ends, SVID expiry)`, and it is renewed while the SVID keeps
renewing. An evicted or banned agent, or a revoked authority, lets the
grant *pause* through the ADR 0043 loop (§3.6.6).

**The SSH CA.**
- **Proof of possession.** `IssueSSHCert` signs any public key the user
  submits. For workloads, require the request to come over mTLS with
  the SVID. Set `KeyId` to the SPIFFE ID and `source-address` to the
  workload's bound address.
- **Short certificates instead of grant-long ones.** Issue 15-minute
  certificates that can be renewed while the grant is in force, the
  `step-ssh` pattern.[^step-ssh] This closes the "revoked grant, valid
  certificate" gap without a KRL.
- **Or add a KRL.** Render `RevokedKeys` for targets that pull it
  (needs distribution to targets: Ansible, or the managed host's
  `AuthorizedPrincipalsCommand`).
  - Recommended: short certificates first; a KRL only for host
    certificates.
- **Host certificates.** `spiffe-step-ssh` shows SPIRE-attested hosts
  getting SSH host certificates. Testudo's `SignHost` could do the same
  for hosts enrolled through §3.3, so brokered SSH trusts host keys by
  certificate instead of TOFU.
- **Effort:** short certificates **S**, workload requests **M**.

**Humans keep human credentials.** A person's grant is still tied to
their sign-in, MFA, posture and device key. SPIFFE does not replace any
of that.

#### 3.6.6 Continuous verification

The loop exists: ADR 0043's gate sets and `judgeGates`/`watchGates` pause
access when a step fails and cut flows (`internal/engine/gate.go:106-190`).
Add these inputs:

| Input | Effect |
| --- | --- |
| SVID expired or not renewed (binding source `spiffe` ends) | unbind, flush the workload's flows, pause its grants |
| Agent evicted or banned, authority tainted or revoked | the same, for every identity under it |
| Federated bundle cannot be refreshed past its `refresh_hint` × N | the federated domain becomes *stale*; policy decides fail-closed (default) or fail-open per domain (§4.3) |
| NAC endpoint quarantined (manual or automatic) | pause grants of identities bound to its addresses |
| Engine anomaly (opt-in per policy step `no_open_findings`) | pause until an operator clears it, never revoke on its own |

All of this hangs on one prerequisite: **unbinding must flush conntrack
for every source, not only for grants** (H6).

**Effort: M.**

### 3.7 Observability and audit

- **Flows.** `flows.Attrs` gains `Workload` (a SPIFFE ID), resolved like
  `User` from lanid bindings of source `spiffe`
  (`internal/flowattr/flowattr.go:321-342`; `internal/flowattr/ends.go`).
  `Ends` gain `Workload` per side. The flow table, topology and policy
  lookup ("check as workload") show it.
- **Devices and bindings.**
  - The device inventory shows a host's SPIRE agent ID and attestation
    method.
  - `GET /api/v1/identity-bindings` filters by `workload`.
- **Logs.**
  - New log category `workload-identity`, with 90 days of retention like
    `identity`. It covers:
    - SVID issued, renewed and expired;
    - agent attested, reattested, evicted and banned;
    - authority prepared, activated, tainted and revoked;
    - bundle fetched or stale;
    - mTLS rejected (ID, reason, peer address).
  - Access *decisions* (allowed, denied, paused) go to `access_events`.
- **Make the hash chain worth its name.** The chain is unkeyed and
  local today (§2.6).
  - Each member signs its chain head with its **SVID key** every N
    events or minutes.
  - It replicates the signed head through Raft as a `CmdResult`-style
    record.
  - The leader's hourly check then detects rewritten history and cut
    tails against heads that other members also hold.
  - `actor` stores a principal ID: the user UUID or the SPIFFE ID.
- **Secrets rule.** SVID private keys, like WireGuard private keys,
  never reach `audit_log`, snapshots or SQLite. Only SPIFFE IDs, serials
  and fingerprints are logged.
- **Effort: M.**

### 3.8 Federation

- **Testudo as a federation party.** Serve the local bundle on
  `https_spiffe` from the member API (§3.5), or on `https_web` from the
  console port when the console has a public certificate.
- **The `trust_domain` kind (federated).** It holds:
  - `bundle_endpoint_url`;
  - `profile`;
  - `endpoint_spiffe_id`;
  - a bootstrap bundle, pasted once and pinned like the join token pins
    the CA.

  It uses go-spiffe's `federation.FetchBundle` with the profile's
  checks, and stores the result as a replicated, server-owned record.
  The leader fetches; every member uses the result.
- **Multi-site.** Sites of *one* cluster share the trust domain, so
  there is nothing to federate. *Separate* clusters (an MSP with
  customer boxes, a merger) federate with each other.
- **Customers' SPIRE, Kubernetes and meshes.**
  - Testudo trusts their bundle: Istio with SPIRE, Linkerd with SPIRE,
    Cilium with SPIRE (beta), Consul.
  - Their workload IDs then appear in `workload_identity` matchers
    under their trust domain.
  - They can federate back to verify Testudo's proxy SVID on backend
    connections.
- **A bundled SPIRE** (option A) gets `federates_with` rendered from the
  same `trust_domain` objects.
- **Risks:**
  - A compromised federated domain can mint any ID *in its own domain*.
    Policy must never grant a foreign domain's IDs more than they need,
    and matchers are always scoped to one trust domain.
  - Bundle size caps and refresh failures (§4.3).
- **Effort: M.**

### 3.9 API and console

- **Machine-to-machine without API tokens.**
  - A `service_account` matches one or more `workload_identity` objects
    and holds roles. Its permissions must be `Within` its creator's, as
    for tokens.
  - Two ways to present it:
    - **mTLS** on a dedicated API listener, for example
      `--api-mtls 0.0.0.0:8444`, which requires a client certificate and
      verifies it with go-spiffe against the local and federated
      bundles;
    - a **JWT-SVID** as `Authorization: Bearer` on the existing
      listener, with audience = the console's configured URL.
  - `protect()` and `authz.Decide` stay the single decision point. The
    principal's `Source` is `spiffe` and its name is the SPIFFE ID.
- **Why a separate listener for mTLS.** `RequestClientCert` on the
  console port makes browsers with installed certificates prompt users.
  A separate port avoids that and can be opened only from management
  zones.
- **Keep `tdo_` tokens**, but fix them alongside (H5):
  - a mandatory expiry;
  - `Owner` as `Ref[User]`, with disable cascading to the token;
  - a hash that includes a per-token salt or uses HMAC under a
    secret-store key.
- **Console TLS.** Optionally serve the console with the node's
  `…/node/<uuid>` SVID chain for API clients that pin the bundle. The
  browser-facing certificate stays a public or operator certificate:
  browsers do not understand SPIFFE.
- **Effort: M.**

## 4. Threat model and failure modes

### 4.1 Compromise of the signing keys

| Key | Today | With the proposal |
| --- | --- | --- |
| Cluster CA key | one CA, 10 y, no rotation and no way to revoke it (see §8) | per-voter authorities; theft of one = mint until that authority is dropped from the bundle (minutes after detection); recovery = `localauthority taint/revoke` equivalent, members re-issue within ½ SVID life |
| Bundled SPIRE server CA | n/a | intermediate under Testudo's authority, `ca_ttl` 24 h; revoke by dropping the upstream authority; KeyManager `disk` on the leader (no TPM key manager exists upstream) |
| SPIRE datastore | n/a | derived; rebuild from the model; an attacker writing it can add registration entries, so entries not in the model are deleted on every reconcile |

The **root of the whole design** is the Raft log and whoever can append
to it. Compromise of a voter's host, root included, is out of scope for
any software design. It is bounded by:
- removal (drops its authority);
- the short SVID life;
- the member API hardening of §3.5.

### 4.2 Agent compromise

A compromised SPIRE agent can obtain every SVID registered for its node
(SPIRE's documented blast radius). Mitigations:
- one node per agent;
- entries scoped to the node by parent ID;
- `agent ban` from the console;
- workload SVIDs of 1 h;
- the continuous-verification hooks in §3.6.6 cut flows when the ban
  lands.

On the appliance, the agent runs as root beside Testudo. Its compromise
is equivalent to root on the node, which already breaks everything.

### 4.3 SPIRE or Testudo authority unavailable

| What fails | What keeps working | Policy |
| --- | --- | --- |
| Bundled SPIRE server (leader failover) | Agents serve cached X.509-SVIDs until expiry; with `availability_target` ≥ 24 h they have renewed well ahead. JWT-SVIDs (5 min) stop being issued. | X.509 paths keep working; JWT-only clients fail. Accept that, or raise JWT TTL to 15 min. |
| Raft quorum lost | Member SVIDs keep working until expiry (72 h; renewal needs the leader). Data plane unchanged (rendered nftables stays). | After 36 h without quorum the Health page goes ERROR; at expiry the cluster transport fails **closed** by design. Recovery = `cluster recover --unsafe`, which keeps the node's own authority and re-issues locally. |
| Federated bundle unreachable | Last bundle kept until its keys expire | Per `trust_domain`: `on_stale: deny` (default) or `keep`. Never fail-open for an expired authority. |
| A workload's SVID expires | Nothing for that workload | Fail closed: bindings end, flows are flushed, grants pause |

**Management plane rule.** The firewall policy always keeps SSH, the
console and the cluster ports open. Nothing in this design changes
that, so an operator can always get in to repair identity.

### 4.4 Clock skew

X.509 validity, JWT `exp`/`nbf`, the ±2 min of device tokens and
posture reports all depend on time.
- Members already run chrony.
- Add a Health check: skew > 30 s against the leader is WARN; > 2 min
  is ERROR and stops the member from **issuing**.
- Issue certificates with `NotBefore = now − 5 min`. `pki.go` already
  uses −1 h for CAs.
- A box whose clock jumps far (a dead RTC battery on a cold boot) gets
  refused by its peers until chrony settles. Make the TUI show this.

### 4.5 Rotation storms

Three triggers:
- a leader failover of the bundled SPIRE, where every agent reattests;
- an authority revoke, where every SVID re-issues;
- a mass re-enrolment of WireGuard peers.

Mitigations:
- SPIRE's agent backoff (sync ×1.5, ±10 %, max 8 min);
- jittered renewal at ½ life ± 10 % for Testudo's own SVIDs;
- rate-limit `wg-peer` enrolment;
- debounce lanid refreshes (already 2 s);
- batch `fwstage.Refresh`.

A 2-site, 500-workload test belongs in the performance suite.

### 4.6 Upgrades

ADR 0047 updates nodes one at a time with A/B images, so mixed versions
are normal for minutes to hours.
- Dual-accept in transport (§3.5) and a bundle version acknowledged per
  member make that safe.
- A bundled SPIRE upgrade follows SPIRE's rule: servers first, agents
  after, at most one minor version apart.
- The `testudo-spire` package pins a version as `testudo-traefik` does.

### 4.7 Bootstrap and recovery

| Situation | Procedure |
| --- | --- |
| Fresh appliance | `cluster init` creates the trust domain and the node's authority; first-run TUI shows the SPIFFE ID and bundle fingerprint; console first-admin code as today |
| Joining node | token (CA pin + trust domain) → CSR → SVID + bundle; TPM quote when available |
| Member lost or stolen | remove → its authority leaves the bundle → its SVIDs fail at once everywhere; ban its SPIRE agent; rotate the cluster key (a new step) |
| All authorities lost (disk wipe on a single node) | restore backup (sealed, includes secrets) or re-init; federated parties must re-pin the new bundle; external agents reattest (x509pop) or re-enrol (join_token) |
| Bundled SPIRE datastore corrupt | delete it; Testudo re-renders entries; agents reattest |

## 5. Recommended architecture

**In short:**
- **SPIFFE as the identity format everywhere** machines talk to
  Testudo, or to each other through it.
- **Testudo's own Raft-replicated PKI as the issuer for Testudo's own
  identities** (option C), with go-spiffe as the library.
- **SPIRE only for third-party workloads**: federated from the
  customer's SPIRE first, and optionally bundled for sites without one
  (option A, the server state derived from the model).
- **Traefik with SPIFFE-aware forward-auth** as the ZTNA enforcement
  point.

```mermaid
flowchart LR
  subgraph Cluster["Testudo cluster (one trust domain)"]
    Raft[(Raft log: model,<br/>bundle, entries)]
    subgraph NodeA["Node A (voter)"]
      AuthA[Authority A]
      Engine[Engine + authz + lanid]
      Proxy[Traefik ingress mTLS<br/>+ forward-auth]
      NFT[nftables id/gate sets]
      Agent[spire-agent<br/>x509pop via node SVID]
      Spire[spire-server on leader<br/>state derived from model]
    end
    NodeB["Node B (voter)<br/>Authority B"]
  end
  Ext[Customer SPIRE / mesh] -- bundle federation --> Engine
  WL[Workload with SVID] -- mTLS or JWT-SVID --> Proxy
  WL -- WG key enrolment over mTLS --> Engine
  Host[External host] -- x509pop via EST cert --> Spire
  Proxy -- forward-auth: SPIFFE ID --> Engine
  Engine -- bindings, grants, pauses --> NFT
  NodeA <-- mTLS member SVIDs --> NodeB
  AuthA --> Raft
  NodeB --> Raft
  Spire -. intermediate under .-> AuthA
```

**In words:**
- Every node of the cluster holds its own signing authority.
- The set of authorities is the trust bundle, kept in the Raft log with
  the model.
- Nodes talk to each other with mutual TLS using SPIFFE certificates
  that the node authorities issue.
- A workload reaches a protected service through Traefik. Traefik checks
  the workload's certificate against the bundle and asks the engine
  whether that SPIFFE ID may use that route.
- A workload that needs network-level access enrols a WireGuard key with
  its certificate, and its address becomes an exact binding in the
  firewall's identity sets.
- Customer SPIRE deployments federate their bundles in.
- Hosts without their own SPIRE can use the bundled SPIRE server. It
  runs on the leader, signs with an intermediate under the node's
  authority, and has its registration entries rendered from the model.
- The engine pauses access and cuts flows whenever an identity stops
  being valid.

**Top recommendations:**
1. **Fix the trust foundations first** (§8, H1–H8), whether or not
   SPIFFE is adopted: the three private advisories, unrevoked old
   serials, and
   the unauthenticated loopback and dnstap channels.
2. **Make member certificates X.509-SVIDs with per-voter authorities**
   and a Raft-replicated bundle. This needs no SPIRE, uses go-spiffe,
   and gives short lifetimes and real revocation.
3. **Build ZTNA on the proxy:** ingress mTLS and JWT-SVID through
   Traefik plus forward-auth, with `workload_identity` as a model kind
   usable in rules and access policies.
4. **Federation before a bundled SPIRE.** Customers who run SPIFFE
   already gain most. The bundled SPIRE follows only if demand shows,
   with its state derived from the model.
5. **Extend continuous verification instead of inventing a new loop.**
   SPIFFE events become binding ends, flow flushes and grant pauses in
   the ADR 0043 machinery.

**Not recommended:**
- embedding SPIRE;
- SVIDs on in-process or socketpair channels;
- a SPIRE-backed CA for general 802.1X devices;
- SPIFFE IDs for people;
- per-site trust domains inside one cluster.

## 6. Roadmap

### Phase 0: proof of concept (4–6 person-weeks, on a branch)

| Milestone | Content | Exit check |
| --- | --- | --- |
| P0.1 | go-spiffe added; member certs gain a URI SAN beside the CN; a go-spiffe authorizer runs in **shadow mode** next to `verifyPeer` and logs disagreements | `TestClusterSVIDShadow` (in-process 3-node cluster) shows zero disagreements over join, renew, remove |
| P0.2 | `/cluster/v1/bundle` in SPIFFE format; spire-server 1.16.1 in a netns test federates with it and attests an agent with x509pop using a member SVID | `TestNetnsSPIREX509Pop` passes |
| P0.3 | Traefik 3.3.4 spike: `tls.options` clientAuth + `passTLSClientCert` + forward-auth reading the URI SAN | a curl with an SVID passes, one without or with the wrong ID is refused; record whether URI SANs arrive |
| P0.4 | Decision memo on Z1–Z5 with measured numbers (binary size, RAM of spire-server/agent on the smallest appliance, failover reattest time for 500 agents) | maintainers decide |

### Phase 1: trust foundations and internal mTLS (L)

| Milestone | Content | Packages and files |
| --- | --- | --- |
| P1.1 | Hardening H1–H8 (§8) | `internal/cluster`, `internal/web/config.go`, `internal/dnstap`, `internal/lbrender`, `internal/privsep`, `internal/engine/lanid.go`, `internal/confapi/auth.go` |
| P1.2 | `trust_domain` (local, server-owned) and the bundle record in Raft; per-voter authorities | `internal/cluster/{manager,fsm}.go`, `internal/pki`, `internal/model` |
| P1.3 | Member X.509-SVIDs (72 h, renew at ½ ± 10 %), Raft `ServerID` bound to the SVID, dual-accept, then "require SVIDs" | `internal/cluster/node.go`, `internal/confapply/cluster.go` |
| P1.4 | Authority rotation (prepare/activate/taint/revoke) as console actions and automatic schedule; Health checks for skew and expiry | `internal/health`, `internal/web` |
| P1.5 | Log category `workload-identity`; signed chain heads for `access_events` | `internal/logstore`, `internal/storage/pam.go`, `internal/engine/accessstore.go` |

**Model changes.**
- Schema bump.
- `trust_domain` (server-owned, created by `cluster init` and by the
  upgrade of an existing cluster from its cluster ID, so no operator
  action).
- `cluster_node` gains `spiffe_id` (read-only) and `attestation`.

**Migration.**
- An existing cluster upgrades node by node with dual-accept.
- The leader creates per-voter authorities and the bundle once a
  majority runs the new version.
- The old cluster CA stays in the bundle until every member holds an
  SVID, then it is tainted and dropped.
- No compatibility layer remains after that step, in line with ADR
  0043's rule.

### Phase 2: ZTNA proxy and identity-aware policy (L)

| Milestone | Content | Packages and files |
| --- | --- | --- |
| P2.1 | `workload_identity` kind; `FromIdentities` and the `who` step accept it; lanid source `spiffe`; `id4_` sets for workloads | `internal/model`, `internal/fwrender/locations.go`, `internal/lanid`, `internal/engine/lanid.go` |
| P2.2 | Traefik ingress mTLS + forward-auth by SPIFFE ID + JWT-SVID; backend `spiffe` ServersTransport | `internal/lbrender`, `internal/lbstage`, `internal/web/access.go` |
| P2.3 | `service_account` + mTLS API listener + JWT-SVID bearer | `internal/web/{session,web}.go`, `internal/identity`, `internal/authz` |
| P2.4 | WireGuard peer enrolment by SVID with `ExpiresAt` = SVID expiry | `internal/web` (new `/api/v1/workload/wg-peer`), `internal/model` (`WGPeer.Workload`), `internal/wgrender` |
| P2.5 | Workloads in JIT grants; SSH certificates of 15 min renewable within a grant; SSH cert issuance over SVID mTLS | `internal/pam`, `internal/sshca`, `internal/engine/pam.go` |
| P2.6 | Continuous verification inputs (§3.6.6) | `internal/engine/gate.go`, `internal/engine/access.go` |
| P2.7 | Flows, bindings, policy lookup and console pages show workloads | `internal/flowattr`, `internal/flows`, `internal/policylookup`, `internal/web/assets` |

### Phase 3: federation, bundled SPIRE, the edges (M–L each)

| Milestone | Content |
| --- | --- |
| P3.1 | Federated `trust_domain` objects, bundle fetch on the leader, staleness policy; Testudo's bundle endpoint for others |
| P3.2 | Optional bundled SPIRE: `testudo-spire` package (pinned tarball, checksum), `spirerender` / `spirestage`, server on the leader with derived state, agents by x509pop through EST; console *Identity → Workload hosts* |
| P3.3 | NAC: `workload_identities` condition, SVID bundles as NAC anchors |
| P3.4 | IPsec certificate authentication, then SVID-based site-to-site |
| P3.5 | TPM DevID for hardware appliances (manufacturing, vendor endorsement CAs); `tpm_devid` for the bundled SPIRE |
| P3.6 | Device SVIDs for paired phones (Secure Enclave CSR), replacing `tmd_` on the VPN enrolment path |

## 7. Test strategy

This follows ADR 0027's layers (`docs/decisions/0027-test-architecture.md`).

**Unit tests, next to the code:**
- SPIFFE ID schema building and parsing;
- the member authorizer (member, removed, superseded serial, wrong
  trust domain);
- bundle versioning and rotation order;
- JWT-SVID audience checks;
- `service_account` `Within`;
- lanid `spiffe` bindings and confidence;
- NAT detection for check-in (P3).

**Golden tests** (`internal/<renderer>/testdata/<case>/`):
- `lbrender`: TLS options, `passTLSClientCert`, ServersTransport
  `spiffe`;
- `fwrender`: workload identity sets;
- `wgrender`: peers expiring with their SVID;
- `spirerender`: server and agent config, entries.

Renderers are gated at 90 % coverage (`docs/development/testing/coverage-gates.txt`).

**Apply tests** (`internal/confapply`, in-process 3-node cluster):
- dual-accept upgrade;
- "require SVIDs" with one member unreachable (must refuse);
- authority rotation while a member is down;
- member removal revoking at once;
- the lost-quorum path.

**API contract tests** (`internal/confapi/contract_test.go`): the new
kinds and routes in the role matrix, with mTLS and JWT-SVID principals.

**Netns real-kernel tests** (`TestNetns…`, `scripts/netns-tests.sh`):
- spire-server and agent with x509pop against Testudo's bundle;
- Traefik ingress mTLS end to end;
- WireGuard enrolment and expiry;
- conntrack flush on unbind.

**End-to-end** (`cmd/testudo/*_e2e_linux_test.go`):
- `spiffe_e2e_linux_test.go`: three nodes, two sites, a federated
  foreign SPIRE, a workload granted access and then cut off by agent
  ban, flows checked;
- runs in the Debian 13 VM as the existing e2e tests do.

**Playwright** (`tests/e2e/specs/`): enrolment page, trust domain and
federation pages, workload identity in rules and the policy editor, Try
it as a workload.

**Failure and performance:**
- clock skew injected through the code's time source;
- a rotation storm of 500 agents and 500 peers in `tests/e2e/perf`;
- SPIRE server failover timing.

## 8. Findings that stand on their own

These came out of the investigation and are worth an issue each,
whether or not SPIFFE goes ahead. Items marked ✓ were re-read in the
code for this document. The others come from a single reading by one
investigator and should be confirmed when an issue is opened.
Following `SECURITY.md`, H1–H3 are reported privately as draft security
advisories; only the maintainers see their details.

| ID | Finding | Where | Severity (proposed) |
| --- | --- | --- | --- |
| H1 ✓ | Cluster CA key material (private advisory GHSA-4qfh-9xfh-w53m) | `internal/cluster` | High |
| H2 ✓ | What a member may propose (private advisory GHSA-7fc2-j2m6-3r6q) | `internal/cluster` | High |
| H3 ✓ | Forwarded principals (private advisory GHSA-cmf6-w93v-4r68) | `internal/web` | High |
| H4 ✓ | Renewal does not revoke the previous member certificate; CSR SANs are copied unvalidated; Raft `ServerID` not bound to the certificate | `manager.go:1136-1145`; `internal/pki/pki.go:263-270`; `internal/cluster/node.go` | Medium |
| H5 | `tdo_` tokens may never expire, `Owner` is free text and survives the owner's disable or delete, unsalted hash in the model | `internal/confapi/auth.go`; `internal/model/entities.go:1024-1031` | Medium |
| H6 ✓ | An identity binding that ends (sign-out, RADIUS Stop) does not flush conntrack | `internal/engine/lanid.go:200-252` | Medium |
| H7 ✓ | Unauthenticated local channels: dnstap socket 0666, Traefik `api.insecure` on loopback, guacd on loopback TCP, forward-auth caller | `internal/dnstap/dnstap.go:252`; `internal/lbrender/render.go:794` | Medium |
| H8 ✓ | Privsep: peer uid check fails open, seccomp errors ignored, the helper's writer always allows writes (contradicts `docs/architecture/security-model.md:50-51`) | `internal/privsep/socket_linux.go:145-146`; `internal/privsep/spawn_linux.go:90`; `cmd/testudo/helper_cmd.go:100` | Medium (doc) / Low (code, both sides are root) |
| H9 ✓ | SSH user certificates stay valid until the original grant end when a grant is revoked early (no KRL) | `internal/sshca/sshca.go:1-7` | Medium |
| H10 | VRRP without authentication; conntrackd and Kea HA sync in clear | `internal/harender/render.go`; `internal/svcrender/kea.go` | Low (sync link) |
| H11 | `access_events` hash chain unkeyed and not anchored | `internal/storage/pam.go:418-431` | Low |
| H12 | Secret store plaintext at rest (0600) | `internal/secrets/secrets.go` | Low (documented choice) |
| H13 | TOTP codes can be replayed within their window; a password change keeps existing sessions | `internal/auth/totp.go`; `internal/web/users.go` | Low |
| H14 ✓ | IPsec is PSK-only although the model hints at certificates | `internal/netops/ipsec_vici.go:68-69` | Low (feature gap) |

### As built

- **H2**: GHSA-7fc2-j2m6-3r6q, fixed in the first release after v1.0.0.
- **H3**: GHSA-cmf6-w93v-4r68, fixed in the first release after v1.0.0.
- **H1**: GHSA-4qfh-9xfh-w53m, fixed in the first release after v1.0.0
  ([ADR 0050](0050-cluster-authorities.md)).
- GHSA-fg3q-fv4j-xwrg, fixed in the first release after v1.0.0
  ([ADR 0051](0051-sign-ins-the-leader-proves.md)).

## 9. ADR candidates

Each is one decision for the maintainers, with the recommendation of
this analysis.

| ID | Question | Recommendation |
| --- | --- | --- |
| **Z1** | Who issues Testudo's own identities: Testudo's PKI in SPIFFE format (C), or a bundled SPIRE (A)? | C |
| **Z2** | Trust domain: one per cluster, named at init from an organisation's DNS name; can it ever be renamed? | One per cluster; renaming = migration, not an edit |
| **Z3** | Per-voter authorities with a Raft-replicated bundle, replacing the single cluster CA | Yes |
| **Z4** | Member SVID lifetime and renewal | 72 h, renew at ½ ± 10 %; authorities 90 d |
| **Z5** | Turning SVID-only transport on: dual-accept, then an explicit step outside commit-confirm with per-member local rollback | Yes; extend ADR 0017's access kinds |
| **Z6** | Bundled SPIRE: ship it at all; if so, server on the leader with derived state, or a customer-supplied SQL database for HA | Federation first; bundled only on demand, derived state |
| **Z7** | Node attestation for appliances: token only, token + TPM DevID on hardware, or x509pop via Testudo's EST for external hosts | Token + DevID where present; x509pop via EST for hosts |
| **Z8** | ZTNA enforcement point: proxy-first (Traefik + forward-auth) with WireGuard enrolment as the L3 path; LAN check-in as opt-in session-confidence binding | Yes |
| **Z9** | New kinds `trust_domain`, `workload_identity`, `service_account`; where they sit in the permission catalogue (`iam` or a new `identity.workload` area) | `iam` |
| **Z10** | Machine API access: mTLS on a dedicated listener and JWT-SVID bearer on the console listener; `tdo_` tokens kept with mandatory expiry | Yes |
| **Z11** | Fail-open or fail-closed per federated trust domain when its bundle goes stale | Closed by default, `keep` opt-in per domain |
| **Z12** | SSH CA: short renewable certificates vs. KRL distribution | Short certificates (15 min) for users; KRL only for host certificates |
| **Z13** | Anomalies as a policy input: may an engine finding pause access, and who clears it? | Pause only, opt-in per policy step, cleared by a person |
| **Z14** | Audit anchoring: sign chain heads with member SVIDs and replicate them | Yes |

# Citations

- `manager`: [Cluster manager: member TLS, join, renewal, member API](https://github.com/dateo/testudo/blob/main/internal/cluster/manager.go)
- `node`: [Raft node and its TLS stream layer](https://github.com/dateo/testudo/blob/main/internal/cluster/node.go)
- `fsm`: [Replicated state: members, revocations, sealed secrets](https://github.com/dateo/testudo/blob/main/internal/cluster/fsm.go)
- `seal`: [Sealing replicated secrets](https://github.com/dateo/testudo/blob/main/internal/cluster/seal.go)
- `pki`: [The certificate authorities](https://github.com/dateo/testudo/blob/main/internal/pki/pki.go)
- `secrets`: [The secret store](https://github.com/dateo/testudo/blob/main/internal/secrets/secrets.go)
- `sshca`: [SSH user and host CA](https://github.com/dateo/testudo/blob/main/internal/sshca/sshca.go)
- `confapply`: [Commit-confirm and rollback](https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go)
- `webconfig`: [Identities forwarded between members](https://github.com/dateo/testudo/blob/main/internal/web/config.go)
- `webtls`: [The console's TLS certificate](https://github.com/dateo/testudo/blob/main/internal/web/tls.go)
- `control`: [The control socket](https://github.com/dateo/testudo/blob/main/internal/web/control.go)
- `session`: [Sessions and bearer tokens](https://github.com/dateo/testudo/blob/main/internal/web/session.go)
- `tokens`: [API tokens](https://github.com/dateo/testudo/blob/main/internal/confapi/auth.go)
- `entities`: [Model kinds](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `identity`: [Principals and their permissions](https://github.com/dateo/testudo/blob/main/internal/identity/identity.go)
- `authz`: [One decision for every permission](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
- `privsep`: [Spawning the privileged helper](https://github.com/dateo/testudo/blob/main/internal/privsep/spawn_linux.go)
- `privsock`: [The helper's socket and peer check](https://github.com/dateo/testudo/blob/main/internal/privsep/socket_linux.go)
- `helpercmd`: [The helper command](https://github.com/dateo/testudo/blob/main/cmd/testudo/helper_cmd.go)
- `unit`: [The main systemd unit](https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo.service)
- `daemons`: [Managed daemons started by the runner](https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go)
- `lbrender`: [Traefik configuration renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)
- `access`: [Forward-auth for https resources](https://github.com/dateo/testudo/blob/main/internal/web/access.go)
- `dnstap`: [The dnstap listener](https://github.com/dateo/testudo/blob/main/internal/dnstap/dnstap.go)
- `fwrender`: [Firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `lanid`: [The identity map in the engine](https://github.com/dateo/testudo/blob/main/internal/engine/lanid.go)
- `bindings`: [Identity bindings and confidence](https://github.com/dateo/testudo/blob/main/internal/lanid/bindings.go)
- `pam`: [Just-in-time access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)
- `gate`: [Gate sets and re-checks during access](https://github.com/dateo/testudo/blob/main/internal/engine/gate.go)
- `vici`: [strongSwan connections over vici](https://github.com/dateo/testudo/blob/main/internal/netops/ipsec_vici.go)
- `nacpki`: [NAC certificate authority, CRL and handshake check](https://github.com/dateo/testudo/blob/main/internal/engine/nac_pki.go)
- `pamstore`: [The hash-chained access-event log](https://github.com/dateo/testudo/blob/main/internal/storage/pam.go)
- `flowattr`: [Flow attribution](https://github.com/dateo/testudo/blob/main/internal/flowattr/flowattr.go)
- `traefiksrc`: [The pinned Traefik release](https://github.com/dateo/testudo/blob/main/packaging/traefik/SOURCES)
- `adr0002`: [ADR 0002: hashicorp/raft](0002-raft-library.md)
- `adr0004`: [ADR 0004: HA pairs as Raft members](0004-ha-pairs-as-raft-members.md)
- `adr0007`: [ADR 0007: credentials](0007-credentials.md)
- `adr0017`: [ADR 0017: commit-confirm by impact](0017-commit-confirm-by-impact.md)
- `adr0023`: [ADR: firewall rules for users and groups](0023-identity-rules.md)
- `adr0042`: [ADR: the iOS app](0042-ios-app.md)
- `adr0043`: [ADR: access workflows and device posture](0043-access-workflows-and-device-posture.md)
- `adr0047`: [ADR: appliance updates](0047-appliance-updates.md)
- `adr0048`: [ADR: NAT traversal](0048-nat-traversal.md)
- `spire-server`: [SPIRE Server configuration reference (v1.16.1)](https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_server.md)
- `spire-agent`: [SPIRE Agent configuration reference (v1.16.1)](https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_agent.md)
- `spire-changelog`: [SPIRE changelog](https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md)
- `spire-scaling`: [Scaling SPIRE](https://github.com/spiffe/spire/blob/v1.16.1/doc/scaling_spire.md)
- `spire-sql`: [SPIRE SQL datastore plugin](https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_datastore_sql.md)
- `spire-devid`: [SPIRE tpm_devid node attestor](https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_tpm_devid.md)
- `spire-systemd`: [SPIRE systemd workload attestor](https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_agent_workloadattestor_systemd.md)
- `spire-unix`: [SPIRE unix workload attestor](https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_agent_workloadattestor_unix.md)
- `spire-release`: [SPIRE v1.16.1 release](https://github.com/spiffe/spire/releases/tag/v1.16.1)
- `gospiffe`: [go-spiffe v2.11.0](https://github.com/spiffe/go-spiffe/releases/tag/v2.11.0)
- `spiffe-id`: [The SPIFFE ID standard](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE-ID.md)
- `x509svid`: [The X509-SVID standard](https://github.com/spiffe/spiffe/blob/main/standards/X509-SVID.md)
- `traefik-spiffe`: [Traefik: SPIFFE](https://doc.traefik.io/traefik/reference/install-configuration/tls/spiffe/)
- `strongswan-id`: [strongSwan identity parsing](https://docs.strongswan.org/docs/latest/config/identityParsing.html)
- `fr-dict`: [FreeRADIUS internal dictionary (TLS-Client-Cert-Subject-Alt-Name-Uri)](https://github.com/FreeRADIUS/freeradius-server/blob/v3.2.x/share/dictionary.freeradius.internal)
- `step-ssh`: [spiffe-step-ssh](https://github.com/spiffe/spiffe-step-ssh)
- `nist`: [NIST SP 800-207, Zero Trust Architecture](https://csrc.nist.gov/pubs/sp/800/207/final)
