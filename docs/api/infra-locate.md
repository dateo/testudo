---
type: API Endpoint
title: "/api/v1/infra-locate"
description: "GET Where is it plugged in: a MAC, an address, a host or a device name resolved to its edge port (not an uplink, a blocked or aggregated link), the path to this firewall and the interface and zone its VLAN arrives in."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-locate"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-locate

## GET

Where is it plugged in: a MAC, an address, a host or a device name resolved to its edge port (not an uplink, a blocked or aggregated link), the path to this firewall and the interface and zone its VLAN arrives in

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `q` | query | true | A MAC, an address, a host or a device name |

| Status | Meaning |
| --- | --- |
| 200 | Location |
| 400 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
