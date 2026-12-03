---
type: Technology
title: "Sentry SDK"
description: "Optional crash and error reporting to a Sentry server named in the settings."
tech: go:github.com/getsentry/sentry-go
status: draft
tags: [telemetry, integrations]
sources:
  - id: sentry
    resource: "https://github.com/dateo/testudo/blob/main/internal/integrations/sentry/sentry.go"
    title: "The Sentry integration"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Sentry SDK

Sentry collects errors and crashes with their stack traces; sentry-go is its SDK.

## Why Testudo uses it

Panics in a long-running appliance should not be found by chance in a journal.

## How Testudo uses it

With a DSN in the settings, panics and reported errors go to that Sentry server; without one nothing is sent.[^sentry]

## Debugging

- No events arriving: the DSN, and whether the node may reach the Sentry server.

## Upstream

- [sentry-go](https://github.com/getsentry/sentry-go)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/getsentry/sentry-go` | v0.46.2 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `sentry`: [The Sentry integration](https://github.com/dateo/testudo/blob/main/internal/integrations/sentry/sentry.go)

[^sentry]: The Sentry integration
