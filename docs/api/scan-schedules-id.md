---
type: API Endpoint
title: "/api/v1/scan-schedules/{id}"
description: "DELETE Delete a Scan schedule; GET Read a Scan schedule; PUT Replace a Scan schedule."
resource: "testudo:api/api/v1/scan-schedules/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/scan-schedules/{id}

## DELETE

Delete a Scan schedule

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

Read a Scan schedule

| Status | Meaning |
| --- | --- |
| 200 | Scan schedule |
| 404 |  |

## PUT

Replace a Scan schedule

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Scan schedule |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
