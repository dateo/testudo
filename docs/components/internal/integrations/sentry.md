---
type: Component
title: "internal/integrations/sentry"
description: "Package sentry wraps github.com/getsentry/sentry-go behind a DSN-gated Init/Capture/Recover surface."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/integrations/sentry"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/integrations/sentry/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/integrations/sentry

## Responsibility

Package sentry wraps github.com/getsentry/sentry-go behind a DSN-gated Init/Capture/Recover surface.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/integrations/sentry` |
| Files | 1 |

## Used by

- [cmd/testudo](../../cmd/testudo.md)
- [internal/engine](../engine.md)
- [internal/tui](../tui.md)

## Technologies

- [sentry-go](../../../technologies/go/sentry-go.md)

# Citations

- `package`: [internal/integrations/sentry/](https://github.com/dateo/testudo/blob/main/internal/integrations/sentry/)

[^package]: The package in the repository
