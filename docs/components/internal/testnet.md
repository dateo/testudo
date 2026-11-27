---
type: Component
title: "internal/testnet"
description: "Package testnet builds throwaway network topologies for integration tests: network namespaces joined by veth pairs, all inside a private namespace so nothing a test does can reach the host's interfaces, routes or ruleset."
resource: "testudo:go/internal/testnet"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/testnet/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/testnet

## Responsibility

Package testnet builds throwaway network topologies for integration tests: network namespaces joined by veth pairs, all inside a private namespace so nothing a test does can reach the host's interfaces, routes or ruleset.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/testnet` |
| Files | 1 |

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)

[^package]: The package in the repository
