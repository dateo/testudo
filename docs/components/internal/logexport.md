---
type: Component
title: "internal/logexport"
description: "Package logexport sends Testudo's records to a log collector or SIEM: syslog (RFC 5424) or CEF over UDP, TCP or TLS, or JSON lines."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/logexport"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/logexport/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/logexport

## Responsibility

Package logexport sends Testudo's records to a log collector or SIEM: syslog (RFC 5424) or CEF over UDP, TCP or TLS, or JSON lines.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/logexport` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/logexport/](https://github.com/dateo/testudo/blob/main/internal/logexport/)

[^package]: The package in the repository
