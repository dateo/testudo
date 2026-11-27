---
type: API Endpoint
title: "/api/v1/nac/engine"
description: "GET FreeRADIUS on this node: whether it is the build shipped with Testudo (and why not), its version, whether it runs, the HA role it follows, the fail mode, and the findings of the network access plan."
resource: "testudo:api/api/v1/nac/engine"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac/engine

## GET

FreeRADIUS on this node: whether it is the build shipped with Testudo (and why not), its version, whether it runs, the HA role it follows, the fail mode, and the findings of the network access plan

| Status | Meaning |
| --- | --- |
| 200 | Engine |
