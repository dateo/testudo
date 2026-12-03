---
type: Technology
title: "iproute2 and netlink"
description: "Interfaces, addresses, routes and neighbours: the iproute2 tools on the host and the netlink libraries Testudo talks to the kernel with."
tech: deb:iproute2, go:github.com/vishvananda/netlink, go:github.com/mdlayher/netlink
status: draft
tags: [interfaces, routing, netlink]
sources:
  - id: ifstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go"
    title: "The interface stage"
  - id: collectors
    resource: "https://github.com/dateo/testudo/blob/main/internal/collectors/"
    title: "The collectors"
  - id: telemetry
    resource: "https://github.com/dateo/testudo/blob/main/internal/telemetry/"
    title: "Kernel counters over netlink"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# iproute2 and netlink

Netlink is the socket interface through which Linux user space configures and watches the network stack. iproute2 (`ip`, `ss`, `bridge`, `tc`) is the standard command-line client of it.

## Why Testudo uses it

Every interface, VLAN, bond, bridge, address and route Testudo manages is a netlink object. Talking netlink directly avoids parsing command output, gives typed errors and lets the collectors subscribe to changes instead of polling.

## How Testudo uses it

The interface stage creates and configures links and addresses through vishvananda/netlink and undoes only what it did itself.[^ifstage] The collectors subscribe to link, address, route and neighbour updates.[^collectors] Lower-level families (conntrack, the WireGuard and Wi-Fi generic-netlink families) go through mdlayher/netlink.[^telemetry] iproute2 itself is a dependency so that the host has `ip` for an operator, and for the scripts of the managed daemons.

## Debugging

- `ip -d link`, `ip addr`, `ip route show table all` and `ip neigh` show what the kernel has; the console's interface views show the same state.
- `ip monitor all` prints the netlink events the collectors receive.
- An interface Testudo does not manage is left alone: compare with `<storage>/interfaces/managed.json`.

## Upstream

- [iproute2](https://wiki.linuxfoundation.org/networking/iproute2)
- [vishvananda/netlink](https://github.com/vishvananda/netlink)
- [mdlayher/netlink](https://github.com/mdlayher/netlink)
- [netlink(7)](https://man7.org/linux/man-pages/man7/netlink.7.html)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `iproute2` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Depends)` |
| `github.com/vishvananda/netlink` | v1.3.1 | Apache-2.0 | `go.mod` |
| `github.com/mdlayher/netlink` | v1.8.0 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `ifstage`: [The interface stage](https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go)
- `collectors`: [The collectors](https://github.com/dateo/testudo/blob/main/internal/collectors/)
- `telemetry`: [Kernel counters over netlink](https://github.com/dateo/testudo/blob/main/internal/telemetry/)

[^ifstage]: The interface stage
[^collectors]: The collectors
[^telemetry]: Kernel counters over netlink
