---
type: API Endpoint
title: "/api/v1/policy-set-instances/{id}/detach"
description: "POST A change set that keeps a placement's rules as ordinary rules and removes the placement."
resource: "testudo:api/api/v1/policy-set-instances/{id}/detach"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-set-instances/{id}/detach

## POST

A change set that keeps a placement's rules as ordinary rules and removes the placement

| Status | Meaning |
| --- | --- |
| 200 | Change set to review |
