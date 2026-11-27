---
type: Component
title: "internal/doctor"
description: "Package doctor implements `testudo doctor`: a layered, first-failing-layer connectivity diagnosis built by composing Testudo's existing probe and netlink primitives (internal/probes, internal/netops)."
resource: "testudo:go/internal/doctor"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/doctor/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/doctor

## Responsibility

Package doctor implements `testudo doctor`: a layered, first-failing-layer connectivity diagnosis built by composing Testudo's existing probe and netlink primitives (internal/probes, internal/netops).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/doctor` |
| Files | 3 |

## Uses

- [internal/netops](netops.md)
- [internal/probes](probes.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)

[^package]: The package in the repository
