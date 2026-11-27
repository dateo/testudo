---
type: API Endpoint
title: "/api/v1/hosts/related"
description: "POST The objects a host brings with it: DNS records, reverse entries, a DHCP reservation, bound services, groups and a NAC endpoint, each with its consequence, defaults, conflicts and fixes; changes nothing."
resource: "testudo:api/api/v1/hosts/related"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/hosts/related

## POST

The objects a host brings with it: DNS records, reverse entries, a DHCP reservation, bound services, groups and a NAC endpoint, each with its consequence, defaults, conflicts and fixes; changes nothing

| Status | Meaning |
| --- | --- |
| 200 | Proposals |
