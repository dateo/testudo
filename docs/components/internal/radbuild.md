---
type: Component
title: "internal/radbuild"
description: "Package radbuild checks that the FreeRADIUS on this node is the build shipped with Testudo (docs/decisions/0026-nac.md R1): the manifest of that build is embedded here (scripts/freeradius/build.sh writes it), and the installed files must have exactly its hashes."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/radbuild"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/radbuild/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/radbuild

## Responsibility

Package radbuild checks that the FreeRADIUS on this node is the build shipped with Testudo (docs/decisions/0026-nac.md R1): the manifest of that build is embedded here (scripts/freeradius/build.sh writes it), and the installed files must have exactly its hashes.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/radbuild` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/radstage](radstage.md)

# Citations

- `package`: [internal/radbuild/](https://github.com/dateo/testudo/blob/main/internal/radbuild/)

[^package]: The package in the repository
