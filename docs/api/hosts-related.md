---
type: API Endpoint
title: "/api/v1/hosts/related"
description: "POST The objects a host brings with it: DNS records, reverse entries, a DHCP reservation, bound services, groups and a NAC endpoint, each with its consequence, defaults, conflicts and fixes; changes nothing."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/hosts/related"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/hosts/related

## POST

The objects a host brings with it: DNS records, reverse entries, a DHCP reservation, bound services, groups and a NAC endpoint, each with its consequence, defaults, conflicts and fixes; changes nothing

| Status | Meaning |
| --- | --- |
| 200 | Proposals |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
