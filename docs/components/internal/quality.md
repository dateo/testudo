---
type: Component
title: "internal/quality"
description: "Package quality holds the pure baseline-quality logic: the persisted per-(target, day-of-week, hour) rollup model, baseline-relative comparison, the bufferbloat letter grade, and ISP-degradation isolation."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/quality"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/quality/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/quality

## Responsibility

Package quality holds the pure baseline-quality logic: the persisted per-(target, day-of-week, hour) rollup model, baseline-relative comparison, the bufferbloat letter grade, and ISP-degradation isolation.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/quality` |
| Files | 1 |

## Uses

- [internal/probes](probes.md)

## Used by

- [internal/engine](engine.md)
- [internal/tui](tui.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/quality/](https://github.com/dateo/testudo/blob/main/internal/quality/)

[^package]: The package in the repository
