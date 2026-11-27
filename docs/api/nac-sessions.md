---
type: API Endpoint
title: "/api/v1/nac/sessions"
description: "GET The network access sessions in force on this node, each with its request and its decision: role, VLAN, mode, scope, the policy that matched and every policy evaluated with its conditions (Why this role)."
resource: "testudo:api/api/v1/nac/sessions"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/nac/sessions

## GET

The network access sessions in force on this node, each with its request and its decision: role, VLAN, mode, scope, the policy that matched and every policy evaluated with its conditions (Why this role)

| Status | Meaning |
| --- | --- |
| 200 | Sessions |
