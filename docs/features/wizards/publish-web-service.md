---
type: Feature
title: "Wizard: Publish a web service"
description: "A site on HTTPS through the proxy: its certificate, the servers behind it, the host name and the rule that lets clients in."
status: draft
tags: [console, wizard]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Wizard: Publish a web service

A site on HTTPS through the proxy: its certificate, the servers behind it, the host name and the rule that lets clients in.[^wizards]

# How it works

1. Start it from the page of a kind it makes, from [Load balancing](../network/load-balancing.md), or from the search (Ctrl K).
2. Answer its steps; each says what it will make.
3. The review lists every object it creates or changes, with the impact, as one change set.
4. Create and apply: one change, confirmed like any other.

# What it makes

[lb_service](../../model/lb_service.md), [lb_router](../../model/lb_router.md), [lb_backend_pool](../../model/lb_backend_pool.md), [certificate](../../model/certificate.md), [filter_rule](../../model/filter_rule.md)

The HTTPS service on port 443 is the one the proxy already has, whatever
its zone, when there is one: the proxy listens on every address, so there
is one service per port. The filter rule opens 443 for the zone the
clients come from.

Every object of a run carries the wizard's name as a label and refers to the first one, so each shows the others among its references.

# Permissions

Creating each of them: [`firewall.filter_rule`](../../permissions/firewall.filter_rule.md), [`loadbalancer.lb_backend_pool`](../../permissions/loadbalancer.lb_backend_pool.md), [`loadbalancer.lb_router`](../../permissions/loadbalancer.lb_router.md), [`loadbalancer.lb_service`](../../permissions/loadbalancer.lb_service.md), [`pki.certificate`](../../permissions/pki.certificate.md). A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)

[^wizards]: The wizards
