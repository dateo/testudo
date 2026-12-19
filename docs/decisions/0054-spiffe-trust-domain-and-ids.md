---
type: Architecture Decision
title: "ADR: One trust domain per cluster, and the SPIFFE ID schema"
description: "Each Testudo cluster is one SPIFFE trust domain named once at init after a DNS name the organisation controls, sites share it, separate clusters and customer deployments federate, and SPIFFE IDs carry only fixed words and model UUIDs in reserved trees for nodes, components, agents and attestation credentials, with operator workloads under /workload and no IDs for people."
status: draft
tags: [spiffe, identity, federation, decisions]
sources:
  - id: design
    resource: "0051-spiffe-spire-design.md"
    title: "ADR 0051: SPIFFE and SPIRE in Testudo; the technical design"
  - id: adr0052
    resource: "0052-spire-on-the-appliance.md"
    title: "ADR 0052: SPIRE on the appliance"
  - id: spiffe-id
    resource: "https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE-ID.md"
    title: "The SPIFFE ID standard"
  - id: spire-changelog
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md"
    title: "SPIRE changelog"
  - id: x509pop
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_x509pop.md"
    title: "SPIRE x509pop node attestor"
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# ADR: One trust domain per cluster, and the SPIFFE ID schema

Status: **proposed 2026-12-19.** It is part of the SPIFFE and SPIRE
design, [ADR 0051](0051-spiffe-spire-design.md) §2.[^design]

## Why

SPIFFE IDs end up in:
- certificates;
- policy;
- logs;
- federation partners' configuration;
- customers' service meshes.

A schema that encodes something mutable (a site, a name, a role) forces
re-issuing and re-writing policy when that thing changes. A trust domain
boundary drawn in the wrong place forces either federation inside one
cluster or one blast radius across clusters that should be separate.

## Decisions

### 1. One trust domain per cluster

- **Naming.** The trust domain is set at `cluster init` from a DNS name
  the organisation controls (`fw.example.com`). The syntax is the
  standard's lowercase `[a-z0-9.-_]`.[^spiffe-id] It is stored in
  `spiffe_settings.trust_domain` and read-only afterwards.
- **Default.** Without a name it is `<cluster-uuid>.testudo.invalid`,
  with a console warning. Testudo never guesses one from a hostname.
- **Sites share the trust domain.** A site is a scope of the model and
  the permission language. One Raft log is one authority of truth, and
  its voters' identity authorities form one bundle (ADR 0052).[^adr0052]
- **Federation boundary.** Separate clusters are separate trust domains
  and federate. So are customers' SPIRE, Kubernetes and mesh
  deployments.
- **Renaming** a trust domain means a new one and a migration that
  re-issues everything. It is not an edit.

### 2. The ID schema

IDs carry only fixed words and model UUIDs.

| Tree | IDs | Issued by |
| --- | --- | --- |
| `/testudo/node/<node-uuid>` | a cluster member | ADR 0050's member authority (URI SAN on the member certificate) |
| `/testudo/node/<node-uuid>/<component>` | `core`, `proxy`, `ipsec`, `radius`, `guacd` | SPIRE |
| `/spire-exchange/node/<node-uuid>`, `/spire-exchange/host/<host-uuid>` | attestation credentials for x509pop in `spiffe` mode | identity authority, at join or through EST |
| `/spire/agent/x509pop/node/<node-uuid>`, `/spire/agent/x509pop/host/<host-uuid>` | SPIRE agents (SPIRE 1.16 requires agent IDs under `/spire/agent`)[^spire-changelog] | SPIRE (x509pop trims the exchange prefix)[^x509pop] |
| `/spire/server` | the SPIRE server | SPIRE |
| `/workload/<segments>` | workloads the operator defines; up to eight segments of `[a-zA-Z0-9.-_]` | SPIRE |
| `/device/<mobile_device-uuid>` | paired phones, later and optional | identity authority |

**Rules:**
- `/testudo`, `/spire` and `/spire-exchange` are reserved; the model
  refuses workload paths there.
- Components without a TLS peer get no ID: the privileged helper
  (indistinguishable from the core and reached only over an inherited
  socket), the in-process collectors, FRR, Suricata, Kea, Unbound,
  hostapd, keepalived and the WireGuard interface.
- **People get no SPIFFE ID.** They keep their sign-in, second factor
  and sessions. A JWT-SVID never stands for a person.
- **Policy matches IDs** exactly or by a prefix ending in `/*`, always
  inside one named trust domain. A matcher never spans trust domains.

### 3. Federated IDs in policy

- A federated trust domain is a `trust_domain` object.
- Its workloads appear in policy only through `workload_identity`
  matchers bound to it. The console shows the trust domain as part of
  every such identity.
- A federated domain can mint any ID within itself. What its IDs may do
  is only what the matchers grant.

## Options not taken

| Option | Why not |
| --- | --- |
| One trust domain per site | federation inside one cluster, one Raft log behind several roots, and sites can move nodes |
| One global trust domain across clusters (one root shared) | X.509 path validation does not constrain URI SANs; any cluster could mint another's IDs |
| Names or sites in IDs (`/site/berlin/fw1/core`) | a rename or a move would re-issue and break policy and partner configuration |
| SPIFFE IDs for people | SPIFFE is workload identity; people have stronger, interactive proof (MFA, posture) that an SVID would bypass |

## Consequences

- Policy, logs and partners see stable IDs. The console resolves UUIDs to
  names.
- A cluster's trust domain name is decided once. The init dialog asks
  for it and explains why.
- Federation is the only way two clusters trust each other's IDs.

# Citations

- `design`: [ADR 0051: SPIFFE and SPIRE in Testudo; the technical design](0051-spiffe-spire-design.md)
- `adr0052`: [ADR 0052: SPIRE on the appliance](0052-spire-on-the-appliance.md)
- `spiffe-id`: [The SPIFFE ID standard](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE-ID.md)
- `spire-changelog`: [SPIRE changelog](https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md)
- `x509pop`: [SPIRE x509pop node attestor](https://github.com/spiffe/spire/blob/v1.16.1/doc/plugin_server_nodeattestor_x509pop.md)
