---
type: Technology
title: "radvd"
description: "IPv6 router advertisements: prefixes, routes and DNS servers announced to the networks of an interface."
tech: deb:radvd
status: draft
tags: [ipv6, slaac]
sources:
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "The services renderer"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# radvd

radvd is the router advertisement daemon: it announces IPv6 prefixes (for SLAAC), the default router and options such as RDNSS (RFC 8106).

## Why Testudo uses it

IPv6 clients find their router through router advertisements, not DHCP. Without them an IPv6 network has no default route.

## How Testudo uses it

The services renderer writes `radvd.conf` from the IPv6 settings of interfaces and DHCPv6 scopes; the stage checks it with radvd's own syntax check before a reload.[^svcrender]

## Debugging

- `radvdump` on a host of the network prints the advertisements it receives.
- `rdisc6 <iface>` (ndisc6) asks for one at once.

## Upstream

- [radvd](https://radvd.litech.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `radvd` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)

[^svcrender]: The services renderer
