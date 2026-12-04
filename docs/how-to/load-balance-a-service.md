---
type: How-to
title: "Load-balance a service"
description: "Spread connections to a TCP, UDP or HTTP port over several servers with health checks, in the kernel or through the proxy."
status: draft
tags: [load-balancing]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "The load-balancer renderer"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Load-balance a service

## With the wizard

Start **Load balancing** from Network › [Load balancing](../features/network/load-balancing.md).[^wizards]

1. **What:** a name, the protocol (TCP, UDP or HTTP by the proxy), the
   port and the servers as `address:port`.
2. **Where:** the zone clients come from.
3. **Review**, create and apply.

## What it makes

- a backend pool, weighted round robin, with a health check: HTTP `/` for
  HTTP, a TCP connect for TCP, none for UDP;
- a service on the port of the zone: `kernel` mode for TCP and UDP
  (nftables, no proxy), `proxy` mode for HTTP (Traefik);[^lbrender]
- a filter rule that lets the zone reach the firewall on that port.

Kernel mode needs nothing beyond nftables; proxy mode needs
[Traefik](../technologies/daemons/traefik.md).

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `lbrender`: [The load-balancer renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)

[^wizards]: The wizards
[^lbrender]: The load-balancer renderer
