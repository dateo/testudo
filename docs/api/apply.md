---
type: API Endpoint
title: "/api/v1/apply"
description: "GET The change waiting for confirmation, if any; POST Commit and apply several change sets as one transaction."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/apply"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/apply

## GET

The change waiting for confirmation, if any

| Status | Meaning |
| --- | --- |
| 200 | Status |

## POST

Commit and apply several change sets as one transaction

| Status | Meaning |
| --- | --- |
| 200 | The change is live and waits for confirmation until the deadline. |
| 409 |  |
| 422 |  |
| 423 |  |
| 502 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
