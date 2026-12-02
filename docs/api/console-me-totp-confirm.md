---
type: API Endpoint
title: "/api/me/totp/confirm"
description: "A route of the console (outside /api/v1): any method: needs a signed-in session."
resource: "testudo:console/api/me/totp/confirm"
sources:
  - id: routes
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-12-02T14:05:12Z }
---

# /api/me/totp/confirm

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | a signed-in session |
