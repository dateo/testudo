---
type: FAQ
title: "I locked myself out with a confirmed change. How do I get back in?"
question: "I locked myself out with a confirmed change. How do I get back in?"
description: "SSH and the console port stay open under any policy; log in and revert the change."
status: draft
tags: [faq]
sources:
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# I locked myself out with a confirmed change. How do I get back in?

**Short answer:** SSH and the console port stay open under any policy; log in and revert the change.

SSH, the console's port, loopback, ICMP and established connections are always allowed, whatever the policy says.[^fwrender] Where the policy names management zones (an appliance: the LAN), SSH and the console are open from those zones only: connect from there. Log in over SSH or the console and revert the record in System › Changes. If no login works, use a host account in `testudo-admin` or reset a password as root with `testudo user passwd`.

**Read more:** [Locked out by a change](../operations/runbooks/locked-out.md), [Identity provider down](../operations/runbooks/identity-provider-down.md).

# Citations

- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)

[^fwrender]: The firewall renderer
