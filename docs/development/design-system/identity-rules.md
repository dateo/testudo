---
type: Design Rule
title: "Audit: firewall rules for users and groups (prompt 11, step 1)"
description: "What the brief does not mention, and changes the work:"
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T15:06:07Z"
generated: { by: docs-agent/1, at: 2026-11-24T15:06:07Z }
---

# Audit: firewall rules for users and groups (prompt 11, step 1)

Status: audit, no code changed. Drafts: [identity/](identity) (`Rule-Users`,
`User-Access`, `Identity-Map`, with screenshots). Decisions:
[identity/adr-identity-rules.md](../../decisions/0023-identity-rules.md). Builds on
prompt 10's From/To model ([policy/adr-policy.md](../../decisions/0024-policy.md)).

## 1. The brief's "current state", checked

| Claim | In the code |
| --- | --- |
| `WGPeer` has `User` and `Groups`; `User` has `Source` and `Groups` | True (`internal/model/entities.go`). `User.Source` is one of local, host, oidc, ldap, radius, tacacs, saml. |
| Identity reaches rules through zero-trust access policies | True: `fwrender.access()` lets a bound peer's own tunnel addresses reach a resource when an `access_policy` names the user, one of the user's or the peer's groups, or everyone; an unbound peer matches nothing. Policies that need approval or MFA grant only through `access_grant` objects. |
| ... and through `identity` aliases whose entries are `alice` or `group:ops` | True: `lanid.Elements` fills each identity alias with the addresses its users are behind now; `fwrender` keeps it a run-time set. |
| `FilterRule` has no user or group field; the rule table and logs show no users | True. |

What the brief does not mention, and changes the work:

* **An identity map exists.** `internal/lanid` keeps `address → user,
  groups, source, reporter (NAS), session, updated, expires`, saved over
  a restart, shared with the HA partner, with a change channel. Its
  sources today:
  * **WireGuard peers** of the model that name a user (`lanid.PeerEntries`,
    computed from the model, every host address of the peer's allowed IPs);
  * **RADIUS accounting** (`lanid/accounting.go`): switches and access
    points doing 802.1X and VPN concentrators report sessions (start,
    interim, stop), with the groups the RADIUS server sent;
  * **captive portals** (`engine/portal.go`): a device that signed in
    (vouchers, directory, terms, register) until its session ends.
* **The console already lists it**: Devices has an identities table
  (address, user, source) from the live snapshot.
* **No remote-access SSO session binds an address.** Remote access is
  WireGuard (peers bound in the model) and the brokered sessions, which
  come from Testudo itself. Single sign-on (OIDC, SAML) signs people in
  to the console and the portal; the portal's directory sign-in is
  already a binding source.
* **The brief's "RADIUS/802.1X accounting feed" is built**; only Windows
  logon events from domain controllers are missing.
* **Groups are flat and not synced.** `Group` has a claim value and
  roles, no parent. Membership is what the model says (`User.Groups`,
  `WGPeer.Groups`) plus the groups a RADIUS server or the portal's
  directory reported for that session. Nothing reads a directory's
  groups on a schedule, so there is no "last sync" to show yet.

## 2. Every place identity is used today

| Where | Use |
| --- | --- |
| `fwrender.access()` | Access policies → forward rules from peers' tunnel addresses, per tunnel device; users, groups (user's and peer's), everyone. |
| `internal/pam` (access manager) | `access_grant` objects for approved requests; torn down by deleting them; conntrack flows killed. |
| `lanid` + `engine/lanid.go` | The map; `runtimeElements` fills identity aliases and the portals' signed-in sets; HA exchange. |
| `fwrender.dynamic` | `identity` aliases stay run-time sets. |
| `policylookup` | An identity alias answers "depends on who is signed in" (the dynamic alias case); no query by user. |
| `internal/identity`, `localauth`, `oidcauth`, `samlauth`, `dirauth`, `pamauth` | Console and portal sign-in; groups from claims or LDAP at sign-in. |
| `web/snapshot.go`, `app.js` | `identities` in the live snapshot; the Devices page lists them. |
| Logs, sessions, traffic, top talkers, Diagnose, anomaly inspector | Addresses only. |

## 3. Consumers of a rule's source

The same as prompt 10's audit §3 (`fwrender`, policy lookup, zone
matrix, Diagnose, change impact, firewall log, load-balancer hints, TUI,
CLI, rules.js, wizards, policy sets). Identities add a third kind of
source next to addresses and locations; every one of them has to learn
it once, in prompt 10's From block.

## 4. Where the drafts and the code differ

| | Draft | Code | Proposal |
| --- | --- | --- | --- |
| D1 | "Remote-access SSO" as an identity source ("3 sessions") | No remote-access sign-in assigns addresses | Not a source; the sources are WireGuard, RADIUS accounting and captive portals; the KPI becomes "From sign-ins" (ADR I1). |
| D2 | "Users and groups from Entra ID · synced 10 min ago", "groups synced 10 min ago" | Nothing syncs groups | Membership shows where it comes from (model, sign-in at time T); a directory group sync is its own ADR (I2). |
| D3 | "Directory sign-in events: not connected yet · Connect" | No Windows event source | As drafted: listed, not connected; the integration is a later ADR (I6). |
| D4 | Activity per user (420 connections to erp-01) | Flows carry addresses | Joined with the binding history at read time (I5). |
| D5 | "Request access" in Check a connection | Access requests exist for access resources | Offered when the destination is an access resource; otherwise "Show the path" only. |
