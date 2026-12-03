---
type: API Endpoint
title: "/api/v1/oidc/client-secret"
description: "POST Store the identity provider's client secret on the node; returns the entry name for the provider object."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/oidc/client-secret"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/oidc/client-secret

## POST

Store the identity provider's client secret on the node; returns the entry name for the provider object

| Status | Meaning |
| --- | --- |
| 201 | Entry name |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
