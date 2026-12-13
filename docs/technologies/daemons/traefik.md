---
type: Technology
title: "Traefik"
description: "The reverse proxy of load balancing and published services: its file provider configured from the model, its access log read back."
tech: run:traefik
status: draft
tags: [load-balancing, proxy]
sources:
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "The load-balancer renderer"
  - id: lbstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbstage/stage.go"
    title: "The load-balancer stage"
  - id: proxy
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/proxy.go"
    title: "Finding the binary"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "The proxy's local addresses"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Traefik

Traefik is an HTTP and TCP reverse proxy and load balancer configured through providers; the file provider reads YAML that can change at run time.

## Why Testudo uses it

Layer-7 load balancing with TLS, health checks and forward authentication is a solved problem; Traefik reloads its dynamic configuration without dropping connections.

## How Testudo uses it

The load-balancer renderer writes Traefik's static and dynamic configuration (YAML); the stage applies it.[^lbrender][^lbstage] Traefik's API listens on `127.0.0.1:18089`, the forward-auth endpoint on `127.0.0.1:18090`.[^confcore] Debian does not package Traefik; Testudo's package `testudo-traefik` (`scripts/traefik/build.sh`) holds the upstream release of the version pinned in `packaging/traefik/SOURCES`, checked against its SHA-256, as `/usr/bin/traefik`. The appliance image, the netns test image and the published container image install it, so the tests run the version the appliance ships. The proxy is `/usr/bin/traefik`, else `/usr/local/bin/traefik`, else `traefik` on `PATH`. Without one, the load balancer's dry run and apply fail with "the proxy (traefik) is not installed": a change is refused, and at boot the start apply fails, so `/readyz` stays unready and an appliance update that lost Traefik is rolled back (issue #184). Kernel-mode load balancing needs no Traefik.[^proxy] The credentials of DNS-01 providers that come from dynamic DNS entries (ADR 0035) are in `traefik.env` beside `traefik.yml`, written 0600 by the privileged side and read into Traefik's environment when it starts (lego's variables: `CF_DNS_API_TOKEN`, `DESEC_TOKEN`, `DUCKDNS_TOKEN`, `RFC2136_*`).[^proxy]

## Debugging

- `curl http://127.0.0.1:18089/api/rawdata` shows the routers, services and their state as Traefik sees them.
- `curl http://127.0.0.1:18089/ping` answers when Traefik runs; its metrics are on the same entry point.
- A backend marked down: its health check path and the firewall between the node and the backend.

## Upstream

- [Traefik](https://traefik.io/traefik/)
- [Traefik documentation](https://doc.traefik.io/traefik/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `traefik` | the host's | the distribution package's | `internal/netops/proxy.go` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `lbrender`: [The load-balancer renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)
- `lbstage`: [The load-balancer stage](https://github.com/dateo/testudo/blob/main/internal/lbstage/stage.go)
- `proxy`: [Finding the binary](https://github.com/dateo/testudo/blob/main/internal/netops/proxy.go)
- `confcore`: [The proxy's local addresses](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)

[^lbrender]: The load-balancer renderer
[^lbstage]: The load-balancer stage
[^proxy]: Finding the binary
[^confcore]: The proxy's local addresses
