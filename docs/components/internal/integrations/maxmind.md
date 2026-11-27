---
type: Component
title: "internal/integrations/maxmind"
description: "Package maxmind enriches observed IPs with country / ASN / anonymity signals from MaxMind GeoLite2 / GeoIP2 .mmdb databases."
resource: "testudo:go/internal/integrations/maxmind"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/integrations/maxmind/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/integrations/maxmind

## Responsibility

Package maxmind enriches observed IPs with country / ASN / anonymity signals from MaxMind GeoLite2 / GeoIP2 .mmdb databases.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/integrations/maxmind` |
| Files | 3 |

## Used by

- [internal/engine](../engine.md)
- [internal/tui](../tui.md)

## Technologies

- [maxmind](../../../technologies/go/maxmind.md)

[^package]: The package in the repository
