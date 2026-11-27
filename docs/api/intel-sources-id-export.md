---
type: API Endpoint
title: "/api/v1/intel-sources/{id}/export"
description: "GET A source's records for other systems: ?format=list (one value per line), csv, json or stix21 (a bundle of indicators with stable IDs)."
resource: "testudo:api/api/v1/intel-sources/{id}/export"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/intel-sources/{id}/export

## GET

A source's records for other systems: ?format=list (one value per line), csv, json or stix21 (a bundle of indicators with stable IDs)

| Status | Meaning |
| --- | --- |
| 200 | The records |
| 400 |  |
| 403 |  |
| 404 |  |
| 409 | The source has no records on this node yet. |
