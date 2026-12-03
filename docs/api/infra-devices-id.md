---
type: API Endpoint
title: "/api/v1/infra-devices/{id}"
description: "GET One device's newest record: identity, chassis, ports with state, counters, VLANs, spanning tree, PoE and LAG, neighbours, MAC and ARP tables, when each section was read, and how reading it goes (health)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra-devices/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra-devices/{id}

## GET

One device's newest record: identity, chassis, ports with state, counters, VLANs, spanning tree, PoE and LAG, neighbours, MAC and ARP tables, when each section was read, and how reading it goes (health)

| Status | Meaning |
| --- | --- |
| 200 | Device |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
