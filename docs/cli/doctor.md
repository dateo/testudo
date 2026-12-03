---
type: CLI Command
title: "testudo doctor"
description: "The command line, testudo doctor: layered connectivity diagnosis (first failing layer = root cause)."
tags: [cli, doctor]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:cli/doctor"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# testudo doctor

| Form | What it does |
| --- | --- |
| `testudo doctor [--target-ip] [--json] [--no-captive]` | layered connectivity diagnosis (first failing layer = root cause) |

# Examples

```sh
testudo doctor [--target-ip] [--json] [--no-captive]
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
