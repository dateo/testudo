---
type: API Endpoint
title: "/api/v1/wlc"
description: "GET The wireless controllers' newest reads: each access point with its radios (channel, width, power, utilisation, clients), the wireless networks it sends with their VLAN, and its uplink; read only."
resource: "testudo:api/api/v1/wlc"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/wlc

## GET

The wireless controllers' newest reads: each access point with its radios (channel, width, power, utilisation, clients), the wireless networks it sends with their VLAN, and its uplink; read only

| Status | Meaning |
| --- | --- |
| 200 | Controllers |
