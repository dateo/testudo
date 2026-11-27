---
type: Component
title: "internal/resolv"
description: "Package resolv is how the node itself resolves names and keeps time (ADR 0015): the upstreams of a setting, a resolver that asks them (over TLS where one names a TLS name), the operating system's own servers and time sources, and a one-shot SNTP query to read a clock's offset."
resource: "testudo:go/internal/resolv"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/resolv/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/resolv

## Responsibility

Package resolv is how the node itself resolves names and keeps time (ADR 0015): the upstreams of a setting, a resolver that asks them (over TLS where one names a TLS name), the operating system's own servers and time sources, and a one-shot SNTP query to read a clock's offset.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/resolv` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
