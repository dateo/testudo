---
type: FAQ
title: "Does Testudo keep the passwords of target servers?"
question: "Does Testudo keep the passwords of target servers?"
description: "No: brokers such as Guacamole hold them; Testudo never vaults or rotates target passwords."
status: draft
tags: [faq]
sources:
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Does Testudo keep the passwords of target servers?

**Short answer:** No: brokers such as Guacamole hold them; Testudo never vaults or rotates target passwords.

Brokered SSH and RDP sessions go through Apache Guacamole and an SSH user CA. Target passwords stay with the broker.[^pam]

**Read more:** [Apache Guacamole](../technologies/daemons/guacamole.md).

# Citations

- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)

[^pam]: Privileged access
