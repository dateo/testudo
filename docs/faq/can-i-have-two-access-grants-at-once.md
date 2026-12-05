---
type: FAQ
title: "Can I have access to two resources at once?"
question: "Can I have access to two resources at once?"
description: "No: privileged access never combines networks, so your newest grant is in force and the others wait until it ends."
status: draft
tags: [faq]
sources:
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0040-pam-one-resource-at-a-time.md"
    title: "ADR: privileged access, one resource at a time"
timestamp: "2026-12-05T23:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T23:00:00Z }
---

# Can I have access to two resources at once?

**Short answer:** No: privileged access never combines networks, so your newest grant is in force and the others wait until it ends.

A device that reaches two networks at once could bridge them, so every resource counts as a network of its own. That covers a network, a host, a load balancer's destination, and an SSH, RDP or HTTPS target.[^adr]

When a second grant of yours becomes active, the first one shows as *waiting*:

- its rules stop and its open connections are cut;
- its brokered session ends;
- it offers no **Open session** and no **Sign SSH key**.

Revoke the newer grant, or let it expire, and the first one is back with a new session, as long as its own time has not run out.[^pam]

Standing access from a policy that needs neither approval nor a second factor is not a grant, so it stays. If you need two resources together for one task, ask an administrator for a resource that covers both.

**Read more:** [Privileged access: one resource at a time](../user/privileged-access.md#one-resource-at-a-time).

# Citations

- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)
- `adr`: [ADR: privileged access, one resource at a time](https://github.com/dateo/testudo/blob/main/docs/decisions/0040-pam-one-resource-at-a-time.md)

[^pam]: Privileged access
[^adr]: ADR: privileged access, one resource at a time
