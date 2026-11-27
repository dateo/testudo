---
type: Component
title: "internal/privsep"
description: "Package privsep implements Testudo's privilege-separation transport: a thin privileged helper process holds CAP_NET_RAW / CAP_NET_ADMIN and performs the narrow set of operations that need them, while the main engine (web server, TUI, collectors, analyzers) runs unprivileged and talks to the helper over a local SOCK_SEQPACKET socket."
resource: "testudo:go/internal/privsep"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/privsep/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/privsep

## Responsibility

Package privsep implements Testudo's privilege-separation transport: a thin privileged helper process holds CAP_NET_RAW / CAP_NET_ADMIN and performs the narrow set of operations that need them, while the main engine (web server, TUI, collectors, analyzers) runs unprivileged and talks to the helper over a local SOCK_SEQPACKET socket.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/privsep` |
| Files | 6 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/netops](netops.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [psx](../../technologies/go/psx.md)

[^package]: The package in the repository
