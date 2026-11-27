---
type: API Endpoint
title: "/api/v1/users/{id}/rights"
description: "GET What a user may do: permissions, rights per kind and, with resource and action, one decision."
resource: "testudo:api/api/v1/users/{id}/rights"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/users/{id}/rights

## GET

What a user may do: permissions, rights per kind and, with resource and action, one decision

| Status | Meaning |
| --- | --- |
| 200 | Rights |
