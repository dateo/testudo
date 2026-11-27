---
type: Component
title: "internal/ifstage"
description: "Package ifstage configures the network devices the model's interfaces name: their addresses, a DHCP client, the MTU and the link state."
resource: "testudo:go/internal/ifstage"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/ifstage/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/ifstage

## Responsibility

Package ifstage configures the network devices the model's interfaces name: their addresses, a DHCP client, the MTU and the link state.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/ifstage` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)

[^package]: The package in the repository
