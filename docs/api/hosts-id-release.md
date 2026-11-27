---
type: API Endpoint
title: "/api/v1/hosts/{id}/release"
description: "GET What deleting a host concerns: the objects derived from it, each with detach or delete as writes, and the references that block the delete."
resource: "testudo:api/api/v1/hosts/{id}/release"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/hosts/{id}/release

## GET

What deleting a host concerns: the objects derived from it, each with detach or delete as writes, and the references that block the delete

| Status | Meaning |
| --- | --- |
| 200 | Dependents |
