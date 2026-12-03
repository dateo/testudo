---
type: Feature
title: "Wizard: Port forward"
description: "Publish a port of a server inside: the NAT rule and the filter rule that lets the sources in."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: render
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The NAT rendering"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Wizard: Port forward

Publish a port of a server inside: the NAT rule and the filter rule that lets the sources in.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [NAT & port forwarding](../policy/nat.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# On a line whose address changes

When the zone's interface takes its address by DHCP or PPPoE, the
forward names that interface and **no address**: it applies to whatever
address the line has (ADR 0035, DD4). An address typed for it is refused
with the reason. **From inside too** (on by default) turns on NAT
reflection, so clients inside reach the forward by its public name; it
matches "an address of this node" and follows a new address without a
reload.[^render] A name for the line comes from
[dynamic DNS](../network/dynamic-dns.md).

# What it makes

[nat_rule](../../model/nat_rule.md), [filter_rule](../../model/filter_rule.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.nat_rule`](../../permissions/firewall.nat_rule.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `render`: [The NAT rendering](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)

[^wizards]: The wizards
[^render]: The NAT rendering
