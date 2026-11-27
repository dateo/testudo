---
type: API Endpoint
title: "/api/v1/pppoe/{id}"
description: "DELETE Delete a PPPoE link; GET Read a PPPoE link; PUT Replace a PPPoE link."
resource: "testudo:api/api/v1/pppoe/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/pppoe/{id}

## DELETE

Delete a PPPoE link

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

Read a PPPoE link

| Status | Meaning |
| --- | --- |
| 200 | PPPoE link |
| 404 |  |

## PUT

Replace a PPPoE link

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | PPPoE link |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
