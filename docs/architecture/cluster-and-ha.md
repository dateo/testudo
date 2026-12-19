---
type: Architecture
title: "Cluster and high availability"
description: "Members replicate the control plane with Raft; an HA pair shares a site's virtual addresses with keepalived and its connections with conntrackd; sites are joined by the WireGuard fabric."
status: draft
tags: [cluster, ha, raft, fabric]
sources:
  - id: cluster
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/manager.go"
    title: "Package cluster"
  - id: adr2
    resource: "../decisions/0002-raft-library.md"
    title: "ADR 0002: hashicorp/raft for the control-plane log"
  - id: adr4
    resource: "../decisions/0004-ha-pairs-as-raft-members.md"
    title: "ADR 0004: HA pairs as Raft members"
  - id: confapply
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/cluster.go"
    title: "Applying in a cluster"
  - id: nat
    resource: "../decisions/0048-nat-traversal.md"
    title: "ADR 0048: NAT traversal"
  - id: adr50
    resource: "../decisions/0050-cluster-authorities.md"
    title: "ADR 0050: Member keys and one authority per voter"
  - id: adr51
    resource: "../decisions/0051-sign-ins-the-leader-proves.md"
    title: "ADR 0051: Sign-ins the leader proves"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Cluster and high availability

Three things are kept apart: what is **agreed** (the control plane),
what **fails over** (a site's addresses and connections), and what
**connects sites** (the fabric).

```mermaid
flowchart TB
  subgraph Control plane: Raft
    L[Leader] --- M1[Member] --- M2[Member]
  end
  subgraph Site A: HA pair
    A1[fw1 active] -- keepalived VRRP,<br/>conntrackd sync --- A2[fw2 standby]
  end
  subgraph Site B
    B1[fw3]
  end
  A1 -- WireGuard fabric,<br/>BGP over it --- B1
  L -. model, change sets, rollout,<br/>sealed secrets .-> A1 & A2 & B1
```

**In words:** every member takes part in the Raft group. Raft replicates
the model, change sets, the state of a rollout, sealed secrets and who
the members are. Packets, sessions and flow records never go through it.
Within a site, two members can form an HA pair:

- keepalived moves the virtual addresses with VRRP;
- conntrackd keeps the connection table in step, so connections survive
  a failover. Connections that end on a node itself (to its own
  addresses, loopback or the sync link) stay out of the sync and out of
  the flush of the kernel's table a minute after the node steps back,
  so its SSH, console and BGP sessions keep running.

Between sites, the members build a WireGuard mesh, the fabric, and route
over it with BGP.
Behind NAT, each node probes its tunnels' ports against members that
reach it and asks them over the member API what they saw
(`/cluster/v1/fabric-probe`): the NAT's mapping and kind, shown in the
fabric card. A pair without a handshake agrees a start time over the
member API (`/cluster/v1/fabric-punch`) and punches through with those
mappings; the helper sets only the peer's endpoint. Sites with no direct
tunnel reach each other through a third site (transit).[^nat]

# The control plane

The configuration store is Raft's state machine.[^cluster] A write is
prepared on the leader, agreed on and applied by every member, and an
object's version is the same number everywhere. A member that does not
lead passes a change on to the leader with who is asking. The leader
resolves that identity again before it decides, and takes the member's
own name from its certificate:

- a login and an API token are looked up again in the leader's model;
- the system actor (a member's own engine) gets write on access grants,
  users, network access endpoints and device certificates only, and may
  reach only their endpoints and the confirmation;
- a member's break-glass account reaches only what is scoped to that
  member's node. For anything else, sign in on the leader, or use the
  local override while the cluster is out of reach.

- **Upgrades.** Every log entry names its type and format version. The
  leader proposes a command only when every voter can apply it, so mixed
  builds during an upgrade never guess.[^cluster]
- **Library.** Raft is [hashicorp/raft](../decisions/0002-raft-library.md)
  with a BoltDB log.[^adr2]
- **Pairs.** An HA pair counts in the quorum as described in ADR 0004.[^adr4]
- **What a member proposes.** A member that does not lead proposes
  through the member API only its own reports and announcements, and
  secrets. It may create a secret the cluster does not have yet. It may
  change or delete an existing one only when it is something the member
  keeps for the people who use it: sessions, phone pairings,
  preferences, second factors and passwords. The cluster's own entries,
  every other existing secret and join tokens are the leader's.

# Trust between members

Members talk to each other over mutual TLS, on the Raft transport and on
the member API. What a member trusts is replicated state:[^adr50]

- **One authority per voter.** Each voter signs with an authority of its
  own, whose key never leaves it. The trust bundle, the voters'
  authority certificates, travels in the log. A voter signs with its
  authority only once every member has announced that it trusts it.
- **Keys on record.** The leader records the key of every certificate it
  signs. A certificate from the cluster's first authority or from a
  retiring one counts only for a current member and only with its
  recorded key, so a copy of such an authority's key makes nothing any
  member accepts.
- **Leaving.** A voter that is removed or demoted retires its authority:
  trusted, signing nothing, until no member's certificate is from it.
- **Upgrades.** A cluster made before moves once every member runs a
  build that knows the bundle: the voters add their authorities, every
  member renews, and the first authority and its key leave every member.
- **Sign-ins.** The leader checks every sign-in and records its
  session; a member passes sign-ins on, and passes a change on with the
  request's own credential, which the leader checks itself. A member
  writes sessions only in its own namespace, good on that member only,
  and nothing that decides how someone signs in. **The protection applies
  once every member runs this build: upgrade all members promptly.** The
  cluster status shows which member holds the move back, and an
  administrator can move without it (`testudo cluster move-sign-ins` on
  the leader, or the cluster screen). At the move everyone signs in once
  more; the cluster stays moved, and a node of an older build no longer
  joins or takes part.[^adr51]

# Applying in a cluster

A change is committed once and applied by every member itself:[^confapply]

1. The pending confirmation travels in the same log entry as the
   change, so whoever leads when the deadline passes can roll back.
2. One member is the **canary** (the leader, or the one the rollout
   policy names). It applies first, and the others follow once it is
   healthy.
3. Every member reports how applying went. More failures than the policy
   allows roll the change back for everyone.

# Failover of a pair

The active member holds the virtual addresses. The standby keeps the
same configuration and the same connection table. The services handle a
failover in their own ways:

- **DHCP** runs on both members, with Kea's HA hook.
- **The resolver** binds the virtual addresses before the member holds
  them (`ip-freebind`).
- **NAC:** FreeRADIUS answers on the pair's shared address from the
  active member.

Fencing (Redfish and fence agents) keeps a member that lost contact from
holding the addresses twice.

# Citations

- `cluster`: [Package cluster](https://github.com/dateo/testudo/blob/main/internal/cluster/manager.go)
- `adr2`: [ADR 0002: hashicorp/raft for the control-plane log](../decisions/0002-raft-library.md)
- `adr4`: [ADR 0004: HA pairs as Raft members](../decisions/0004-ha-pairs-as-raft-members.md)
- `confapply`: [Applying in a cluster](https://github.com/dateo/testudo/blob/main/internal/confapply/cluster.go)
- `nat`: [ADR 0048: NAT traversal](../decisions/0048-nat-traversal.md)
- `adr50`: [ADR 0050: Member keys and one authority per voter](../decisions/0050-cluster-authorities.md)
- `adr51`: [ADR 0051: Sign-ins the leader proves](../decisions/0051-sign-ins-the-leader-proves.md)

[^cluster]: Package cluster
[^adr2]: ADR 0002: hashicorp/raft for the control-plane log
[^adr4]: ADR 0004: HA pairs as Raft members
[^confapply]: Applying in a cluster
[^nat]: ADR 0048: NAT traversal
[^adr50]: ADR 0050: Member keys and one authority per voter
[^adr51]: ADR 0051: Sign-ins the leader proves
