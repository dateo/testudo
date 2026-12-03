---
type: Component
title: "internal/logstore"
description: "Package logstore keeps the node's log records (ADR 0011): one SQLite file per category and day under its directory, so retention is a file delete, each index stays small and log writes stay away from the main database."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/logstore"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/logstore

## Responsibility

Package logstore keeps the node's log records (ADR 0011): one SQLite file per category and day under its directory, so retention is a file delete, each index stays small and log writes stay away from the main database.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/logstore` |
| Files | 1 |

## Uses

- [internal/query](query.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/docgen](docgen.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

## Technologies

- [sqlite](../../technologies/go/sqlite.md)

# Citations

- `package`: [internal/logstore/](https://github.com/dateo/testudo/blob/main/internal/logstore/)

[^package]: The package in the repository
