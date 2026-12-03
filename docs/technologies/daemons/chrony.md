---
type: Technology
title: "chrony"
description: "Time: chronyd keeps the clock and serves NTP to the networks the model allows."
tech: deb:chrony
status: draft
tags: [ntp, time]
sources:
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "The services renderer"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# chrony

chrony is an NTP implementation that synchronises fast and holds time well on machines that are not always on.

## Why Testudo uses it

Logs, flows, certificates, TOTP codes and Raft all need a correct clock. A firewall is also the natural NTP server for its networks.

## How Testudo uses it

The services renderer writes `chrony.conf` with the upstream servers and the networks allowed to ask; the stage checks it with `chronyd -p` before a restart.[^svcrender]

## Debugging

- `chronyc sources -v` and `chronyc tracking` show the upstream servers and the offset.
- With no source reachable, the node keeps serving its own clock at stratum 10.
- The distribution's `chrony` and `systemd-timesyncd` units must be disabled before Testudo runs NTP.
- `chronyc clients` shows who asks this node for time.

## Upstream

- [chrony](https://chrony-project.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `chrony` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)

[^svcrender]: The services renderer
