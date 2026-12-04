---
type: How-to
title: "Firewall rules and NAT"
description: "Working with the packet filter in the console: the firewall overview, zones, rules by zone pair, Which rule?, rule hits, NAT and port forwards, and what the notes at the top of the page mean."
status: draft
tags: [user-guide, firewall, nat, rules, zones]
sources:
  - id: rules
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js"
    title: "The Firewall rules page"
  - id: render
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/"
    title: "Rendering the model into nftables"
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "Zones, filter rules and NAT rules in the model"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Firewall rules and NAT

The firewall is the configuration model rendered into one nftables
table and loaded in one transaction.[^render] You never edit nftables by
hand: rules, zones, NAT and access grants are objects, and the kernel
follows them. In the console it is **Policy › Firewall rules** and
**Policy › NAT & port forwarding**. Background: [the firewall](../architecture/firewall.md).

## The page

**Policy › Firewall rules** has these tabs:

| Tab | What it is for |
| --- | --- |
| **Overview** | Allowed and blocked connections, the rules applied, rule hygiene, top rules and top blocked sources |
| **Rules** | The rules by zone pair, in order, or as a zone matrix; **Which rule?** |
| **Zones** | The zones and what happens to traffic no rule decides |
| **Policy sets**, **Set placements** | Rules written once and placed in several places; editing the set updates every placement |

The **Overview** counts what was allowed and blocked in the chosen range,
how many rules are applied, and **Rule hygiene**: rules worth a look
because they never matched, allow any service from anywhere, or have no
description. **Open the rule** goes straight to one.

![Firewall overview: allowed and blocked, rules applied, rule hygiene and the rules worth a look](images/firewall-overview.png)

## Zones

Every interface belongs to a **zone** (`lan`, `servers`, `dmz`, `guest`,
`vpn`, …). Rules are written from one zone to another. A zone's
**Default action** applies to traffic entering from it that no rule
matches; **Allow traffic inside the zone** lets traffic between its
interfaces through without a rule; **Reverse-path check** drops packets
whose source would not be routed back out the interface they came in
on.[^model]

![Zones: Brightwater's zones, each blocking by default, with how many objects use them](images/firewall-zones.png)

To add a zone: on **Zones**, click **Create zone**, give its name and
**Default action**, and click **Apply**. Then put interfaces in it
([Interfaces and DHCP](interfaces-and-dhcp.md)).

## Read the rules

**Rules** shows the rules **By zone pair**: for each pair (`lan › servers`)
its rules in order, then *Everything else* with the zone's default.
**In order** shows one list by sequence; **Zone matrix** shows which zone
may reach which. **All traffic**, **Through**, **To this firewall** and
**From this firewall** narrow the list.[^rules]

![Firewall rules by zone pair: each rule with its source, destination, service, action and hits](images/firewall-rules.png)

A rule matches source and destination zones, interfaces, addresses
(literal, a host, a host group, a country or a dynamic list), users and
groups, services and ports, and says **Allow**, **Block** or **Reject**.
**Log matches** records the packets it matches; **Hits** and **Lately**
count them. A rule can **End** at a set time.

## Add a rule

1. On **Rules**, click **New rule**, **Add rule here** on a zone pair, or
   **+ after** on a rule.
2. Pick the **From zones** and **To zones**, the addresses or users, the
   **Services** and the **Action**.
3. Click **Apply**. The rule applies with the 60 s confirmation
   ([Getting started](getting-started.md)).

**Similar** lists the rules like one and offers to merge them. The
wizards (**Internet access for a zone…**) create a rule together with
the NAT and the objects it needs. **Settings** holds the firewall
defaults (default action, established and invalid, ICMP, management
ports, timeouts, hardening).

## Find which rule decides

1. On **Rules**, fill in **Which rule?**: source address, destination
   address, port and protocol; optionally the zones.
2. Click **Find**.

It names the rule that decides (or the zone's default), why it matches,
a NAT rule that translates first, and rules before it that match under a
condition; the rule is highlighted in the list.[^rules] It answers "why
can't this laptop reach the ERP?" without reading the whole list.

## Publish a server: port forwarding

**NAT & port forwarding** lists the NAT rules with their packet counts:
**Source NAT** and **Source NAT (interface address)** (masquerade) for
outgoing traffic, **Port forward (destination NAT)** for servers reached
from outside, and **One-to-one NAT**. A port forward that names a host
follows the host when its address changes.

![NAT & port forwarding: the office's masquerade and two published HTTPS services](images/nat.png)

1. Click **Port forward…**.
2. Give the public port and protocol, the server inside and who may
   reach it.
3. Click through to apply. The wizard makes the NAT rule and the filter
   rule that lets the traffic in, with **NAT reflection** on so the
   forward works from inside too.

## Troubleshooting

The notes at the top of **Rules** say what the kernel holds:

| Note | Meaning | What to do |
| --- | --- | --- |
| **Pending: applying the rules again** | The kernel does not hold the model's rules (after a reboot or a change by hand); Testudo loads them again | Usually nothing ([firewall drift](../operations/runbooks/firewall-drift.md)) |
| **The rules are not applied on this node** | The engine could not load them; the last rules that loaded stay active; the banner shows the engine's error | Fix the cause; see **System › Health** |
| **Changes are off on this node** | The node's switch for kernel writes is off | **System › Settings › This node** |
| **No default rules** | There is no firewall policy object, so traffic no rule decides is allowed | Set the defaults with **Settings** |

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| Traffic is blocked | A rule or a zone default | **Which rule?**, then **System › Diagnostics › Diagnose connectivity** |
| A forward works from outside, not inside | **NAT reflection** is off | Turn it on ([FAQ](../faq/why-does-my-forward-not-work-from-inside.md)) |
| A rule I added by hand with `nft` is gone | The drift check reloads the model's table | Make it a rule here ([FAQ](../faq/can-i-edit-the-nftables-rules-by-hand.md)) |

The screenshots' demo node runs without privileges, so it shows "The
rules are not applied on this node" with `nft is not installed`; a real
node should not.

More: [Troubleshooting](troubleshooting.md).

## Related

- [Publish a server](../how-to/publish-a-server.md)
- [Give a zone internet access](../how-to/give-a-zone-internet-access.md)
- [Firewall rules](../features/policy/firewall-rules.md) and [NAT](../features/policy/nat.md), the features
- [Zones and policies](../explanations/zones-and-policies.md), background
- [Threat prevention](threat-prevention.md)

# Citations

- `rules`: [The Firewall rules page](https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js)
- `render`: [Rendering the model into nftables](https://github.com/dateo/testudo/blob/main/internal/fwrender/)
- `model`: [Zones, filter rules and NAT rules in the model](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)

[^rules]: The Firewall rules page
[^render]: Rendering the model into nftables
[^model]: Zones, filter rules and NAT rules in the model
