---
type: Tutorial
title: "How a packet crosses Testudo"
description: "Follow one connection from the network driver through early drop, NAT, connection tracking, the filter and the IPS to the way out, and see what Testudo records on the way."
status: draft
tags: [learning-path, firewall, packet-path]
sources:
  - id: golden
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft"
    title: "A rendered ruleset (golden file)"
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
  - id: xdp
    resource: "https://github.com/dateo/testudo/blob/main/internal/xdp/xdp.go"
    title: "XDP early drop"
  - id: nflog
    resource: "https://github.com/dateo/testudo/blob/main/internal/nflog/"
    title: "Logged packets"
  - id: nfhooks
    resource: "https://wiki.nftables.org/wiki-nftables/index.php/Netfilter_hooks"
    title: "Netfilter hooks"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# How a packet crosses Testudo

**Prerequisites:** [Networking basics for Testudo](networking-basics.md);
[Zones and policies](../explanations/zones-and-policies.md),
[Connection tracking](../explanations/connection-tracking.md) and
[Network address translation](../explanations/nat.md).
**At the end** you can say, for any packet, which part of Testudo
decided about it and where to look.

The example: a client on the internet opens HTTPS to `203.0.113.5:443`,
which a port forward sends to the server `192.0.2.10:8443` in the LAN.
The rules quoted are from a rendered ruleset in Testudo's tests.[^golden]

```mermaid
flowchart LR
  NIC[Network driver] --> XDP{XDP early drop}
  XDP -- listed source --> D1[dropped]
  XDP --> PRE[prerouting: DNAT]
  PRE --> RT{routing decision}
  RT -- to the firewall --> IN[input chain]
  RT -- through --> FWD[forward chain]
  FWD -- no rule accepts --> D2[dropped and logged]
  FWD --> IPS[ips chain: queue to Suricata]
  IPS --> POST[postrouting: SNAT, masquerade]
  POST --> OUT[out]
```

**In words:** the network driver hands the packet to XDP, which drops
sources of threat lists. Destination NAT in prerouting rewrites the
destination. The routing decision sends the packet to the firewall
itself (the input chain) or through it (the forward chain). The forward
chain accepts or drops; an accepted packet of an inspected zone is queued
to the IPS. Source NAT in postrouting rewrites the source on the way out.

## 1. The driver: XDP

If the uplink has an early-drop filter, an XDP program checks the source
against the threat lists before the kernel builds a socket buffer.[^xdp]
A listed source ends here, cheaply.

## 2. prerouting: destination NAT

The nat chain on the prerouting hook (priority `dstnat`) matches the port
forward and rewrites the destination:[^nfhooks]

```text
iifname @z_wan_000000 ip daddr 203.0.113.5 meta l4proto tcp th dport 443 counter dnat ip to 192.0.2.10:8443
```

Connection tracking records the connection and the translation.

## 3. The routing decision

The new destination is in the LAN, so the packet goes **through** the
firewall: the forward chain. A packet for the firewall itself (the
console, SSH, DNS on the node) would take the input chain.

## 4. forward: the filter

The chain's policy is `drop`. In order:[^golden]

1. `ct state established,related accept`: later packets of this
   connection stop here.
2. `ct state invalid drop`.
3. Anti-spoof on the WAN zone: a source that would not be routed back out
   of its interface is dropped.
4. `ct status dnat accept`: what a port forward translated is let in
   (the forward's own filter rule says who may).
5. Blocklists (threat aliases), then the rules in sequence order, each
   with its object's ID as the comment.
6. Intra-zone traffic, then the drop, logged at 10 per second with the
   prefix `t:drop:forward`.

## 5. The IPS

If the LAN or WAN zone is inspected, a second chain on the same hook
(priority `filter + 10`) queues the accepted packet to Suricata, which
returns its verdict.[^fwrender] See [Intrusion detection and prevention](../explanations/ids-and-ips.md).

## 6. postrouting: source NAT

On the way out, the nat chain on postrouting (priority `srcnat`)
masquerades LAN sources leaving through the WAN. For our example only
hairpin traffic (a LAN client using the public address) is masqueraded.

## What Testudo records

- **Counters** of every rule, by object ID, on the rule's page.
- **Early drops** of XDP, counted per list, on the list's page under
  Objects › Dynamic lists › External data.
- **Logged packets** (rules with logging on, the policy's drops) through
  NFLOG group 7 into the logs.[^nflog]
- **Flows** from connection tracking and capture, resolved to device,
  host and user: see [Flows](../explanations/flows.md).

## Try it

On a test node, `nft list table inet testudo` shows the same chains;
`conntrack -L -p tcp --dport 443` shows the translated connection.

**Next path:** [From discovery to policy](from-discovery-to-policy.md).

# Citations

- `golden`: [A rendered ruleset (golden file)](https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft)
- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `xdp`: [XDP early drop](https://github.com/dateo/testudo/blob/main/internal/xdp/xdp.go)
- `nflog`: [Logged packets](https://github.com/dateo/testudo/blob/main/internal/nflog/)
- `nfhooks`: [Netfilter hooks](https://wiki.nftables.org/wiki-nftables/index.php/Netfilter_hooks)

[^golden]: A rendered ruleset (golden file)
[^xdp]: XDP early drop
[^nfhooks]: Netfilter hooks
[^fwrender]: The firewall renderer
[^nflog]: Logged packets
