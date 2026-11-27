---
type: API Endpoint
title: "/api/v1/infra"
description: "GET The infrastructure map (ADR 0018): the devices polled over SNMP and their neighbours, the links LLDP and CDP report, and the hosts on their switch ports; running names the poll in progress."
resource: "testudo:api/api/v1/infra"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra

## GET

The infrastructure map (ADR 0018): the devices polled over SNMP and their neighbours, the links LLDP and CDP report, and the hosts on their switch ports; running names the poll in progress

| Status | Meaning |
| --- | --- |
| 200 | Map |
