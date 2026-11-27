---
type: Component
title: "internal/overview"
description: "Package overview holds the overview dashboards as data (ADR O5, docs/decisions/0021-overview-dashboards.md): one definition per area names its question, the sources of its attention line, exactly four KPIs and at most two rows of panels."
resource: "testudo:go/internal/overview"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/overview/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/overview

## Responsibility

Package overview holds the overview dashboards as data (ADR O5, docs/decisions/0021-overview-dashboards.md): one definition per area names its question, the sources of its attention line, exactly four KPIs and at most two rows of panels.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/overview` |
| Files | 1 |

## Used by

- [internal/web](web.md)

[^package]: The package in the repository
