---
type: Component
title: "internal/guacproto"
description: "Package guacproto speaks the Guacamole protocol to guacd: instructions as guacd writes them, and the select/connect handshake the console's tunnel makes before it copies a session's instructions both ways (docs/decisions/0046-managed-guacd.md)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:go/internal/guacproto"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/guacproto/"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# internal/guacproto

## Responsibility

Package guacproto speaks the Guacamole protocol to guacd: instructions as guacd writes them, and the select/connect handshake the console's tunnel makes before it copies a session's instructions both ways (docs/decisions/0046-managed-guacd.md).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/guacproto` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/guacproto/](https://github.com/dateo/testudo/blob/main/internal/guacproto/)

[^package]: The package in the repository
