---
type: Feature
title: "Load balancing"
description: "Load balancing: services, routers and backend pools with health checks, through Traefik (HTTP, TLS by name) or the kernel (layer 4)."
status: draft
tags: [console, network]
resource: "testudo:console/live/lb"
sources:
  - id: nav
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Load balancing

Load balancing: services, routers and backend pools with health checks, through Traefik (HTTP, TLS by name) or the kernel (layer 4).[^page]

# Why

Publishing a service on several servers, with certificates and health checks, without a separate proxy.

# How to use it

1. Create a backend pool and a service; route by host name or port.
2. Or use the wizards Publish a web service and Load balancing.

# Where

| | |
| --- | --- |
| Navigation | Network › Load balancing (`#/live/lb`) |
| Tabs | Overview |
| Kinds of the model | [lb_service](../../model/lb_service.md), [lb_router](../../model/lb_router.md), [lb_backend_pool](../../model/lb_backend_pool.md), [middleware](../../model/middleware.md) |
| Permissions | [`loadbalancer.lb_backend_pool`](../../permissions/loadbalancer.lb_backend_pool.md), [`loadbalancer.lb_router`](../../permissions/loadbalancer.lb_router.md), [`loadbalancer.lb_service`](../../permissions/loadbalancer.lb_service.md), [`loadbalancer.middleware`](../../permissions/loadbalancer.middleware.md) |
| Wizards | [Publish a web service](../wizards/publish-web-service.md), [Load balancing](../wizards/load-balancing.md) |

[^page]: The page
