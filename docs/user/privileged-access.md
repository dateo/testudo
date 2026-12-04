---
type: How-to
title: "Privileged access: request, approve and revoke"
description: "Privileged access management (PAM) in the console: resources and access policies, just-in-time requests, approval by someone else, active grants, revoke, break-glass and the access-event log."
status: draft
tags: [user-guide, pam, privileged-access, zero-trust, access-grant]
sources:
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js"
    title: "The Zero-trust access page"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Privileged access: request, approve and revoke

Testudo's privileged access management (PAM) gives administrators access
to a server only when they need it, for a limited time, approved by
someone else and recorded. Nobody holds standing access to a database
or a hypervisor: they ask, an approver says yes, the firewall opens the
way for that person's VPN devices only, and closes it again on its own.
In the console it is **Policy › Zero-trust access**.[^page] The background
is in [privileged access](../architecture/privileged-access.md).

## The pieces

| Piece | What it is | Tab |
| --- | --- | --- |
| Resource | A target: an SSH or RDP server, an HTTPS service or a network | Resources |
| Access policy | Who may ask for a resource (users, groups or everyone), for how long at most, and whether a request needs an approver and a second factor | Access policies |
| Grant | One request: who, what, why, for how long, and its state (pending, active, denied, expired, revoked) | Grants |

The requester reaches a resource through their WireGuard peer: a person
without a peer of their own cannot be granted anything
([Remote access VPN](remote-access-vpn.md)).

## Describe the resources

**Resources** lists what can be asked for. At Brightwater the ERP
database, the file and backup servers are SSH resources, the jump host
is RDP, and the hypervisors' and switches' management networks are
network resources.

![Resources: SSH, RDP and network targets with their DNS names](images/zero-trust-resources.png)

**Create access resource** asks for the type, the target (an address,
a network or a host object) and the port. An SSH or RDP resource can be
reached by its name (`erpdb01.corp.example`) once a grant is active.

## Say who may ask

An **access policy** names one resource, the users and groups that may
ask for it, the longest grant (`max_duration`, such as `4h`) and whether
a request **needs approval** and a **second factor**. Without approval a
request is granted at once.[^pam]

![Access policies: each resource with the groups that may ask for it](images/zero-trust-policies.png)

## Request access

On **Grants**, **Request access** asks for:

1. the **resource**,
2. the **duration** (at most what the policy allows),
3. a **ticket or change reference**, optional,
4. a **justification** of a few words, required.

**Request** sends it. Without an approver in the policy the grant is
active at once; otherwise it waits as *pending*.

![Grants: requests waiting for approval, active grants with their time left, and a denied one with its reason](images/zero-trust-grants.png)

## Approve or deny

An approver sees pending requests in the **Overview**'s request queue
and on the **Grants** tab, which has **Approve** and **Deny**. Nobody approves their own
request, whatever their role.[^pam] A denial carries a reason the
requester sees.

When a grant is approved, Testudo renders firewall rules for the
requester's peers to the resource on every member of the cluster. The
**Window** column shows how long the grant has left; at the end the rules
go and live connections are cut.

## Revoke

**Revoke** ends an active grant now: its rules are removed and its open
connections are killed, not left to time out.

## Break-glass

**Break glass** is the emergency path for administrators: access without
a policy or an approver, for at most 4 hours. It raises a WARN alert and
shows on the Overview, so it is never silent.

## The overview and the access-event log

**Overview** counts active grants, waiting requests and break-glass
grants in force, and lists what ends in the next 24 hours. Every request,
approval, denial, revoke and expiry is written to a hash-chained
access-event log, one chain per member (**Logs › Authentication &
access**): an edited or deleted entry breaks the chain, and the console
says so. Each entry names the person who acted.

![Zero-trust access overview: active grants, the request queue and grants ending soon](images/zero-trust-overview.png)

## Related

- [Grant just-in-time access](../how-to/grant-just-in-time-access.md): the
  same steps from the API and the CLI.
- [Can I approve my own access request?](../faq/can-i-approve-my-own-access-request.md)
- [Does Testudo keep the passwords of target servers?](../faq/does-testudo-keep-the-passwords-of-target-servers.md)
- [Users, groups and roles](users-groups-and-roles.md): who is an approver.

# Citations

- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)
- `page`: [The Zero-trust access page](https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js)

[^pam]: Privileged access
[^page]: The Zero-trust access page
