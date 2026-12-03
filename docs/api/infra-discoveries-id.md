---
type: API Endpoint
title: "/api/v1/infra-discoveries/{id}"
description: "DELETE Delete a Infrastructure discovery; GET Read a Infrastructure discovery; PUT Replace a Infrastructure discovery."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-discoveries/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-discoveries/{id}

## DELETE

Delete a Infrastructure discovery

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 204 | Deleted |
| 404 |  |
| 409 |  |
| 428 |  |

## GET

Read a Infrastructure discovery

| Status | Meaning |
| --- | --- |
| 200 | Infrastructure discovery |
| 404 |  |

## PUT

Replace a Infrastructure discovery

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Infrastructure discovery |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
