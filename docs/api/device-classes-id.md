---
type: API Endpoint
title: "/api/v1/device-classes/{id}"
description: "DELETE Delete a Device class; GET Read a Device class; PUT Replace a Device class."
resource: "testudo:api/api/v1/device-classes/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/device-classes/{id}

## DELETE

Delete a Device class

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

Read a Device class

| Status | Meaning |
| --- | --- |
| 200 | Device class |
| 404 |  |

## PUT

Replace a Device class

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Device class |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
