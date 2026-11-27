---
type: API Endpoint
title: "/api/v1/groups"
description: "GET List Group objects; POST Create a Group."
resource: "testudo:api/api/v1/groups"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/groups

## GET

List Group objects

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

Create a Group

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 201 | Group |
| 422 |  |
