---
type: Component
title: "internal/doctor"
description: "Package doctor implements `testudo doctor`: a layered, first-failing-layer connectivity diagnosis built by composing Testudo's existing probe and netlink primitives (internal/probes, internal/netops)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/doctor"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/doctor/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/doctor

## Responsibility

Package doctor implements `testudo doctor`: a layered, first-failing-layer connectivity diagnosis built by composing Testudo's existing probe and netlink primitives (internal/probes, internal/netops).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/doctor` |
| Files | 3 |

## Uses

- [internal/netops](netops.md)
- [internal/probes](probes.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)

# Citations

- `package`: [internal/doctor/](https://github.com/dateo/testudo/blob/main/internal/doctor/)

[^package]: The package in the repository
