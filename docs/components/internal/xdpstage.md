---
type: Component
title: "internal/xdpstage"
description: "Package xdpstage applies the model's early-drop filter: the networks of its aliases, run-time content included, are dropped in the driver of its interfaces by the privileged side's XDP program."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/xdpstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/xdpstage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/xdpstage

## Responsibility

Package xdpstage applies the model's early-drop filter: the networks of its aliases, run-time content included, are dropped in the driver of its interfaces by the privileged side's XDP program.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/xdpstage` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/fwrender](fwrender.md)
- [internal/model](model.md)
- [internal/netops](netops.md)
- [internal/xdp](xdp.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/xdpstage/](https://github.com/dateo/testudo/blob/main/internal/xdpstage/)

[^package]: The package in the repository
