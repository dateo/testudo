---
type: API Endpoint
title: "/api/v1/dynamic-dns/{id}/effective"
description: "GET The Dynamic DNS as one site or node sees it, with the origin of every overridden field."
resource: "testudo:api/api/v1/dynamic-dns/{id}/effective"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# /api/v1/dynamic-dns/{id}/effective

## GET

The Dynamic DNS as one site or node sees it, with the origin of every overridden field

| Status | Meaning |
| --- | --- |
| 200 | Effective object |
| 404 |  |
