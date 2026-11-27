---
type: API Endpoint
title: "/api/v1/radius-clients/{id}"
description: "DELETE Delete a RADIUS client; GET Read a RADIUS client; PUT Replace a RADIUS client."
resource: "testudo:api/api/v1/radius-clients/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/radius-clients/{id}

## DELETE

Delete a RADIUS client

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

Read a RADIUS client

| Status | Meaning |
| --- | --- |
| 200 | RADIUS client |
| 404 |  |

## PUT

Replace a RADIUS client

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | RADIUS client |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
