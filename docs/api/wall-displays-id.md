---
type: API Endpoint
title: "/api/v1/wall-displays/{id}"
description: "DELETE Delete a Wall display; GET Read a Wall display; PUT Replace a Wall display."
resource: "testudo:api/api/v1/wall-displays/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/wall-displays/{id}

## DELETE

Delete a Wall display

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

Read a Wall display

| Status | Meaning |
| --- | --- |
| 200 | Wall display |
| 404 |  |

## PUT

Replace a Wall display

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Wall display |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
