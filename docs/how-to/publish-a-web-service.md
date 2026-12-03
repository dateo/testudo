---
type: How-to
title: "Publish a web service over HTTPS"
description: "A site on HTTPS through the proxy: a certificate from Let's Encrypt or the local authority, the servers behind it, the host name and the rule."
status: draft
tags: [load-balancing, https, traefik]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "The load-balancer renderer"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Publish a web service over HTTPS

Needs [Traefik](../technologies/daemons/traefik.md) installed on the node.

## With the wizard

Start **Publish a web service** from Network › [Load balancing](../features/network/load-balancing.md)
or the search.[^wizards]

1. **What:** a name, the host name clients use (it must point at this
   firewall) and the servers behind it as `address:port`, comma-separated;
   several are balanced.
2. **Where:** the zone clients come from.
3. **Certificate:** Let's Encrypt (the name must reach this firewall on
   port 443) with an e-mail address for expiry warnings, or the local
   authority (clients must trust it).
4. **Review**, create and apply.

## What it makes

- a [certificate](../model/certificate.md) for the host name; with Let's Encrypt it uses
  the TLS-ALPN-01 challenge, so no port 80 is needed;
- a [backend pool](../model/lb_backend_pool.md) of the servers, weighted round robin,
  with an HTTP health check of `/`;
- an [HTTPS service](../model/lb_service.md) on port 443 of the zone in proxy mode;
- a [router](../model/lb_router.md) for the host name that terminates TLS with the
  certificate and sends to the pool;
- a filter rule that lets the zone reach the firewall on TCP 443.

The renderer turns them into Traefik's configuration.[^lbrender]

## Check it

`curl -v https://<host name>/` from outside. A backend marked down: its
health check path (`/` must answer) and the firewall between the node and
the backend.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `lbrender`: [The load-balancer renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)

[^wizards]: The wizards
[^lbrender]: The load-balancer renderer
