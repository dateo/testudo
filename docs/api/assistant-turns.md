---
type: API Endpoint
title: "/api/v1/assistant/turns"
description: "POST Ask a question: the answer streams as server-sent events (step, a2ui, done, turn; error)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/assistant/turns"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/assistant/turns

## POST

Ask a question: the answer streams as server-sent events (step, a2ui, done, turn; error). The A2UI messages are built and checked by the server

| Status | Meaning |
| --- | --- |
| 200 | An event stream |
| 400 |  |
| 403 |  |
| 404 |  |
| 429 |  |
| 503 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
