---
type: How-to
title: "Cluster and high availability"
description: "System › Cluster & HA in the console: the cluster's status and members, flows across sites, sites and nodes, HA pairs, rollout policies and fence devices, and what a standalone node shows."
status: draft
tags: [user-guide, cluster, ha, raft, vrrp]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The Cluster & HA page"
  - id: kinds
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "Sites, nodes, HA pairs, rollout policies and fence devices"
  - id: confirm
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go"
    title: "Applying a change and its rollout"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Cluster and high availability

Several Testudo nodes can share one configuration. A **cluster**
replicates the configuration model to every member, so a rule written
at the head office also exists at the branch and the warehouse. An
**HA pair** makes two nodes of one site act as one router: one holds
the virtual addresses, the other takes them over when it fails, and
open connections survive the move. In the console this is **System ›
Cluster & HA**.[^page] The background is in
[cluster and HA](../architecture/cluster-and-ha.md); building one step
by step is in [Build a cluster of sites](../operations/build-a-cluster.md)
and [Set up an HA pair](../operations/ha-pair.md).

## The page

| Tab | What it is for |
| --- | --- |
| Cluster status | The members, who leads, whether each runs the newest configuration; tokens to join |
| Flows across sites | Connections seen at more than one member, and the path they took |
| Sites | The locations: voter, fabric endpoint, networks announced |
| Nodes | The appliances: site, cluster address, fabric index and uplinks |
| HA pairs | Two nodes of a site sharing virtual addresses |
| Rollout | Which member tries a change first, and how many may fail |
| Fence devices | How to power a failed node off |

## A node on its own

A node that is not in a cluster shows **This node runs alone** on
**Cluster status**: to join a cluster it has to be started with
`--cluster-raft` and `--cluster-api`, on addresses of the site mesh,
never on a WAN interface.[^page] Nothing is wrong with a standalone node;
most single-site firewalls run that way
([Do I need a cluster?](../faq/do-i-need-a-cluster.md)).

![Cluster status on fw-hq-01: This node runs alone, with the hint to start it with --cluster-raft and --cluster-api on the site mesh](images/cluster.png)

The other tabs still work: you can describe sites and nodes before the
cluster exists.

## Start a cluster or join one

Once a node is started with the cluster addresses, **Cluster status**
says it is ready for a cluster and offers two cards:[^page]

- **Start a cluster**: this node becomes the first member, and its
  configuration becomes the cluster's.
- **Join an existing cluster**: paste a join token from a member and
  click **Join**. The node has to be empty; it receives the cluster's
  configuration.

To make a token, on any member's **Cluster status** click **Token for a
voter** or **Token for a member without a vote**. A token is good once
and for 30 minutes.

## Read the cluster status

On a member, the page shows:

- a line with this member, the **leader**, the configuration record,
  and a change waiting for confirmation if there is one;
- the members' table: **Member**, **Role**, **Configuration** (*applied*,
  *not there yet*, *failed*, *differs* or *no report*), **Build** and
  **Address**;
- for an administrator: **Make voter**, **Take vote** and **Remove** per
  member, and **Hand over leadership**;
- **HA pair on this node** and **Fabric on this member**, when there is
  one.

Warnings in red say when this member cannot reach a majority, or when
the number of voters is even. Voters decide: keep three or five, at
three locations or more. Members without a vote receive the
configuration and do not count for the majority
([How many voters does a cluster need?](../faq/how-many-voters-does-a-cluster-need.md)).

**Remove** asks you to type the member's name. The member leaves, its
certificate is revoked, and it must join again with a new token.

## Describe sites and nodes

**Sites › Create site**: **Location**, the **Voting node** that breaks a
tie for the site, **Witness only** (votes but carries no traffic), and
for the site-to-site fabric the **Mesh endpoint**, **AS number**,
**Networks announced into the fabric** and **Hub**.[^kinds]

**Nodes › Create cluster node**: the **Site**, the **Hostname** as the
node reports it, the **Cluster address** on the site mesh, and optional
**Router ID** and **VRRP priority**. Under **HA**, the **Address on the
HA sync link**; under **Fabric**, a unique **Fabric index** (1 to 31)
and up to four **Uplinks**. The fabric public key is filled in by the
node itself.

## Make an HA pair

1. Give both nodes an **Address on the HA sync link**: a cable or VLAN
   between them that carries nothing else.
2. **HA pairs › Create HA pair** (its scope is the site).
3. **Nodes**: the two nodes. The first is preferred unless the nodes set
   their own VRRP priority.
