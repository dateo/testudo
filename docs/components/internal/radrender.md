---
type: Component
title: "internal/radrender"
description: "Package radrender turns what Testudo decided about network access into FreeRADIUS's configuration (docs/decisions/0026-nac.md R2)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/radrender"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/radrender/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/radrender

## Responsibility

Package radrender turns what Testudo decided about network access into FreeRADIUS's configuration (docs/decisions/0026-nac.md R2).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/radrender` |
| Files | 1 |

## Used by

- [internal/nac](nac.md)
- [internal/radrender/v3](radrender/v3.md)
- [internal/radstage](radstage.md)

# Citations

- `package`: [internal/radrender/](https://github.com/dateo/testudo/blob/main/internal/radrender/)

[^package]: The package in the repository
