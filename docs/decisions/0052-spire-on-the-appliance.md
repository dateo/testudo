---
type: Architecture Decision
title: "ADR: SPIRE on the appliance; bundled daemons, the server on the Raft leader, its CA chained to the voters"
description: "SPIRE runs as two packaged daemons, the server only on the Raft leader with a SQLite datastore treated as a cache and the disk key manager, its CA an intermediate that a Testudo UpstreamAuthority plugin signs with the leader voter's identity authority, and an agent on every node that attests with x509pop in SPIFFE mode."
status: draft
tags: [spiffe, spire, cluster, pki, decisions]
sources:
  - id: design
    resource: "0051-spiffe-spire-design.md"
    title: "ADR 0051: SPIFFE and SPIRE in Testudo; the technical design"
  - id: adr0050
    resource: "0050-cluster-authorities.md"
    title: "ADR 0050: member keys and one authority per voter"
  - id: adr0047
    resource: "0047-appliance-updates.md"
    title: "ADR 0047: appliance updates"
  - id: pki
    resource: "https://github.com/dateo/testudo/blob/main/internal/pki/pki.go"
    title: "Certificate authorities"
  - id: daemons
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go"
    title: "Managed daemons"
  - id: scaling
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/scaling_spire.md"
    title: "Scaling SPIRE"
  - id: spire-server
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_server.md"
    title: "SPIRE Server reference (v1.16.1)"
  - id: upstreamproto
    resource: "https://github.com/spiffe/spire-plugin-sdk/blob/v1.16.1/proto/spire/plugin/server/upstreamauthority/v1/upstreamauthority.proto"
    title: "SPIRE UpstreamAuthority plugin interface"
  - id: x509pop
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_x509pop.md"
    title: "SPIRE x509pop node attestor"
  - id: x509svid
    resource: "https://github.com/spiffe/spiffe/blob/main/standards/X509-SVID.md"
    title: "The X509-SVID standard"
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# ADR: SPIRE on the appliance; bundled daemons, the server on the Raft leader, its CA chained to the voters

Status: **accepted 2026-12-19.** It is part of the SPIFFE and SPIRE
design, [ADR 0051](0051-spiffe-spire-design.md) §1, where the details
are.[^design]

## Why

Testudo needs SPIFFE identities for its own components and for the
workloads it protects. SPIRE issues them, and it brings four things:
attestation, rotation, the Workload API and federation. It also brings
its own assumptions:
- HA means several servers sharing one PostgreSQL or MySQL database.[^scaling]
- No built-in consensus exists.
- It is not meant to be a library.

Testudo already has one replicated store, the Raft log. ADR 0050 gave
each voter its own authority and put the trust bundle in Raft.[^adr0050]

## Decisions

1. **Bundled daemons.**
   - A package `testudo-spire` holds upstream's static `spire-server`
     and `spire-agent` (v1.16.1 to start), pinned by version and
     SHA-256 like `testudo-traefik`.
   - Units: `testudo-spire-server.service` (user `testudo-spire`, no
     capabilities) and `testudo-spire-agent.service` (root, for the
     `unix` and `systemd` attestors).
   - The engine starts them through the runner's daemon table.[^daemons]
   - Configs are rendered, never conffiles.
2. **One server per cluster, on the Raft leader.**
   - Its SQLite datastore is a **cache**: registration entries,
     federation relationships and bans are rebuilt from the model
     (ADR 0053), and agents reattest.
   - On a leadership change the old leader stops its server and the new
     one starts it.
   - Each engine forwards agent connections from `127.0.0.1:18081` to
     the current leader, so agents need no reconfiguration.
3. **Key manager `disk`**, in the server's 0700 state directory.
   - `memory` would mint a new CA at every restart.
   - Upstream has no TPM key manager.
   - Cloud KMS key managers are allowed in cloud images only.
4. **The SPIRE CA is an intermediate chained to Testudo.**
   - Each voter gets a second authority next to ADR 0050's member
     authority: an **identity authority**.
     - ECDSA P-256, path length 1.
     - Its key stays with the voter.
     - It carries a URI name constraint for the trust domain, if the PoC
       shows every consumer accepts it; the X509-SVID standard warns
       about library support.[^x509svid]
   - The member authorities are `MaxPathLenZero` and keep signing only
     members.[^pki]
   - A Testudo UpstreamAuthority plugin (`MintX509CAAndSubscribe`,
     `PublishJWTKeyAndSubscribe`)[^upstreamproto] has the leader's
     engine sign the server's CSR with its identity authority.
     - It returns every authority of the bundle as upstream roots.
     - It records the server's JWT keys in Raft, so JWT-SVIDs survive a
       failover.
   - The PoC uses upstream's `disk` UpstreamAuthority, which re-reads its
     files on every CSR.[^spire-server]
