---
type: Feature
title: "Required second factor"
description: "Who has to sign in with a one-time code: everyone, through the sign-in settings, or the members of a role; for which identity sources Testudo asks; and the set-up at the first sign-in."
status: draft
tags: [console, system, identity]
sources:
  - id: mfa
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/mfa.go"
    title: "The second factor at sign-in"
  - id: resolve
    resource: "https://github.com/dateo/testudo/blob/main/internal/identity/identity.go"
    title: "Who needs one"
  - id: secrets
    resource: "https://github.com/dateo/testudo/blob/main/internal/localauth/localauth.go"
    title: "Where the secrets are kept"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Required second factor

Who has to sign in with a one-time code from an authenticator app (TOTP):
everyone, or the members of a role; for which identity sources Testudo
asks for its own code; and how someone who has none yet sets it up at
their first sign-in.[^mfa]

# Who needs one

Two switches, and both work at once:

- **Everyone:** the [sign-in settings](../../model/sign_in_settings.md)'
  *Everyone needs a second factor*.
- **A role:** a [role](../../model/role.md)'s *Members need a second
  factor*. A user needs one when any of their roles (their own or their
  groups') requires it.

Either applies only to users of the sources in the sign-in settings'
*Testudo asks for its code at*: `local`, `host`, `ldap`, `radius`,
`tacacs`, `oidc`, `saml`. Empty, and with no sign-in settings at all, it
is local users only. Leave out a source whose own sign-in asks for a
second factor already, such as an identity provider with MFA: then every
LDAP user can need a code while OIDC users do not.[^resolve]

The host's break-glass group (`testudo-admin`) never needs one: it is how
someone gets in when everything else fails.

# At the sign-in

1. The first factor as before: the password (local, host, a directory) or
   the identity provider.
2. Someone who needs a second factor and has one is asked for the code
   (*Enter your code*), whatever the source.
3. Someone who needs one and has none gets a session that can only set it
   up: a page with a QR code (and the secret as text), confirmed with the
   first code from the app. Until then the console and the API answer 403;
   the session can sign out. After the code the console opens.

A secret is kept only once a code has confirmed it, so an abandoned set-up
leaves nothing behind. Who needs a second factor cannot turn theirs off;
an administrator can take it away (**System › Users & authentication ›
Users**, the user, **Credentials** › **Remove second factor**), and the
user sets up a new one at the next sign-in.

Sessions that are open when the requirement is switched on keep going; it
applies from the next sign-in. That way switching it on (a change confirmed
within 60 s) cannot lock out the administrator who confirms it.

# Where the secrets are

In the node's secret store, replicated to every member, never in the model,
logs or SQLite (as local passwords):[^secrets]

- a local user's under their id;
- anyone else's under their source and who it says they are (the subject
  of a single sign-on, else the user name, in lower case), hashed. A
  directory's user needs no user object to have one; an administrator who
  makes one for them (same source and user name) sees and resets it.

# Limits

- The set-up's secret waits on the member that made it: a set-up that
  moves to another member mid-way starts again.
- The host's PAM stack may ask for a code of its own; with `host` among the
  sources, Testudo asks for its code as well.

# Citations

- `mfa`: [The second factor at sign-in](https://github.com/dateo/testudo/blob/main/internal/web/mfa.go)
- `resolve`: [Who needs one](https://github.com/dateo/testudo/blob/main/internal/identity/identity.go)
- `secrets`: [Where the secrets are kept](https://github.com/dateo/testudo/blob/main/internal/localauth/localauth.go)

[^mfa]: The second factor at sign-in
[^resolve]: Who needs one
[^secrets]: Where the secrets are kept
