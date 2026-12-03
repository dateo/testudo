---
type: Component
title: "internal/fwstage"
description: "Package fwstage applies the nftables ruleset that internal/fwrender produces from the model: the policy and baseline, the rules, NAT, kernel load balancing, access grants."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/fwstage"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwstage/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/fwstage

## Responsibility

Package fwstage applies the nftables ruleset that internal/fwrender produces from the model: the policy and baseline, the rules, NAT, kernel load balancing, access grants.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/fwstage` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/fwrender](fwrender.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)

# Citations

- `package`: [internal/fwstage/](https://github.com/dateo/testudo/blob/main/internal/fwstage/)

[^package]: The package in the repository
