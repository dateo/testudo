---
type: API Endpoint
title: "/api/v1/log-exports/{id}"
description: "DELETE Delete a Log export; GET Read a Log export; PUT Replace a Log export."
resource: "testudo:api/api/v1/log-exports/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/log-exports/{id}

## DELETE

Delete a Log export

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

Read a Log export

| Status | Meaning |
| --- | --- |
| 200 | Log export |
| 404 |  |

## PUT

Replace a Log export

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Log export |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
