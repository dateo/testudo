---
type: API Endpoint
title: "/api/v1/assistant/health/probe"
description: "POST As GET /api/v1/assistant/health, and ask the model one test question with one tool."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/assistant/health/probe"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/assistant/health/probe

## POST

As GET /api/v1/assistant/health, and ask the model one test question with one tool

| Status | Meaning |
| --- | --- |
| 200 | Health |
| 403 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
