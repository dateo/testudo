---
type: API Endpoint
title: "/api/pam"
description: "A route of the console (outside /api/v1): any method: needs view on access."
resource: "testudo:console/api/pam"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/pam

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | view on access |
