---
type: Technology
title: "SQLite (modernc.org/sqlite)"
description: "The local database of metrics, samples and the log store, in pure Go without cgo."
tech: go:modernc.org/sqlite
status: draft
tags: [storage, sqlite]
sources:
  - id: storage
    resource: "https://github.com/dateo/testudo/blob/main/internal/storage/"
    title: "Storage"
  - id: logstore
    resource: "https://github.com/dateo/testudo/blob/main/internal/logstore/"
    title: "The log store"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# SQLite (modernc.org/sqlite)

SQLite is an embedded SQL database in one file. modernc.org/sqlite is SQLite translated to Go, so no C compiler is needed.

## Why Testudo uses it

Metrics, alerts and logs need queries and retention, not a server. Pure Go keeps the build static and cross-compilable.

## How Testudo uses it

Storage keeps metrics, samples and alerts in SQLite; the log store keeps its partitions there.[^storage][^logstore] Secrets never go into SQLite. See [storage and retention](../../architecture/storage-and-retention.md).

## Debugging

- `sqlite3 <file> '.tables'` reads a copy of a database (never the live file while Testudo writes).

## Upstream

- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite)
- [SQLite](https://sqlite.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `modernc.org/sqlite` | v1.50.1 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `storage`: [Storage](https://github.com/dateo/testudo/blob/main/internal/storage/)
- `logstore`: [The log store](https://github.com/dateo/testudo/blob/main/internal/logstore/)

[^storage]: Storage
[^logstore]: The log store
