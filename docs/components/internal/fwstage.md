---
type: Component
title: "internal/fwstage"
description: "Package fwstage applies the nftables ruleset that internal/fwrender produces from the model: the policy and baseline, the rules, NAT, kernel load balancing, access grants."
resource: "testudo:go/internal/fwstage"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/fwstage/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/fwstage

## Responsibility

Package fwstage applies the nftables ruleset that internal/fwrender produces from the model: the policy and baseline, the rules, NAT, kernel load balancing, access grants.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/fwstage` |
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

[^package]: The package in the repository
