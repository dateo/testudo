---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/traffic"
description: "GET Per-port traffic in and out (bit/s): ?port= (ifIndex), ?from= and ?to= (Unix seconds; the last 24 hours)."
resource: "testudo:api/api/v1/infra-devices/{id}/traffic"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-devices/{id}/traffic

## GET

Per-port traffic in and out (bit/s): ?port= (ifIndex), ?from= and ?to= (Unix seconds; the last 24 hours)

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `port` | query | false | ifIndex |
| `from` | query | false | Unix seconds |
| `to` | query | false | Unix seconds |

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |
