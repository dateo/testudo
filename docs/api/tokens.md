---
type: API Endpoint
title: "/api/v1/tokens"
description: "POST Create an API token for the caller with some of the caller's own permissions; the token is returned this one time."
resource: "testudo:api/api/v1/tokens"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/tokens

## POST

Create an API token for the caller with some of the caller's own permissions; the token is returned this one time

| Status | Meaning |
| --- | --- |
| 201 | Token |
| 403 | The token would carry a permission the caller does not hold. |
