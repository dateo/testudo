---
type: API Endpoint
title: "/api/v1/whoami"
description: "GET The caller and their permissions."
resource: "testudo:api/api/v1/whoami"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/whoami

## GET

The caller and their permissions

| Status | Meaning |
| --- | --- |
| 200 | Identity |
