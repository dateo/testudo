---
type: Component
title: "internal/nac"
description: "Package nac is Testudo's network access control (docs/development/design-system/nac/ adr-nac.md): what one node's FreeRADIUS is configured with, and how a request is decided."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-05T19:08:11Z"
resource: "testudo:go/internal/nac"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/nac/"
generated: { by: process:docgen, at: 2026-12-05T19:08:11Z }
---

# internal/nac

## Responsibility

Package nac is Testudo's network access control (docs/development/design-system/nac/ adr-nac.md): what one node's FreeRADIUS is configured with, and how a request is decided.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/nac` |
| Files | 9 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/radrender](radrender.md)

## Used by

- [internal/assistant](assistant.md)
- [internal/engine](engine.md)
- [internal/radstage](radstage.md)
- [internal/web](web.md)
- [internal/wifiprofile](wifiprofile.md)

## Technologies

- [freeradius](../../technologies/daemons/freeradius.md)

# Citations

- `package`: [internal/nac/](https://github.com/dateo/testudo/blob/main/internal/nac/)

[^package]: The package in the repository
