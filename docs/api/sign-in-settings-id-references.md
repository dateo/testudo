---
type: API Endpoint
title: "/api/v1/sign-in-settings/{id}/references"
description: "GET What this Sign-in settings uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses."
resource: "testudo:api/api/v1/sign-in-settings/{id}/references"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T14:05:12Z }
---

# /api/v1/sign-in-settings/{id}/references

## GET

What this Sign-in settings uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses

| Status | Meaning |
| --- | --- |
| 200 | References |
