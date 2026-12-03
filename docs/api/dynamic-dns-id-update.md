---
type: API Endpoint
title: "/api/v1/dynamic-dns/{id}/update"
description: "POST Update a dynamic DNS entry's names now, on this node, whatever is due; needs the action dynamic_dns.update on the entry and is audited."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/dynamic-dns/{id}/update"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/dynamic-dns/{id}/update

## POST

Update a dynamic DNS entry's names now, on this node, whatever is due; needs the action dynamic_dns.update on the entry and is audited. On an HA pair only the node that holds the addresses updates

| Status | Meaning |
| --- | --- |
| 200 | The entry's state after the update; a refused update is an answer too |
| 404 |  |
| 409 |  |
| 422 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
