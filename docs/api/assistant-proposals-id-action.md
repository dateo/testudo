---
type: API Endpoint
title: "/api/v1/assistant-proposals/{id}/{action}"
description: "POST Accept (into a new change set of the caller, or the one named) or dismiss one of the caller's proposals, with the hash shown; nothing is applied."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/assistant-proposals/{id}/{action}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/assistant-proposals/{id}/{action}

## POST

Accept (into a new change set of the caller, or the one named) or dismiss one of the caller's proposals, with the hash shown; nothing is applied

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | true |  |
| `action` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Decided |
| 400 |  |
| 403 |  |
| 404 |  |
| 409 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
