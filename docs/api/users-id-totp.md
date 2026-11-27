---
type: API Endpoint
title: "/api/v1/users/{id}/totp"
description: "DELETE Remove a local user's second factor; POST Give a local user a new second factor; the otpauth URI is returned once."
resource: "testudo:api/api/v1/users/{id}/totp"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/users/{id}/totp

## DELETE

Remove a local user's second factor

| Status | Meaning |
| --- | --- |
| 204 | Removed |

## POST

Give a local user a new second factor; the otpauth URI is returned once

| Status | Meaning |
| --- | --- |
| 201 | Enrolled |
