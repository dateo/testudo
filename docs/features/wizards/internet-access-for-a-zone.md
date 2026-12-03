---
type: Feature
title: "Wizard: Internet access for a zone"
description: "Let a zone out through the uplink: the address translation and the rule, all traffic or only the web and DNS."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Wizard: Internet access for a zone

Let a zone out through the uplink: the address translation and the rule, all traffic or only the web and DNS.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [Firewall rules](../policy/firewall-rules.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[nat_rule](../../model/nat_rule.md), [filter_rule](../../model/filter_rule.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`firewall.nat_rule`](../../permissions/firewall.nat_rule.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
