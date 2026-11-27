---
type: API Endpoint
title: "/api/v1/bgp-neighbors/{id}"
description: "DELETE Delete a BGP neighbor; GET Read a BGP neighbor; PUT Replace a BGP neighbor."
resource: "testudo:api/api/v1/bgp-neighbors/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
