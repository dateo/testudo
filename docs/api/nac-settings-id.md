---
type: API Endpoint
title: "/api/v1/nac-settings/{id}"
description: "DELETE Delete a Network access settings; GET Read a Network access settings; PUT Replace a Network access settings."
resource: "testudo:api/api/v1/nac-settings/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac-settings/{id}

## DELETE

Delete a Network access settings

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

Read a Network access settings

| Status | Meaning |
| --- | --- |
| 200 | Network access settings |
| 404 |  |

## PUT

Replace a Network access settings

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Network access settings |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
