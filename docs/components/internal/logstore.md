---
type: Component
title: "internal/logstore"
description: "Package logstore keeps the node's log records (ADR 0011): one SQLite file per category and day under its directory, so retention is a file delete, each index stays small and log writes stay away from the main database."
resource: "testudo:go/internal/logstore"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/logstore/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/logstore

## Responsibility

Package logstore keeps the node's log records (ADR 0011): one SQLite file per category and day under its directory, so retention is a file delete, each index stays small and log writes stay away from the main database.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/logstore` |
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

[^package]: The package in the repository
