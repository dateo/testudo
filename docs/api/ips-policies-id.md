---
type: API Endpoint
title: "/api/v1/ips-policies/{id}"
description: "DELETE Delete a Intrusion prevention; GET Read a Intrusion prevention; PUT Replace a Intrusion prevention."
resource: "testudo:api/api/v1/ips-policies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/ips-policies/{id}

## DELETE

Delete a Intrusion prevention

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

Read a Intrusion prevention

| Status | Meaning |
| --- | --- |
| 200 | Intrusion prevention |
| 404 |  |

## PUT

Replace a Intrusion prevention

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Intrusion prevention |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
