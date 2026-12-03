---
type: Explanation
title: "VRRP and high availability"
description: "How two firewalls share addresses with VRRP, why connection state must be synchronised, and what split brain and fencing are."
status: draft
tags: [ha, vrrp, learning]
sources:
  - id: harender
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/render.go"
    title: "The HA renderer"
  - id: fence
    resource: "https://github.com/dateo/testudo/blob/main/internal/fence/fence.go"
    title: "Fencing"
  - id: rfc5798
    resource: "https://www.rfc-editor.org/rfc/rfc5798"
    title: "RFC 5798: VRRP version 3"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# VRRP and high availability

## The idea

Clients have one default gateway address. If the firewall that owns it
fails, the network stops. **VRRP** (Virtual Router Redundancy Protocol)
lets two or more routers share a **virtual address**: the master holds it
and sends advertisements; when they stop, the backup with the highest
priority takes the address over and announces it with a gratuitous ARP
(IPv4) or an unsolicited neighbour advertisement (IPv6).[^rfc5798]

## What else has to move

Moving the address is not enough for a stateful firewall:

- **Connections.** The backup has never seen the connections the master
  accepted; it would drop their packets as `invalid`. conntrackd copies
  the connection table to the partner continuously. See
  [connection tracking](connection-tracking.md).
- **Services.** DHCP leases, the resolver and the load balancer have to
  answer from the new active node, with the same leases and certificates.

## In Testudo

An HA pair is two nodes of a site with a dedicated sync link. The HA
renderer writes keepalived's VRRP instances (one per interface and
address family) and conntrackd's sync configuration.[^harender] Kea runs
its own hot-standby over the sync link, so leases move too. `preempt` off
(the default) leaves the addresses where they are when the preferred
node comes back, which saves one more failover.

## Split brain and fencing

If the two nodes cannot hear each other but both run, both claim the
address: **split brain**. Packets go to either, connections break. Two
defences:

- a dedicated sync link, so a broken LAN does not separate the pair;
- **fencing**: before taking over, power the other node off through its
  management controller (IPMI, Redfish) or a switched PDU.[^fence]

## HA is not the cluster

The pair shares traffic; the [cluster](consensus-and-quorum.md) shares
configuration. A pair can keep forwarding without a cluster majority, but
cannot take changes. See [cluster and HA](../architecture/cluster-and-ha.md) and
[Set up an HA pair](../operations/ha-pair.md).

# Citations

- `harender`: [The HA renderer](https://github.com/dateo/testudo/blob/main/internal/harender/render.go)
- `fence`: [Fencing](https://github.com/dateo/testudo/blob/main/internal/fence/fence.go)
- `rfc5798`: [RFC 5798: VRRP version 3](https://www.rfc-editor.org/rfc/rfc5798)

[^rfc5798]: RFC 5798: VRRP version 3
[^harender]: The HA renderer
[^fence]: Fencing
