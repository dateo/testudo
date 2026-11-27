---
type: Component
title: "internal/docgen"
description: "Package docgen keeps docs/ a valid Open Knowledge Format bundle (prompt 18, docs/development/documentation-audit.md): it writes the index.md of every directory and the root log.md, and checks every concept: its frontmatter, its type against docs/okf-types.md, its description and its links."
resource: "testudo:go/internal/docgen"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/docgen/"
generated: { by: process:docgen, at: 2026-11-27T12:25:21Z }
---

# internal/docgen

## Responsibility

Package docgen keeps docs/ a valid Open Knowledge Format bundle (prompt 18, docs/development/documentation-audit.md): it writes the index.md of every directory and the root log.md, and checks every concept: its frontmatter, its type against docs/okf-types.md, its description and its links.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/docgen` |
| Files | 10 |

## Uses

- [internal/logstore](logstore.md)
- [internal/model](model.md)
- [internal/web](web.md)

## Used by

- [internal/docgen/cmd/docgen](docgen/cmd/docgen.md)

## External imports

- `github.com/noahzmr/testudo/internal/okf`

[^package]: The package in the repository
