---
type: Component
title: "internal/testnet"
description: "Package testnet builds throwaway network topologies for integration tests: network namespaces joined by veth pairs, all inside a private namespace so nothing a test does can reach the host's interfaces, routes or ruleset."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/testnet"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/testnet/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/testnet

## Responsibility

Package testnet builds throwaway network topologies for integration tests: network namespaces joined by veth pairs, all inside a private namespace so nothing a test does can reach the host's interfaces, routes or ruleset.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/testnet` |
| Files | 1 |

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [iproute2-and-netlink](../../technologies/daemons/iproute2-and-netlink.md)

# Citations

- `package`: [internal/testnet/](https://github.com/dateo/testudo/blob/main/internal/testnet/)

[^package]: The package in the repository
