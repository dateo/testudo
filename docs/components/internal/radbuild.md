---
type: Component
title: "internal/radbuild"
description: "Package radbuild checks that the FreeRADIUS on this node is the build shipped with Testudo (docs/decisions/0026-nac.md R1): the manifest of that build is embedded here (scripts/freeradius/build.sh writes it), and the installed files must have exactly its hashes."
resource: "testudo:go/internal/radbuild"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/radbuild/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/radbuild

## Responsibility

Package radbuild checks that the FreeRADIUS on this node is the build shipped with Testudo (docs/decisions/0026-nac.md R1): the manifest of that build is embedded here (scripts/freeradius/build.sh writes it), and the installed files must have exactly its hashes.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/radbuild` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/radstage](radstage.md)

[^package]: The package in the repository
