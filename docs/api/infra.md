---
type: API Endpoint
title: "/api/v1/infra"
description: "GET The infrastructure map (ADR 0018): the devices polled over SNMP and their neighbours, the links LLDP and CDP report, and the hosts on their switch ports; running names the poll in progress."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/infra"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/infra

## GET

The infrastructure map (ADR 0018): the devices polled over SNMP and their neighbours, the links LLDP and CDP report, and the hosts on their switch ports; running names the poll in progress

| Status | Meaning |
| --- | --- |
| 200 | Map |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
