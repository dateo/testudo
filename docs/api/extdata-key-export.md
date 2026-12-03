---
type: API Endpoint
title: "/api/v1/extdata/{key}/export"
description: "GET A data object's entries as a file: a source as plain, csv, json or stix21; a list, a country or an AS as plain or csv."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/extdata/{key}/export"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/extdata/{key}/export

## GET

A data object's entries as a file: a source as plain, csv, json or stix21; a list, a country or an AS as plain or csv. The attribution and licence are in X-Attribution and X-Licence, and in a first comment line of plain and csv; needs firewall.extdata:export

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |
| `format` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | The file |
| 400 |  |
| 403 |  |
| 404 |  |
| 409 | No records yet |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
