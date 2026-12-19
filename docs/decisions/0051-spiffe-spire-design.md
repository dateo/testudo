---
type: Architecture Decision
title: "ADR: SPIFFE and SPIRE in Testudo; the technical design"
description: "The concrete design for making SPIFFE identities and SPIRE a first-class part of Testudo with zero-trust network access as the driving use case: how SPIRE runs on appliances and clusters, the ID schema, attestation, a registration controller fed by the model, every enforcement point, lifecycle and failure behaviour, federation, packaging and an ordered list of pull requests."
status: draft
tags: [spiffe, spire, ztna, identity, design]
sources:
  - id: adr0049
    resource: "0049-spiffe-spire-ztna-analysis.md"
    title: "ADR 0049: SPIFFE and SPIRE for zero-trust access; analysis"
  - id: adr0050
    resource: "0050-cluster-authorities.md"
    title: "ADR 0050: member keys and one authority per voter"
  - id: adr0052
    resource: "0052-spire-on-the-appliance.md"
    title: "ADR 0052: how SPIRE runs on the appliance"
  - id: adr0053
    resource: "0053-spiffe-registration-from-the-model.md"
    title: "ADR 0053: the model is the source of truth for registrations"
  - id: adr0054
    resource: "0054-spiffe-trust-domain-and-ids.md"
    title: "ADR 0054: trust domain and SPIFFE ID schema"
  - id: adr0043
    resource: "0043-access-workflows-and-device-posture.md"
    title: "ADR 0043: access workflows and device posture"
  - id: adr0017
    resource: "0017-commit-confirm-by-impact.md"
    title: "ADR 0017: commit-confirm by impact"
  - id: adr0047
    resource: "0047-appliance-updates.md"
    title: "ADR 0047: appliance updates"
  - id: trust
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/trust.go"
    title: "Cluster trust: authorities, issuing, peer checks"
  - id: command
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/command.go"
    title: "Replicated cluster state"
  - id: pki
    resource: "https://github.com/dateo/testudo/blob/main/internal/pki/pki.go"
    title: "Certificate authorities"
  - id: confapply
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go"
    title: "Stages, apply and rollback"
  - id: daemons
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go"
    title: "Managed daemons"
  - id: lanid
    resource: "https://github.com/dateo/testudo/blob/main/internal/lanid/bindings.go"
    title: "Identity bindings"
  - id: fwloc
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/locations.go"
    title: "Identity selections for the firewall"
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "Traefik renderer"
  - id: access
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/access.go"
    title: "Forward-auth"
  - id: session
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/session.go"
    title: "Sessions and bearer tokens"
  - id: nacapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/api.go"
    title: "NAC decision API"
  - id: vici
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/ipsec_vici.go"
    title: "strongSwan over vici"
  - id: est
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/nac_est.go"
    title: "EST enrolment"
  - id: frsources
    resource: "https://github.com/dateo/testudo/blob/main/packaging/freeradius/SOURCES"
    title: "The FreeRADIUS release Testudo builds"
  - id: traefiksrc
    resource: "https://github.com/dateo/testudo/blob/main/packaging/traefik/SOURCES"
    title: "The Traefik release Testudo ships"
  - id: spire-server
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_server.md"
    title: "SPIRE Server reference (v1.16.1)"
  - id: spire-agent
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_agent.md"
    title: "SPIRE Agent reference (v1.16.1)"
  - id: spire-changelog
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md"
    title: "SPIRE changelog"
  - id: x509pop
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_x509pop.md"
    title: "SPIRE x509pop node attestor"
  - id: authpolicy
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/pkg/server/authpolicy/policy_data.json"
    title: "SPIRE server API authorization policy"
  - id: entryproto
    resource: "https://github.com/spiffe/spire-api-sdk/blob/v1.16.1/proto/spire/api/server/entry/v1/entry.proto"
    title: "SPIRE Entry API"
  - id: delegated
    resource: "https://github.com/spiffe/spire-api-sdk/blob/v1.16.1/proto/spire/api/agent/delegatedidentity/v1/delegatedidentity.proto"
    title: "SPIRE Delegated Identity API"
  - id: upstreamproto
    resource: "https://github.com/spiffe/spire-plugin-sdk/blob/v1.16.1/proto/spire/plugin/server/upstreamauthority/v1/upstreamauthority.proto"
    title: "SPIRE UpstreamAuthority plugin interface"
  - id: gospiffe
    resource: "https://github.com/spiffe/go-spiffe/tree/v2.11.0"
    title: "go-spiffe v2.11.0"
  - id: x509svid
    resource: "https://github.com/spiffe/spiffe/blob/main/standards/X509-SVID.md"
    title: "The X509-SVID standard"
  - id: traefik-mtls
    resource: "https://doc.traefik.io/traefik/reference/routing-configuration/http/tls/tls-options/"
    title: "Traefik TLS options"
  - id: traefik-spiffe
    resource: "https://doc.traefik.io/traefik/reference/install-configuration/tls/spiffe/"
    title: "Traefik SPIFFE"
  - id: swanid
    resource: "https://github.com/strongswan/strongswan/blob/6.2.0/src/libstrongswan/utils/identification.c"
    title: "strongSwan identities"
  - id: frdict
    resource: "https://github.com/FreeRADIUS/freeradius-server/blob/release_3_2_11/share/dictionary.freeradius.internal"
    title: "FreeRADIUS internal dictionary"
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# ADR: SPIFFE and SPIRE in Testudo; the technical design

Status: **proposed 2026-12-19.** This is the design. The decisions it
rests on are drafted separately:

- [ADR 0052](0052-spire-on-the-appliance.md): how SPIRE runs.[^adr0052]
- [ADR 0053](0053-spiffe-registration-from-the-model.md): the model is
  the source of truth for registrations.[^adr0053]
- [ADR 0054](0054-spiffe-trust-domain-and-ids.md): the trust domain and
  the ID schema.[^adr0054]

[ADR 0049](0049-spiffe-spire-ztna-analysis.md)[^adr0049] is background;
this document narrows it to SPIFFE and SPIRE only. It builds on ADR
0050[^adr0050], which is now on `main`: one authority per voter and a
trust bundle replicated through Raft. Nothing here is built yet.

Code facts are cited from `main` at 2d3cb51d. Upstream facts were
checked against SPIRE v1.16.1, spire-api-sdk and spire-plugin-sdk
v1.16.1, go-spiffe v2.11.0, Traefik v3.8.3 (and 3.3.4), strongSwan 6.2.0
and FreeRADIUS release_3_2_11, on 2026-12-19.

## Contents

1. Architecture
2. Trust domain and SPIFFE IDs
3. Attestation
4. Registration entries from the model
5. Zero-trust enforcement with SPIFFE
6. Lifecycle and failure behaviour
7. Federation
8. Packaging and operations
9. Implementation plan
10. Open decisions
11. Parked

## 1. Architecture

### 1.1 The decision in one picture

```mermaid
flowchart TB
  subgraph Leader["Raft leader (any voter)"]
    Eng1[testudo engine<br/>registration controller<br/>upstream signer]
    Srv[spire-server<br/>sqlite = cache<br/>KeyManager disk]
    UA[testudo-spire-upstream<br/>plugin]
    Srv -- plugin_cmd --> UA
    UA -- unix socket, CSR --> Eng1
    Eng1 -- Server API, local socket --> Srv
  end
  subgraph Node["Every node"]
    Eng2[testudo engine]
    Fwd[spire forwarder<br/>127.0.0.1:18081]
    Agt[spire-agent<br/>x509pop + unix + systemd]
    Prx[Traefik]
    Chr[charon]
    Agt -- Workload API --> Eng2
    Agt -- Workload API --> Prx
    Agt -- Delegated Identity API --> Eng2
    Eng2 -- vici load-cert --> Chr
    Agt -- TLS end to end --> Fwd
  end
  Fwd -- TCP to leader:8081 --> Srv
  Raft[(Raft log: model, authorities,<br/>JWT keys, entries as model)]
  Eng1 --- Raft
  Eng2 --- Raft
  Host[external host<br/>spire-agent x509pop] -- TCP 8081 via a node's forwarder --> Fwd
```

**In words:**
- SPIRE ships as two packaged daemons.
- `spire-server` runs **only on the Raft leader**. Its SQLite datastore
  is a cache that can be rebuilt.
- Its signing CA is an intermediate. A small UpstreamAuthority plugin
  asks the Testudo engine to sign it with **the leader voter's identity
  authority**, which is replicated as part of the cluster's trust
  bundle.
- `spire-agent` runs on **every node**. It attests with an X.509
  credential that Testudo issued to the node at join (x509pop in
  `spiffe` mode).
- Each node's engine forwards agent traffic to whichever node leads, so
  agents never need reconfiguring after a failover.
- The engine on the leader reconciles registration entries from the
  model into the SPIRE Server API.
- On every node the engine takes its own SVID, and SVIDs for the daemons
  it drives, from the local agent.
- Cluster transport (Raft and the member API) does **not** depend on
  SPIRE. It keeps the certificates of ADR 0050, which gain the member's
  SPIFFE ID.

### 1.2 How SPIRE runs: bundled systemd services

**Recommended: bundled, separately packaged daemons** (ADR 0052). They
are built from the upstream static musl release, pinned by version and
SHA-256 like `testudo-traefik`[^traefiksrc], and started through the
runner's daemon table (`internal/netops/daemons.go:118`).[^daemons]

| Option | Verdict | Reason |
| --- | --- | --- |
| Bundled daemons | **chosen** | upstream attestation, rotation, federation and Workload API as auditors know them; the Traefik and guacd packaging pattern already exists |
| Embedded in the Testudo binary | rejected | SPIRE has no supported library API; its `go.mod` asks Go 1.27.5 and would pull its dependency tree, its cgo SQLite and its release cadence into Testudo |
| External SPIRE only | rejected as the default, kept as an option | most appliance customers run no SPIRE; Testudo's own components would have no identities. Kept for customers who do run it, through federation (§7) and an `external` mode (§1.6) |

### 1.3 Server placement, HA and datastore

SPIRE's own HA is several servers sharing one PostgreSQL or MySQL
database.[^spire-server] The appliance ships no such database, and Raft
is the one replicated store.

**Recommended:**
- **One `spire-server` per cluster, on the Raft leader.**
  - Its `sql` datastore is SQLite in `/var/lib/testudo-spire/server`.
  - It is a **cache**. What must survive (entries, federation
    relationships, trust anchors, JWT keys) is in Raft.
  - Agent records are rebuilt by reattestation.
- On leadership change:
  - The old leader's engine stops its server.
  - The new leader's engine renders the server config, starts the
    server and reconciles entries.
  - Every engine's forwarder (§1.5) dials the new leader.
  - Agents find themselves unknown to the new server and **reattest
    without a restart**. x509pop can reattest; evicted reattestable
    agents do so since v1.10.0.[^spire-changelog]
- **A single node** is its own leader; nothing changes.
- **An HA pair**: the partner is a Raft non-voter (ADR 0004). It becomes
  leader only when promoted; until then it runs an agent only.

Rejected alternatives:

| Alternative | Why not |
| --- | --- |
| A server on every voter with a shared database | needs PostgreSQL or MySQL on the appliance, a second replicated store beside Raft |
| A server on every voter, each with its own SQLite, in one trust domain | servers of one trust domain must share entries and JWT keys; merging them by hand works around SPIRE's model |
| Nested SPIRE (one server per site under a root server) | a second topology beside Raft's; revisit only for very large multi-site clusters |

