---
type: Component
title: "internal/jobs"
description: "Package jobs runs the node's long tasks (scans, imports, feed refreshes, applies) so they outlive the request that started them, show progress and can be cancelled (ADR 0012)."
resource: "testudo:go/internal/jobs"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/jobs/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/jobs

## Responsibility

Package jobs runs the node's long tasks (scans, imports, feed refreshes, applies) so they outlive the request that started them, show progress and can be cancelled ([ADR 0012](../../decisions/0012-discovery-jobs.md)).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/jobs` |
| Files | 1 |

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/storage](storage.md)
- [internal/web](web.md)

[^package]: The package in the repository
