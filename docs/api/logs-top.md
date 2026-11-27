---
type: API Endpoint
title: "/api/v1/logs/top"
description: "GET The most frequent values of ?field= (src, dst, dport, sport, rule, action, proto, source, severity, in, out) among the records, ?n= of them (10)."
resource: "testudo:api/api/v1/logs/top"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/logs/top

## GET

The most frequent values of ?field= (src, dst, dport, sport, rule, action, proto, source, severity, in, out) among the records, ?n= of them (10)

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `category` | query | false |  |
| `q` | query | false | The table's terms: field:value, -field:value, a,b, networks, port ranges, free text |
| `from` | query | false | Unix milliseconds |
| `to` | query | false | Unix milliseconds |
| `range` | query | false | A duration back from now, such as 24h |

| Status | Meaning |
| --- | --- |
| 200 | Counts |
| 400 |  |
| 403 |  |
