---
type: API Endpoint
title: "/api/v1/radius-servers/{id}"
description: "DELETE Delete a RADIUS server; GET Read a RADIUS server; PUT Replace a RADIUS server."
resource: "testudo:api/api/v1/radius-servers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/radius-servers/{id}

## DELETE

Delete a RADIUS server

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

Read a RADIUS server

| Status | Meaning |
| --- | --- |
| 200 | RADIUS server |
| 404 |  |

## PUT

Replace a RADIUS server

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | RADIUS server |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
