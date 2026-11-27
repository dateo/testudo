---
type: API Endpoint
title: "/api/v1/flows/sites"
description: "GET Connections seen at more than one member, with where, over which tunnel and path; query all=1 adds the rest."
resource: "testudo:api/api/v1/flows/sites"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/flows/sites

## GET

Connections seen at more than one member, with where, over which tunnel and path; query all=1 adds the rest

| Status | Meaning |
| --- | --- |
| 200 | Correlated connections |
