---
type: API Endpoint
title: "/api/v1/dynamic-dns/{id}"
description: "DELETE Delete a Dynamic DNS; GET Read a Dynamic DNS; PUT Replace a Dynamic DNS."
resource: "testudo:api/api/v1/dynamic-dns/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# /api/v1/dynamic-dns/{id}

## DELETE

Delete a Dynamic DNS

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

Read a Dynamic DNS

| Status | Meaning |
| --- | --- |
| 200 | Dynamic DNS |
| 404 |  |

## PUT

Replace a Dynamic DNS

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Dynamic DNS |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