5. **An agent on every node**, attesting with **x509pop in `spiffe` mode**
   (`svid_prefix = "/spire-exchange"`).[^x509pop]
   - The credential is an exchange certificate
     (`…/spire-exchange/node/<uuid>`) that the leader issues with the
     member certificate at join and renewal.
   - External hosts get one through EST (`…/spire-exchange/host/<uuid>`).
   - The agent's trust bundle comes from Raft (`trust_bundle_path`,
     `rebootstrap_mode = "never"`).
6. **The cluster transport does not use SPIRE.** Raft and the member API
   keep ADR 0050's certificates, which gain the member's SPIFFE ID as a
   URI SAN. The leader election that places the SPIRE server must not
   depend on it.
7. **An `external` mode.** A customer's SPIRE can be the authority
   instead. Testudo then runs agents only and federates.

## Options not taken

| Option | Why not |
| --- | --- |
| Embed SPIRE in the Testudo binary | no supported library API; SPIRE's Go version, cgo SQLite and dependency tree would come with it |
| External SPIRE only | most appliance customers run none; Testudo's own components would have no identities |
| A server on every voter with PostgreSQL or MySQL | a second replicated store and a database on the appliance |
| A server on every voter, each with its own SQLite, one trust domain | servers of a trust domain must share entries and JWT keys; we would be working around SPIRE |
| A self-signed SPIRE CA | a failover with an empty datastore would mint a new root and invalidate every SVID |
| Chaining to ADR 0050's member authorities | they are path-length 0, and member trust should stay separate from workload trust |

## Consequences

- **Package size.** About 250 MiB of static binaries per image, carried
  in both A/B slots (ADR 0047).[^adr0047] Decided: it ships in the
  image, not as an optional extension.
- **Opt-in.** SPIFFE stays off until an operator enables it, on new and
  existing clusters alike.
- **Failover.**
  - All agents reattest after a failover; x509pop reattests without a
    restart.
  - Issued SVIDs stay valid, because every voter's identity authority is
    in the bundle.
  - Entries come back within one reconcile.
- **Quorum loss.** Without quorum there is no SPIRE server. Components
  keep their SVIDs until expiry (12 h); workloads keep theirs for 1 h by
  default. Enforcement fails closed after that.
- **Revocation.** Revoking a SPIRE CA goes through Testudo: retire the
  identity authority. SPIRE's own taint is unavailable with an
  UpstreamAuthority, except the upstream-authority RPCs.
- **New dependencies.** gRPC and protobuf (through go-spiffe and
  spire-api-sdk), and the spire-plugin-sdk for the plugin binary. Each
  gets a Technology concept and a licence row; all are Apache-2.0 or
  BSD-3.

## Open

- Whether the URI name constraint stays (PoC result).

TPM DevID attestation is not in the first release; x509pop comes
first.

# Citations

- `design`: [ADR 0051: SPIFFE and SPIRE in Testudo; the technical design](0051-spiffe-spire-design.md)
- `adr0050`: [ADR 0050: member keys and one authority per voter](0050-cluster-authorities.md)
- `adr0047`: [ADR 0047: appliance updates](0047-appliance-updates.md)
- `pki`: [Certificate authorities](https://github.com/dateo/testudo/blob/main/internal/pki/pki.go)
- `daemons`: [Managed daemons](https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go)
- `scaling`: [Scaling SPIRE](https://github.com/spiffe/spire/blob/v1.16.1/doc/scaling_spire.md)
- `spire-server`: [SPIRE Server reference (v1.16.1)](https://github.com/spiffe/spire/blob/v1.16.1/doc/spire_server.md)
- `upstreamproto`: [SPIRE UpstreamAuthority plugin interface](https://github.com/spiffe/spire-plugin-sdk/blob/v1.16.1/proto/spire/plugin/server/upstreamauthority/v1/upstreamauthority.proto)
- `x509pop`: [SPIRE x509pop node attestor](https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_x509pop.md)
- `x509svid`: [The X509-SVID standard](https://github.com/spiffe/spiffe/blob/main/standards/X509-SVID.md)
