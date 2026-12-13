---
type: FAQ
title: "Why does Testudo use Traefik and not HAProxy?"
question: "Why does Testudo use Traefik and not HAProxy?"
description: "The load balancer's proxy mode is Traefik, because its file provider reloads without dropping connections; kernel mode needs no proxy at all."
status: draft
tags: [faq]
sources:
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "The load-balancer renderer"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Why does Testudo use Traefik and not HAProxy?

**Short answer:** The load balancer's proxy mode is Traefik, because its file provider reloads without dropping connections; kernel mode needs no proxy at all.

Layer-7 load balancing (HTTP, TLS, SNI, ACME) runs Traefik through its file provider, which changes routers and services at run time; TCP and UDP balancing runs in the kernel through nftables.[^lbrender] Debian does not package Traefik, so Testudo ships the upstream release of the version it tests as its own package, `testudo-traefik` (`/usr/bin/traefik`), in the appliance image.

**Read more:** [Traefik](../technologies/daemons/traefik.md).

# Citations

- `lbrender`: [The load-balancer renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)

[^lbrender]: The load-balancer renderer
