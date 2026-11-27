---
type: API Endpoint
title: "/api/v1/identity-bindings"
description: "GET Who is at which address now: each binding's user, groups, device, source and confidence, the conflicting claims, and the WireGuard peers bound to nobody; ?address=, ?user=, ?group= and ?source= narrow it."
resource: "testudo:api/api/v1/identity-bindings"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/identity-bindings

## GET

Who is at which address now: each binding's user, groups, device, source and confidence, the conflicting claims, and the WireGuard peers bound to nobody; ?address=, ?user=, ?group= and ?source= narrow it

| Status | Meaning |
| --- | --- |
| 200 | Identity bindings |
