---
type: Component
title: "internal/signins"
description: "Package signins names the secret-store entries that decide who is signed in to the console (ADR 0055): sessions, and the tickets and grants of published services that hang on them."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T09:37:50Z"
resource: "testudo:go/internal/signins"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/signins/"
generated: { by: process:docgen, at: 2026-12-19T09:37:50Z }
---

# internal/signins

## Responsibility

Package signins names the secret-store entries that decide who is signed in to the console (ADR 0055): sessions, and the tickets and grants of published services that hang on them.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/signins` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/signins/](https://github.com/dateo/testudo/blob/main/internal/signins/)

[^package]: The package in the repository
