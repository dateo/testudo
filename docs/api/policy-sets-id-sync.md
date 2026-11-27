---
type: API Endpoint
title: "/api/v1/policy-sets/{id}/sync"
description: "POST The changes that make the rules of every placement of a policy set what the set says, as a change set to review and apply; nothing is applied."
resource: "testudo:api/api/v1/policy-sets/{id}/sync"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-sets/{id}/sync

## POST

The changes that make the rules of every placement of a policy set what the set says, as a change set to review and apply; nothing is applied

| Status | Meaning |
| --- | --- |
| 200 | Change set to review |
