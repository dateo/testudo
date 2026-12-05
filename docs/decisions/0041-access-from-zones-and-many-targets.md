---
type: Architecture Decision
title: "ADR: access from zones, many targets, filtered bridges"
description: "Privileged access reaches several hosts, host groups, aliases and networks as one resource, may be used from the devices Testudo ties to a person in chosen zones instead of only their VPN, and the firewall can filter between the ports of a bridge so that rules also hold between hosts on one segment."
status: stable
tags: [pam, access, ztna, firewall, bridge]
timestamp: "2026-12-06T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-06T00:00:00Z }
---

# ADR: access from zones, many targets, filtered bridges

Status: **accepted 2026-12-06**. It extends
[privileged access](../user/privileged-access.md),
[ADR 0040](0040-pam-one-resource-at-a-time.md) (one resource at a time) and
the [firewall](../firewall.md).

## Why

Access policies opened one address or network, and only to a person's
WireGuard devices. That covered remote access, but not:

- a person at their desk in one zone, who needs a server in another zone
  or in the same zone;
- a resource that is several hosts, for example a database tier.

Two hosts on one segment also talk past the firewall, so a rule between
them was accepted but never held.

## Decisions

1. **More targets.** A network resource names more targets: hosts, host
   groups, aliases, and typed addresses or networks (`targets`). It is
   reached directly. Names and virtual addresses stand for one target,
   so a resource with more targets has neither. It is still one network
   for ADR 0040: a grant opens all its targets together.
   - The firewall matches the targets like a filter rule's destination:
     static content in one set, run-time sets (hosts that follow DNS
     names, dynamic aliases) by reference.
   - Connections are cut, counted and recorded at each target's address
     or network, resolved from the model and the run-time sets.
2. **Used from zones.** A policy's **Used from zones** (`from_zones`)
   names where its access may be used from. Empty keeps the old rule:
   the people's WireGuard peers only. With zones, the source is every
   device Testudo ties to the person now (802.1X and RADIUS accounting,
   the captive portal, WireGuard peers), arriving from those zones.
   - A device with no known user never matches.
   - The firewall uses the person's identity set, which the engine
     fills.
   - A grant uses its policy's zones; a break-glass grant stays on the VPN.
   - A grant used from zones needs no WireGuard peer. Its connections
     are cut at the devices tied to the person at that moment.
3. **Filter between ports.** A bridge marked **Filter between ports**
   (`filter_ports`) hands the IP traffic between its ports to the packet
   filter, through `br_netfilter` for that bridge alone
   (`IFLA_BR_NF_CALL_IPTABLES`, `_IP6TABLES`).
   - The traffic meets the one table `inet testudo` like other forwarded
     traffic: from the bridge's zone to the same zone. The zone's
     **Allow traffic inside the zone** and the rules decide.
   - Neighbour and router discovery between the bridge's hosts always
     passes, so IPv6 keeps working.
   - The helper loads `br_netfilter` when it is missing, and then switches
     its global settings off, so other bridges are not filtered. If
     something else loaded the module first (a container runtime), its
     settings stay.

## Consequences

- One table, one model: nothing is filtered outside `inet testudo`. A
  second table in the bridge family was considered and refused.
- Hosts behind another switch on one bridge port still reach each other
  there. They need a VLAN of their own, or client isolation on Wi-Fi.
- The resolver answers resource names on the VPN interfaces only. Access
  used from zones reaches targets by their addresses.
- A container runtime that turned the module's global settings on hands
  every bridge to the filter, as it did before this decision.
- `TestAccessResourceTargets`, `TestAccessUsedFromZones`,
  `TestBridgeFilterPorts` (rendering), `TestResourceTargets`,
  `TestPeerIPsFromZones` (engine), `TestAccessResourceRules` (model) and
  the capture filter test hold the rules.
