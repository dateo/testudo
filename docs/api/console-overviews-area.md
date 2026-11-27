---
type: API Endpoint
title: "/api/v1/overviews/{area}"
description: "A route of the console (outside /api/v1): GET: needs view on the area the overview shows."
resource: "testudo:console/api/v1/overviews/{area}"
sources:
  - id: routes
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/routeneeds.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/overviews/{area}

A route of the console, behind its session check; not part of the versioned configuration API.

| Method | Needs |
| --- | --- |
| GET | view on the area the overview shows |
