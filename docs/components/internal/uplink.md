---
type: Component
title: "internal/uplink"
description: "Package uplink knows what a node's uplink says about the network in front of it: whether the address a router in front handed out by DHCP is in the same network as one of the node's own (then nothing gets through: the node cannot tell the two networks apart), a free network for the LAN instead, and what the router in front is (a FRITZ!Box, by the vendor of its MAC address)."
resource: "testudo:go/internal/uplink"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/uplink/"
generated: { by: process:docgen, at: 2026-11-30T22:03:02Z }
---

# internal/uplink

## Responsibility

Package uplink knows what a node's uplink says about the network in front of it: whether the address a router in front handed out by DHCP is in the same network as one of the node's own (then nothing gets through: the node cannot tell the two networks apart), a free network for the LAN instead, and what the router in front is (a FRITZ!Box, by the vendor of its MAC address).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/uplink` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/setupconsole](setupconsole.md)

## Technologies

- [oui](../../technologies/go/oui.md)

[^package]: The package in the repository
