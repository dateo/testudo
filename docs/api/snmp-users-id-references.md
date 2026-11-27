---
type: API Endpoint
title: "/api/v1/snmp-users/{id}/references"
description: "GET What this SNMP user uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses."
resource: "testudo:api/api/v1/snmp-users/{id}/references"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/snmp-users/{id}/references

## GET

What this SNMP user uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses

| Status | Meaning |
| --- | --- |
| 200 | References |
