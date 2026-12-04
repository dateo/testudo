---
type: How-to
title: "Users, groups and roles"
description: "Identity and access management in the console: local and directory users, groups and the roles they give, fine-grained permissions, identity providers and the required second factor."
status: draft
tags: [user-guide, identity, iam, users, roles, mfa]
sources:
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js"
    title: "The Users & authentication page"
  - id: identity
    resource: "https://github.com/dateo/testudo/blob/main/internal/identity/"
    title: "Identity"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Users, groups and roles

Testudo's identity and access management decides who may sign in to the
console, what each person may see and change, who may ask for privileged
access, and which network a person's device gets. Users, groups and roles
are objects of the configuration model, the same on every member of a
cluster. In the console it is **System › Users & authentication**.[^page]
Background: [identity and permissions](../architecture/identity-and-permissions.md).

## The overview

**Overview** counts users, how many have a second factor, administrators
without one, and the audit records of the last 24 hours. **Administrators
without a second factor** is a to-do list.

![Users & authentication overview: users, second factors, administrators and audit records](images/users.png)

## Users

A user comes from an **identity source**: `local` (password in Testudo's
secret store), `host` (the machine's own accounts through PAM), or a
directory or identity provider (`oidc`, `saml`, `ldap`, `radius`,
`tacacs`).[^identity] **Create user** makes a local user; users of a
provider appear when they first sign in.

A user's **groups** decide most of what they get. A disabled user can no
longer sign in or ask for privileged access.

## Groups

Groups collect users and give them **roles**. A group can also map a
group or claim of an identity provider (for example an Entra ID group),
so membership follows the directory.

![User groups: each group with the role it gives and how many members it has](images/user-groups.png)

At Brightwater, `it-ops` gives the `it-operator` role and may ask for
privileged access, `approvers` approve requests, `security` gets the built-in
`auditor` role (reads everything, changes nothing), and `finance`, `sales` and `warehouse` decide the
network their laptops get.

## Roles and permissions

A role is a list of permissions of the form `area:read` or
`area:write`, optionally narrowed to one site or one node
(`@site:<id>`, `@node:<id>`). The built-in roles cover the usual
cases (`admin`, `operator`, `read-only`, `firewall-editor`,
`nac-operator`, `security-analyst`, `vpn-user` and others); your own sit
next to them.

![Roles: built-in and own roles with their permissions](images/roles.png)

**Check access** on a user says whether they may do one thing, and which
permission allows it.
**Members need a second factor** on a role makes its members set up a
one-time code at their next sign-in ([required second factor](../features/system/second-factor.md)).

## Identity providers

The tabs **Identity provider**, **LDAP / AD**, **RADIUS**, **TACACS+** and
**SAML** connect outside sources; **Sign-in settings** says who needs a
second factor and for which sources Testudo asks for the code. **API tokens** are for
scripts; **Wall displays** are read-only screens for a NOC.

## The same identities elsewhere

The users and groups here are the ones the rest of Testudo uses:

- **Privileged access:** policies name groups ([Privileged access](privileged-access.md)).
- **Network access control:** NAC policies give a role by group
  ([Network access control](network-access-control.md)).
- **Firewall rules** can match a group as their source: the rule follows
  the person to whichever address they have.
- **VPN peers** belong to a user ([Remote access VPN](remote-access-vpn.md)).

## Related

- [How do I reset the password of the user testudo?](../faq/how-do-i-reset-the-password-of-the-user-testudo.md)
- [Locked out](../operations/runbooks/locked-out.md)

# Citations

- `page`: [The Users & authentication page](https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js)
- `identity`: [Identity](https://github.com/dateo/testudo/blob/main/internal/identity/)

[^page]: The Users & authentication page
[^identity]: Identity
