---
type: CLI Command
title: "testudo push-relay"
description: "The command line, testudo push-relay: the push relay phones' notices go through (ADR 0042)."
tags: [cli, push-relay]
status: stable
timestamp: "2026-12-21T09:33:30Z"
resource: "testudo:cli/push-relay"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-21T09:33:30Z }
---

# testudo push-relay

| Form | What it does |
| --- | --- |
| `testudo push-relay serve --apns-key F --apns-key-id K --apns-team-id T` | the push relay phones' notices go through (ADR 0042) |

# Examples

```sh
testudo push-relay serve --apns-key F --apns-key-id K --apns-team-id T
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
