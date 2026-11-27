---
type: API Endpoint
title: "/api/v1/extdata/{key}/entries"
description: "GET A data object's entries, searched and paged: a source's records with the fields it keeps, a list's networks, a country's or an AS's ranges, a region's countries, a category's sources."
resource: "testudo:api/api/v1/extdata/{key}/entries"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T07:50:06Z }
---

# /api/v1/extdata/{key}/entries

## GET

A data object's entries, searched and paged: a source's records with the fields it keeps, a list's networks, a country's or an AS's ranges, a region's countries, a category's sources

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |
| `q` | query | false |  |
| `type` | query | false |  |
| `cursor` | query | false |  |
| `limit` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | A page |
| 400 |  |
| 404 |  |
