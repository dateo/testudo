---
type: Component
title: "internal/ifstage"
description: "Package ifstage configures the network devices the model's interfaces name: their addresses, a DHCP client, the MTU and the link state."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/ifstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/ifstage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/ifstage

## Responsibility

Package ifstage configures the network devices the model's interfaces name: their addresses, a DHCP client, the MTU and the link state.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/ifstage` |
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

# Citations

- `package`: [internal/ifstage/](https://github.com/dateo/testudo/blob/main/internal/ifstage/)

[^package]: The package in the repository
