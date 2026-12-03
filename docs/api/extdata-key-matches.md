---
type: API Endpoint
title: "/api/v1/extdata/{key}/matches"
description: "GET Per day how often traffic of a data object was blocked, allowed, refused by DNS filtering or dropped early, by who counted it (flows, the firewall log, DNS); and the rules whose only external data object it is, with their hits since applied."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/extdata/{key}/matches"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/extdata/{key}/matches

## GET

Per day how often traffic of a data object was blocked, allowed, refused by DNS filtering or dropped early, by who counted it (flows, the firewall log, DNS); and the rules whose only external data object it is, with their hits since applied. Kept 90 days

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |
| `range` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Matches |
| 400 |  |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
