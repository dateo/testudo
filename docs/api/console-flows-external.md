---
type: API Endpoint
title: "/api/flows/external"
description: "A route of the console (outside /api/v1): GET: needs view on firewall or interfaces."
resource: "testudo:console/api/flows/external"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/flows/external

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | view on firewall or interfaces |