### 1.4 Key manager and CA design

**Key manager: `disk`**, `keys_path` in the server's state directory,
mode 0700, owned by the dedicated `testudo-spire` user.
- `memory` would lose the server's keys on every restart and mint a new
  CA each time.
- No TPM key manager exists upstream; the server-side key managers are
  `disk`, `memory`, the cloud KMSs, Vault Transit and KMIP.
- **KMS** (`aws_kms`, `gcp_kms`, `azure_key_vault`) is offered only for
  the cloud images, where the node can reach it.

**CA: chain to Testudo, not self-signed.** The SPIRE server's X.509 CA
is an intermediate minted through the UpstreamAuthority interface.[^upstreamproto]

1. **A second authority per voter: the *identity authority*.**
   - ADR 0050's member authorities are created with `MaxPathLenZero`
     (`internal/pki/pki.go:111-113`), so they cannot sign an
     intermediate.[^pki] They also sign only cluster members, which
     should stay their only job.
   - Each voter therefore gets an identity authority:
     - ECDSA P-256, `IsCA`, **path length 1**, KeyUsage `CertSign|CRLSign`;
     - **a URI name constraint** permitting only the trust domain
       (`PermittedURIDomains: [<td>]`);
     - a key in the voter's own secret store, never replicated.
   - The X509-SVID standard allows URI name constraints but warns about
     library support.[^x509svid] The PoC (PR 5) checks that Go,
     OpenSSL (FreeRADIUS, strongSwan) and Traefik accept the chain. If
     one of them does not, the constraint is dropped and recorded.
   - Identity authorities are kept in `State.Authorities` next to
     member authorities, with a new field `Use` (`member` or
     `identity`), and follow ADR 0050's states (`active`, `legacy`,
     `retiring`).
2. **A Testudo UpstreamAuthority plugin** (`testudo-spire-upstream`, a
   small separate binary).
   - `MintX509CAAndSubscribe` forwards SPIRE's CSR over a Unix socket to
     the leader's engine.
   - The engine signs with **its own** identity authority, caps the TTL
     at `ca_ttl`, and writes an access event.
   - It streams back `upstream_x509_roots` = every identity and member
     authority in the bundle.
   - `PublishJWTKeyAndSubscribe` records the server's JWT public key
     **in Raft** and returns all known JWT keys. A JWT-SVID signed
     before a failover still validates after it.
   - The CA key of the identity authority never leaves the engine.
   - The PoC uses the upstream `disk` UpstreamAuthority instead, which
     re-reads its files on every CSR.
3. **The trust domain's X.509 bundle** = all active, legacy and
   retiring identity and member authorities. Testudo serves it to
   agents, federation partners and its own verifiers. Member
   certificates (§2) are therefore valid SVIDs of the trust domain.

**Consequences:**
- A leader failover changes which identity authority signs, but every
  voter's authority is already trusted, so **no SVID becomes invalid**.
- Removing a voter retires its identity authority, as ADR 0050 does for
  member authorities.
- Revoking an identity authority (key compromise) invalidates every
  SPIRE CA it signed. The server mints a new CA from the leader's
  authority within one rotation, and agents re-issue.
- SPIRE cannot *taint* its local X.509 authorities while an
  UpstreamAuthority is configured; it offers
  `TaintX509UpstreamAuthority` and `RevokeX509UpstreamAuthority`
  instead.[^spire-server] Forced rotation goes through Testudo: retire
  the upstream identity authority (ADR 0050's states), and the
  controller calls those RPCs so agents re-issue at once.

### 1.5 Reaching the server: a forwarder in every engine

- An agent names one `server_address`.
- Every engine listens on `127.0.0.1:18081` and forwards each TCP
  connection to the current leader's `spire-server` on the member
  network (`<raft advertise host>:8081`).
- TLS stays end to end between agent and server; the forwarder sees
  ciphertext only.
- For external hosts the forwarder also listens on the node's address
  in the zones of the enrolled hosts. The firewall renders an accept
  for port 8081 from `workload_host` addresses only.
- The server's port 8081 accepts connections only from members (a
  rendered rule like the cluster ports).

### 1.6 Source of truth

The model, replicated by Raft, is the source of truth (ADR 0053).

| Data | Lives in | Written by |
| --- | --- | --- |
| Trust domain, settings, workload identities, hosts, federation relationships, service accounts | model kinds (§4.4) | operators, through commit-confirm |
| Internal component entries | derived from `cluster_node` and the settings | the controller, never stored |
| Identity and member authorities, JWT keys | `State` (Raft), like ADR 0050 | engines, through the leader |
| Registration entries in SPIRE | SPIRE datastore, **derived** | the controller on the leader |
| Attested agents, bans | SPIRE datastore (runtime); bans mirrored to `workload_host.banned` | SPIRE; the controller re-applies bans after a failover |
| Issued SVIDs | nowhere persistent; agents' memory | SPIRE |

An **`external` mode** (`spiffe_settings.mode: external`) lets a customer
SPIRE own the trust domain:
- Testudo runs no server.
- Its agents attest to the customer's server, with entries the customer
  creates.
- Testudo federates for policy.

## 2. Trust domain and SPIFFE IDs

The decisions are in ADR 0054; this is the specification.

### 2.1 Trust domain

- **One trust domain per Testudo cluster.** It is set at `cluster init`
  and cannot be edited.
- It is named after a DNS name the organisation controls, for example
  `fw.example.com`. The syntax is lowercase `[a-z0-9.-_]`.
- If unset, `<cluster-uuid>.testudo.invalid` is used; the console shows
  a warning, because federation partners need a meaningful name.
- **Sites share the trust domain.** Sites are scopes of the model, not
  trust boundaries.
- **Separate clusters are separate trust domains and federate** (§7).
- Renaming a trust domain = a new trust domain plus a migration
  (re-issue everything); it is not an edit.

### 2.2 ID schema

IDs carry only immutable identifiers (UUIDs from the model) and fixed
words. Names, sites and roles are looked up in the model.

| Subject | SPIFFE ID | Issued by | Example |
| --- | --- | --- | --- |
| Appliance node (member) | `spiffe://<td>/testudo/node/<node-uuid>` | ADR 0050 member authority (URI SAN added to the member certificate) | `spiffe://fw.example.com/testudo/node/5e0c…` |
| Node attestation credential | `spiffe://<td>/spire-exchange/node/<node-uuid>` | identity authority, at join | `…/spire-exchange/node/5e0c…` |
| SPIRE agent on a node | `spiffe://<td>/spire/agent/x509pop/node/<node-uuid>` | SPIRE (x509pop `spiffe` mode, path trimmed) | `…/spire/agent/x509pop/node/5e0c…` |
| Testudo core (engine) | `spiffe://<td>/testudo/node/<node-uuid>/core` | SPIRE | `…/testudo/node/5e0c…/core` |
| Privileged helper | **none** (§3.3) | | |
| Collectors | **none** (in-process goroutines) | | |
| Traefik | `spiffe://<td>/testudo/node/<node-uuid>/proxy` | SPIRE | |
| strongSwan (charon) | `spiffe://<td>/testudo/node/<node-uuid>/ipsec` | SPIRE (delegated) | |
| FreeRADIUS | `spiffe://<td>/testudo/node/<node-uuid>/radius` | SPIRE (delegated); used for RadSec when that comes, registered disabled until then | |
| guacd | `spiffe://<td>/testudo/node/<node-uuid>/guacd` | SPIRE (delegated) | |
| FRR, Suricata, Kea, Unbound, hostapd, keepalived | **none**: no TLS peer to authenticate | | |
| WireGuard | **none**: a kernel interface, configured by the helper | | |
| SPIRE server | SPIRE's own `spiffe://<td>/spire/server` | SPIRE | |
| External host's attestation credential | `spiffe://<td>/spire-exchange/host/<host-uuid>` | identity authority, through EST (§3.2) | |
| External host's agent | `spiffe://<td>/spire/agent/x509pop/host/<host-uuid>` | SPIRE | |
| External workload | `spiffe://<td>/workload/<name-path>` | SPIRE | `…/workload/payments/api`, `…/workload/ci/deployer` |
| Paired phone (Phase 3, optional) | `spiffe://<td>/device/<mobile_device-uuid>` | identity authority from a Secure Enclave CSR | |
| People | **none**. People keep their sign-in, MFA and sessions; a SPIFFE ID never names a person. | | |

**Rules:**
- `/testudo/…`, `/spire/…` and `/spire-exchange/…` are reserved for
  Testudo and SPIRE.
- Operator-defined workloads live under `/workload/`. The rest of the
  path is chosen by the operator from `[a-zA-Z0-9.-_]` segments, case
  as written, at most eight segments.
- A **matcher** in policy is an exact ID or a prefix ending in `/*`,
  always inside one named trust domain.

## 3. Attestation

### 3.1 Node attestation per deployment type

| Deployment | Attestor | Credential | Notes |
| --- | --- | --- | --- |
| Appliance node, any hardware (default) | **x509pop, `mode = "spiffe"`, `svid_prefix = "/spire-exchange"`**[^x509pop] | the node's `/spire-exchange/node/<uuid>` certificate, issued at join with the member certificate | reattestable; no extra enrolment step |
| Appliance with TPM 2.0 and an LDevID provisioned by dateo | `tpm_devid` in addition, **later** | DevID certificate + TPM | stronger proof of *this box*; needs a manufacturing step and the TPM vendors' endorsement CAs; not in the first release (O4) |
| VM / lab node | x509pop as above | same | lab: `join_token` is allowed but marked "not reattestable" |
| Cloud image (AWS, GCP, Azure) | `aws_iid` / `gcp_iit` / `azure_imds` in addition | instance identity document | only in cloud images; selectors tie entries to account and project |
| External Linux host | x509pop as above | `/spire-exchange/host/<uuid>` certificate from Testudo's EST endpoint | §3.2 |

SPIRE 1.16.0 requires agent IDs under `/spire/agent`.[^spire-changelog]
x509pop in `spiffe` mode yields
`/spire/agent/x509pop/<path after the prefix>`, which conforms.

**Join (appliance node).** Today's flow, with a credential added:

1. An operator makes a join token (*Cluster → Token for a voter*) as
   today.
2. The new node joins (ADR 0050). Its join request now also carries a
   CSR for its exchange credential.
3. The leader signs the member certificate (with the URI SAN
   `…/testudo/node/<uuid>`) and the exchange credential (identity
   authority, 72 h, renewed with the member certificate at ½).
4. The engine writes both to `/var/lib/testudo-spire/agent/node.{crt,key}`
   (0600, root), renders `agent.conf` with
   `trust_bundle_path = <identity+member authorities>` and starts the
   agent.
5. The agent attests through the local forwarder. The controller has
   already created the node's internal entries (§4).
6. The console's member list shows **Agent: attested (x509pop)** and the
   node's SPIFFE ID. The TUI's first-run screen shows the trust domain
   and the bundle fingerprint, to compare out of band.

**Node replacement and recovery:**
- **Dead node, new hardware.**
  - Remove the member: authorities retire; the controller **bans** its
    agent ID and deletes its entries.
  - Join the new node fresh. It gets a new UUID, so new IDs; policies
    reference nodes by role or site, not by ID.
- **Reinstalled node, same identity.** Not supported. A node is its key
  (ADR 0050); re-join as a new member.
