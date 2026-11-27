---
type: API Endpoint
title: "/api/v1/intel-sources/{id}/upload"
description: "POST Send the file of an upload source: its records replace the source's as its format says; the last five files are kept."
resource: "testudo:api/api/v1/intel-sources/{id}/upload"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/intel-sources/{id}/upload

## POST

Send the file of an upload source: its records replace the source's as its format says; the last five files are kept

| Status | Meaning |
| --- | --- |
| 200 | Status |
| 403 |  |
| 422 | The file is not of the source's format, or the source is not an upload source. |
