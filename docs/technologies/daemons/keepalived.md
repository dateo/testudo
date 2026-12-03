---
type: Technology
title: "keepalived"
description: "VRRP for HA pairs: the virtual addresses that move to the standby when the active member fails."
tech: deb:keepalived
status: draft
tags: [ha, vrrp]
sources:
  - id: harender
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/render.go"
    title: "The HA renderer"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# keepalived

keepalived implements VRRP (RFC 5798): two or more routers share virtual IP addresses, and the one with the highest priority holds them.

## Why Testudo uses it

An HA pair needs addresses that survive the failure of one member, and gateways on the LAN must not notice. VRRP is the standard for that, and keepalived is the standard VRRP daemon on Linux.

## How Testudo uses it

The HA renderer writes `keepalived.conf` from the pair's model objects, and the HA stage runs it with its pid file in `/run/testudo-ha`.[^harender] A role change starts the takeover of the other services described in [cluster and HA](../../architecture/cluster-and-ha.md).

## Debugging

- `/var/lib/testudo/ha` holds the rendered configuration and `keepalived.log`, which shows every transition.
- `ip addr` on both members shows which one holds the virtual addresses.
- `tcpdump -ni <iface> vrrp` shows the advertisements; two members both claiming master means they cannot hear each other.

## Upstream

- [keepalived](https://www.keepalived.org/)
- [RFC 5798](https://www.rfc-editor.org/rfc/rfc5798)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `keepalived` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `harender`: [The HA renderer](https://github.com/dateo/testudo/blob/main/internal/harender/render.go)

[^harender]: The HA renderer
