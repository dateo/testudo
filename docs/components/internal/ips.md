---
type: Component
title: "internal/ips"
description: "Package ips runs Suricata as the appliance's intrusion prevention: its configuration, the rule sources kept on the node, the datasets made from the intelligence records, the control socket, and the events it writes."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/ips"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/ips/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/ips

## Responsibility

Package ips runs Suricata as the appliance's intrusion prevention: its configuration, the rule sources kept on the node, the datasets made from the intelligence records, the control socket, and the events it writes.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/ips` |
| Files | 7 |

## Uses

- [internal/intel](intel.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/extdata](extdata.md)
- [internal/ipsstage](ipsstage.md)

# Citations

- `package`: [internal/ips/](https://github.com/dateo/testudo/blob/main/internal/ips/)

[^package]: The package in the repository
