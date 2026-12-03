---
type: FAQ
title: "How do I reset the password of the user testudo?"
question: "How do I reset the password of the user testudo?"
description: "As root on the host: testudo user passwd testudo."
status: draft
tags: [faq]
sources:
  - id: usercmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/user_cmd.go"
    title: "testudo user"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# How do I reset the password of the user testudo?

**Short answer:** As root on the host: testudo user passwd testudo.

Run `testudo user passwd testudo` as root on the host. It talks to the running service over the control socket, and the new password is good on every member of the cluster.[^usercmd] The first password is printed once to the journal on the first start (`journalctl -u testudo | grep password:`).

**Read more:** [Install Testudo](../operations/install.md).

# Citations

- `usercmd`: [testudo user](https://github.com/dateo/testudo/blob/main/cmd/testudo/user_cmd.go)

[^usercmd]: testudo user
