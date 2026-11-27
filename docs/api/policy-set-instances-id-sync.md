---
type: API Endpoint
title: "/api/v1/policy-set-instances/{id}/sync"
description: "POST The changes that make the rules of one placement what its set says, as a change set to review and apply."
resource: "testudo:api/api/v1/policy-set-instances/{id}/sync"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-set-instances/{id}/sync

## POST

The changes that make the rules of one placement what its set says, as a change set to review and apply

| Status | Meaning |
| --- | --- |
| 200 | Change set to review |
