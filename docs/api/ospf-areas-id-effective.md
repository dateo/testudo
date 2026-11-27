---
type: API Endpoint
title: "/api/v1/ospf-areas/{id}/effective"
description: "GET The OSPF area as one site or node sees it, with the origin of every overridden field."
resource: "testudo:api/api/v1/ospf-areas/{id}/effective"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/ospf-areas/{id}/effective

## GET

The OSPF area as one site or node sees it, with the origin of every overridden field

| Status | Meaning |
| --- | --- |
| 200 | Effective object |
| 404 |  |
