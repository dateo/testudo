---
type: Component
title: "internal/infra"
description: "Package infra maps the network infrastructure from what its switches and firewalls report over SNMP (ADR 0018): their identity, their ports with state and VLAN configuration, their LLDP and CDP neighbours, the MACs they learned and their ARP tables."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/infra"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/infra/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/infra

## Responsibility

Package infra maps the network infrastructure from what its switches and firewalls report over SNMP (ADR 0018): their identity, their ports with state and VLAN configuration, their LLDP and CDP neighbours, the MACs they learned and their ARP tables.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/infra` |
| Files | 15 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)
- [internal/netcheck](netcheck.md)
- [internal/storage](storage.md)
- [internal/topograph](topograph.md)
- [internal/web](web.md)

## Technologies

- [snmp](../../technologies/daemons/snmp.md)

# Citations

- `package`: [internal/infra/](https://github.com/dateo/testudo/blob/main/internal/infra/)

[^package]: The package in the repository
