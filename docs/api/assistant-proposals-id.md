---
type: API Endpoint
title: "/api/v1/assistant-proposals/{id}"
description: "GET One of the caller's proposals with its ops, for Edit first."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/assistant-proposals/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/assistant-proposals/{id}

## GET

One of the caller's proposals with its ops, for Edit first

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Proposal |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
