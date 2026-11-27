---
type: API Endpoint
title: "/api/v1/lb-backend-pools/{id}"
description: "DELETE Delete a Backend pool; GET Read a Backend pool; PUT Replace a Backend pool."
resource: "testudo:api/api/v1/lb-backend-pools/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/lb-backend-pools/{id}

## DELETE

Delete a Backend pool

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

Read a Backend pool

| Status | Meaning |
| --- | --- |
| 200 | Backend pool |
| 404 |  |

## PUT

Replace a Backend pool

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Backend pool |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
