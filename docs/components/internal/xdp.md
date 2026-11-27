---
type: Component
title: "internal/xdp"
description: "Package xdp drops packets from listed networks in the driver, before the kernel builds a socket buffer: the first line against floods from networks that are known to be hostile."
resource: "testudo:go/internal/xdp"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/xdp/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/xdp

## Responsibility

Package xdp drops packets from listed networks in the driver, before the kernel builds a socket buffer: the first line against floods from networks that are known to be hostile.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/xdp` |
| Files | 2 |

## Used by

- [internal/netops](netops.md)
- [internal/xdpstage](xdpstage.md)

## Technologies

- [ebpf](../../technologies/go/ebpf.md)
- [golang-x](../../technologies/go/golang-x.md)

[^package]: The package in the repository
