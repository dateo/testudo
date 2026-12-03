---
type: Component
title: "internal/xdp"
description: "Package xdp drops packets from listed networks in the driver, before the kernel builds a socket buffer: the first line against floods from networks that are known to be hostile."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/xdp"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/xdp/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/xdp

## Responsibility

Package xdp drops packets from listed networks in the driver, before the kernel builds a socket buffer: the first line against floods from networks that are known to be hostile.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/xdp` |
| Files | 2 |

## Used by

- [internal/netops](netops.md)
- [internal/xdpstage](xdpstage.md)

## Technologies

- [ebpf](../../technologies/go/ebpf.md)
- [golang-x](../../technologies/go/golang-x.md)

# Citations

- `package`: [internal/xdp/](https://github.com/dateo/testudo/blob/main/internal/xdp/)

[^package]: The package in the repository
