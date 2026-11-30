---
type: API Endpoint
title: "/api/v1/access-settings"
description: "GET List Access settings objects; POST Create a Access settings."
resource: "testudo:api/api/v1/access-settings"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-30T06:30:21Z }
---

# /api/v1/access-settings

## GET

List Access settings objects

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

Create a Access settings

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 201 | Access settings |
| 422 |  |
