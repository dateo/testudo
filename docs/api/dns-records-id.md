---
type: API Endpoint
title: "/api/v1/dns-records/{id}"
description: "DELETE Delete a DNS record; GET Read a DNS record; PUT Replace a DNS record."
resource: "testudo:api/api/v1/dns-records/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/dns-records/{id}

## DELETE

Delete a DNS record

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

Read a DNS record

| Status | Meaning |
| --- | --- |
| 200 | DNS record |
| 404 |  |

## PUT

Replace a DNS record

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | DNS record |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
