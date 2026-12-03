---
type: API Endpoint
title: "/api/v1/scans"
description: "GET The scans of the last 30 days on this node, newest first; with ?address= the scans that found that address and what each saw there; POST Start a scan of an address or a network (at most a /16; IPv6 a /112) with a profile; it runs as a job."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/scans"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/scans

## GET

The scans of the last 30 days on this node, newest first; with ?address= the scans that found that address and what each saw there

| Status | Meaning |
| --- | --- |
| 200 | Scans |

## POST

Start a scan of an address or a network (at most a /16; IPv6 a /112) with a profile; it runs as a job

| Status | Meaning |
| --- | --- |
| 202 | The scan |
| 400 |  |
| 403 |  |
| 409 | A scan already runs on this node. |
| 429 | Ten scans an hour per user; Retry-After says when. |
| 503 | nmap is not installed on this node (missing: nmap). |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
