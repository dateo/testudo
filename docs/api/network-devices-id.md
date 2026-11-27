---
type: API Endpoint
title: "/api/v1/network-devices/{id}"
description: "DELETE Delete a Network device; GET Read a Network device; PUT Replace a Network device."
resource: "testudo:api/api/v1/network-devices/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/network-devices/{id}

## DELETE

Delete a Network device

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

Read a Network device

| Status | Meaning |
| --- | --- |
| 200 | Network device |
| 404 |  |

## PUT

Replace a Network device

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Network device |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
