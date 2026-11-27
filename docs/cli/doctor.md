---
type: CLI Command
title: "testudo doctor"
description: "testudo doctor: layered connectivity diagnosis (first failing layer = root cause)."
resource: "testudo:cli/doctor"
sources:
  - id: usage
    resource: "https://github.com/noahzmr/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# testudo doctor

| Form | What it does |
| --- | --- |
| `testudo doctor [--target-ip] [--json] [--no-captive]` | layered connectivity diagnosis (first failing layer = root cause) |

# Examples

```sh
testudo doctor [--target-ip] [--json] [--no-captive]
```
