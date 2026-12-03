---
type: Component
title: "internal/wlc"
description: "Package wlc reads wireless controllers for the access point views (N9 of docs/decisions/0022-network-devices.md): the access points, their radios (channel, width, power, utilisation, clients), the wireless networks they send and the VLAN each lands in."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/wlc"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/wlc/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/wlc

## Responsibility

Package wlc reads wireless controllers for the access point views (N9 of docs/decisions/0022-network-devices.md): the access points, their radios (channel, width, power, utilisation, clients), the wireless networks they send and the VLAN each lands in.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/wlc` |
| Files | 2 |

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/wlc/](https://github.com/dateo/testudo/blob/main/internal/wlc/)

[^package]: The package in the repository
