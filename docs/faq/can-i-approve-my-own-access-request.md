---
type: FAQ
title: "Can I approve my own access request?"
question: "Can I approve my own access request?"
description: "No: nobody approves their own request; an administrator can use break-glass for at most four hours."
status: draft
tags: [faq]
sources:
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Can I approve my own access request?

**Short answer:** No: nobody approves their own request; an administrator can use break-glass for at most four hours.

Operators request, approvers and administrators approve, and nobody approves their own request. Break-glass is for administrators only, lasts at most four hours and raises a WARN.[^pam]

**Read more:** [Grant just-in-time access](../how-to/grant-just-in-time-access.md).

# Citations

- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)

[^pam]: Privileged access
