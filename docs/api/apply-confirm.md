---
type: API Endpoint
title: "/api/v1/apply/confirm"
description: "POST Keep the pending change."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/apply/confirm"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/apply/confirm

## POST

Keep the pending change

| Status | Meaning |
| --- | --- |
| 204 | Done |
| 409 | Nothing is waiting for confirmation. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
