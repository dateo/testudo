---
type: Feature
title: "Routing"
description: "Routing: static routes, gateways with health checks, policy routes, VRFs, BGP neighbours and OSPF areas through FRR."
status: draft
tags: [console, network]
resource: "testudo:console/live/routes"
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

# Routing

Routing: static routes, gateways with health checks, policy routes, VRFs, BGP neighbours and OSPF areas through FRR.[^page]

# Why

Routes and dynamic routing are configured where the rest of the network is.

# How to use it

1. Add routes and gateways; group gateways for failover.
2. Configure BGP neighbours or OSPF areas.
3. The Routing table and Neighbours tabs show the kernel's state.

# Where

| | |
| --- | --- |
| Navigation | Network › Routing (`#/live/routing-overview`) |
| Tabs | Overview, Static routes, Gateways, Policy routes, BGP, OSPF, VRFs, Path policies, Routing table, Neighbours |
| Kinds of the model | [route](../../model/route.md), [gateway](../../model/gateway.md), [policy_route](../../model/policy_route.md), [bgp_neighbor](../../model/bgp_neighbor.md), [ospf_area](../../model/ospf_area.md), [vrf](../../model/vrf.md), [path_policy](../../model/path_policy.md) |
| Permissions | [`routing.bgp_neighbor`](../../permissions/routing.bgp_neighbor.md), [`routing.gateway`](../../permissions/routing.gateway.md), [`routing.ospf_area`](../../permissions/routing.ospf_area.md), [`routing.path_policy`](../../permissions/routing.path_policy.md), [`routing.policy_route`](../../permissions/routing.policy_route.md), [`routing.route`](../../permissions/routing.route.md), [`routing.vrf`](../../permissions/routing.vrf.md) |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
