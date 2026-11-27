---
type: API Endpoint
title: "/api/v1/bonds/{id}"
description: "DELETE Delete a Bond; GET Read a Bond; PUT Replace a Bond."
resource: "testudo:api/api/v1/bonds/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/bonds/{id}

## DELETE

Delete a Bond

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

Read a Bond

| Status | Meaning |
| --- | --- |
| 200 | Bond |
| 404 |  |

## PUT

Replace a Bond

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Bond |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
