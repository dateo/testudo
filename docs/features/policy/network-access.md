---
type: Feature
title: "Network access"
description: "Network access control: switches and access points ask Testudo, through FreeRADIUS, who may join and in which role."
status: draft
tags: [console, policy]
resource: "testudo:console/live/nac-overview"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Network access

Network access control: switches and access points ask Testudo, through FreeRADIUS, who may join and in which role.[^page]

# Why

A port or SSID should give each device the network it is allowed, decided centrally by identity, certificate or MAC.

# How to use it

1. Add the switches as RADIUS clients with a shared secret.
2. Create a scope in Monitor mode, roles (VLAN, ACL) and policies.
3. Watch Sessions until the decisions are right; then switch the scope to Enforce.
4. Or use the wizard Set up network access.

# Where

| | |
| --- | --- |
| Navigation | Policy › Network access (`#/live/nac-overview`) |
| Tabs | Overview, Policies, Roles, Endpoints, RADIUS clients, Device certificates, Sessions, Settings |
| Kinds of the model | [nac_policy](../../model/nac_policy.md), [nac_role](../../model/nac_role.md), [nac_endpoint](../../model/nac_endpoint.md), [radius_client](../../model/radius_client.md), [nac_scope](../../model/nac_scope.md), [nac_settings](../../model/nac_settings.md), [device_certificate](../../model/device_certificate.md) |
| Permissions | [`nac.nac_endpoint`](../../permissions/nac.nac_endpoint.md), [`nac.nac_policy`](../../permissions/nac.nac_policy.md), [`nac.nac_role`](../../permissions/nac.nac_role.md), [`nac.nac_scope`](../../permissions/nac.nac_scope.md), [`nac.nac_settings`](../../permissions/nac.nac_settings.md), [`nac.device_certificate`](../../permissions/nac.device_certificate.md), [`nac.radius_client`](../../permissions/nac.radius_client.md) |
| Wizards | [Set up network access](../wizards/set-up-network-access.md) |

# Limits and details

Quarantine and registration are built-in roles; certificates for EAP-TLS come from the NAC CA (EST, SCEP).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/nac.js)

[^page]: The page
