---
type: Component
title: "internal/nflog"
description: "Package nflog reads the packets that nftables rules log to a netfilter log group (\"log group N\"), over the kernel's nfnetlink_log interface."
resource: "testudo:go/internal/nflog"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/nflog/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/nflog

## Responsibility

Package nflog reads the packets that nftables rules log to a netfilter log group ("log group N"), over the kernel's nfnetlink_log interface.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/nflog` |
| Files | 2 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)
- [internal/netops](netops.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

[^package]: The package in the repository
