---
type: Technology
title: "FRR"
description: "The routing suite behind dynamic routing: Testudo renders frr.conf for BGP, OSPF and static routes and reloads it."
tech: deb:frr, deb:frr-pythontools
status: draft
tags: [routing, bgp, ospf]
sources:
  - id: frrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/frrender/render.go"
    title: "The FRR renderer"
  - id: frrstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/frrstage/"
    title: "The FRR stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# FRR

FRRouting (FRR) is a routing protocol suite for Linux: BGP, OSPFv2 and v3, IS-IS, RIP, PIM, BFD and more, with `zebra` installing routes into the kernel and `vtysh` as its shell.

## Why Testudo uses it

Testudo needs real dynamic routing without writing a routing daemon. FRR is the maintained standard on Linux, and its `frr-reload.py` (in `frr-pythontools`) applies a configuration as a difference instead of restarting sessions.

## How Testudo uses it

The FRR renderer writes one complete `frr.conf` from the model's routing objects.[^frrender] The FRR stage checks it and applies it with FRR's reload; routes and neighbour states are read back through `vtysh`.[^frrstage]

## Debugging

- FRR runs only the daemons enabled in `/etc/frr/daemons` (`bgpd`, `ospfd`, `ospf6d`, `bfdd`); a change that needs one that does not run is refused, and the message names it.
- `vtysh -c 'show running-config'` against the rendered file shows what FRR took.
- `vtysh -c 'show bgp summary'`, `show ip ospf neighbor` and `show ip route` show sessions and routes.
- `journalctl -u frr` holds FRR's own errors when a reload is refused.

## Upstream

- [FRRouting](https://frrouting.org/)
- [FRR documentation](https://docs.frrouting.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `frr` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `frr-pythontools` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `frrender`: [The FRR renderer](https://github.com/dateo/testudo/blob/main/internal/frrender/render.go)
- `frrstage`: [The FRR stage](https://github.com/dateo/testudo/blob/main/internal/frrstage/)

[^frrender]: The FRR renderer
[^frrstage]: The FRR stage
