---
type: API Endpoint
title: "/api/v1/oidc/client-secret"
description: "POST Store the identity provider's client secret on the node; returns the entry name for the provider object."
resource: "testudo:api/api/v1/oidc/client-secret"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/oidc/client-secret

## POST

Store the identity provider's client secret on the node; returns the entry name for the provider object

| Status | Meaning |
| --- | --- |
| 201 | Entry name |
