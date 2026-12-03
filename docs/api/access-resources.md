---
type: API Endpoint
title: "/api/v1/access-resources"
description: "GET List Access resource objects; POST Create a Access resource."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/access-resources"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/access-resources

## GET

List Access resource objects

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

Create a Access resource

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 201 | Access resource |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
