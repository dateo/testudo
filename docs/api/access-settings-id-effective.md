---
type: API Endpoint
title: "/api/v1/access-settings/{id}/effective"
description: "GET The Access settings as one site or node sees it, with the origin of every overridden field."
resource: "testudo:api/api/v1/access-settings/{id}/effective"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-30T06:30:21Z }
---

# /api/v1/access-settings/{id}/effective

## GET

The Access settings as one site or node sees it, with the origin of every overridden field

| Status | Meaning |
| --- | --- |
| 200 | Effective object |
| 404 |  |
