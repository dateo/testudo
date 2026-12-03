---
type: API Endpoint
title: "/api/v1/history"
description: "GET Committed records, newest first, with before and after per object."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/history"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/history

## GET

Committed records, newest first, with before and after per object

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `before` | query | false |  |
| `limit` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Records |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
