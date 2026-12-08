---
type: Component
title: "internal/pam"
description: "Package pam is Testudo's privileged-access control plane: requests for access, their approval, and grants - the just-in-time, time-boxed permissions a request turns into, which end on time with their live connections cut."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-08T18:25:23Z"
resource: "testudo:go/internal/pam"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/"
generated: { by: process:docgen, at: 2026-12-08T18:25:23Z }
---

# internal/pam

## Responsibility

Package pam is Testudo's privileged-access control plane: requests for access, their approval, and grants - the just-in-time, time-boxed permissions a request turns into, which end on time with their live connections cut.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/pam` |
| Files | 1 |

## Uses

- [internal/auth](auth.md)
- [internal/counters](counters.md)
- [internal/model](model.md)
- [internal/netops](netops.md)
- [internal/storage](storage.md)

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/pam/](https://github.com/dateo/testudo/blob/main/internal/pam/)

[^package]: The package in the repository
