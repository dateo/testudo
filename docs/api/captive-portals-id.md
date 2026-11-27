---
type: API Endpoint
title: "/api/v1/captive-portals/{id}"
description: "DELETE Delete a Captive portal; GET Read a Captive portal; PUT Replace a Captive portal."
resource: "testudo:api/api/v1/captive-portals/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/captive-portals/{id}

## DELETE

Delete a Captive portal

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

Read a Captive portal

| Status | Meaning |
| --- | --- |
| 200 | Captive portal |
| 404 |  |

## PUT

Replace a Captive portal

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Captive portal |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
