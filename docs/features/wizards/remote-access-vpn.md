---
type: Feature
title: "Wizard: Remote access VPN"
description: "A WireGuard tunnel for people on the road, with the zones they may reach; add their devices under Peers."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Wizard: Remote access VPN

A WireGuard tunnel for people on the road, with the zones they may reach; add their devices under Peers.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [VPN](../network/vpn.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[wg_tunnel](../../model/wg_tunnel.md), [zone](../../model/zone.md), [filter_rule](../../model/filter_rule.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.zone`](../../permissions/firewall.zone.md), [`vpn.wg_tunnel`](../../permissions/vpn.wg_tunnel.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
