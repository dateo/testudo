---
type: Component
title: "internal/jobs"
description: "Package jobs runs the node's long tasks (scans, imports, feed refreshes, applies) so they outlive the request that started them, show progress and can be cancelled (ADR 0012)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/jobs"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/jobs/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/jobs

## Responsibility

Package jobs runs the node's long tasks (scans, imports, feed refreshes, applies) so they outlive the request that started them, show progress and can be cancelled ([ADR 0012](../../decisions/0012-discovery-jobs.md)).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/jobs` |
| Files | 1 |

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/storage](storage.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/jobs/](https://github.com/dateo/testudo/blob/main/internal/jobs/)

[^package]: The package in the repository
