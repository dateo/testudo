---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/macs"
description: "GET The MACs the device learned: MAC, VLAN, port, first and last seen (30 days)."
resource: "testudo:api/api/v1/infra-devices/{id}/macs"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-devices/{id}/macs

## GET

The MACs the device learned: MAC, VLAN, port, first and last seen (30 days)

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |
