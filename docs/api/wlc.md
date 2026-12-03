---
type: API Endpoint
title: "/api/v1/wlc"
description: "GET The wireless controllers' newest reads: each access point with its radios (channel, width, power, utilisation, clients), the wireless networks it sends with their VLAN, and its uplink; read only."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/wlc"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/wlc

## GET

The wireless controllers' newest reads: each access point with its radios (channel, width, power, utilisation, clients), the wireless networks it sends with their VLAN, and its uplink; read only

| Status | Meaning |
| --- | --- |
| 200 | Controllers |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
