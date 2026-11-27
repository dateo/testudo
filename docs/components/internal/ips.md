---
type: Component
title: "internal/ips"
description: "Package ips runs Suricata as the appliance's intrusion prevention: its configuration, the rule sources kept on the node, the datasets made from the intelligence records, the control socket, and the events it writes."
resource: "testudo:go/internal/ips"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/ips/"
generated: { by: process:docgen, at: 2026-11-27T06:58:01Z }
---

# internal/ips

## Responsibility

Package ips runs Suricata as the appliance's intrusion prevention: its configuration, the rule sources kept on the node, the datasets made from the intelligence records, the control socket, and the events it writes.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/ips` |
| Files | 7 |

## Uses

- [internal/intel](intel.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/extdata](extdata.md)
- [internal/ipsstage](ipsstage.md)

[^package]: The package in the repository
