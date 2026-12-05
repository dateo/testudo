---
type: API Endpoint
title: "/api/v1/radius-accounting"
description: "GET List RADIUS accounting objects; POST Create a RADIUS accounting (deprecated: every new or changed object is refused; use radius_client (accounting_only))."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T19:35:29Z"
resource: "testudo:api/api/v1/radius-accounting"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T19:35:29Z }
---

# /api/v1/radius-accounting

## GET

List RADIUS accounting objects

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `with` | query | false | used_by: add to every object how many other objects reference it |
| `q` | query | false | Terms as in the console table: text, field:value, -field:value, a,b; addresses by containment, numbers by comparison (>, <, a-b) |
| `sort` | query | false | Fields to sort by, - for descending: -hits,name |
| `offset` | query | false |  |
| `limit` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | List |

## POST

Create a RADIUS accounting (deprecated: every new or changed object is refused; use radius_client (accounting_only))

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 201 | RADIUS accounting |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
