---
type: Feature
title: "Firewall rules"
description: "The packet filter: zones, rules in sections, policy sets and the default policy, rendered into one nftables table."
status: draft
tags: [console, policy]
resource: "testudo:console/live/firewall"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js"
    title: "The page"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0041-access-from-zones-and-many-targets.md"
    title: "ADR: access from zones, many targets, filtered bridges"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Firewall rules

The packet filter: zones, rules in sections, policy sets and the default policy, rendered into one nftables table.[^page]

# Why

What may pass between zones is the core of the firewall; one table from one model means the kernel never holds a rule nobody can see.

# How to use it

1. Open Firewall rules; the Overview tab shows hits, drops and the zone matrix.
2. Add a rule in a section: from and to zones, addresses or groups, services, action, logging.
3. Apply: changes that alter what passes wait 60 s for confirmation and roll back without it.
4. A rule's sheet shows its hits, what it matches and the rules that shadow it.

# Where

| | |
| --- | --- |
| Navigation | Policy › Firewall rules (`#/live/firewall-overview`) |
| Tabs | Overview, Rules, Zones, Policy sets, Set placements (the default rules are rows of **Rules**) |
| Kinds of the model | [filter_rule](../../model/filter_rule.md), [zone](../../model/zone.md), [firewall_policy](../../model/firewall_policy.md), [policy_set](../../model/policy_set.md), [policy_set_instance](../../model/policy_set_instance.md) |
| Permissions | [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.firewall_policy`](../../permissions/firewall.firewall_policy.md), [`firewall.policy_set`](../../permissions/firewall.policy_set.md), [`firewall.policy_set_instance`](../../permissions/firewall.policy_set_instance.md), [`firewall.zone`](../../permissions/firewall.zone.md) |
| Wizards | [Internet access for a zone](../wizards/internet-access-for-a-zone.md) |

# Limits and details

The kernel is checked every 30 s and loaded again on drift. iptables rules are shown read-only.

A rule's location (countries, regions, AS) can leave out network kinds: hosting, cloud, access, business, education. An allowing rule whose countries or regions are more than 5 % hosting and cloud networks shows "Includes data centres" in the rule table; one click leaves hosting and cloud out. Hovering a location pill shows its data object, and the logged packets name the sources of their countries and networks under the table.

## Hosts on one segment

Two hosts in the same subnet on the same switch talk to each other directly. Their traffic never reaches the firewall, so a rule between them is accepted but does not hold. Where the segment is a bridge of the firewall, mark the bridge **Filter between ports** (Network › Interfaces › Bridges).[^adr]

- The IP traffic between the bridge's ports then meets the rules, from the bridge's zone to the same zone.
- **Allow traffic inside the zone** decides what no rule matches. Without it, hosts on the bridge reach each other only where a rule says so.
- Neighbour and router discovery always passes, so IPv6 keeps working.
- Hosts behind another switch on one bridge port still reach each other there. Give them a VLAN of their own, or use client isolation on Wi-Fi.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/rules.js)
- `adr`: [ADR: access from zones, many targets, filtered bridges](https://github.com/dateo/testudo/blob/main/docs/decisions/0041-access-from-zones-and-many-targets.md)

[^page]: The page
[^adr]: ADR: access from zones, many targets, filtered bridges
