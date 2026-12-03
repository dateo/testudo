---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/macs"
description: "GET The MACs the device learned: MAC, VLAN, port, first and last seen (30 days)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-devices/{id}/macs"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-devices/{id}/macs

## GET

The MACs the device learned: MAC, VLAN, port, first and last seen (30 days)

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
