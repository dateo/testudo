---
type: Feature
title: "Wizard: Site-to-site VPN"
description: "An IPsec tunnel to another site: its networks, a zone for the tunnel and the rules both ways."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Wizard: Site-to-site VPN

An IPsec tunnel to another site: its networks, a zone for the tunnel and the rules both ways.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [VPN](../network/vpn.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[ipsec_tunnel](../../model/ipsec_tunnel.md), [zone](../../model/zone.md), [filter_rule](../../model/filter_rule.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.zone`](../../permissions/firewall.zone.md), [`vpn.ipsec_tunnel`](../../permissions/vpn.ipsec_tunnel.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
