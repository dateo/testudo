---
type: API Endpoint
title: "/api/v1/extdata"
description: "GET The catalogue of external data: every threat list, service range, reference source, operator list, IPS rule source, region and category, with what its store says of it."
resource: "testudo:api/api/v1/extdata"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T06:47:56Z }
---

# /api/v1/extdata

## GET

The catalogue of external data: every threat list, service range, reference source, operator list, IPS rule source, region and category, with what its store says of it

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `kind` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Catalogue |
| 400 |  |
