---
type: Component
title: "internal/radrender"
description: "Package radrender turns what Testudo decided about network access into FreeRADIUS's configuration (docs/decisions/0026-nac.md R2)."
resource: "testudo:go/internal/radrender"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/radrender/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/radrender

## Responsibility

Package radrender turns what Testudo decided about network access into FreeRADIUS's configuration (docs/decisions/0026-nac.md R2).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/radrender` |
| Files | 1 |

## Used by

- [internal/nac](nac.md)
- [internal/radrender/v3](radrender/v3.md)
- [internal/radstage](radstage.md)

[^package]: The package in the repository
