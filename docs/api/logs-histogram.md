---
type: API Endpoint
title: "/api/v1/logs/histogram"
description: "GET Counts of the records per ?step= (such as 10m), grouped ?by= action, proto, severity or source."
resource: "testudo:api/api/v1/logs/histogram"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/logs/histogram

## GET

Counts of the records per ?step= (such as 10m), grouped ?by= action, proto, severity or source

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `category` | query | false |  |
| `q` | query | false | The table's terms: field:value, -field:value, a,b, networks, port ranges, free text |
| `from` | query | false | Unix milliseconds |
| `to` | query | false | Unix milliseconds |
| `range` | query | false | A duration back from now, such as 24h |

| Status | Meaning |
| --- | --- |
| 200 | Buckets |
| 400 |  |
| 403 |  |
