---
type: Component
title: "internal/push"
description: "Package push sends content-free notices to the Testudo app through Apple's push service (APNs), with the operator's own token-based provider key (a .p8 file: ES256 JWT), as marathon's session-broker does (ADR 0042, M2)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-06T18:36:44Z"
resource: "testudo:go/internal/push"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/push/"
generated: { by: process:docgen, at: 2026-12-06T18:36:44Z }
---

# internal/push

## Responsibility

Package push sends content-free notices to the Testudo app through Apple's push service (APNs), with the operator's own token-based provider key (a .p8 file: ES256 JWT), as marathon's session-broker does (ADR 0042, M2).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/push` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/push/](https://github.com/dateo/testudo/blob/main/internal/push/)

[^package]: The package in the repository
