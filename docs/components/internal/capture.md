---
type: Component
title: "internal/capture"
description: "Package capture provides pure-Go packet capture via AF_PACKET (Linux)."
resource: "testudo:go/internal/capture"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/capture/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/capture

## Responsibility

Package capture provides pure-Go packet capture via AF_PACKET (Linux).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/capture` |
| Files | 5 |

## Uses

- [internal/events](events.md)
- [internal/flows](flows.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)
- [gopacket](../../technologies/go/gopacket.md)

[^package]: The package in the repository
