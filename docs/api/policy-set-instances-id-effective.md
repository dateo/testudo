---
type: API Endpoint
title: "/api/v1/policy-set-instances/{id}/effective"
description: "GET The Policy set instance as one site or node sees it, with the origin of every overridden field."
resource: "testudo:api/api/v1/policy-set-instances/{id}/effective"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-set-instances/{id}/effective

## GET

The Policy set instance as one site or node sees it, with the origin of every overridden field

| Status | Meaning |
| --- | --- |
| 200 | Effective object |
| 404 |  |
