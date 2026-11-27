---
type: Component
title: "internal/quality"
description: "Package quality holds the pure baseline-quality logic: the persisted per-(target, day-of-week, hour) rollup model, baseline-relative comparison, the bufferbloat letter grade, and ISP-degradation isolation."
resource: "testudo:go/internal/quality"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/quality/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/quality

## Responsibility

Package quality holds the pure baseline-quality logic: the persisted per-(target, day-of-week, hour) rollup model, baseline-relative comparison, the bufferbloat letter grade, and ISP-degradation isolation.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/quality` |
| Files | 1 |

## Uses

- [internal/probes](probes.md)

## Used by

- [internal/engine](engine.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

[^package]: The package in the repository
