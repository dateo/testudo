---
type: Feature
title: "Load balancing"
description: "Load balancing: services, routers and backend pools with health checks, through Traefik (HTTP, TLS by name) or the kernel (layer 4)."
status: draft
tags: [console, network]
resource: "testudo:console/live/lb"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Load balancing

Load balancing: services, routers and backend pools with health checks, through Traefik (HTTP, TLS by name) or the kernel (layer 4).[^page]

# Why

Publishing a service on several servers, with certificates and health checks, without a separate proxy.

# How to use it

1. Create a backend pool and a service; route by host name or port.
2. Or use the wizards Publish a web service and Load balancing.
3. For backends that only answer HTTPS, set the pool's **HTTPS to the
   backends**: `verify` checks each backend's certificate against the
   pool's backend authority (an external chain or one of the appliance's
   authorities; empty takes the system's) and the backend name (sent in
   SNI; empty is each backend's host). `skip_verify` speaks HTTPS without
   the check, for appliances with self-signed certificates; anyone on the
   path to the backend can then pose as it. HTTP services only: a TCP
   service passes TLS through.

# Where

| | |
| --- | --- |
| Navigation | Network › Load balancing (`#/live/ov-lb`) |
| Tabs | Overview, Load balancer services, Routers, Pools, Middlewares |
| Kinds of the model | [lb_service](../../model/lb_service.md), [lb_router](../../model/lb_router.md), [lb_backend_pool](../../model/lb_backend_pool.md), [middleware](../../model/middleware.md) |
| Permissions | [`loadbalancer.lb_backend_pool`](../../permissions/loadbalancer.lb_backend_pool.md), [`loadbalancer.lb_router`](../../permissions/loadbalancer.lb_router.md), [`loadbalancer.lb_service`](../../permissions/loadbalancer.lb_service.md), [`loadbalancer.middleware`](../../permissions/loadbalancer.middleware.md) |
| Wizards | [Publish a web service](../wizards/publish-web-service.md), [Load balancing](../wizards/load-balancing.md) |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
