---
type: API Endpoint
title: "/api/v1/interfaces/{id}"
description: "DELETE Delete a Interface; GET Read a Interface; PUT Replace a Interface."
resource: "testudo:api/api/v1/interfaces/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/interfaces/{id}

## DELETE

Delete a Interface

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

Read a Interface

| Status | Meaning |
| --- | --- |
| 200 | Interface |
| 404 |  |

## PUT

Replace a Interface

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Interface |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
