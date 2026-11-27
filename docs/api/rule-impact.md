---
type: API Endpoint
title: "/api/v1/rule-impact"
description: "POST A filter rule as an editor holds it against the connections of the last 24 hours: how many it meets as saved, would still meet, would newly meet, and where the others would go; nothing is committed."
resource: "testudo:api/api/v1/rule-impact"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/rule-impact

## POST

A filter rule as an editor holds it against the connections of the last 24 hours: how many it meets as saved, would still meet, would newly meet, and where the others would go; nothing is committed

| Status | Meaning |
| --- | --- |
| 200 | Rule impact |
