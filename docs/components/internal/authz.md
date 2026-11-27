---
type: Component
title: "internal/authz"
description: "Package authz decides what a principal may do (docs/decisions/0031-annotations-and-permissions.md, P1 to P5 and Z1): one function, Decide, for every route, change, operational action and AI tool call."
resource: "testudo:go/internal/authz"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/authz/"
generated: { by: process:docgen, at: 2026-11-27T13:14:17Z }
---

# internal/authz

## Responsibility

Package authz decides what a principal may do (docs/decisions/0031-annotations-and-permissions.md, P1 to P5 and Z1): one function, Decide, for every route, change, operational action and AI tool call.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/authz` |
| Files | 2 |

## Uses

- [internal/model](model.md)
- [internal/perm](perm.md)

## Used by

- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/identity](identity.md)
- [internal/web](web.md)

[^package]: The package in the repository
