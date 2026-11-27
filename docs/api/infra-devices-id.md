---
type: API Endpoint
title: "/api/v1/infra-devices/{id}"
description: "GET One device's newest record: identity, chassis, ports with state, counters, VLANs, spanning tree, PoE and LAG, neighbours, MAC and ARP tables, when each section was read, and how reading it goes (health)."
resource: "testudo:api/api/v1/infra-devices/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-devices/{id}

## GET

One device's newest record: identity, chassis, ports with state, counters, VLANs, spanning tree, PoE and LAG, neighbours, MAC and ARP tables, when each section was read, and how reading it goes (health)

| Status | Meaning |
| --- | --- |
| 200 | Device |
| 404 |  |
