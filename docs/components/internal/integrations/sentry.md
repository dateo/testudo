---
type: Component
title: "internal/integrations/sentry"
description: "Package sentry wraps github.com/getsentry/sentry-go behind a DSN-gated Init/Capture/Recover surface."
resource: "testudo:go/internal/integrations/sentry"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/integrations/sentry/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/integrations/sentry

## Responsibility

Package sentry wraps github.com/getsentry/sentry-go behind a DSN-gated Init/Capture/Recover surface.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/integrations/sentry` |
| Files | 1 |

## Used by

- [cmd/testudo](../../cmd/testudo.md)
- [internal/engine](../engine.md)
- [internal/tui](../tui.md)

## Technologies

- [sentry-go](../../../technologies/go/sentry-go.md)

[^package]: The package in the repository
