---
type: API Endpoint
title: "/api/v1/wireless-controllers/{id}"
description: "DELETE Delete a Wireless controller; GET Read a Wireless controller; PUT Replace a Wireless controller."
resource: "testudo:api/api/v1/wireless-controllers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/wireless-controllers/{id}

## DELETE

Delete a Wireless controller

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

Read a Wireless controller

| Status | Meaning |
| --- | --- |
| 200 | Wireless controller |
| 404 |  |

## PUT

Replace a Wireless controller

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Wireless controller |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
