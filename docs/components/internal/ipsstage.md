---
type: Component
title: "internal/ipsstage"
description: "Package ipsstage applies the model's IPS policy: Suricata runs with a configuration rendered from it, the rule sources' rules as the policy changes them, and datasets of the threat domains the intelligence records list."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/ipsstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipsstage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/ipsstage

## Responsibility

Package ipsstage applies the model's IPS policy: Suricata runs with a configuration rendered from it, the rule sources' rules as the policy changes them, and datasets of the threat domains the intelligence records list.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/ipsstage` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/fwrender](fwrender.md)
- [internal/ips](ips.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/ipsstage/](https://github.com/dateo/testudo/blob/main/internal/ipsstage/)

[^package]: The package in the repository
