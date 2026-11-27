---
type: API Endpoint
title: "/api/v1/lb-routers/{id}"
description: "DELETE Delete a Router; GET Read a Router; PUT Replace a Router."
resource: "testudo:api/api/v1/lb-routers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/lb-routers/{id}

## DELETE

Delete a Router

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

Read a Router

| Status | Meaning |
| --- | --- |
| 200 | Router |
| 404 |  |

## PUT

Replace a Router

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Router |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
