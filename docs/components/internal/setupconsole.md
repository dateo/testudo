---
type: Component
title: "internal/setupconsole"
description: "Package setupconsole is the console on an appliance's screen (tty1): which port is which, where the Web UI is, a new password for the administrator and a new address for a port, without a browser."
resource: "testudo:go/internal/setupconsole"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/setupconsole/"
generated: { by: process:docgen, at: 2026-11-30T20:42:00Z }
---

# internal/setupconsole

## Responsibility

Package setupconsole is the console on an appliance's screen (tty1): which port is which, where the Web UI is, a new password for the administrator and a new address for a port, without a browser.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/setupconsole` |
| Files | 6 |

## Used by

- [cmd/testudo](../cmd/testudo.md)

## Technologies

- [bubbletea](../../technologies/go/bubbletea.md)
- [golang-x](../../technologies/go/golang-x.md)

[^package]: The package in the repository
