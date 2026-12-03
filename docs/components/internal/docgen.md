---
type: Component
title: "internal/docgen"
description: "Package docgen keeps docs/ a valid Open Knowledge Format bundle (prompt 18, docs/development/documentation-audit.md): it writes the index.md of every directory and the root log.md, and checks every concept: its frontmatter, its type against docs/okf-types.md, its description and its links."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/docgen"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/docgen/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/docgen

## Responsibility

Package docgen keeps docs/ a valid Open Knowledge Format bundle (prompt 18, docs/development/documentation-audit.md): it writes the index.md of every directory and the root log.md, and checks every concept: its frontmatter, its type against docs/okf-types.md, its description and its links.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/docgen` |
| Files | 10 |

## Uses

- [internal/logstore](logstore.md)
- [internal/model](model.md)
- [internal/okf](okf.md)
- [internal/web](web.md)

## Used by

- [internal/docgen/cmd/docgen](docgen/cmd/docgen.md)

# Citations

- `package`: [internal/docgen/](https://github.com/dateo/testudo/blob/main/internal/docgen/)

[^package]: The package in the repository
