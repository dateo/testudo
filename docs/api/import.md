---
type: API Endpoint
title: "/api/v1/import"
description: "POST Replace the model with a snapshot as one transaction; dry_run=1 only reports the diff."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/import"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/import

## POST

Replace the model with a snapshot as one transaction; dry_run=1 only reports the diff

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `dry_run` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | The change is live and waits for confirmation until the deadline. |
| 409 |  |
| 422 |  |
| 423 |  |
| 502 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