- **Lost quorum.** `cluster recover --unsafe` makes the node leader; its
  engine starts `spire-server` with an empty cache; agents reattest.
- **Agent data lost** (disk wiped, node intact). The agent reattests with
  its exchange credential; nothing else to do.

### 3.2 External hosts

A `workload_host` object (§4.4) is created in the console under
*Identity → Workload hosts → Enrol*. The flow:

1. The console shows a one-time code (15 min to 7 days) and the install
   commands. The commands install the upstream `spire-agent`, write
   `agent.conf` and fetch the bundle from
   `https://<node>/.well-known/spiffe/bundle` (pinned by the fingerprint
   shown).
2. The host generates a key and sends a CSR to
   `POST /.well-known/est/simpleenroll` with the code. Today's EST
   endpoint (`internal/engine/nac_est.go`) is bound to NAC endpoints and
   the NAC CA.[^est] It gains a **profile**: a code made for a
   `workload_host` signs with the leader's identity authority. The
   certificate gets the single URI SAN `…/spire-exchange/host/<uuid>`,
   KeyUsage `digitalSignature`, 30 days, renewable through EST
   `simplereenroll` with the current certificate.
3. The agent attests (x509pop `spiffe` mode). The server's agent ID
   `…/spire/agent/x509pop/host/<uuid>` is written back to the host
   object, which shows **attested**.
4. Removing the host bans its agent and deletes its entries; its
   credential is not renewed.

### 3.3 Workload attestation for Testudo's components

The agent runs as root with the `unix` attestor
(`discover_workload_path = true`) and the `systemd` attestor. The
selectors below are concrete; `<td>` and `<n>` (node UUID) are filled in
by the controller. Every entry has `parent_id` =
`spiffe://<td>/spire/agent/x509pop/node/<n>`, so it is served only on
that node.

