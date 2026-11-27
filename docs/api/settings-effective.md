---
type: API Endpoint
title: "/api/v1/settings/effective"
description: "GET The DNS servers, search domains, time sources, time zone and DHCP defaults in effect on this node, each with where it comes from."
resource: "testudo:api/api/v1/settings/effective"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/settings/effective

## GET

The DNS servers, search domains, time sources, time zone and DHCP defaults in effect on this node, each with where it comes from

| Status | Meaning |
| --- | --- |
| 200 | Effective |
| 403 |  |
