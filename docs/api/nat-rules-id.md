---
type: API Endpoint
title: "/api/v1/nat-rules/{id}"
description: "DELETE Delete a NAT rule; GET Read a NAT rule; PUT Replace a NAT rule."
resource: "testudo:api/api/v1/nat-rules/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nat-rules/{id}

## DELETE

Delete a NAT rule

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

Read a NAT rule

| Status | Meaning |
| --- | --- |
| 200 | NAT rule |
| 404 |  |

## PUT

Replace a NAT rule

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | NAT rule |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
