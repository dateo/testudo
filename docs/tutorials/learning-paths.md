---
type: Overview
title: "Learning paths"
description: "The tutorials in the order to take them, what each needs first and which explanations it builds on."
status: draft
tags: [learning-path]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Learning paths

Each tutorial names its prerequisites at the top and ends with questions
to check yourself. Take them in this order; the explanations are the
background they build on.

| # | Tutorial | Needs first | Builds on |
| --- | --- | --- | --- |
| 1 | [Networking basics for Testudo](networking-basics.md) | nothing | [routing](../explanations/routing-bgp-ospf.md), [DHCP](../explanations/dhcp-and-slaac.md), [DNS](../explanations/dns.md), [zones](../explanations/zones-and-policies.md), [conntrack](../explanations/connection-tracking.md), [NAT](../explanations/nat.md) |
| 2 | [How a packet crosses Testudo](how-a-packet-crosses-testudo.md) | 1 | [IDS and IPS](../explanations/ids-and-ips.md), [flows](../explanations/flows.md) |
| 3 | [From discovery to policy](from-discovery-to-policy.md) | 1 | [DHCP](../explanations/dhcp-and-slaac.md), [DNS](../explanations/dns.md) |
| 4 | [Reading flows and anomalies](reading-flows-and-anomalies.md) | 2 | [flows](../explanations/flows.md) |
| 5 | [Network access with 802.1X](network-access-with-8021x.md) | 1 | [802.1X and EAP](../explanations/8021x-and-eap.md), [zones](../explanations/zones-and-policies.md) |

For running a cluster, read [consensus and quorum](../explanations/consensus-and-quorum.md)
and [VRRP and high availability](../explanations/vrrp-and-ha.md) before
[Build a cluster of sites](../operations/build-a-cluster.md); for VPNs,
[WireGuard and IPsec](../explanations/vpns-wireguard-and-ipsec.md) before the
[VPN how-tos](../how-to/index.md).
