---
type: Component
title: "internal/logexport"
description: "Package logexport sends Testudo's records to a log collector or SIEM: syslog (RFC 5424) or CEF over UDP, TCP or TLS, or JSON lines."
resource: "testudo:go/internal/logexport"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/logexport/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/logexport

## Responsibility

Package logexport sends Testudo's records to a log collector or SIEM: syslog (RFC 5424) or CEF over UDP, TCP or TLS, or JSON lines.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/logexport` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)
- [internal/web](web.md)

[^package]: The package in the repository
