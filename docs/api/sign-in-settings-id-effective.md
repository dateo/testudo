---
type: API Endpoint
title: "/api/v1/sign-in-settings/{id}/effective"
description: "GET The Sign-in settings as one site or node sees it, with the origin of every overridden field."
resource: "testudo:api/api/v1/sign-in-settings/{id}/effective"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T14:05:12Z }
---

# /api/v1/sign-in-settings/{id}/effective

## GET

The Sign-in settings as one site or node sees it, with the origin of every overridden field

| Status | Meaning |
| --- | --- |
| 200 | Effective object |
| 404 |  |
