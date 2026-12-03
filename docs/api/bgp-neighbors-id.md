---
type: API Endpoint
title: "/api/v1/bgp-neighbors/{id}"
description: "DELETE Delete a BGP neighbor; GET Read a BGP neighbor; PUT Replace a BGP neighbor."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/bgp-neighbors/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/bgp-neighbors/{id}

## DELETE

Delete a BGP neighbor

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

Read a BGP neighbor

| Status | Meaning |
| --- | --- |
| 200 | BGP neighbor |
| 404 |  |

## PUT

Replace a BGP neighbor

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | BGP neighbor |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
