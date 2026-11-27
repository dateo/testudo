---
type: API Endpoint
title: "/api/v1/node-settings/{id}"
description: "DELETE Delete a Node settings; GET Read a Node settings; PUT Replace a Node settings."
resource: "testudo:api/api/v1/node-settings/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/node-settings/{id}

## DELETE

Delete a Node settings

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

Read a Node settings

| Status | Meaning |
| --- | --- |
| 200 | Node settings |
| 404 |  |

## PUT

Replace a Node settings

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Node settings |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
