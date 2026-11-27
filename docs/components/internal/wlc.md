---
type: Component
title: "internal/wlc"
description: "Package wlc reads wireless controllers for the access point views (N9 of docs/decisions/0022-network-devices.md): the access points, their radios (channel, width, power, utilisation, clients), the wireless networks they send and the VLAN each lands in."
resource: "testudo:go/internal/wlc"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/wlc/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/wlc

## Responsibility

Package wlc reads wireless controllers for the access point views (N9 of docs/decisions/0022-network-devices.md): the access points, their radios (channel, width, power, utilisation, clients), the wireless networks they send and the VLAN each lands in.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/wlc` |
| Files | 2 |

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
