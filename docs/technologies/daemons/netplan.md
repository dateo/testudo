---
type: Technology
title: "netplan"
description: "Ubuntu's network configuration: Testudo reads it to show interfaces it does not manage and calls it where the host's own configuration has to apply."
tech: run:netplan
status: draft
tags: [interfaces, ubuntu]
sources:
  - id: wg
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/wireguard.go"
    title: "Calling netplan"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# netplan

netplan is Ubuntu's YAML network configuration, rendered into systemd-networkd or NetworkManager.

## Why Testudo uses it

On Ubuntu the host's own interfaces are often netplan's. Testudo must not fight it, so it reads it and calls it rather than writing behind it.

## How Testudo uses it

The helper runs `netplan <subcommand>` where a change has to go through the host's configuration.[^wg] Interfaces Testudo manages are its own objects: see [the interface stage](../../architecture/config-pipeline.md).

## Debugging

- `netplan get` and `netplan status` show what netplan wants and what it applied.

## Upstream

- [netplan](https://netplan.io/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `netplan` | the host's | the distribution package's | `internal/netops/wireguard.go` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `wg`: [Calling netplan](https://github.com/dateo/testudo/blob/main/internal/netops/wireguard.go)

[^wg]: Calling netplan
