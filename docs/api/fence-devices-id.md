---
type: API Endpoint
title: "/api/v1/fence-devices/{id}"
description: "DELETE Delete a Fence device; GET Read a Fence device; PUT Replace a Fence device."
resource: "testudo:api/api/v1/fence-devices/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/fence-devices/{id}

## DELETE

Delete a Fence device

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

Read a Fence device

| Status | Meaning |
| --- | --- |
| 200 | Fence device |
| 404 |  |

## PUT

Replace a Fence device

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Fence device |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
