---
type: Component
title: "internal/update"
description: "Package update checks and stages signed releases of the appliance (docs/decisions/0047-appliance-updates.md): a channel's signed index names releases, a release's signed SHA256SUMS names its files, and nothing is installed that does not match both."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-12T20:24:14Z"
resource: "testudo:go/internal/update"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/update/"
generated: { by: process:docgen, at: 2026-12-12T20:24:14Z }
---

# internal/update

## Responsibility

Package update checks and stages signed releases of the appliance (docs/decisions/0047-appliance-updates.md): a channel's signed index names releases, a release's signed SHA256SUMS names its files, and nothing is installed that does not match both.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/update` |
| Files | 4 |

## Uses

- [internal/backup](backup.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/engine](engine.md)
- [internal/netops](netops.md)
- [internal/web](web.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

# Citations

- `package`: [internal/update/](https://github.com/dateo/testudo/blob/main/internal/update/)

[^package]: The package in the repository
