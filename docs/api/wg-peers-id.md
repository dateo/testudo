---
type: API Endpoint
title: "/api/v1/wg-peers/{id}"
description: "DELETE Delete a WireGuard peer; GET Read a WireGuard peer; PUT Replace a WireGuard peer."
resource: "testudo:api/api/v1/wg-peers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/wg-peers/{id}

## DELETE

Delete a WireGuard peer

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

Read a WireGuard peer

| Status | Meaning |
| --- | --- |
| 200 | WireGuard peer |
| 404 |  |

## PUT

Replace a WireGuard peer

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | WireGuard peer |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
