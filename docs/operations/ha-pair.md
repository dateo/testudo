---
type: How-to
title: "Set up an HA pair"
description: "Configure two firewalls of a site as active and standby: virtual addresses with VRRP, sessions with conntrackd, and how a failover behaves."
status: draft
tags: [ha, vrrp]
sources:
  - id: harender
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/render.go"
    title: "The HA renderer"
  - id: cluster
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/cluster.go"
    title: "Voter failover"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Set up an HA pair

An HA pair is two nodes of one site: one active, one standby. They share
virtual addresses ([keepalived](../technologies/daemons/keepalived.md))
and their connection-tracking state ([conntrackd](../technologies/daemons/conntrack-tools.md)).[^harender]

## Steps

1. Give both nodes of the site a `sync_address` on a dedicated link (a
   cable between the two, or its own VLAN).
2. In System › [Cluster & HA](../features/system/cluster-and-ha.md), create an HA
   pair: both nodes (the first is preferred), the sync interface, and one
   VRRP instance per interface and address family with the service
   addresses. Leave `preempt` off unless you want the addresses back on
   the preferred node whenever it returns.
3. Apply and confirm. The cluster overview shows which node is active and
   whether keepalived and conntrackd run on each.

Routes, NAT and services that clients reach should use the virtual
addresses. Certificates the load balancer obtains by ACME are ordered by
the node with the addresses and copied to its partner, so HTTPS stays
valid through a failover.

## Test a failover

In a maintenance window, stop the active node (`systemctl stop testudo`)
and watch the addresses move; connections continue.

## Votes in a pair

If the pair's voter is unreachable for 30 seconds and the voters that are
left are still a majority (the other sites' voters, or a witness), the
cluster gives the site's vote to the partner, and the audit log says
`cluster_voter_failover`. The old voter comes back as a non-voter.[^cluster]

A cluster that is one pair and nothing else has one voter. When that node
fails, the partner still takes over the traffic: the virtual addresses,
the connections and the leases move. What it cannot do alone is decide:
the model takes no change (the API answers 503) until the voter is back.
For changes during a failure, add a third node as a witness voter; if the
voter is lost for good, see [Lost quorum](runbooks/quorum-lost.md).

# Citations

- `harender`: [The HA renderer](https://github.com/dateo/testudo/blob/main/internal/harender/render.go)
- `cluster`: [Voter failover](https://github.com/dateo/testudo/blob/main/internal/engine/cluster.go)

[^harender]: The HA renderer
[^cluster]: Voter failover
