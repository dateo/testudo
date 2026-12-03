---
type: Component
title: "internal/privsep"
description: "Package privsep implements Testudo's privilege-separation transport: a thin privileged helper process holds CAP_NET_RAW / CAP_NET_ADMIN and performs the narrow set of operations that need them, while the main engine (web server, TUI, collectors, analyzers) runs unprivileged and talks to the helper over a local SOCK_SEQPACKET socket."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/privsep"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/privsep

## Responsibility

Package privsep implements Testudo's privilege-separation transport: a thin privileged helper process holds CAP_NET_RAW / CAP_NET_ADMIN and performs the narrow set of operations that need them, while the main engine (web server, TUI, collectors, analyzers) runs unprivileged and talks to the helper over a local SOCK_SEQPACKET socket.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/privsep` |
| Files | 6 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/netops](netops.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [psx](../../technologies/go/psx.md)

# Citations

- `package`: [internal/privsep/](https://github.com/dateo/testudo/blob/main/internal/privsep/)

[^package]: The package in the repository