4. **Virtual addresses**: one row per interface and address family, with
   a **Virtual router ID** unique on that segment.
5. **Sync link**: the interface between the nodes.
6. **Advertisement interval (ms)**: default 1000; the standby takes over
   after about three intervals.
7. **Take back when the preferred node returns**: off leaves the
   addresses where they are.
8. **Fencing**, so two halves of a split network never both answer:
   - **Witnesses**: addresses a node must reach to keep the virtual
     addresses, such as the upstream router;
   - **Need the cluster's majority**;
   - **Power the partner off on takeover**, which needs a fence device.
9. Apply, and confirm within 60 seconds.[^kinds]

Point routes, NAT and services at the virtual addresses, not at either
node's own address
([Do connections survive a failover?](../faq/do-connections-survive-a-failover-of-an-ha-pair.md)).

## Add a fence device

**Fence devices › Create fence device** powers one node off:[^kinds]

- **Node**: the node it switches off.
- **Type** *redfish*: the server's management controller (iDRAC, iLO,
  XCC). **Address**, **User**, a **Password** credential, optional
  **Redfish system** and **Controller authority (PEM)**.
- **Type** *agent*: a fence agent such as `fence_ipmilan` or
  `fence_apc_snmp`, with its **Agent options**.
- **Action**: *off* (the default) is confirmed before the takeover is
  called done; *reboot* is not.

Tick **Do not check the certificate** only for a controller with a
self-signed certificate on an isolated network.

**Check the power state** on a saved fence device asks the controller
whether its node is on: the test of the address and credentials. It
switches nothing.

**Fence the partner** on an HA pair with **Power the partner off on
takeover** is the manual way, for a partner that hangs. The node serving
the page powers its partner off through the partner's fence device, but
only if the partner does not answer; the same partner is not fenced
twice within a short hold time. You type the pair's name to confirm. It
needs `cluster:write`, and the audit log records who asked
(`ha.stonith_request`) next to the fencing itself (`ha.stonith`).

## Roll changes out carefully

A **Rollout policy** says how a change spreads: the **Canary node** (or
a member of the **Canary site**) applies it first, and **Members that
may fail** says how many members may fail to apply it before it is
taken back everywhere; 0 needs all.[^kinds] While the canary has not
applied a change, the change cannot be confirmed yet.[^confirm] In a
cluster every change waits for confirmation
([Changes and audit](changes-and-audit.md)).

## Flows across sites

**Flows across sites** asks every member for its flows when you open it
and lists connections seen at more than one member: **Connection**,
**Sites**, **Path**, **Bytes**, and where each member saw it (interface,
zone, fabric tunnel and NAT). The first line says which members
answered. **Refresh** asks again.[^page]

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| *This member cannot reach a majority* | Too many voters are down or cut off | Changes wait until the majority is back; traffic keeps flowing. See [Lost quorum](../operations/runbooks/quorum-lost.md) |
| A member's **Configuration** says *failed*, *differs* or *no report* | It could not apply a change, its running state drifted, or it is cut off | Check **System › Health** on that member; see [A site cut off from the cluster](../operations/runbooks/site-cut-off.md) |
| **Local override in force on this member** | A break-glass administrator made an emergency change while the member was cut off | Make the change again as a normal change if it should stay, then **Resolve: go back to the cluster's configuration** |
| Both nodes of a pair hold the virtual addresses | They cannot hear each other's VRRP advertisements | Add **Witnesses** or a fence device; see [HA daemons](../operations/runbooks/ha-daemons.md) |
| Two voters warning | Neither can lose the other | Add a third voter, a small witness is enough |

What happens to traffic during a split is in
[What happens to traffic when the cluster loses its majority?](../faq/what-happens-to-traffic-when-the-cluster-loses-its-majority.md)

## Related

- [Build a cluster of sites](../operations/build-a-cluster.md)
- [Set up an HA pair](../operations/ha-pair.md)
- [Lost quorum](../operations/runbooks/quorum-lost.md)
- [Site-to-site VPN](site-to-site-vpn.md)
- Feature reference: [Cluster & HA](../features/system/cluster-and-ha.md)

# Citations

- `page`: [The Cluster & HA page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)
- `kinds`: [Sites, nodes, HA pairs, rollout policies and fence devices](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)
- `confirm`: [Applying a change and its rollout](https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go)

[^page]: The Cluster & HA page
[^kinds]: Sites, nodes, HA pairs, rollout policies and fence devices
[^confirm]: Applying a change and its rollout
