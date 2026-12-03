---
type: Feature
title: "Wizard: Load balancing"
description: "Spread connections to a port over several servers, with health checks."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Wizard: Load balancing

Spread connections to a port over several servers, with health checks.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [Load balancing](../network/load-balancing.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[lb_service](../../model/lb_service.md), [lb_backend_pool](../../model/lb_backend_pool.md)

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`loadbalancer.lb_backend_pool`](../../permissions/loadbalancer.lb_backend_pool.md), [`loadbalancer.lb_service`](../../permissions/loadbalancer.lb_service.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
