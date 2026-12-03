---
type: API Endpoint
title: "/api/v1/nac/sessions"
description: "GET The network access sessions in force on this node, each with its request and its decision: role, VLAN, mode, scope, the policy that matched and every policy evaluated with its conditions (Why this role)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/nac/sessions"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/nac/sessions

## GET

The network access sessions in force on this node, each with its request and its decision: role, VLAN, mode, scope, the policy that matched and every policy evaluated with its conditions (Why this role)

| Status | Meaning |
| --- | --- |
| 200 | Sessions |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
