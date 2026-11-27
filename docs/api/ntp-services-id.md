---
type: API Endpoint
title: "/api/v1/ntp-services/{id}"
description: "DELETE Delete a NTP service; GET Read a NTP service; PUT Replace a NTP service."
resource: "testudo:api/api/v1/ntp-services/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/ntp-services/{id}

## DELETE

Delete a NTP service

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

Read a NTP service

| Status | Meaning |
| --- | --- |
| 200 | NTP service |
| 404 |  |

## PUT

Replace a NTP service

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | NTP service |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
