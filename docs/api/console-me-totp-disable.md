---
type: API Endpoint
title: "/api/me/totp/disable"
description: "A route of the console (outside /api/v1): any method: needs a signed-in session."
resource: "testudo:console/api/me/totp/disable"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/me/totp/disable

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | a signed-in session |
