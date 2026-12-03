---
type: Technology
title: "conntrack-tools"
description: "conntrackd keeps the connection-tracking tables of an HA pair in sync, so established connections survive a failover."
tech: deb:conntrackd, deb:conntrack
status: draft
tags: [ha, conntrack]
sources:
  - id: harender
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/render.go"
    title: "The HA renderer"
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/"
    title: "Access grants and their teardown"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# conntrack-tools

conntrack-tools are the user-space tools for the kernel's connection tracking: `conntrackd` replicates the table between firewalls, and `conntrack` lists and deletes entries.

## Why Testudo uses it

A stateful firewall drops packets of connections it has not seen. Without a synchronised table, every connection breaks when the standby takes over.

## How Testudo uses it

The HA renderer writes `conntrackd.conf`; its control socket lives in `/run/testudo-ha`.[^harender] Removing an access grant kills the live flows it allowed, which Testudo does over netlink in pure Go, not through the `conntrack` command.[^pam]

## Debugging

- `conntrackd -C /var/lib/testudo/ha/conntrackd.conf -s` shows the sync statistics, `-i` and `-e` the internal and external caches; `conntrackd.log` is next to it.
- `conntrack -L` lists the tracked connections; `conntrack -E` follows events.

## Upstream

- [conntrack-tools](https://conntrack-tools.netfilter.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `conntrackd` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `conntrack` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `harender`: [The HA renderer](https://github.com/dateo/testudo/blob/main/internal/harender/render.go)
- `pam`: [Access grants and their teardown](https://github.com/dateo/testudo/blob/main/internal/pam/)

[^harender]: The HA renderer
[^pam]: Access grants and their teardown
