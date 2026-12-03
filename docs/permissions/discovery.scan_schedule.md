---
type: Permission
title: "discovery.scan_schedule"
description: "What a permission on Scan schedule (scan_schedule) allows: its actions, field groups and scopes."
tags: [permissions, authorization, discovery]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:permission/discovery.scan_schedule"
sources:
  - id: catalogue
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# discovery.scan_schedule

The permission resource of [Scan schedule](../model/scan_schedule.md) in the area `discovery`; risk low.

| | |
| --- | --- |
| Actions | `view`, `create`, `update`, `delete`, `apply`, `confirm`, `rollback`, `scan.start` |
| Field groups | `` |
| Scopes | node |

# Examples

```
discovery.scan_schedule:view
discovery.scan_schedule:update[]@site:<uuid>
discovery.*:write
```

The grammar is `<resource>:<action>[<field groups>]@<scope>`; `discovery:read` and `discovery:write` of before still work (read is view; write is view, create, update, delete, apply, confirm and rollback).

# Citations

- `catalogue`: [internal/model/schema/perm.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/perm.json)
- `authz`: [internal/authz/authz.go](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
