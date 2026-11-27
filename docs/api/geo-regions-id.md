---
type: API Endpoint
title: "/api/v1/geo-regions/{id}"
description: "DELETE Delete a Region; GET Read a Region; PUT Replace a Region."
resource: "testudo:api/api/v1/geo-regions/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/geo-regions/{id}

## DELETE

Delete a Region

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

Read a Region

| Status | Meaning |
| --- | --- |
| 200 | Region |
| 404 |  |

## PUT

Replace a Region

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Region |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
