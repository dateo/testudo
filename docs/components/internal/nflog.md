---
type: Component
title: "internal/nflog"
description: "Package nflog reads the packets that nftables rules log to a netfilter log group (\"log group N\"), over the kernel's nfnetlink_log interface."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/nflog"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/nflog/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/nflog

## Responsibility

Package nflog reads the packets that nftables rules log to a netfilter log group ("log group N"), over the kernel's nfnetlink_log interface.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/nflog` |
| Files | 2 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)
- [internal/netops](netops.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

# Citations

- `package`: [internal/nflog/](https://github.com/dateo/testudo/blob/main/internal/nflog/)

[^package]: The package in the repository
