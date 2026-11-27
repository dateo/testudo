---
type: Component
title: "internal/pam"
description: "Package pam is Testudo's privileged-access control plane: requests for access, their approval, and grants - the just-in-time, time-boxed permissions a request turns into, which end on time with their live connections cut."
resource: "testudo:go/internal/pam"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/pam/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/pam

## Responsibility

Package pam is Testudo's privileged-access control plane: requests for access, their approval, and grants - the just-in-time, time-boxed permissions a request turns into, which end on time with their live connections cut.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/pam` |
| Files | 1 |

## Uses

- [internal/auth](auth.md)
- [internal/counters](counters.md)
- [internal/netops](netops.md)
- [internal/storage](storage.md)

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

[^package]: The package in the repository
