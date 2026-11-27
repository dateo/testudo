---
type: API Endpoint
title: "/api/v1/vrfs/{id}"
description: "DELETE Delete a VRF; GET Read a VRF; PUT Replace a VRF."
resource: "testudo:api/api/v1/vrfs/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/vrfs/{id}

## DELETE

Delete a VRF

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

Read a VRF

| Status | Meaning |
| --- | --- |
| 200 | VRF |
| 404 |  |

## PUT

Replace a VRF

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | VRF |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
