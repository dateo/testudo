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
  - id: creds
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "A user's credentials in the console"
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

## The page

| Tab | What it is for |
| --- | --- |
| **Overview** | Users, how many have a second factor, administrators without one, audit records of the last 24 hours |
| **Users** | Every user with their identity source |
| **User groups** | Groups and the roles they give |
| **Roles** | Built-in and own roles with their permissions |
| **Sign-in settings** | Who needs a second factor, and for which sources Testudo asks for the code |
| **API tokens**, **Wall displays** | Tokens for scripts; read-only screens for a NOC |
| **Phones** | Phones paired with the Testudo app, and whose they are |
| **Identity provider**, **LDAP / AD**, **RADIUS**, **TACACS+**, **SAML**, **RADIUS accounting** | Outside sources of users and groups |
| **Signed-in addresses** | Which user is behind which address now |

![Users & authentication overview: users, second factors, administrators and audit records](images/users.png)

**Administrators without a second factor** on the Overview is a to-do
list.

**Users** lists each user with name, email, **Identity source** and how
many objects use them. At Brightwater all staff are local users.

![Users: Brightwater's staff, all local users, with their email and how many objects use each](images/user-list.png)

A user comes from an **identity source**: `local` (password in Testudo's
secret store), `host` (the machine's own accounts through PAM), or a
directory or identity provider (`oidc`, `saml`, `ldap`, `radius`,
`tacacs`).[^identity] Users of a provider appear when they first sign in.

## Create a local user

1. On **Users**, click **Create user**.
2. Enter the username and email, and pick the user's **Groups**.
3. Click **Apply**.
4. Open the user. Under **Credentials**, click **Set password** (at least
   10 characters). Until then the sheet says *No password yet: this user
   cannot log in*.[^creds]

A **Disabled** user can no longer sign in or ask for privileged access.

## Reset a password or a second factor

1. Open the user on **Users**.
2. Under **Credentials**:
   - **Set password** gives a new password;
   - **Replace second factor** (or **Enroll second factor**) shows the
     new code's setup once, to add to the authenticator app;
   - **Remove second factor** lets the user sign in with the password
     alone until a new factor is enrolled.

From the host, as root: `testudo user passwd <name>` and
`testudo user totp disable <name>`.

## Pair a phone with the Testudo app

The Testudo app requests and ends your privileged access from a phone
([ADR 0042](../decisions/0042-ios-app.md)). It acts as you, with your
permissions and no more.

1. Open **Settings → My account** and choose **Pair a phone**. The
   console needs HTTPS: the app trusts only this console's certificate.
2. In the app, scan the QR code. The code is good once, for five minutes.
3. The phone appears under **My phones**. **Unpair** signs it out at once.

If you are an approver or an administrator, the app also lists the
requests waiting for a decision (never your own) and lets you approve or
deny them. Each decision needs Face ID on the phone and is signed by the
phone's own key, so a copied token cannot decide anything. The access log
names the phone that decided. Only a paired phone can decide this way; in
the console you decide on the **Access** tab, as before.

### Push notices to phones

Without push, the app shows what is new when it opens. With push, a phone
hears within seconds about a request to decide, about its own grants
(granted, denied, waiting, back, ending in ten minutes, ended), and about
warnings and worse alerts of the node in an area its user may view (as the
console's alert list). The node
sends to Apple directly, with your own APNs key, as marathon does:

1. In the Apple Developer account that signs the app, create a key with
   **Apple Push Notifications service (APNs)** and download the `.p8` file.
   Note its key ID and your team ID.
2. Under **Credentials**, add a credential with the content of the `.p8`
   file.
3. In the node settings (**Integrations**), turn on **Push notices to
   phones**, and set **APNs key ID**, **APNs team ID**, **APNs key (.p8)**
   and, if you sign the app with your own bundle ID, **App bundle ID**.
4. In the app, turn on **Account › Notify me**.

A push says only "Something new in Testudo": Apple learns nothing about
what happened or for whom. The app fetches the details from the node with
its own token. The phone's push token is kept in the node's secret store,
and goes when the phone is unpaired or Apple no longer takes it.

### VPN on the phone

The app can bring up its own WireGuard tunnel to the node. The phone makes
its key pair itself and keeps the private key in its Keychain; the node
only ever learns the public key.

1. In the node settings (**Integrations**), turn on **VPN for phones**. If
   the node has more than one road-warrior tunnel, pick the **Tunnel for
   phones**; otherwise the only one is taken. The tunnel needs a public
   endpoint.
2. In the app, turn on the VPN. The phone gets its own peer on that tunnel,
   with the next free address, owned by you and tied to the phone.

Anyone who may use the app may do this. What the tunnel reaches is still up
to access grants and the filter rules, as for any other peer of the user.
Unpairing or deleting the phone removes its peer in the same change;
disabling the phone takes the peer out of the tunnel until it is enabled
again.

### The overview on the phone

The app shows the overviews its user may open in the console, and no
others: a user who may read only the firewall sees no VPN or access
overview, on the phone or in the console's list. The alerts, the open count
and the worst severity are those of the areas the user may view, as in the
console's alert list. While the app is open it follows changes as they
happen; a widget shows the grant in force and the open alerts.

An administrator sees every phone under **Phones** and can disable or
delete one, for example when a phone is lost. Nobody can change a
phone's user or key: pair it again instead.

## Give a role through a group

Groups collect users and give them **roles**. A group can also map a
group or claim of an identity provider (for example an Entra ID group),
so membership follows the directory.

![User groups: each group with the role it gives and how many members it has](images/user-groups.png)

1. On **User groups**, open or create a group.
2. Pick its **Roles**, and under **Mapped from** the provider group or
   claim it follows, if any.
3. Click **Apply**.
4. Add local users to it on the user, under **Groups**.

At Brightwater, `it-ops` gives the `it-operator` role and may ask for
privileged access, `approvers` approve requests, `security` gets the
built-in `auditor` role (reads everything, the audit log included,
changes nothing), and
`finance`, `sales` and `warehouse` decide the network their laptops get.

## Make your own role

A role is a list of permissions of the form `area:read` or
`area:write`, optionally narrowed to one site or one node
(`@site:<id>`, `@node:<id>`). The built-in roles cover the usual
cases (`admin`, `operator`, `read-only`, `approver`, `firewall-editor`,
`network-editor`, `nac-operator`, `security-analyst`, `auditor`,
`vpn-user`); your own sit next to them.[^identity]

![Roles: built-in and own roles with their permissions](images/roles.png)

1. On **Roles**, click **Create role**.
2. List its permissions.
3. Tick **Members need a second factor** if its members must sign in
   with a one-time code ([required second factor](../features/system/second-factor.md)).
4. Click **Apply**.

## Require a second factor

**Sign-in settings** holds one object. On a new node it is empty.

![Sign-in settings: no settings yet, with the button to create them](images/sign-in-settings.png)

1. Click **Create Sign-in settings**.
2. Tick **Everyone needs a second factor**, or leave it off and require
   it per role.
3. Under **Testudo asks for its code at**, pick the sources; empty means
   local users only. Leave out a provider that asks for its own second
   factor.
4. Click **Apply**. Users without a factor set one up at their next
   sign-in, before they see anything else.

## Check what a user may do

Open the user: **Check access** says whether they may do one thing, and
which permission decides.[^page]

## The same identities elsewhere

- **Privileged access:** policies name groups ([Privileged access](privileged-access.md)).
- **Network access control:** NAC policies give a role by group
  ([Network access control](network-access-control.md)).
- **Firewall rules** can match a group as their source: the rule follows
  the person to whichever address they have.
- **VPN peers** belong to a user ([Remote access VPN](remote-access-vpn.md)).

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| A user lost their second factor | New phone | **Remove second factor** or **Replace second factor** under **Credentials** |
| A lost phone still has the Testudo app | It was paired | Its owner unpairs it under **My phones**, or an administrator deletes it under **Phones** |
| **Pair a phone** says the console does not serve HTTPS | Plain HTTP | Turn on HTTPS for the console (`--tls-auto` or a certificate) |
| Only a QR code after signing in | A role or the sign-in settings require a factor the user has not set up | Scan it and enter the first code |
| *No password yet: this user cannot log in* | A local user without a password | **Set password** |
| Single sign-on fails for everyone | The identity provider is down | Sign in as a local user ([Identity provider down](../operations/runbooks/identity-provider-down.md)) |
| A page is missing for a user | Their roles cannot read it | **Check access**, then change the group's roles |

More: [Troubleshooting](troubleshooting.md).

## Related

- [Users and authentication](../features/system/users-and-authentication.md), the feature.
- [How do I reset the password of the user testudo?](../faq/how-do-i-reset-the-password-of-the-user-testudo.md)
- [Locked out](../operations/runbooks/locked-out.md)

# Citations

- `page`: [The Users & authentication page](https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js)
- `identity`: [Identity](https://github.com/dateo/testudo/blob/main/internal/identity/)
- `creds`: [A user's credentials in the console](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The Users & authentication page
[^identity]: Identity
[^creds]: A user's credentials in the console
