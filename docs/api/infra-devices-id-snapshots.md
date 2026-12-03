---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/snapshots"
description: "GET When the device's configuration snapshots were taken (on every change and daily, kept 90 days), oldest first."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-devices/{id}/snapshots"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-devices/{id}/snapshots

## GET

When the device's configuration snapshots were taken (on every change and daily, kept 90 days), oldest first

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
