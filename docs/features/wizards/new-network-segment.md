---
type: Feature
title: "Wizard: New network segment"
description: "A VLAN or an interface with its zone, addresses, DHCP and the way out."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Wizard: New network segment

A VLAN or an interface with its zone, addresses, DHCP and the way out.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [Interfaces](../network/interfaces.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[vlan](../../model/vlan.md), [interface](../../model/interface.md), [zone](../../model/zone.md), [dhcp_scope](../../model/dhcp_scope.md), [nat_rule](../../model/nat_rule.md), [filter_rule](../../model/filter_rule.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.nat_rule`](../../permissions/firewall.nat_rule.md), [`firewall.zone`](../../permissions/firewall.zone.md), [`interfaces.interface`](../../permissions/interfaces.interface.md), [`interfaces.vlan`](../../permissions/interfaces.vlan.md), [`services.dhcp_scope`](../../permissions/services.dhcp_scope.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
