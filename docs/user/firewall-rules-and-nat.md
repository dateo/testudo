---
type: How-to
title: "Firewall rules and NAT"
description: "Working with the packet filter in the console: zones, rules by zone pair, Which rule?, rule hits, NAT and port forwards, and what the warnings at the top of the page mean."
status: draft
tags: [user-guide, firewall, nat, rules, zones]
sources:
  - id: rules
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js"
    title: "The Firewall rules page"
  - id: render
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/"
    title: "Rendering the model into nftables"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Firewall rules and NAT

The firewall is the configuration model rendered into one nftables
table and loaded in one transaction.[^render] You never edit nftables by
hand: rules, zones, NAT and access grants are objects, and the kernel
follows them. In the console it is **Policy › Firewall rules** and
**Policy › NAT & port forwarding**. Background: [the firewall](../architecture/firewall.md).

## Zones

Every interface belongs to a **zone** (`lan`, `servers`, `dmz`, `guest`,
`vpn`, …) and every zone has a default action for what no rule allows.
Rules are written from one zone to another. Zones are on the **Zones**
tab.

## Rules

**Rules** shows the rules **by zone pair**: for each pair (`lan › servers`)
its rules in order, then *Everything else* with the zone's default.
**In order** shows one list by sequence; **Zone matrix** shows which zone
may reach which.[^rules]

![Firewall rules by zone pair: each rule with its source, destination, service, action and hits](images/firewall-rules.png)

A rule matches source and destination zones, addresses (literal, a host,
a host group, a country or a dynamic list), groups of users, services
and ports, and says **Allow**, **Block** or **Reject**. **Log** records
the packets it matches; **Hits** and **Lately** count them.

**New rule** and **+ after** create rules; **Similar** lists the rules
like one and offers to merge them. The wizards (for
example *Internet access for a zone…*) create a rule together with the
NAT and the objects it needs.

## Which rule?

**Which rule?** takes a source, a destination, a port and a protocol and
shows which rule decides, with the zones it found. It answers "why can't
this laptop reach the ERP?" without reading the whole list.

## The notes at the top

- **Pending: applying the rules again**: the kernel does not hold the
  model's rules (after a reboot or a change by hand), and Testudo loads
  them again.
- **The rules are not applied on this node**: the engine could not load
  them; the last rules that loaded stay active, and the note shows the
  engine's error.
- **No default rules**: there is no firewall policy object yet, so
  traffic no rule decides is allowed.

## NAT and port forwarding

**NAT & port forwarding** lists the published services with their packet
counts: **masquerade** and **source NAT** for outgoing traffic, **port
forwards** (destination NAT) for servers reached from outside, and
**one-to-one** NAT. A port forward that names a host follows the host
when its address changes.

![NAT & port forwarding: the office's masquerade and two published HTTPS services](images/nat.png)

**Port forward…** opens a wizard that makes the NAT rule and the filter
rule that lets the traffic in.

## Related

- [Publish a server](../how-to/publish-a-server.md)
- [Give a zone internet access](../how-to/give-a-zone-internet-access.md)
- [Can I edit the nftables rules by hand?](../faq/can-i-edit-the-nftables-rules-by-hand.md)
- [Why does my forward not work from inside?](../faq/why-does-my-forward-not-work-from-inside.md)

# Citations

- `rules`: [The Firewall rules page](https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js)
- `render`: [Rendering the model into nftables](https://github.com/dateo/testudo/blob/main/internal/fwrender/)

[^rules]: The Firewall rules page
[^render]: Rendering the model into nftables
