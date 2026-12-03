---
type: API Endpoint
title: "/api/v1/policy-set-instances"
description: "GET List Policy set instance objects; POST Create a Policy set instance."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/policy-set-instances"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/policy-set-instances

## GET

List Policy set instance objects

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

Create a Policy set instance

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 201 | Policy set instance |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
