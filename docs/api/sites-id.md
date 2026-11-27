---
type: API Endpoint
title: "/api/v1/sites/{id}"
description: "DELETE Delete a Site; GET Read a Site; PUT Replace a Site."
resource: "testudo:api/api/v1/sites/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/sites/{id}

## DELETE

Delete a Site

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

Read a Site

| Status | Meaning |
| --- | --- |
| 200 | Site |
| 404 |  |

## PUT

Replace a Site

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Site |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
