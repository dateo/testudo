---
type: API Endpoint
title: "/api/v1/xdp-filters/{id}"
description: "DELETE Delete a Early drop; GET Read a Early drop; PUT Replace a Early drop."
resource: "testudo:api/api/v1/xdp-filters/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/xdp-filters/{id}

## DELETE

Delete a Early drop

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

Read a Early drop

| Status | Meaning |
| --- | --- |
| 200 | Early drop |
| 404 |  |

## PUT

Replace a Early drop

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Early drop |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
