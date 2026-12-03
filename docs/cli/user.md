---
type: CLI Command
title: "testudo user"
description: "The command line, testudo user: local users of the model (roles: read-only, approver, operator, admin)."
tags: [cli, user]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:cli/user"
sources:
  - id: usage
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# testudo user

| Form | What it does |
| --- | --- |
| `testudo user list \| add <name> [--role R] \| del <name>` | local users of the model (roles: read-only, approver, operator, admin) |
| `testudo user role <name> <role> \| disable \| enable` | change role or block logins |
| `testudo user passwd [name]` | set a password (default: testudo); talks to the running daemon |
| `testudo user totp <enroll\|disable> <name>` | MFA (TOTP) - enroll prints the otpauth URI once |

# Examples

```sh
testudo user list
```

# Citations

- `usage`: [cmd/testudo/main.go](https://github.com/dateo/testudo/blob/main/cmd/testudo/main.go)
