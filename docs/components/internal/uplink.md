---
type: Component
title: "internal/uplink"
description: "Package uplink knows what a node's uplink says about the network in front of it: whether the address a router in front handed out by DHCP is in the same network as one of the node's own (then nothing gets through: the node cannot tell the two networks apart), a free network for the LAN instead, and what the router in front is (a FRITZ!Box, by the vendor of its MAC address)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/uplink"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/uplink/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/uplink

## Responsibility

Package uplink knows what a node's uplink says about the network in front of it: whether the address a router in front handed out by DHCP is in the same network as one of the node's own (then nothing gets through: the node cannot tell the two networks apart), a free network for the LAN instead, and what the router in front is (a FRITZ!Box, by the vendor of its MAC address).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/uplink` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/setupconsole](setupconsole.md)

## Technologies

- [oui](../../technologies/go/oui.md)

# Citations

- `package`: [internal/uplink/](https://github.com/dateo/testudo/blob/main/internal/uplink/)

[^package]: The package in the repository
