---
type: CLI Command
title: "testudo backup"
description: "The command line, testudo backup: encrypted backup of model, secrets, users and certificates."
resource: "testudo:cli/backup"
sources:
  - id: usage
    resource: "https://github.com/noahzmr/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-11-27T06:24:59Z }
---

# testudo backup

| Form | What it does |
| --- | --- |
| `testudo backup create --out FILE` | encrypted backup of model, secrets, users and certificates |
| `testudo backup inspect --in FILE` | check an archive and list what it holds |
| `testudo backup restore --in FILE [--force]` | put an archive back (daemon stopped) |

# Examples

```sh
testudo backup create --out FILE
```
