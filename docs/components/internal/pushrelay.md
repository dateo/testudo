---
type: Component
title: "internal/pushrelay"
description: "Package pushrelay is the push relay of ADR 0042: a small service, run by dateo, that holds the app's APNs key so that nodes need none."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-21T09:40:53Z"
resource: "testudo:go/internal/pushrelay"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/pushrelay/"
generated: { by: process:docgen, at: 2026-12-21T09:40:53Z }
---

# internal/pushrelay

## Responsibility

Package pushrelay is the push relay of ADR 0042: a small service, run by dateo, that holds the app's APNs key so that nodes need none.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/pushrelay` |
| Files | 5 |

## Uses

- [internal/push](push.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/pushrelay/](https://github.com/dateo/testudo/blob/main/internal/pushrelay/)

[^package]: The package in the repository
