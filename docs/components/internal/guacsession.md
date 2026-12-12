---
type: Component
title: "internal/guacsession"
description: "Package guacsession keeps the console's open remote sessions on this node (docs/decisions/0046-managed-guacd.md): who has which grant's session open, the caps on them, and closing a grant's sessions when it ends."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:go/internal/guacsession"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/guacsession/"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# internal/guacsession

## Responsibility

Package guacsession keeps the console's open remote sessions on this node (docs/decisions/0046-managed-guacd.md): who has which grant's session open, the caps on them, and closing a grant's sessions when it ends.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/guacsession` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)

## Technologies

- [uuid](../../technologies/go/uuid.md)

# Citations

- `package`: [internal/guacsession/](https://github.com/dateo/testudo/blob/main/internal/guacsession/)

[^package]: The package in the repository
