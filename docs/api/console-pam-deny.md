---
type: API Endpoint
title: "/api/pam/deny"
description: "A route of the console (outside /api/v1): any method: needs an approver's or an administrator's role."
resource: "testudo:console/api/pam/deny"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/pam/deny

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| any | an approver's or an administrator's role |
