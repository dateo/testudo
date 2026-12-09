---
type: Component
title: "internal/testutil/personas"
description: "Package personas loads the QA personas of docs/development/testing/personas.md into a model store: the fixture world's sites, the built-in roles, the personas' own roles and one user object per persona that signs in."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-09T08:00:54Z"
resource: "testudo:go/internal/testutil/personas"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/testutil/personas/"
generated: { by: process:docgen, at: 2026-12-09T08:00:54Z }
---

# internal/testutil/personas

## Responsibility

Package personas loads the QA personas of docs/development/testing/personas.md into a model store: the fixture world's sites, the built-in roles, the personas' own roles and one user object per persona that signs in.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/testutil/personas` |
| Files | 1 |

## Uses

- [internal/confstore](../confstore.md)
- [internal/identity](../identity.md)
- [internal/model](../model.md)

## Used by

- [internal/testutil/personas/seed](personas/seed.md)

# Citations

- `package`: [internal/testutil/personas/](https://github.com/dateo/testudo/blob/main/internal/testutil/personas/)

[^package]: The package in the repository
