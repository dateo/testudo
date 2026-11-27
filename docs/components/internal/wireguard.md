---
type: Component
title: "internal/wireguard"
description: "Package wireguard treats WireGuard as a first-class Testudo subsystem rather than a generic interface."
resource: "testudo:go/internal/wireguard"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/wireguard/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/wireguard

## Responsibility

Package wireguard treats WireGuard as a first-class Testudo subsystem rather than a generic interface.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/wireguard` |
| Files | 5 |

## Uses

- [internal/events](events.md)
- [internal/netops](netops.md)

## Used by

- [internal/analyzers](analyzers.md)
- [internal/engine](engine.md)
- [internal/tui](tui.md)

## Technologies

- [yaml](../../technologies/go/yaml.md)

[^package]: The package in the repository
