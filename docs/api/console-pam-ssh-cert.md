---
type: API Endpoint
title: "/api/pam/ssh/cert"
description: "A route of the console (outside /api/v1): any method: needs a signed-in session."
resource: "testudo:console/api/pam/ssh/cert"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/pam/ssh/cert

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | a signed-in session |
