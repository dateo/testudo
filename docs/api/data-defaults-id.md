---
type: API Endpoint
title: "/api/v1/data-defaults/{id}"
description: "DELETE Delete a Default data; GET Read a Default data; PUT Replace a Default data."
resource: "testudo:api/api/v1/data-defaults/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/data-defaults/{id}

## DELETE

Delete a Default data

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

Read a Default data

| Status | Meaning |
| --- | --- |
| 200 | Default data |
| 404 |  |

## PUT

Replace a Default data

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Default data |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
