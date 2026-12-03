---
type: API Endpoint
title: "/api/v1/intel-sources/{id}/export"
description: "GET A source's records for other systems: ?format=list (one value per line), csv, json or stix21 (a bundle of indicators with stable IDs)."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/intel-sources/{id}/export"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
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

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
