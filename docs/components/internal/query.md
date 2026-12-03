---
type: Component
title: "internal/query"
description: "Package query filters and sorts lists of JSON objects with the console table's terms (internal/web/assets/table.js, TQ): free text, field:value, -field:value to exclude, a,b for any of, \"quoted values\", addresses by containment (src:10.1.0.0/16), numbers by comparison (hits:\u003e1000, 100-200)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/query"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/query/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/query

## Responsibility

Package query filters and sorts lists of JSON objects with the console table's terms (internal/web/assets/table.js, TQ): free text, field:value, -field:value to exclude, a,b for any of, "quoted values", addresses by containment (src:10.1.0.0/16), numbers by comparison (hits:>1000, 100-200).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/query` |
| Files | 1 |

## Used by

- [internal/confapi](confapi.md)
- [internal/logstore](logstore.md)

# Citations

- `package`: [internal/query/](https://github.com/dateo/testudo/blob/main/internal/query/)

[^package]: The package in the repository
