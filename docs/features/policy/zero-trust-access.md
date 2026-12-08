---
type: Feature
title: "Zero-trust access"
description: "Zero-trust access: resources, policies and just-in-time grants for people on the VPN, with brokered SSH and RDP sessions."
status: draft
tags: [console, policy]
resource: "testudo:console/live/access"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Zero-trust access

Zero-trust access: resources, policies and just-in-time grants for people on the VPN, with brokered SSH and RDP sessions.[^page]

# Why

Administrators should reach a server only when they need to, approved by someone else, with every session recorded.

# How to use it

1. An operator requests access to a resource; an approver approves (never their own).
2. The grant opens firewall rules for the requester's devices on every member and ends on its own: their WireGuard peers, or their devices in the policy's **Used from zones**.
3. A person's grants combine; a policy can make resources one at a time,
   and then a later grant waits, its time starting when it comes into force
   (ADR 0045).
4. Break-glass is for admins only, at most 4 h, and raises a warning.

# Where

| | |
| --- | --- |
| Navigation | Policy › Zero-trust access (`#/live/ov-access`) |
| Tabs | Overview, Grants, Resources, Access policies, Access settings |
| Kinds of the model | [access_resource](../../model/access_resource.md), [access_policy](../../model/access_policy.md), [access_grant](../../model/access_grant.md), [access_settings](../../model/access_settings.md) |
| Permissions | [`access.access_grant`](../../permissions/access.access_grant.md), [`access.access_policy`](../../permissions/access.access_policy.md), [`access.access_resource`](../../permissions/access.access_resource.md), [`access.access_settings`](../../permissions/access.access_settings.md) |

# Limits and details

Grants are model objects; revoking one kills its live connections. A grant that waits behind a newer one of the same person renders nothing and opens no session ([ADR 0040](../../decisions/0040-pam-one-resource-at-a-time.md)); standing access from a policy without approval is not affected. A network resource may open several targets as one resource, and a policy may be used from zones instead of the VPN only ([ADR 0041](../../decisions/0041-access-from-zones-and-many-targets.md)). Target passwords are never stored in Testudo.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js)

[^page]: The page
