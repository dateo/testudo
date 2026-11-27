---
type: API Endpoint
title: "/api/v1/consistency"
description: "GET Where the model disagrees with itself or with the network (records to nothing, copies of hosts, leases elsewhere, hosts unseen, shared addresses, NAC MACs, interfaces by name), as findings with fixes."
resource: "testudo:api/api/v1/consistency"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/consistency

## GET

Where the model disagrees with itself or with the network (records to nothing, copies of hosts, leases elsewhere, hosts unseen, shared addresses, NAC MACs, interfaces by name), as findings with fixes

| Status | Meaning |
| --- | --- |
| 200 | Findings |
