---
type: API Endpoint
title: "/api/v1/extdata/attribution"
description: "GET What to show next to enriched values: the reference sources that answer countries and networks, every enabled source with its publisher, licence and attribution, and the registries built in (OUI, IANA)."
resource: "testudo:api/api/v1/extdata/attribution"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T08:31:38Z }
---

# /api/v1/extdata/attribution

## GET

What to show next to enriched values: the reference sources that answer countries and networks, every enabled source with its publisher, licence and attribution, and the registries built in (OUI, IANA)

| Status | Meaning |
| --- | --- |
| 200 | Attribution |
