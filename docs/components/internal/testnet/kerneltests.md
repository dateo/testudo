---
type: Component
title: "internal/testnet/kerneltests"
description: "Package kerneltests finds the tests that need a real kernel (network namespaces, nftables, the managed daemons), so scripts/netns-tests.sh runs every one of them and none is forgotten (docs/decisions/0027-test-architecture.md, T1 layer 5)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/testnet/kerneltests"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/testnet/kerneltests/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/testnet/kerneltests

## Responsibility

Package kerneltests finds the tests that need a real kernel (network namespaces, nftables, the managed daemons), so scripts/netns-tests.sh runs every one of them and none is forgotten (docs/decisions/0027-test-architecture.md, T1 layer 5).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/testnet/kerneltests` |
| Files | 1 |

## Used by

- [internal/testnet/kerneltests/list](kerneltests/list.md)

# Citations

- `package`: [internal/testnet/kerneltests/](https://github.com/dateo/testudo/blob/main/internal/testnet/kerneltests/)

[^package]: The package in the repository
