---
type: API Endpoint
title: "/api/pam/breakglass"
description: "A route of the console (outside /api/v1): any method: needs a permission for everything (an administrator)."
resource: "testudo:console/api/pam/breakglass"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/pam/breakglass

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | a permission for everything (an administrator) |
