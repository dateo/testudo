---
type: Architecture Decision
title: "ADR: Captive portal sign-in on HTTPS with the console's identities"
description: "The captive portal serves its page on HTTPS only, with a local-CA certificate by default; guests sign in with the same sources, second factor and single sign-on as the console and the VPN; the page is the design system's LoginPage."
status: draft
tags: [captive-portal, guest-access, identity, tls, design-system]
timestamp: "2026-12-05T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T18:00:00Z }
---

# ADR: Captive portal sign-in on HTTPS with the console's identities

Status: **accepted 2026-12-05**, with the guest Wi-Fi of Wi-Fi M3 (#79,
PR #88).

## Why

The captive portal had its own sign-in: vouchers, terms, registration,
and an "account" check against local users and directories that left out
the second factor, the host's PAM codes and single sign-on. People who
sign in to the console and the VPN with Entra ID or a TOTP code could
not use the same account on the guest or staff Wi-Fi. The page was
served on plain HTTP, so a password typed there crossed the air in
clear text on an open network. It also had a style of its own, not the
dateo design system the console uses.

## Decisions

**P1. HTTPS always.** Each portal listens twice: plain HTTP on its
**Port** (8008), where the firewall sends a held device's port-80
requests, answers every request with a redirect; the page and every
sign-in are on the **HTTPS port** (default: the plain port plus one,
8009). The firewall opens both to the portal's zones. There is no
switch for plain HTTP: a password, a code or a voucher never goes over
it.

**P2. The local CA's certificate by default.** Without a certificate of
its own, the portal's certificate comes from the cluster's local
authority for the node's addresses in the portal's zones (and the host
name, when set). It is issued again when the names change or 14 days
before it ends. Phones warn until they trust the authority; that is the
cost of a page that needs no public name. With a certificate object the
portal uses it, and needs the host name it is for (a model rule):
devices are then sent to that name instead of the address. A redirect to
an address needs no DNS before signing in; a name does.

**P3. The console's sign-in path.** Password sign-in on the portal and
on the console share one function (`proveAccount`): local users first,
then the directories (LDAP, RADIUS, TACACS+), then the host's PAM.
`identity.Resolve` decides disabled, groups and whether a second factor
is needed, as on the console. The second factor is a step of its own
(a token for the device and the portal, 5 minutes, 5 tries); the host's
PAM asks for its code with the password. An account whose second factor
is required but not set up is refused, with a pointer to the console:
the portal does not enrol factors.

**P4. No console role needed.** The portal admits any account, or only
members of its **Directory groups**. A role decides what someone may do
in the console; going online is the portal's own decision. A person
signed in at a portal is a user on the network for the session, and
their zone's rules and grants decide what they reach (need-to-know).

**P5. Single sign-on (method `sso`).** The enabled OIDC and SAML
providers of the console are offered on the portal. The provider answers
at the portal's own address, `https://<host name>:<HTTPS port>`: OIDC at
`/portal/sso/callback`, SAML at `/auth/saml/acs` with the console's
entity ID. That address must be registered at the provider, and `sso`
needs the host name (a model rule). A provider is reached before the
device signed in, so its hosts belong in the walled garden; the firewall
refuses `sso` with an empty garden. A flow is bound to the device and
the portal that started it and counts once; the login then goes through
the same groups and second-factor check as a password (P3, P4) and
registers the person as a remote user, as on the console.

**P6. The design system's LoginPage.** The page is
`internal/web/assets/portal.html`: the LoginPage with the brand band and
the ways in as cards, the console's `tokens.css`, IBM Plex and the
testudo-by-dateo logo. It needs no script, so it works in a phone's
sign-in sheet. The portal serves only these files of the console (an
allow-list); nothing else of the console is reachable from a guest
network.

**P7. The sign-in page opens by itself.** A guest network may be open
(no passphrase): the portal is then the only door. Phones find the
portal through their own connectivity check: its plain-HTTP request is
caught (P1) and answered with the redirect, so the phone shows its
sign-in sheet. With a certificate of its own for its name, the portal
also announces its captive-portal API (RFC 8908,
`https://<host name>:<HTTPS port>/portal/api`) in DHCPv4 option 114 and
DHCPv6 option 103 (RFC 8910). Devices then ask the API whether they are
held and where to sign in, without guessing from a redirect. With the
local CA's certificate the option is left out: devices check the API's
certificate and would distrust it.

**P8. Setting a device up for the Enterprise network.** A portal may
name an Enterprise Wi-Fi network to set devices up for (`onboard`; it
needs the directory or single sign-on among its methods). After a sign-in
with an account the page offers the set-up: a certificate for this
device, as an Apple profile or a file for Android
(docs/decisions/0037-wifi-access-point.md W14). A voucher or the terms
never get one. A session that signed in another way is told to sign in
again with an account.

## Not now

- The captive-portal option in router advertisements (RFC 8910, option
  37).

- Passkeys on the portal.
- Enrolling a second factor on the portal.
- A DNS record for the portal's host name from the model: an operator
  adds it to the resolver.
- Accounting a portal session to the identity alias of the firewall (the
  NAC PR of M3 does this for 802.1X).

## Consequences

- Guests see a certificate warning until they trust the local authority,
  unless the portal has a certificate of its own.
- A phone's own portal check opens the plain-HTTP page, which sends it
  on to HTTPS; this works without DNS.
- The console and the portal can't drift apart in who may sign in or how
  a factor is checked: both call the same code.
