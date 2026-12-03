---
type: API Endpoint
title: "/api/v1/wg-peers/{id}/client-config"
description: "GET A peer's client configuration, with placeholders where its two secrets go."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/wg-peers/{id}/client-config"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/wg-peers/{id}/client-config

## GET

A peer's client configuration, with placeholders where its two secrets go

| Status | Meaning |
| --- | --- |
| 200 | Configuration |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
