---
type: API Endpoint
title: "/api/v1/assistant-conversations/{id}/export"
description: "GET One of the caller's conversations as Markdown."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/assistant-conversations/{id}/export"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/assistant-conversations/{id}/export

## GET

One of the caller's conversations as Markdown

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Markdown |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
