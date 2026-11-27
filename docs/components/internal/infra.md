---
type: Component
title: "internal/infra"
description: "Package infra maps the network infrastructure from what its switches and firewalls report over SNMP (ADR 0018): their identity, their ports with state and VLAN configuration, their LLDP and CDP neighbours, the MACs they learned and their ARP tables."
resource: "testudo:go/internal/infra"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/infra/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/infra

## Responsibility

Package infra maps the network infrastructure from what its switches and firewalls report over SNMP (ADR 0018): their identity, their ports with state and VLAN configuration, their LLDP and CDP neighbours, the MACs they learned and their ARP tables.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/infra` |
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

[^package]: The package in the repository
