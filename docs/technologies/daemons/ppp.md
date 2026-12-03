---
type: Technology
title: "ppp (PPPoE)"
description: "pppd and its PPPoE plug-in for interfaces in PPPoE mode, the usual DSL uplink."
tech: deb:ppp
status: draft
tags: [pppoe, interfaces]
sources:
  - id: ifstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go"
    title: "The interface stage"
  - id: unit
    resource: "https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo-pppoe@.service"
    title: "The PPPoE unit"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# ppp (PPPoE)

pppd is the Point-to-Point Protocol daemon; with the `pppoe` plug-in it dials PPP over Ethernet, as most DSL providers require.

## Why Testudo uses it

A firewall on a DSL line has to dial the line itself to own the public address.

## How Testudo uses it

A PPPoE interface runs as the unit `testudo-pppoe@<iface>`; the credentials come from the node's secret store.[^ifstage][^unit]

## Debugging

- `journalctl -u testudo-pppoe@<iface>` shows LCP, authentication and IPCP.
- Authentication failures are the credentials; a timeout before PADO means nothing answers on the line.

## Upstream

- [ppp](https://ppp.samba.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `ppp` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `ifstage`: [The interface stage](https://github.com/dateo/testudo/blob/main/internal/ifstage/stage.go)
- `unit`: [The PPPoE unit](https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo-pppoe@.service)

[^ifstage]: The interface stage
[^unit]: The PPPoE unit
