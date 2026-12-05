---
type: How-to
title: "First steps after installing"
description: "Who logs in, zones and interfaces, the policy and default-deny, then rules and services: the order to set up a new node."
status: draft
tags: [getting-started]
sources:
  - id: pamd
    resource: "https://github.com/dateo/testudo/blob/main/packaging/pam.d/testudo"
    title: "The PAM service"
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/config.go"
    title: "Apply and confirm in the API"
  - id: configcmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/config_cmd.go"
    title: "testudo config"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# First steps after installing

1. **Who logs in.** In System › [Users & authentication](../features/system/users-and-authentication.md):
   users, groups and roles; or an OIDC or SAML provider; or host accounts
   through PAM (`/etc/pam.d/testudo`).[^pamd] Put the administrators' host
   accounts into the group `testudo-admin`: they get in when everything
   else fails. A role, or the Sign-in settings for everyone, can require
   a second factor; whoever has none yet sets it up at the next sign-in
   before anything else.[^web]
2. **Zones and interfaces.** Zones are on Policy › [Firewall rules](../features/policy/firewall-rules.md);
   then Network › [Interfaces](../features/network/interfaces.md): the zone of
   each device and, where Testudo should set them, its addresses, DHCP
   client, MTU and link state. See [Configure interfaces](../how-to/configure-interfaces.md).
3. **Policy.** Turning on default-deny, like every change, applies at
   once and **rolls back after 60 seconds unless you confirm** (the banner,
   or `POST /api/v1/apply/confirm`).[^web] An API client names the change
   it means with `If-Match: "<index>"` (the `Testudo-Pending` header of
   its write); when another change is waiting, the answer is 409 and
   nothing is confirmed. The same goes for `POST /api/v1/apply/rollback`.
   If the change cut you off, wait: it undoes itself. SSH, the console port, loopback, ICMP and established
   connections stay open under any policy, and on a cluster member the
   ports of `--cluster-raft` and `--cluster-api`. The policy's management
   zones keep SSH and the console to the zones named (an appliance: the
   LAN).
4. **Rules, NAT, routes, tunnels, services** in their sections, or with a
   wizard ([how-tos](../how-to/index.md)). Several changes can be collected in a
   change set and applied together.

From the host, `testudo config status` and `testudo config history` show
the model; `testudo config compact` folds old history into a snapshot.[^configcmd]

**Why it works this way:** every change is a change of the model, applied
by stages and confirmed or rolled back as a whole. See the
[configuration pipeline](../architecture/config-pipeline.md).

# Citations

- `pamd`: [The PAM service](https://github.com/dateo/testudo/blob/main/packaging/pam.d/testudo)
- `web`: [Apply and confirm in the API](https://github.com/dateo/testudo/blob/main/internal/web/config.go)
- `configcmd`: [testudo config](https://github.com/dateo/testudo/blob/main/cmd/testudo/config_cmd.go)

[^pamd]: The PAM service
[^web]: Apply and confirm in the API
[^configcmd]: testudo config
