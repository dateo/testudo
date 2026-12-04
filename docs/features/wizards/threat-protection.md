---
type: Feature
title: "Wizard: Threat protection"
description: "Inspection of the zones by the IPS, threat lists from well-known sources, and early drop of listed sources on the uplinks."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Wizard: Threat protection

Inspection of the zones by the IPS, threat lists from well-known sources, and early drop of listed sources on the uplinks.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [Threat prevention](../policy/threat-prevention.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[ips_policy](../../model/ips_policy.md), [intel_source](../../model/intel_source.md), [xdp_filter](../../model/xdp_filter.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`firewall.intel_source`](../../permissions/firewall.intel_source.md), [`firewall.ips_policy`](../../permissions/firewall.ips_policy.md), [`firewall.xdp_filter`](../../permissions/firewall.xdp_filter.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
