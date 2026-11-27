---
type: FAQ
title: "Why does Testudo use Traefik and not HAProxy?"
question: "Why does Testudo use Traefik and not HAProxy?"
description: "The load balancer's proxy mode is Traefik, because its file provider reloads without dropping connections; kernel mode needs no proxy at all."
status: draft
tags: [faq]
sources:
  - id: lbrender
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/lbrender/render.go"
    title: "The load-balancer renderer"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Why does Testudo use Traefik and not HAProxy?

**Short answer:** The load balancer's proxy mode is Traefik, because its file provider reloads without dropping connections; kernel mode needs no proxy at all.

Layer-7 load balancing (HTTP, TLS, SNI, ACME) runs Traefik through its file provider, which changes routers and services at run time; TCP and UDP balancing runs in the kernel through nftables.[^lbrender] Debian does not package Traefik, so its release binary goes to `/usr/local/bin/traefik`.

**Read more:** [Traefik](../technologies/daemons/traefik.md).

[^lbrender]: The load-balancer renderer
