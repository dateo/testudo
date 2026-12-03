---
type: Explanation
title: "Zones and policies"
description: "Why a firewall groups interfaces into zones, how rules between zones are evaluated, and what default-deny means in Testudo."
status: draft
tags: [firewall, zones, learning]
sources:
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
  - id: golden
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft"
    title: "A rendered ruleset (golden file)"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Zones and policies

## The idea

A firewall sits between networks of different trust: the internet, the
office LAN, guests, servers, VPN users. Writing rules per interface
quickly gets out of hand, because a network may have several interfaces
(two LAN ports, a VLAN, a tunnel) and an interface may change. A **zone**
names a level of trust and collects the interfaces that belong to it.
Rules then say "from zone LAN to zone WAN, allow HTTPS" and stay true
when an interface is added.

## In Testudo

- A zone is a model object; the interfaces of the model name their zone.
  The renderer turns each zone into an nftables set of interface names
  (`z_lan_…`), and rules match on those sets.[^fwrender][^golden]
- Each zone has a **default action** for traffic that no rule accepts.
  Zones that wizards make drop by default.
- Traffic between two interfaces of the same zone is accepted by a rule
  of its own (`intra-zone`), unless the zone says otherwise.
- The WAN zone gets an **anti-spoof** rule: a packet whose source address
  would not be routed back out of the interface it came in on is dropped.
- Rules are ordered by their sequence number and evaluated top to bottom;
  the first that matches decides.

## Default-deny

With **default-deny**, the input and forward chains drop whatever no rule
accepts. Testudo always keeps these open, whatever the policy says:
established and related connections, loopback, ICMP, SSH, the console's
port and, on a cluster member, its raft and member-API ports. Turning
default-deny on is a change like any other: it applies at once and rolls
back after 60 seconds unless confirmed. See [the firewall](../architecture/firewall.md).

## Things to keep in mind

- A zone is about *where* a packet is, not *who* sent it. For who, use
  hosts, groups and users in rules, or [network access control](8021x-and-eap.md).
- Rules are stateful: the reply to an accepted connection is accepted by
  the first rule of every chain, see [connection tracking](connection-tracking.md).

Related: [Firewall rules](../features/policy/firewall-rules.md),
[How a packet crosses Testudo](../tutorials/how-a-packet-crosses-testudo.md).

# Citations

- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `golden`: [A rendered ruleset (golden file)](https://github.com/dateo/testudo/blob/main/internal/fwrender/testdata/site.nft)

[^fwrender]: The firewall renderer
[^golden]: A rendered ruleset (golden file)
