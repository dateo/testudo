---
type: FAQ
title: "How do I scrape Testudo with Prometheus?"
question: "How do I scrape Testudo with Prometheus?"
description: "Create a read-only API token and scrape /metrics with it as a bearer token."
status: draft
tags: [faq]
sources:
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/web.go"
    title: "The health endpoints"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# How do I scrape Testudo with Prometheus?

**Short answer:** Create a read-only API token and scrape /metrics with it as a bearer token.

`/metrics` needs a session or an API token. Create a token with read permissions only and scrape with `Authorization: Bearer <token>`. `/healthz` and `/readyz` need no login.[^web]

**Read more:** [Monitor Testudo](../operations/monitoring.md).

# Citations

- `web`: [The health endpoints](https://github.com/dateo/testudo/blob/main/internal/web/web.go)

[^web]: The health endpoints
