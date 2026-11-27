---
type: API Endpoint
title: "/api/v1/users/{id}/credentials"
description: "GET Whether a local user has a password and a second factor."
resource: "testudo:api/api/v1/users/{id}/credentials"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/users/{id}/credentials

## GET

Whether a local user has a password and a second factor

| Status | Meaning |
| --- | --- |
| 200 | Credentials |
