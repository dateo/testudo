---
type: Feature
title: "Users & authentication"
description: "Users and authentication: users, groups, roles, API tokens and identity providers (OIDC, SAML, LDAP, RADIUS, TACACS+), and who is signed in where."
status: draft
tags: [console, system]
resource: "testudo:console/live/identity"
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

# Users & authentication

Users and authentication: users, groups, roles, API tokens and identity providers (OIDC, SAML, LDAP, RADIUS, TACACS+), and who is signed in where.[^page]

# Why

Who may do what is one model of users and fine-grained permissions, from any identity source.

# How to use it

1. Create users or connect an identity provider; map its groups.
2. Give roles: permissions are resource:action[field groups]@scope.
3. "Check access" says what a user may do and why.

# Where

| | |
| --- | --- |
| Navigation | System › Users & authentication (`#/live/ov-users`) |
| Tabs | Overview, Users, User groups, Roles, Sign-in settings, API tokens, Wall displays, Identity provider, LDAP / AD, RADIUS, TACACS+, SAML, RADIUS accounting, Signed-in addresses |
| Kinds of the model | [user](../../model/user.md), [group](../../model/group.md), [role](../../model/role.md), [sign_in_settings](../../model/sign_in_settings.md), [api_token](../../model/api_token.md), [wall_display](../../model/wall_display.md), [oidc_provider](../../model/oidc_provider.md), [ldap_directory](../../model/ldap_directory.md), [radius_server](../../model/radius_server.md), [tacacs_server](../../model/tacacs_server.md), [saml_provider](../../model/saml_provider.md), [radius_accounting](../../model/radius_accounting.md) |
| Permissions | [`iam.api_token`](../../permissions/iam.api_token.md), [`iam.group`](../../permissions/iam.group.md), [`iam.ldap_directory`](../../permissions/iam.ldap_directory.md), [`iam.oidc_provider`](../../permissions/iam.oidc_provider.md), [`iam.radius_accounting`](../../permissions/iam.radius_accounting.md), [`iam.radius_server`](../../permissions/iam.radius_server.md), [`iam.role`](../../permissions/iam.role.md), [`iam.saml_provider`](../../permissions/iam.saml_provider.md), [`iam.sign_in_settings`](../../permissions/iam.sign_in_settings.md), [`iam.tacacs_server`](../../permissions/iam.tacacs_server.md), [`iam.user`](../../permissions/iam.user.md), [`settings.wall_display`](../../permissions/settings.wall_display.md) |

# Limits and details

Local password hashes and TOTP secrets live in the secret store. Who has to sign in with a one-time code (everyone, or a role's members, per identity source) is [Required second factor](second-factor.md).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/identity-pages.js)

[^page]: The page