| Component | Process facts | Selectors | SPIFFE ID | X.509 TTL | Gets it through |
| --- | --- | --- | --- | --- | --- |
| core (engine) | `/usr/bin/testudo`, uid 0, unit `testudo.service` | `systemd:id:testudo.service`, `unix:uid:0`, `unix:path:/usr/bin/testudo` | `…/testudo/node/<n>/core` | 12 h | Workload API (go-spiffe `X509Source`, `JWTSource`) |
| Traefik | `/usr/bin/traefik`, uid 0, child of the runner, so cgroup `testudo.service` | `systemd:id:testudo.service`, `unix:uid:0`, `unix:path:/usr/bin/traefik` | `…/testudo/node/<n>/proxy` | 12 h | Workload API (Traefik's static `spiffe.workloadAPIAddr`) |
| charon | unit `testudo-ipsec.service` | `systemd:id:testudo-ipsec.service`, `unix:uid:0` | `…/testudo/node/<n>/ipsec` | 12 h | **Delegated Identity API** by the core, by charon's PID; loaded over vici |
| FreeRADIUS | unit `testudo-radius.service`, user `testudo-radius` | `systemd:id:testudo-radius.service`, `unix:user:testudo-radius` | `…/testudo/node/<n>/radius` | 12 h | Delegated, written as files (RadSec, later) |
| guacd | unit `testudo-guacd.service`, user `testudo-guacd` | `systemd:id:testudo-guacd.service`, `unix:user:testudo-guacd` | `…/testudo/node/<n>/guacd` | 12 h | Delegated, written as files |
| privileged helper | same binary, uid and unit as the core | **indistinguishable from the core** | none | | see §5.3 |

**Why no hash selector.** `unix:sha256` would change with every appliance
update (ADR 0047) and race the A/B switch. Path plus unit plus uid is the
attestation, and the binary's integrity is the image's job: signed
images, and dm-verity in the hardened image work.

**Why Traefik needs the path selector.** It runs in the core's cgroup,
so the unit alone would give it the core's identity. A `unix:path`
selector on both entries keeps them apart. The **core's** entry must
carry `unix:path:/usr/bin/testudo` too, or Traefik would also match it.

The core is the agent's only **authorized delegate**:
`authorized_delegates = ["spiffe://<td>/testudo/node/<n>/core"]` on the
admin socket. It asks by PID (supported since v1.10.2[^spire-changelog]),
taking the PID from systemd's `MainPID` of the daemon's unit and
re-checking it through a pidfd, as SPIRE's docs advise against PID
reuse.[^delegated]

Concrete entries for node `5e0c…` in trust domain `fw.example.com`, in
the Entry API's shape:[^entryproto]

```json
[
  {
    "id": "testudo-c0re-5e0c9f1a2b3c4d5e",
    "spiffe_id": {"trust_domain": "fw.example.com", "path": "/testudo/node/5e0c…/core"},
    "parent_id": {"trust_domain": "fw.example.com", "path": "/spire/agent/x509pop/node/5e0c…"},
    "selectors": [
      {"type": "systemd", "value": "id:testudo.service"},
      {"type": "unix", "value": "uid:0"},
      {"type": "unix", "value": "path:/usr/bin/testudo"}
    ],
    "x509_svid_ttl": 43200,
    "jwt_svid_ttl": 300,
    "hint": "core",
    "admin": false
  },
  {
    "id": "testudo-pr0x-5e0c9f1a2b3c4d5e",
    "spiffe_id": {"trust_domain": "fw.example.com", "path": "/testudo/node/5e0c…/proxy"},
    "parent_id": {"trust_domain": "fw.example.com", "path": "/spire/agent/x509pop/node/5e0c…"},
    "selectors": [
      {"type": "systemd", "value": "id:testudo.service"},
      {"type": "unix", "value": "uid:0"},
      {"type": "unix", "value": "path:/usr/bin/traefik"}
    ],
    "x509_svid_ttl": 43200,
    "hint": "proxy"
  },
  {
    "id": "testudo-ipsc-5e0c9f1a2b3c4d5e",
    "spiffe_id": {"trust_domain": "fw.example.com", "path": "/testudo/node/5e0c…/ipsec"},
    "parent_id": {"trust_domain": "fw.example.com", "path": "/spire/agent/x509pop/node/5e0c…"},
    "selectors": [
      {"type": "systemd", "value": "id:testudo-ipsec.service"},
      {"type": "unix", "value": "uid:0"}
    ],
    "x509_svid_ttl": 43200,
    "dns_names": ["n1.site-a.fw.example.com"],
    "hint": "ipsec"
  }
]
```

The `dns_names` on the IPsec entry exist for strongSwan peers that are
not Testudo (§5.5).

## 4. Registration entries from the model

### 4.1 What the controller does

`internal/spirectl` runs **only on the Raft leader**, next to
`spire-server`, and talks to it over the server's local Unix socket.
SPIRE treats every caller on that socket as an admin
(`allow_local`),[^authpolicy] so the socket directory is 0750 and owned
by `testudo-spire`, and only root (the engine) and the server reach it.

On every model change applied on the leader, on every leadership gain,
on a server (re)start, and every 60 s, the controller:

1. **Computes the desired set** from the model (`Desired`):
   - internal entries for every `cluster_node`;
   - every `workload_identity` with a `registration`;
   - every `trust_domain` (federation relationships);
   - the bans of every `workload_host` and removed member.
2. **Lists the actual set** from SPIRE:
   - `ListEntries` paged, following `next_page_token` even without a
     page size;
   - `ListFederationRelationships`;
   - `ListAgents` filtered `by_banned`.
3. **Reconciles by entry ID.**
   - Entry IDs are set by Testudo. Custom IDs have been supported since
     SPIRE v1.8.0.[^spire-changelog]
   - The form is `testudo-<4 letters of kind>-<16 hex of SHA-256(model
     uuid, node uuid)>`, the same on every leader.
   - Missing entries → `BatchCreateEntry`.
   - Changed entries → `BatchUpdateEntry` with an `input_mask` of only
     the changed fields.
   - **Present but not desired → `BatchDeleteEntry`.** That covers
     entries made by hand on the server: the server is Testudo's, and
     drift is reported (log `workload-identity`, WARN *"an entry not in
     the model was removed"*).
   - The same applies to federation relationships and bans.
4. **Writes status** back as runtime state, not model:
   - per `workload_identity`: entry present, last issued, agents
     serving it;
   - per `workload_host`: agent ID, attestation type, last seen,
     `can_reattest`.

   Shown in the console and over `GET /api/v1/spiffe/status`.

Batch calls are chunked at 100 entries. A per-entry failure (for
example `ALREADY_EXISTS` with another ID for the same SPIFFE ID, parent
and selectors) is logged and retried on the next round; the rest of
the batch still applies.

**Commit-confirm.**
- Entries are rendered from the model, so a rolled-back commit
  reconciles back to the old set at once (ADR 0017's re-apply of the
  previous artifacts).[^adr0017]
- An SVID issued for an entry that the rollback removed stays valid
  until its TTL (§6.4). Enforcement points check the live model, not
  only the SVID (§5).

### 4.2 Where it sits

The controller is not a `confapply.Stage`.[^confapply]
- A stage renders the same artifact on every node and runs `Apply`
  everywhere.
- Entries exist once per cluster, in a server that only the leader
  runs.

The split:

| Package | Job |
| --- | --- |
| `internal/spiffeids` | the ID schema of §2.2 as pure functions; no I/O |
| `internal/spirerender` | `server.conf`, `agent.conf`, plugin data, bundle files: pure renderers with golden tests |
| `internal/spirestage` | a `confapply.Stage` on every node: writes the agent config and bundle, starts the agent; on the leader also the server config and server |
| `internal/spirectl` | the leader's reconciler: desired set, SPIRE Server API client, drift handling |
| `internal/spireup` | the UpstreamAuthority plugin binary's logic and the engine's signing endpoint |
| `internal/spiffeauth` | go-spiffe sources, authorizers, matchers from model objects; used by web, lbstage, NAC, IPsec |

### 4.3 Main types and interfaces (signatures only)

```go
// Package spiffeids builds and checks the IDs of ADR 0054.
package spiffeids

type Component string

const (
	Core   Component = "core"
	Proxy  Component = "proxy"
	IPsec  Component = "ipsec"
	RADIUS Component = "radius"
	Guacd  Component = "guacd"
)

func Node(td spiffeid.TrustDomain, nodeID string) (spiffeid.ID, error)
func NodeComponent(td spiffeid.TrustDomain, nodeID string, c Component) (spiffeid.ID, error)
func Exchange(td spiffeid.TrustDomain, kind ExchangeKind, id string) (spiffeid.ID, error)
func NodeAgent(td spiffeid.TrustDomain, nodeID string) (spiffeid.ID, error)
func HostAgent(td spiffeid.TrustDomain, hostID string) (spiffeid.ID, error)
func Workload(td spiffeid.TrustDomain, path string) (spiffeid.ID, error) // under /workload/
func Reserved(id spiffeid.ID) bool                                        // /testudo, /spire, /spire-exchange
```

```go
// Package spirectl reconciles the model into a SPIRE server.
package spirectl

// Entry is the controller's own view of a registration entry; the API
// client maps it to and from the SDK's types.Entry.
type Entry struct {
	ID            string
	SPIFFEID      spiffeid.ID
	ParentID      spiffeid.ID
	Selectors     []Selector
	X509TTL       time.Duration
	JWTTTL        time.Duration
	DNSNames      []string
	FederatesWith []spiffeid.TrustDomain
	Hint          string
	Downstream    bool
	ExpiresAt     time.Time // zero: never
	Source        model.Ref[model.WorkloadIdentity] // empty for internal entries
}

type Selector struct{ Type, Value string }

type Relationship struct {
	TrustDomain      spiffeid.TrustDomain
	BundleEndpoint   string
	Profile          string // "https_web" | "https_spiffe"
	EndpointSPIFFEID spiffeid.ID
	BootstrapBundle  *spiffebundle.Bundle
}

// Desired is everything the model says the server must hold.
type Desired struct {
	Entries       map[string]Entry // by entry ID
	Relationships map[spiffeid.TrustDomain]Relationship
	Banned        map[spiffeid.ID]bool
}

// Plan is what one reconcile round changes.
type Plan struct {
	Create, Update []Entry
	UpdateMasks    map[string][]string
	Delete         []string
	Relationships  RelationshipPlan
	Ban            []spiffeid.ID
}

// Server is the slice of the SPIRE Server API the controller uses.
type Server interface {
	ListEntries(ctx context.Context) ([]Entry, error)
	CreateEntries(ctx context.Context, es []Entry) ([]Result, error)
	UpdateEntries(ctx context.Context, es []Entry, masks map[string][]string) ([]Result, error)
	DeleteEntries(ctx context.Context, ids []string) ([]Result, error)
	ListAgents(ctx context.Context, f AgentFilter) ([]Agent, error)
	BanAgent(ctx context.Context, id spiffeid.ID) error
	DeleteAgent(ctx context.Context, id spiffeid.ID) error
	ListRelationships(ctx context.Context) ([]Relationship, error)
	SetRelationships(ctx context.Context, p RelationshipPlan) error
	Bundle(ctx context.Context) (*spiffebundle.Bundle, error)
}

type Result struct {
	ID  string
	Err error
}

// Build derives the desired set; pure, golden-tested.
func Build(st *confstore.State, td spiffeid.TrustDomain) (Desired, error)

// Diff compares desired with actual; pure, table-tested.
func Diff(want Desired, have Actual) Plan

// Controller runs the loop on the leader.
type Controller struct {
	Server  Server
	State   func() *confstore.State
	Leads   func() bool
	Report  func(Status)               // runtime status for the console
	Log     func(logstore.Record)
	Event   func(action, detail string) // access_events
	Every   time.Duration               // 60 s
}

func (c *Controller) Run(ctx context.Context, wake <-chan struct{}) error
func (c *Controller) Reconcile(ctx context.Context) (Plan, error)

// Dial connects to the server's local socket (gRPC over unix).
func Dial(ctx context.Context, socket string) (Server, io.Closer, error)
```

```go
// Package spireup is the engine's side of the UpstreamAuthority plugin.
package spireup

type Signer interface {
	// SignCA signs a SPIRE server CA CSR with this voter's identity
	// authority, capped at maxTTL; it returns the chain and the roots.
	SignCA(ctx context.Context, csr []byte, preferredTTL time.Duration) (chain, roots [][]byte, err error)
	// PublishJWTKey records the server's JWT public key in the replicated
	// state and returns every JWT key the trust domain holds.
	PublishJWTKey(ctx context.Context, k JWTKey) ([]JWTKey, error)
	// Roots streams the trust bundle's X.509 roots and JWT keys whenever
	// they change.
	Roots(ctx context.Context) (<-chan Bundle, error)
}

type JWTKey struct {
	KeyID     string
	PublicKey []byte // PKIX DER
	ExpiresAt time.Time
}

// Serve answers the plugin on a Unix socket; only the uid of
// testudo-spire may connect (SO_PEERCRED, fail closed).
func Serve(ctx context.Context, l *net.UnixListener, s Signer, uid uint32) error
```

```go
// Package spiffeauth turns model objects into go-spiffe authorizers and
// keeps the sources every enforcement point uses.
package spiffeauth

type Sources struct {
	X509 *workloadapi.X509Source    // this component's SVID and the bundles
	JWT  *workloadapi.JWTSource
	Bundles *workloadapi.BundleSource // local + federated, X.509 and JWT
}

func Open(ctx context.Context, socket string) (*Sources, error)

// Matcher compiles workload_identity references (exact or prefix, per
// trust domain) into a spiffeid.Matcher.
func Matcher(st *confstore.State, refs []model.Ref[model.WorkloadIdentity]) (spiffeid.Matcher, error)

// Authorize returns a tlsconfig.Authorizer that accepts a peer only when
// the live model still allows it (looked up on every handshake).
func Authorize(live func() *confstore.State, allow func(*confstore.State, spiffeid.ID) bool) tlsconfig.Authorizer

// Principal maps a verified SPIFFE ID to an identity.Principal through
// the service_account that names it; ErrNoAccount when none does.
func Principal(st *confstore.State, id spiffeid.ID) (identity.Principal, error)
```

### 4.4 Model additions

New kinds, all in the `iam` permission area (`iam.spiffe_settings`,
`iam.workload_identity`, …), registered with `register(...)` and a
`KindDesc` like every kind:

| Kind | Scope | Owner | Purpose |
| --- | --- | --- | --- |
| `spiffe_settings` | global, singleton | operator; `trust_domain` server-owned after init | on/off, mode (`bundled`, `external`), TTLs, bundle endpoint, JWT issuer, API listener |
| `trust_domain` | global | local one server-owned; federated ones operator | federation relationships and policy behaviour when stale |
| `workload_identity` | global, site or node | operator | an ID or prefix used in policy; optionally a registration (issued by the local SPIRE) |
| `workload_host` | site | operator creates; enrolment fields server-owned | an external host with a SPIRE agent |
| `service_account` | global | operator | a machine principal for the API: workload identities + roles |

`workload_identity` with a registration:

```yaml
kind: workload_identity
name: payments-api
trust_domain: { id: 7c1e… }          # the local trust domain
match: exact                         # exact | prefix
path: /workload/payments/api         # under /workload/ for local issue
groups: [ { id: 4f2a… } ]            # model groups, for policy that names groups
registration:
  host: { id: 91b3… }                # workload_host; or node: {id}, or site: {id} (any host of the site)
  selectors:
    - systemd:id:payments-api.service
    - unix:user:payments
  dns_names: [payments.internal.example.com]
  x509_svid_ttl: 1h
  jwt_svid_ttl: 5m
  federates_with: [ { id: 2d9a… } ]  # federated trust_domain objects
```

A matcher for IDs of a federated trust domain (no registration):

```yaml
kind: workload_identity
name: partner-ci
trust_domain: { id: 2d9a… }          # partner.example (federated)
match: prefix
path: /ns/ci/*
```

```yaml
kind: trust_domain
name: partner.example
federation:
  bundle_endpoint_url: https://spire.partner.example:8443
  profile: https_spiffe              # https_spiffe | https_web
  endpoint_spiffe_id: spiffe://partner.example/spire/server
  bootstrap_bundle: |                # pasted once; pinned like a join token pins the CA
    {"keys":[…],"spiffe_refresh_hint":300}
  on_stale: deny                     # deny | keep
  max_bundle_age: 24h
```

```yaml
kind: workload_host
name: build-runner-03
site: { id: a1c4… }
attestation: x509pop                 # x509pop | join_token (lab) | tpm_devid | aws_iid | gcp_iit | azure_imds
# server-owned, written by enrolment and the controller:
agent_id: spiffe://fw.example.com/spire/agent/x509pop/host/91b3…
banned: false
```

```yaml
kind: service_account
name: deploy-pipeline
workloads: [ { id: 5b77… } ]         # workload_identity refs (local or federated)
roles: [ { id: … } ]                 # permissions, never wider than the creator's
expires_at: 2027-06-30T00:00:00Z
```

```yaml
kind: spiffe_settings
enabled: true
mode: bundled                        # bundled | external
trust_domain: fw.example.com         # set once at init, read-only after
x509_svid_ttl: 1h                    # default for workload identities
jwt_svid_ttl: 5m
component_svid_ttl: 12h              # Testudo's own components
ca_ttl: 168h                         # 7 days: SPIRE guarantees an SVID at most a sixth of it
agent_ttl: 24h
api_listener: { port: 8444, zones: [ { id: … } ] }
bundle_endpoint: { enabled: true, profile: https_spiffe }
jwt_issuer: https://fw.example.com
external:                            # mode external only
  server_address: spire.corp.example:8081
  trust_bundle_url: https://spire.corp.example/bundle
```

Fields added to existing kinds:

| Kind | Field | Meaning |
| --- | --- | --- |
| `filter_rule` | `from_identities` accepts `workload_identity` | L3/L4 match through identity sets (§5.7) |
| `access_policy` step `who` | `workloads []Ref[WorkloadIdentity]` | a workload may request a JIT grant (§5.8) |
| `lb_router` | `client_auth: none\|spiffe`, `require_workloads []Ref[WorkloadIdentity]` | ingress mTLS and per-route allow-list (§5.4) |
| `lb_backend_pool` | `backend_workloads []Ref[WorkloadIdentity]` | Traefik → backend SPIFFE mTLS |
| `wg_peer` | `workload Ref[WorkloadIdentity]` | a peer enrolled by an SVID (§5.5) |
| `ipsec_connection` | `auth: psk\|spiffe`, `remote_workload Ref[WorkloadIdentity]` | SVID authentication |
| `nac_policy.when` | `workloads []Ref[WorkloadIdentity]` | EAP-TLS with an SVID (§5.6) |

Every new reference gets a role in `model.RefRoles` (`matches_from`,
`authorizes`, `issues_to`).

**Access kinds.** `spiffe_settings`, `trust_domain`, `workload_identity`
and `service_account` join ADR 0017's access kinds: always confirmed.

## 5. Zero-trust enforcement with SPIFFE

Every enforcement point follows one rule. **The SVID proves who the peer
is; the live model decides what it may do, at the time of the request.**
An SVID is never a capability by itself. It cannot be revoked before it
expires, so a decision that rests only on "it has a valid SVID" would
outlive the policy that allowed it.

### 5.1 Testudo core and API

| | Design |
| --- | --- |
| **SVID** | The core's `…/core` X.509-SVID and JWT bundles from the local agent (`spiffeauth.Open`, go-spiffe `workloadapi.NewX509Source`, `NewBundleSource`).[^gospiffe] |
| **mTLS listener** | A second listener, `spiffe_settings.api_listener` (default 8444), opened by the firewall only from the configured zones. `tlsconfig.MTLSServerConfig(source, bundles, spiffeauth.Authorize(...))`: the peer's ID must be named by an enabled, unexpired `service_account` (local or federated trust domain). It serves `/api/v1` only, not the console. |
| **JWT-SVID** | On the console listener, `Authorization: Bearer <JWT>`. `tokenSession` (`internal/web/session.go:123`)[^session] already tells `tdo_` and `tmd_` apart by prefix; a token with two dots goes to `jwtsvid.ParseAndValidate(token, bundles, []string{<console URL>})`. The audience must be the console's configured URL exactly. |
| **Authorization** | `spiffeauth.Principal` maps the ID to the `service_account` and gives an `identity.Principal{Name: "spiffe:<id>", Source: "spiffe", Permissions: …}`. `protect()` and `authz.Decide` stay the single decision point; nothing else changes. |
| **Rendered config** | Firewall accept for 8444 from the listener's zones; nothing for daemons. |

### 5.2 Inter-node Raft and cluster transport

| | Design |
| --- | --- |
| **SVID** | **Not from SPIRE.** The member certificate of ADR 0050, issued by the leader's member authority, gains the URI SAN `spiffe://<td>/testudo/node/<uuid>` (today `SignRequest` drops URI SANs, `internal/pki/pki.go:263-270`). The CN stays for builds that do not know the SAN. |
| **Why not SPIRE** | SPIRE's server runs on the Raft leader. Raft must not need SPIRE to elect that leader. |
| **Peer authentication** | ADR 0050's checks (bundle, key on record, revocation) plus: the URI SAN, when present, must equal the CN's member. Raft RPCs bind the `ServerID` to the peer's SPIFFE ID; a mismatch is refused and logged. |
| **Authorization** | Unchanged: what a member may do is ADR 0050's member-API rules. |
| **Rendered config** | None; the cluster ports' rules are unchanged. |

### 5.3 Core and privileged helper

**No SVID on this channel.**
- The helper is the same binary, re-executed on an unnamed
  `socketpair` that only the parent holds.
- SPIRE cannot tell it from the core: same path, uid and unit. Even if
  it could, mTLS over a socket nobody else can reach adds nothing that
  the inherited descriptor does not already give.

What SPIFFE adds here is **attribution**. The helper's audit rows gain
`peer_spiffe_id` = the core's ID, stamped by the core, next to `actor`
and `peer_uid`, so an operation can be traced to the node's workload
identity in exported logs.

If the helper ever becomes its own systemd unit with a named socket, it
would take a `…/helper` entry (`systemd:id:testudo-helper.service`) and
require the core's SVID (`tlsconfig.AuthorizeID(core)`) over mTLS on
that socket. That is noted for later and not built.

### 5.4 Traefik as an identity-aware access proxy

| | Design |
| --- | --- |
| **SVID (to backends)** | Traefik's own `…/proxy` SVID through its static `spiffe.workloadAPIAddr` = the agent socket.[^traefik-spiffe] Traefik waits at start until the first SVID arrives, so the static `spiffe` block is rendered only when some pool has `backend_workloads`. |
| **Backend authentication** | `serversTransport.spiffe.ids` = the pool's `backend_workloads`, exact IDs only. Traefik's `spiffe.ids` is a list, so prefix matchers are refused for backends. |
| **Client authentication (ingress)** | A router with `client_auth: spiffe` gets `tls.options.spiffe-<router>`: `clientAuthType: RequireAndVerifyClientCert`, `caFiles: [<bundle file>]`.[^traefik-mtls] The bundle file holds the local and federated X.509 authorities that the router's `require_workloads` reach. |
| **Authorization** | Middlewares on the router, in order: `passTLSClientCert{pem: true}`, then `forwardAuth` to the engine with `?router=<id>&auth=spiffe`. `handleForwardAuth` (`internal/web/access.go:111`)[^access] parses the PEM and **verifies the chain again** with `x509svid.Verify` against the same bundles. It matches the ID against the router's `require_workloads` in the live model, writes an access event, and returns `X-Forwarded-Workload: spiffe://…`. With a JWT-SVID instead of a client certificate (`auth=jwt`), the engine validates it with the router's URL as audience. |
| **Header hygiene** | Traefik's `passTLSClientCert` never deletes incoming headers; stripping relies on the entrypoint's `forwardedHeaders`.[^traefik-mtls] `lbrender` renders entrypoints with `forwardedHeaders.trustedIPs: []` (no `insecure`), so a client cannot send its own `X-Forwarded-Tls-Client-Cert`. A golden test holds this. |
| **Rendered config** | `tls.options`, two middlewares and `serversTransports` in `dynamic/testudo.yml`; the bundle file in a watched directory. |

**Reload on bundle change.** Traefik reads CA file contents when it loads
the dynamic configuration. `lbstage` rewrites the bundle file and then
`dynamic/testudo.yml` (with a `# bundle <sequence>` line), so the file
provider reloads both.

**Version.** Traefik 3.3.4 (pinned) has HTTP backend SPIFFE. Its *TCP*
default-transport SPIFFE handling was broken until v3.7.18 / v3.8.0.
PR 14 moves the pin to 3.8.x before any TCP route uses SPIFFE.

### 5.5 WireGuard and strongSwan

**WireGuard** has no certificates. The SVID authenticates the
**enrolment of a key** and keeps the peer alive.

| | Design |
| --- | --- |
| **SVID** | The workload host's workload, from its own agent. |
| **Enrolment** | `POST /api/v1/spiffe/wg-peer` on the mTLS listener, with the WireGuard public key. The engine creates a server-owned `wg_peer{workload: <ref>, tunnel, allowed_ips: [/32 from the tunnel's pool]}` once: a model change, confirmed through the commit-confirm of a server-owned create, like paired phones. |
| **Liveness** | `POST /api/v1/spiffe/checkin` over mTLS at every SVID rotation (go-spiffe's `X509Source.Updated()`). The engine puts a lanid entry `{Source: "spiffe", Address: <peer /32>, Workload: <id>, Expires: <SVID NotAfter>}`. This is runtime state, so no commit-confirm per rotation. |
| **Authorization** | Rules that name the workload identity match its identity set (§5.7). A peer without a live binding matches nothing; its handshake still completes but it reaches nothing. |
| **Rendered config** | The peer in `wgrender` as today; the binding in `id4_`/`id6_` sets. |

**strongSwan**: certificate authentication with SVIDs.

| | Design |
| --- | --- |
| **SVID** | charon's `…/ipsec` SVID, fetched by the core over the Delegated Identity API with charon's PID, then `load-key` and `load-cert` over vici by the helper. Each authority of the bundle is loaded with `load-cert flag=CA`, because `remote.cacerts` takes only the first certificate of a PEM file. |
| **Connection** | `ipsec_connection.auth: spiffe` renders `local.auth = pubkey`, `local.certs` = the SVID, `remote.auth = pubkey` and `remote.cacerts` = the bundle authorities. Today `connMessage` hard-codes `auth psk` (`internal/netops/ipsec_vici.go:55-69`).[^vici] |
| **Peer identity** | Testudo ↔ Testudo: `remote.id = uri:spiffe://<td>/testudo/node/<peer>/ipsec`. strongSwan parses `uri:` identities and matches them **exactly**, with no wildcards.[^swanid] The `uri` ID type is strongSwan-private on the wire, so it is used only between strongSwan peers. Third-party gateways: the IPsec entry's `dns_names` (`remote.id = <fqdn>`), and Testudo checks the peer certificate's URI SAN after the SA is up (`list-sas`); a mismatch terminates the SA and logs. |
| **Rotation** | On `X509Source.Updated()` the core re-loads key and certificate. Established SAs keep their keys; `reauth_time` is rendered below the SVID TTL, so IKE re-authenticates with the new certificate. |

### 5.6 FreeRADIUS and EAP-TLS device identity

| | Design |
| --- | --- |
| **Which devices** | Hosts that run a SPIRE agent (Linux servers, build hosts, kiosks). The SVID reaches the supplicant through `spiffe-helper`-style files. Laptops, phones and printers stay with Testudo's NAC CA and EST/SCEP: their supplicants read OS stores, not the Workload API. |
| **Trust** | `radrender` adds the X.509 authorities of the local and federated trust domains that some `nac_policy.when.workloads` reaches, as extra EAP-TLS trust anchors. A bundle change re-renders and reloads FreeRADIUS through `radstage`. |
| **Identity** | FreeRADIUS exposes `TLS-Client-Cert-Subject-Alt-Name-Uri` since 3.2.7;[^frdict] Testudo builds 3.2.10.[^frsources] `internal/nac/api.go`'s `attrs.cert()`[^nacapi] reads it into a new `Cert.URI`. |
| **Authorization** | `nacCertCheck` verifies the chain against the bundle for that trust domain and refuses IDs whose `workload_host` is banned or removed. The NAC decision matches `when.workloads`. Accounting Start/Stop feeds lanid with `Source: "spiffe"`. |
| **Revocation** | No CRL for SVIDs. Short TTLs, plus a CoA disconnect when the host is banned or the identity deleted (the existing `dropDeviceSessions` path). |

### 5.7 Identity-aware nftables policy

nftables matches addresses. A SPIFFE ID becomes an address through a
**lanid binding**, and the binding fills the rule's identity set, as
users do today.[^lanid][^fwloc]

- **Binding sources.** New source `spiffe`:
  - `exact` confidence when the address is a WireGuard peer enrolled by
    that workload (§5.5);
  - `session` for a NAC session (§5.6);
  - `session` for a LAN check-in: `POST /api/v1/spiffe/checkin` over
    mTLS from an address in a directly attached subnet. It is refused
    when the source is behind NAT or not in a local zone's subnet. This
    is opt-in per zone.
- **Type changes.**
  - `lanid.Entry` and `Binding` gain `Workload string` (the SPIFFE ID)
    and `WorkloadRefs []string` (the matching `workload_identity` IDs).
  - `ConfidenceOf("spiffe")` returns `session`, with WireGuard-derived
    entries set to `exact`.
  - `Binding.Matches` gains a workload branch. Today it returns false
    without a user.
- **Selections.** `fwrender.IdentitySelection` gains `Workloads []string`.
  `IdentitySelections` sorts `workload_identity` refs into it. Sets stay
  `id4_<hash>`/`id6_<hash>`; nothing new in the ruleset shape.
- **Expiry.**
  - A binding ends at its `Expires` (SVID NotAfter), when a newer
    check-in replaces it, when the host is banned, or when the identity
    is deleted.
  - **Ending a binding flushes conntrack for that source**, through
    `FlushConntrack`. This is the same path grants use and is required
    before any of this ships.

The same set serves every rule that names the workload: forward rules,
NAT exemptions, access grants.

### 5.8 PAM and JIT grants bound to SVIDs

- **Who may request.** An access policy whose `who` step names
  `workloads`. The request comes over the mTLS listener or with a
  JWT-SVID whose audience is the console URL. **Approval is always by a
  person**; workloads never approve.
- **Binding.** The grant's subject is the workload identity, and
  enforcement uses its identity set (§5.7) or its router (§5.4).
  - The grant renders only while the workload has a live binding.
  - The ADR 0043 gate loop[^adr0043] treats "no live binding" as a
    failing step: the grant is *paused*, its flows cut, and it resumes
    when the binding returns before the grant ends.
- **Revocation, by layer:**

  | Layer | Action | Takes effect |
  | --- | --- | --- |
  | Grant | revoke or expire the `access_grant` | at once: rules removed, flows killed (as today) |
  | Workload identity | delete it, or remove its registration | entry deleted within one reconcile (≤ 60 s, usually immediate); bindings end and flows flush at once; the issued SVID stays cryptographically valid until its TTL but no enforcement point accepts it, because every check reads the live model |
  | Host | ban the `workload_host` | agent banned (`BanAgent`); its bindings end at once; its SVIDs expire within their TTL |
  | Authority | drop or retire an identity authority (key compromise) | every SVID chaining to it fails at the next handshake on every member once the bundle replicates (seconds) |

- **SSH certificates for workloads.** A workload with an SSH grant may
  ask `POST /api/v1/spiffe/ssh-cert` over mTLS.
  - The certificate has `KeyId` = its SPIFFE ID and `source-address` =
    its bound addresses.
  - Validity is `min(15 min, grant end)`, renewable while the grant is
    in force.
  - An early revocation leaves at most 15 minutes, not the rest of the
    grant.

### 5.9 Three flows

**Flow 1: a workload reaches a protected HTTPS service through Traefik.**

```mermaid
sequenceDiagram
  participant W as Workload (SVID from its agent)
  participant T as Traefik (router client_auth spiffe)
  participant E as Testudo engine (forward-auth)
  participant B as Backend (SVID)
  W->>T: TLS ClientHello + X.509-SVID
  T->>T: verify chain against bundle file (RequireAndVerifyClientCert)
  T->>E: forwardAuth ?router=r1&auth=spiffe + X-Forwarded-Tls-Client-Cert (PEM)
  E->>E: x509svid.Verify again, match ID against router r1 require_workloads (live model)
  alt allowed
    E-->>T: 200 + X-Forwarded-Workload: spiffe://td/workload/payments/api
    T->>B: mTLS with proxy SVID, backend ID checked (serversTransport spiffe.ids)
    B-->>T: response
    T-->>W: response
    E->>E: access event (allowed, router, ID)
  else not allowed
    E-->>T: 403
    T-->>W: 403
    E->>E: access event (denied, reason)
  end
```

**In words:** the workload presents its X.509-SVID to Traefik, which
checks the chain against the trust bundle. Traefik then asks Testudo's
forward-auth, passing the certificate. Testudo verifies the certificate
again, checks the SPIFFE ID against the route's allowed workloads in the
current model, and records the decision. If allowed, Traefik connects to
the backend with its own SVID and checks the backend's SPIFFE ID.

**Flow 2: an external host enrols, a workload gets network access over
WireGuard.**

```mermaid
sequenceDiagram
  participant O as Operator (console)
  participant H as Host (spire-agent)
  participant N as Testudo node (EST, forwarder, API)
  participant S as spire-server (leader)
  participant C as spirectl (leader)
  participant F as nftables
  O->>N: create workload_host + workload_identity (commit-confirm)
  C->>S: BatchCreateEntry (parent = host agent ID)
  O->>H: install agent, one-time code, bundle fingerprint
  H->>N: EST simpleenroll (code, CSR)
  N-->>H: /spire-exchange/host/<uuid> certificate (identity authority)
  H->>N: x509pop attestation via forwarder :8081
  N->>S: (TCP forwarded)
  S-->>H: agent SVID, entries for this host
  H->>H: workload gets X.509-SVID (unix/systemd selectors)
  H->>N: POST /api/v1/spiffe/wg-peer over mTLS (WG public key)
  N->>N: server-owned wg_peer{workload}, address from pool
  H->>N: POST /api/v1/spiffe/checkin over mTLS (at every rotation)
  N->>F: lanid binding spiffe/exact → id4_ set of rules naming the workload
```

**In words:**
1. The operator creates the host and the workload identity; the leader's
   controller registers the entry in SPIRE.
2. The host gets an attestation certificate from Testudo's EST endpoint
   with a one-time code, and its agent attests to the SPIRE server
   through a node's forwarder.
3. The workload on the host receives its SVID.
4. Over mutual TLS it enrols a WireGuard key once, then checks in at
   every rotation.
5. Each check-in binds the peer's address to the workload, which puts
   it into the firewall sets of the rules that name that workload.

**Flow 3: a workload's JIT grant and its revocation.**

```mermaid
sequenceDiagram
  participant W as Workload
  participant E as Testudo engine
  participant P as Approver (person)
  participant F as nftables / conntrack
  participant S as spire-server
  W->>E: POST /api/v1/me/access/requests over mTLS (resource, reason)
  E->>E: policy steps: who=workloads ok, approval required
  E->>P: approval request (console / app)
  P-->>E: approve (signed)
  E->>E: access_grant{subject: workload}, access event
  E->>F: grant rules from the workload's identity set
  Note over W,F: grant in force while binding is live (gate loop)
  alt grant revoked or expired
    E->>F: remove rules, kill flows
  else host banned
    E->>S: BanAgent(host agent ID)
    E->>F: end bindings, flush flows, grant paused
  else identity authority dropped
    E->>E: bundle without the authority (Raft)
    W--xE: next handshake fails everywhere
  end
```

**In words:**
1. A workload asks for a just-in-time grant over mutual TLS.
2. Testudo runs the policy's steps and asks a person to approve.
3. The approved grant opens rules from the workload's identity set, and
   stays in force only while the workload has a live binding.
4. Revoking the grant removes the rules and cuts the flows at once.
5. Banning the host ends its bindings and pauses the grant.
6. Dropping a compromised authority makes every SVID under it fail at
   the next handshake.

## 6. Lifecycle and failure behaviour

### 6.1 TTLs

| Credential | TTL | Renewed | Notes |
| --- | --- | --- | --- |
| Identity authority | 10 y, like ADR 0050's | retire and replace through ADR 0050's states | key never leaves the voter |
| SPIRE server CA (intermediate) | `ca_ttl` 7 d | SPIRE prepares the next at ½, activates it at ⅙ left | minted by the plugin; 7 d so the 24 h agent SVIDs fit |
| Agent SVID | `agent_ttl` 24 h | agent, at ½ | |
| Testudo component SVIDs | 12 h | agent, at ½ | survive a 6-hour server outage before renewal is due |
| Workload X.509-SVID | 1 h default, per identity | agent, at ½ | SPIRE guarantees `SVID TTL ≤ min(ca_ttl/6, 7 d)` for every SVID, agents' included: 28 h with a 7-day CA; the model refuses longer |
| JWT-SVID | 5 min | on request | audience-bound |
| Exchange credential (node) | 72 h | with the member certificate | |
| Exchange credential (host) | 30 d | EST `simplereenroll` | |
| Member certificate (cluster) | 90 d (ADR 0050) | at ⅓ left | not SPIRE |

### 6.2 Rotation in each consumer

| Consumer | How it picks up a new SVID | Restart? |
| --- | --- | --- |
| Core: API listener, forward-auth, check-ins | go-spiffe `X509Source` is read on every handshake | no |
| Traefik | Workload API stream (its own) | no |
| charon | core re-loads over vici on `Updated()` | no; IKE reauth uses it |
| FreeRADIUS (RadSec, later) | core rewrites files and sends HUP | reload |
| guacd | core rewrites files | guacd restart (TLS context read at start); idle-time only, sessions kept |
| Bundle files (Traefik, FreeRADIUS) | rewritten on bundle sequence change | Traefik: file reload; FreeRADIUS: reload |

**The 60-second confirm and rollback** (ADR 0017) covers model changes
only.
- SVID and bundle rotations are not model changes. They never start a
  confirmation and never roll back.
- A commit that *enables* SPIFFE enforcement on a router or a rule is a
  model change and is confirmed as usual. If the operator loses access
  because of it, the timer restores the previous rules.
- A rollback that removes a registration deletes the entry; an SVID
  already issued for it is refused by every enforcement point at once,
  because they read the live model (§5).

### 6.3 SPIRE unavailable

| Enforcement point | SPIRE server down (agents up) | Local agent down | Policy |
| --- | --- | --- | --- |
| Cluster transport | unaffected | unaffected | not SPIRE |
| API mTLS / JWT-SVID | works while the core's SVID (12 h) and bundles are cached | listener keeps the last SVID until expiry, then refuses | **fail closed** after expiry; the console (cookies, `tdo_`) is unaffected |
| Traefik ingress mTLS | works; bundle file is on disk | works | fail closed only if the bundle file is missing (router refuses) |
| Traefik → backend | works until proxy SVID expiry (12 h) | Traefik keeps the last SVID | fail closed |
| WireGuard by SVID | existing bindings live until their SVID expiry; new enrolments refused | check-ins fail; bindings expire | **fail closed** |
| strongSwan | existing SAs; reauth with cached cert | same | fail closed at certificate expiry |
| EAP-TLS with SVIDs | trust anchors on disk | same | unaffected until the client's SVID expires |
| nftables identity sets | bindings expire at SVID NotAfter | same | **fail closed** |
| Management plane (SSH, console, cluster ports) | always open, per the firewall's baseline | | never depends on SPIRE |

**No fail-open anywhere.** The availability lever is TTLs, not opening
policy. A cluster without quorum for longer than a component SVID's TTL
(12 h) loses SPIFFE-based enforcement until `cluster recover` makes a
leader. The Health page raises WARN after 1 h without a server and
ERROR when the first component SVID is under 2 h from expiry.

### 6.4 Bundle updates

- **Source.** The bundle comes from `State.Authorities`, filtered to
  `Use` `identity` and `member`, plus the JWT keys in `State`.
- **Delivery.** On a change:
  - each engine rewrites the agent's `trust_bundle_path`; agents also
    receive the bundle from the server on sync;
  - each engine rewrites the bundle files for Traefik and FreeRADIUS;
  - each engine bumps its served SPIFFE bundle's `sequence_number`.
- **Federated bundles.**
  - They are fetched by the leader's SPIRE server through the
    federation relationships the controller sets.
  - The engine reads them back with `ListFederatedBundles` and
    replicates them as runtime state.
  - `on_stale: deny` drops a trust domain from every authorizer once
    its bundle is older than `max_bundle_age`.

### 6.5 Clock skew

- Health checks every node's offset against the leader: WARN at 30 s,
  ERROR at 2 min.
- At ERROR the node's engine stops serving check-ins and the identity
  authority refuses to sign, but the agent keeps running.
- The plugin backdates intermediates by 5 minutes.
- JWT validation allows the go-spiffe default leeway, and no more.

### 6.6 Key compromise response

| Compromised | Response | Console action |
| --- | --- | --- |
| A workload's key | delete or disable its `workload_identity`, or ban its host; SVID unusable at once at every enforcement point | *Identity → Workloads → Disable* |
| A host | ban the `workload_host`; re-enrol after rebuild with a new UUID | *Ban host* |
| A node (member) | remove the member (ADR 0050 retires its authorities); ban its agent ID | *Cluster → Remove* |
| The SPIRE server's CA key | retire the upstream identity authority it chained to (ADR 0050 `retiring`, then drop); the server mints from a fresh authority; agents re-issue within ½ TTL | *Identity → Authorities → Retire* |
| An identity authority's key | same as above | same |

## 7. Federation

- **Bundle endpoint.** The leader's `spire-server` serves
  `federation.bundle_endpoint` with profile `https_spiffe` on port 8443
  of the member network. Each node's forwarder publishes it on the
  console's address as `https://<node>:8443` when
  `bundle_endpoint.enabled`. `https_web` (with the console's public
  certificate, `serving_cert_file`) is offered for partners that cannot
  bootstrap `https_spiffe`.
- **Federating with someone.**
  1. A `trust_domain` object, with the partner's endpoint, profile and
     bootstrap bundle.
  2. The controller creates the relationship
     (`BatchCreateFederationRelationship`).
  3. Workload identities that should be visible to the partner carry
     `federates_with`.
- **Multi-site Testudo.** One cluster = one trust domain; nothing to
  federate. Two clusters (an MSP and its customers, a merger) federate
  each way.
- **Customer SPIRE, Kubernetes, meshes.** Istio or Linkerd with SPIRE,
  Cilium's SPIRE integration, plain SPIRE.
  - Their bundle endpoint goes into a `trust_domain`.
  - Their workloads appear in policy only through `workload_identity`
    matchers scoped to that trust domain.
  - In `external` mode the customer's SPIRE *is* Testudo's trust domain
    authority.
- **How federated IDs look in policy.** Like local ones. The trust
  domain is part of the matcher and shown as a badge in the console. A
  rule naming `partner-ci` matches `spiffe://partner.example/ns/ci/*`
  and nothing in any other trust domain, whatever the path.
- **Limits.**
  - A federated trust domain can mint any ID *in its own domain*.
    Matchers never span trust domains.
  - Service accounts for federated IDs need an explicit object.
  - Bundles over 4 MiB are refused by SPIRE since 1.16.1, and the
    engine applies the same cap.

## 8. Packaging and operations

### 8.1 Packages and units

**A new package `testudo-spire`**, built like `testudo-traefik`:
- `scripts/spire/build.sh` and `packaging/spire/SOURCES` pin
  `VERSION=1.16.1` with the SHA-256 of
  `spire-1.16.1-linux-{amd64,arm64}-musl.tar.gz` from upstream's
  `_sha256sum.txt`.
- The binaries are static.

| Path | Content |
| --- | --- |
| `/usr/lib/testudo/spire/bin/spire-server` | ~173 MiB (v1.16.1 amd64) |
| `/usr/lib/testudo/spire/bin/spire-agent` | ~76 MiB |
| `/usr/lib/systemd/system/testudo-spire-server.service` | `User=testudo-spire`, `StateDirectory=testudo-spire/server` (0700), `RuntimeDirectory=testudo-spire/server` (0750), empty capability set, `NoNewPrivileges`, `ProtectSystem=strict`, `ExecStart=… run -config /var/lib/testudo-spire/server/server.conf` |
| `/usr/lib/systemd/system/testudo-spire-agent.service` | root (the `unix` path selectors and the `systemd` D-Bus queries need it), `CapabilityBoundingSet=CAP_SYS_PTRACE CAP_DAC_READ_SEARCH`, `StateDirectory=testudo-spire/agent` (0700), Workload API socket `/run/testudo-spire/agent/public/api.sock` (0777 by SPIRE's design; callers are told apart by attestation), admin socket `/run/testudo-spire/agent/private/admin.sock` (directory 0700) |
| `postinst` | system user `testudo-spire`; nothing enabled |

The `testudo` package gains `/usr/lib/testudo/spire/testudo-spire-upstream`,
the small plugin binary. Its checksum is computed at render time for
`plugin_checksum`.

The runner's daemon table (`internal/netops/daemons.go:118`) gains two
fixed specs, `spire-server` and `spire-agent`, with unit,
`unitEnv` and config paths. The engine starts and stops them through
`DaemonControl` like guacd.

Size: about 250 MiB uncompressed per image slot. ADR 0047's A/B images
carry it twice; it ships in the image (O2), so `mkosi.conf` lists
`testudo-spire` next to `testudo-traefik`.

### 8.2 Default configs (rendered, never conffiles)

`server.conf`, as `spirerender` writes it on the leader:

```hcl
server {
  bind_address = "10.255.255.1"     # this member's raft advertise host
  bind_port = "8081"
  socket_path = "/run/testudo-spire/server/private/api.sock"
  trust_domain = "fw.example.com"
  data_dir = "/var/lib/testudo-spire/server"
  log_level = "INFO"
  log_format = "json"
  ca_key_type = "ec-p256"
  ca_ttl = "168h"
  default_x509_svid_ttl = "1h"
  default_jwt_svid_ttl = "5m"
  agent_ttl = "24h"
  jwt_issuer = "https://fw.example.com"
  federation {
    bundle_endpoint { address = "10.255.255.1"  port = 8443  profile "https_spiffe" {} }
  }
}
plugins {
  DataStore "sql" { plugin_data { database_type = "sqlite3"  connection_string = "/var/lib/testudo-spire/server/datastore.sqlite3" } }
  KeyManager "disk" { plugin_data { keys_path = "/var/lib/testudo-spire/server/keys.json" } }
  NodeAttestor "x509pop" { plugin_data { mode = "spiffe"  svid_prefix = "/spire-exchange" } }
  UpstreamAuthority "testudo" {
    plugin_cmd = "/usr/lib/testudo/spire/testudo-spire-upstream"
    plugin_checksum = "<sha256 of the binary>"
    plugin_data { socket = "/run/testudo-spire/upstream.sock" }
  }
}
health_checks { listener_enabled = true  bind_address = "127.0.0.1"  bind_port = "18082" }
telemetry { Prometheus { host = "127.0.0.1"  port = 18083 } }
```

`agent.conf` on every node:

```hcl
agent {
  data_dir = "/var/lib/testudo-spire/agent"
  server_address = "127.0.0.1"      # the engine's forwarder
  server_port = "18081"
  socket_path = "/run/testudo-spire/agent/public/api.sock"
  admin_socket_path = "/run/testudo-spire/agent/private/admin.sock"
  authorized_delegates = ["spiffe://fw.example.com/testudo/node/5e0c…/core"]
  trust_domain = "fw.example.com"
  trust_bundle_path = "/var/lib/testudo-spire/agent/bundle.pem"
  rebootstrap_mode = "never"
  log_format = "json"
}
plugins {
  KeyManager "disk" { plugin_data { directory = "/var/lib/testudo-spire/agent" } }
  NodeAttestor "x509pop" { plugin_data {
    private_key_path = "/var/lib/testudo-spire/agent/node.key"
    certificate_path = "/var/lib/testudo-spire/agent/node.crt"
  } }
  WorkloadAttestor "unix" { plugin_data { discover_workload_path = true } }
  WorkloadAttestor "systemd" { plugin_data {} }
}
health_checks { listener_enabled = true  bind_address = "127.0.0.1"  bind_port = "18084" }
telemetry { Prometheus { host = "127.0.0.1"  port = 18085 } }
```

`rebootstrap_mode = "never"`: a node's bundle comes from Raft, never
from the network.

### 8.3 Upgrade and migration from today's certificates

1. **Nothing changes until `spiffe_settings.enabled`.** A build that
   knows SPIFFE adds the URI SAN to member certificates at their next
   renewal. An older peer ignores it, because ADR 0050 verifies by
   chain, key and CN.
2. **Enabling** (an access kind, so confirmed):
   - each voter makes its identity authority, and the leader adds them
     to the bundle;
   - members get exchange credentials at their next renewal, or at once
     through *Cluster → Renew now*;
   - agents start; the leader starts the server.
3. **Existing API tokens, NAC certificates, WireGuard peers and IPsec
   PSKs** keep working. SPIFFE is added per object (`auth: spiffe`,
   `client_auth: spiffe`) and never replaces anything silently.
4. **SPIRE upgrades** ride on appliance updates. The new image carries
   the new `testudo-spire`. Servers come before agents because the
   leader updates last (ADR 0047's order), and SPIRE's skew rule (agents
   at most one minor version behind) holds within one update round.
5. **Disabling** stops the agents and the server and removes the
   bindings, so their flows are flushed. Entries are left in the cache,
   to be rebuilt.

### 8.4 Observability and audit

**Metrics.** The engine scrapes SPIRE's loopback Prometheus endpoints
and re-exports selected series on `/metrics`:
- `server_ca.sign.x509_svid`, `server_ca.sign.jwt_svid`;
- `ca.manager.x509_ca.prepare`/`activate` and the
  `manager.x509_ca.rotate.*` gauges;
- `agent_svid.rotate`;
- `cache_manager.expiring_svids`.

It adds its own:
- `testudo_spiffe_entries{state}`;
- `testudo_spiffe_bindings{source}`;
- `testudo_spiffe_authz_total{point,result}`;
- `testudo_spiffe_bundle_age_seconds{trust_domain}`.

**Logs.** A new log category `workload-identity`. The categories are a
fixed list, `logstore.Categories`, so one is added along with its
`docs/logs` page. It records:
- entries created, updated, deleted and drift removed;
- agents attested, reattested, banned and evicted;
- CA minted and authority rotated;
- bundles fetched or stale;
- every mTLS or JWT-SVID refusal, with the ID, reason, point and peer
  address.

SPIRE's own JSON logs are tailed, and lines with `alert=true` become
`workload-identity` WARN records, keeping `alert_type`.

**Audit (hash-chained `access_events`).** Actions:
- `spiffe.authority.minted` (each SPIRE CA the plugin signs);
- `spiffe.host.enrolled`, `spiffe.host.banned`;
- `spiffe.grant.*` (workload grants);
- `spiffe.authz.denied` for denials at the ingress proxy and API.

The actor is the person or `system`. Workload subjects are written as
their SPIFFE ID, not a name. SVID private keys never reach logs, SQLite
or exports.

**Health.**
- Subsystems: `spire-server` (leader), `spire-agent` (every node),
  `spiffe-bundle` (age, sequence), `spiffe-clock`.
- Checks: SPIRE's `/live` and `/ready` on loopback, and the core's own
  SVID expiry.

### 8.5 Console and TUI

| Where | What |
| --- | --- |
| *Identity → Workloads* | workload identities (local and federated), each with its matcher, registration, hosts serving it, last issued, bindings now, policies that name it |
| *Identity → Workload hosts* | enrol (code, commands, fingerprint), state, agent ID, attestation, last seen, ban |
| *Identity → Trust domains* | local (bundle fingerprint, authorities and their states, JWT keys); federated (endpoint, last fetch, sequence, staleness) |
| *Identity → Service accounts* | workloads, roles, expiry, last used |
| *Cluster → Members* | each member's SPIFFE ID, agent state, server role (leader) |
| *Firewall / Load balancer / VPN / NAC / Access policies* | workload identities in pickers; a "Workload" column in flows and bindings; *Try it as a workload* in the policy editor |
| TUI first run and *Cluster* | trust domain, bundle fingerprint, agent state, leader's server state |

## 9. Implementation plan

**Each PR:**
- updates the docs it touches (`make docs`);
- adds Technology concepts for new dependencies;
- passes `make docs-check` and `scripts/ci-local.sh`;
- puts every SPIFFE path behind `spiffe_settings.enabled`, which stays
  off by default (O6).

### PoC (PRs 1–5)

| # | Title | Scope | Files | Tests | Accepted when |
| --- | --- | --- | --- | --- | --- |
| 1 | `deps: go-spiffe v2.11 and gRPC` | add `github.com/spiffe/go-spiffe/v2` and `github.com/spiffe/spire-api-sdk` (pulls gRPC and protobuf, new to `go.mod`); Technology concepts and licence rows | `go.mod`, `go.sum`, `docs/technologies/go/go-spiffe.md`, `…/grpc.md`, `third-party-licences.md` | `go build ./...`, docs check | build and docs check green; binary growth measured and noted |
| 2 | `packaging: testudo-spire 1.16.1` | build script, SOURCES with checksums, both units, postinst; not in the appliance image yet | `scripts/spire/build.sh`, `packaging/spire/*`, `docs/technologies/daemons/spire.md` | build refuses a wrong checksum; `systemd-analyze verify` on the units | package installs on Debian 13; units start with a hand-written config |
| 3 | `spiffeids, spirerender: IDs and configs` | the ID schema of §2.2; server and agent config renderers; `spiffe_settings` kind (enabled, trust domain, TTLs only) | `internal/spiffeids`, `internal/spirerender`, `internal/model/spiffe.go` | unit tests for every ID function and refusal; golden tests for configs | golden configs match §8.2 |
| 4 | `spirestage: one node, server and agent` | stage starts the server (on the leader; a single node is leader) and the agent; **`disk` UpstreamAuthority** fed from the node's identity authority files; agent attests with x509pop `spiffe` mode using an exchange credential the stage issues; the core's entry created by a minimal `spirectl` (internal entries only) | `internal/spirestage`, `internal/spirectl` (Build, Diff, Dial for internal entries), `internal/netops/daemons.go`, `internal/engine` wiring | `TestNetnsSPIRESingleNode`: server ready, agent attested, entry present | agent attested, `ListEntries` shows the core's entry |
| 5 | `web: core SVID and one mTLS endpoint` | `spiffeauth.Open` in the engine; listener on 8444 with `tlsconfig.MTLSServerConfig` authorizing **`spiffe_settings.poc_allow`** (one exact SPIFFE ID); one route `GET /api/v1/spiffe/whoami` answering the peer's ID and the server's own; chain check of the URI name constraint with Go, OpenSSL and Traefik | `internal/spiffeauth`, `internal/web/spiffe.go`, `internal/web/web.go` | netns: a client with an SVID for the allowed ID gets 200; another ID, no certificate, or an expired SVID are refused; name-constraint chain verified by `openssl verify` | all four cases pass; result of the name-constraint check recorded in ADR 0052 |

### Foundations (PRs 6–10)

| # | Title | Scope | Tests | Accepted when |
| --- | --- | --- | --- | --- |
| 6 | `cluster: SPIFFE URI SAN on member certificates; ServerID binding` | `SignRequest` keeps a validated URI SAN; peer checks compare it with the CN; Raft RPC ID binding | 3-node trust tests; mixed-build upgrade test | an older build still connects; a mismatched ServerID is refused |
| 7 | `cluster: identity authorities and Use` | per-voter identity authority (pathlen 1, URI constraint), `Authority.Use`, exchange credentials at join and renewal | trust tests for retire and drop, join, failover | failover keeps every SVID valid |
| 8 | `spireup: Testudo UpstreamAuthority plugin` | plugin binary, engine signer, JWT keys in Raft, access events | plugin unit tests against spire-plugin-sdk test harness; netns failover test | after a leader failover the new server's CA chains to the new leader's authority and old JWT-SVIDs still validate |
| 9 | `spirectl: full reconciler and forwarder` | desired set from the model, drift deletion, relationships, bans, status; forwarder on 127.0.0.1:18081 following the leader | table tests for Diff; netns 3-node failover: agents reattest, entries rebuilt | after `kill -9` of the leader every agent is attested again within 2 min |
| 10 | `logs, metrics, health: workload-identity` | log category, metrics, health subsystems, SPIRE alert lines | unit tests; docs pages | Health shows server and agent; a refused handshake is logged |

### ZTNA (PRs 11–17)

| # | Title | Scope |
| --- | --- | --- |
| 11 | `model: workload_identity, workload_host, trust_domain, service_account` | kinds, refs and roles, server-owned fields, access kinds, OpenAPI and permission docs |
| 12 | `web: service accounts over mTLS and JWT-SVID` | `spiffeauth.Principal`, `tokenSession` JWT branch, listener zones; `spiffe_settings.enabled` stays opt-in (O6) |
| 13 | `lanid, fwrender: workload bindings and sets; flush on unbind` | `Source "spiffe"`, `Binding.Workload`, `IdentitySelection.Workloads`, conntrack flush on every unbind, check-in endpoint |
| 14 | `lbrender: ingress mTLS, forward-auth by SPIFFE ID, backend SPIFFE; Traefik 3.8.x` | `tls.options`, `passTLSClientCert`, forward-auth `auth=spiffe|jwt`, `forwardedHeaders` hygiene, `serversTransports.spiffe`, Traefik pin bump |
| 15 | `wireguard: peers enrolled by SVID` | `wg-peer` and check-in endpoints, server-owned peers |
| 16 | `pam: workloads in who, grants bound to bindings, SSH certs over mTLS` | gate loop input, 15-minute SSH certificates |
| 17 | `est, console: workload hosts` | EST profile for exchange credentials, enrolment UI, ban |

### Edges (PRs 18–21)

| # | Title |
| --- | --- |
| 18 | `federation: trust_domain relationships, bundle endpoint, staleness policy` |
| 19 | `ipsec: certificate auth and SVIDs over vici` |
| 20 | `nac: URI SAN, workload conditions, SPIFFE trust anchors` |
| 21 | `spirestage: external mode` (customer SPIRE as the authority) |

**Tests across all PRs** follow ADR 0027's layers:
- unit tests next to the code;
- golden tests for every renderer;
- confapply 3-node tests for anything that touches the cluster;
- `TestNetns…` for SPIRE, Traefik, WireGuard and conntrack;
- `cmd/testudo/spiffe_e2e_linux_test.go` with three nodes, a federated
  SPIRE and a banned host, in the Debian 13 VM;
- Playwright specs for the console pages.

## 10. Open decisions

Decided on 2026-12-19:

| ID | Decision | Outcome |
| --- | --- | --- |
| O1 | The architecture of ADR 0052: bundled daemons, server on the leader, SQLite as cache, chained to per-voter identity authorities | **accepted** |
| O2 | Image size: ~250 MiB of SPIRE in every A/B slot, or an optional extension | **in the image** |
| O4 | TPM DevID provisioning in manufacturing | **not in the first release; x509pop first** |
| O5 | Default workload X.509-SVID TTL | **1 h** for workloads; 12 h for Testudo's components |
| O6 | Turn `spiffe_settings.enabled` on by default for new clusters after PR 12 | **no**: SPIFFE stays opt-in for every cluster |
| O7 | Name of the trust domain when the operator gives none at init | **`<cluster-uuid>.testudo.invalid`** with a console warning, never a guess from the hostname |
| O8 | Supported Traefik version for SPIFFE features | **3.8.x**, bumped in PR 14 |

Still open:

| ID | Decision | Recommendation |
| --- | --- | --- |
| O3 | Keep the URI name constraint on identity authorities if the PoC shows a consumer rejects it | **keep it**: no consumer checked so far rejects it (below); check BoringSSL with the first Envoy consumer |

PoC result for O3 (2026-12-19). The chain is identity authority (critical
`nameConstraints` permitting URI `<trust domain>`, path length 1), then a CA
like SPIRE's (path length 0), then an X509-SVID. Go's `crypto/x509`, go-spiffe's
`x509svid.Verify` and OpenSSL 3.0 (`openssl verify -x509_strict`) accept the
chain for an ID of the trust domain and refuse the same chain for an ID of
another (`permitted subtree violation`). The same holds against the real
SPIRE 1.16.1 server signing through the disk UpstreamAuthority. Tests:
`internal/spirestage` (`TestNameConstraintAcrossSPIREsCA`,
`TestNetnsSPIRESingleNode`) and `internal/spiffeauth`.

## 11. Parked

Out of scope for this design, noted only:
- secret store encryption at rest;
- TOTP replay;
- password changes ending sessions;
- VRRP authentication;
- conntrackd and Kea HA sync in clear;
- the dnstap socket mode;
- Traefik's insecure local API;
- the helper's fail-open uid check and ignored seccomp error.

# Citations

- `adr0049`: [ADR 0049: SPIFFE and SPIRE for zero-trust access; analysis](0049-spiffe-spire-ztna-analysis.md)
- `adr0050`: [ADR 0050: member keys and one authority per voter](0050-cluster-authorities.md)
- `adr0052`: [ADR 0052: how SPIRE runs on the appliance](0052-spire-on-the-appliance.md)
- `adr0053`: [ADR 0053: the model is the source of truth for registrations](0053-spiffe-registration-from-the-model.md)
- `adr0054`: [ADR 0054: trust domain and SPIFFE ID schema](0054-spiffe-trust-domain-and-ids.md)
- `adr0043`: [ADR 0043: access workflows and device posture](0043-access-workflows-and-device-posture.md)
- `adr0017`: [ADR 0017: commit-confirm by impact](0017-commit-confirm-by-impact.md)
- `adr0047`: [ADR 0047: appliance updates](0047-appliance-updates.md)
- `trust`: [Cluster trust: authorities, issuing, peer checks](https://github.com/dateo/testudo/blob/main/internal/cluster/trust.go)
- `command`: [Replicated cluster state](https://github.com/dateo/testudo/blob/main/internal/cluster/command.go)
- `pki`: [Certificate authorities](https://github.com/dateo/testudo/blob/main/internal/pki/pki.go)
- `confapply`: [Stages, apply and rollback](https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go)
- `daemons`: [Managed daemons](https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go)
- `lanid`: [Identity bindings](https://github.com/dateo/testudo/blob/main/internal/lanid/bindings.go)
- `fwloc`: [Identity selections for the firewall](https://github.com/dateo/testudo/blob/main/internal/fwrender/locations.go)
- `lbrender`: [Traefik renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)
- `access`: [Forward-auth](https://github.com/dateo/testudo/blob/main/internal/web/access.go)
- `session`: [Sessions and bearer tokens](https://github.com/dateo/testudo/blob/main/internal/web/session.go)
- `nacapi`: [NAC decision API](https://github.com/dateo/testudo/blob/main/internal/nac/api.go)
- `vici`: [strongSwan over vici](https://github.com/dateo/testudo/blob/main/internal/netops/ipsec_vici.go)
- `est`: [EST enrolment](https://github.com/dateo/testudo/blob/main/internal/engine/nac_est.go)
- `frsources`: [The FreeRADIUS release Testudo builds](https://github.com/dateo/testudo/blob/main/packaging/freeradius/SOURCES)
- `traefiksrc`: [The Traefik release Testudo ships](https://github.com/dateo/testudo/blob/main/packaging/traefik/SOURCES)
- `spire-server`: [SPIRE Server reference (v1.16.1)](https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_server.md)
- `spire-agent`: [SPIRE Agent reference (v1.16.1)](https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_agent.md)
- `spire-changelog`: [SPIRE changelog](https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md)
- `x509pop`: [SPIRE x509pop node attestor](https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_x509pop.md)
- `authpolicy`: [SPIRE server API authorization policy](https://github.com/spiffe/spire/blob/v1.16.1/pkg/server/authpolicy/policy_data.json)
- `entryproto`: [SPIRE Entry API](https://github.com/spiffe/spire-api-sdk/blob/v1.16.1/proto/spire/api/server/entry/v1/entry.proto)
- `delegated`: [SPIRE Delegated Identity API](https://github.com/spiffe/spire-api-sdk/blob/v1.16.1/proto/spire/api/agent/delegatedidentity/v1/delegatedidentity.proto)
- `upstreamproto`: [SPIRE UpstreamAuthority plugin interface](https://github.com/spiffe/spire-plugin-sdk/blob/v1.16.1/proto/spire/plugin/server/upstreamauthority/v1/upstreamauthority.proto)
- `gospiffe`: [go-spiffe v2.11.0](https://github.com/spiffe/go-spiffe/tree/v2.11.0)
- `x509svid`: [The X509-SVID standard](https://github.com/spiffe/spiffe/blob/main/standards/X509-SVID.md)
- `traefik-mtls`: [Traefik TLS options](https://doc.traefik.io/traefik/reference/routing-configuration/http/tls/tls-options/)
- `traefik-spiffe`: [Traefik SPIFFE](https://doc.traefik.io/traefik/reference/install-configuration/tls/spiffe/)
- `swanid`: [strongSwan identities](https://github.com/strongswan/strongswan/blob/6.2.0/src/libstrongswan/utils/identification.c)
- `frdict`: [FreeRADIUS internal dictionary](https://github.com/FreeRADIUS/freeradius-server/blob/release_3_2_11/share/dictionary.freeradius.internal)
