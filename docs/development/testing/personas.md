---
type: Reference
title: "QA personas"
description: "The people (and machines) QA tests Testudo as: their job, how they reach Testudo, their account fixture, what they must and must not be able to do, and the journeys they own."
status: draft
tags: [development, testing, reference, qa]
timestamp: "2026-12-09T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-09T07:30:00Z }
---

# QA personas

A persona is a fixed test identity: a person with a job, an account
fixture and a set of things they must and must not be able to do. QA
journeys name a persona for every step ("as Olivia, add a port forward;
as Rita, see it but not change it"), so anyone can repeat the step with
the same account and the same data.

Rules:

* Go tests load the personas with `personas.Load(t)` from
  `internal/testutil/personas` (see [The fixture loader](#the-fixture-loader)).
* Every persona has exactly one account fixture (below). Tests and manual
  QA use that account, never an ad-hoc admin.
* Every QA scenario tests both sides: what the persona **can** do and at
  least one thing they **cannot** do.
* Personas are fictional. Names use `example.com`; public addresses come
  from `192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24` and
  `2001:db8::/32`.
* Passwords and TOTP seeds are not in this page. The fixture loader makes
  them and prints them once, like every other secret.

## The fixture world

All personas work for **Example Corp**, which runs Testudo on a
two-member cluster at headquarters and one node at a branch. An MSP looks
after a customer site.

| Site | Kind | Zones |
| --- | --- | --- |
| `berlin-hq` | headquarters, cluster of 2 | `lan`, `servers`, `dmz`, `iot`, `guest`, `vpn`, `mgmt` |
| `hamburg-branch` | branch, 1 node | `lan`, `iot`, `guest` |
| `customer-acme` | MSP customer, 1 node | `lan`, `guest` |

Shared objects: the host `db01.example.com` (resource for privileged
access), the published service `intranet.example.com`, the printer
`printer-2og.example.com`, a captive portal on `guest` with the methods
`vouchers` and `terms`, and an 802.1X policy for `lan` with MAB for `iot`.

## Overview

The roles come from `internal/identity/identity.go` (`BuiltinRoles`). Two
personas use a role of their own; their permissions are listed with them.

| ID | Persona | Job title | Role | Scope | Source | MFA |
| --- | --- | --- | --- | --- | --- | --- |
| P01 | Ada Brandt | Head of IT Infrastructure | `admin` | global | local | yes |
| P02 | Olivia Kaya | Senior Network Engineer (on call) | `operator` | global | oidc | yes |
| P03 | Felix Neumann | Firewall Administrator | `firewall-editor` | global | oidc | yes |
| P04 | Nora Petrov | Network Engineer, WAN and VPN | `network-editor` | global | oidc | yes |
| P05 | Sam Ortiz | Branch IT Technician | own role `operator-hamburg` | `site:hamburg-branch` | local | yes |
| P06 | Marco Silva | MSP Service Engineer | own role `msp-engineer` | `site:customer-acme` | local | yes |
| P07 | Priya Nair | Information Security Officer | `approver` | global | oidc | yes |
| P08 | Jonas Weber | SOC Security Analyst | `security-analyst` | global | oidc | yes |
| P09 | Lena Hoffmann | IT Service Desk Agent | `nac-operator` | global | host (PAM) | no |
| P10 | Rita Lange | NOC Analyst | `read-only` | global | oidc | no |
| P11 | Aaron Klein | External Compliance Auditor | `auditor` | global | local | yes |
| P12 | Hannah Vogel | Receptionist | own role `front-desk` | `site:berlin-hq` | local | no |
| P13 | Emma Schulz | Accountant (office user) | none | - | directory (802.1X) | - |
| P14 | Victor Hahn | Field Sales Manager (remote) | `vpn-user` | - | oidc | yes |
| P15 | Dana Fischer | External Database Contractor | `vpn-user` | - | local | yes |
| P16 | Gina Morales | Visitor | none | - | captive portal | - |
| P17 | Tom Richter | Facility Manager (IoT devices) | none | - | MAB (devices) | - |
| P18 | Kai Brenner | Linux System Administrator | break-glass | host | host `testudo-admin`, root | - |
| P19 | `ci-deploy` | CI pipeline (machine) | API token of P04 | as P04 | token | - |
| P20 | Ben Krüger | Former employee (leaver) | `operator`, disabled | global | oidc | yes |
| P21 | Mallory | Attacker | none | - | none / stolen | - |

Groups: **console users** (P01-P12) sign in to the Web UI, TUI or API;
**network users** (P13-P17) never see the console but feel every change
to it; **edge cases** (P18-P21) test the boundaries.

---

## Console users

### P01 Ada Brandt - Head of IT Infrastructure

Owns the platform: first setup, cluster, users, roles, sign-in settings,
the firewall's default-deny policy. Works from the Web UI on a laptop and
changes little, but each change is large.

* **Account:** `ada`, local, role `admin`, TOTP enrolled.
* **Must be able to:** run the first-setup wizard; create users and roles;
  set default-deny and confirm it within 60 s; let a change roll back by
  not confirming it; join a second member to the cluster; set the Sentry
  DSN and other settings; break-glass access (≤ 4 h, raises a WARN).
* **Must not:** approve her own access request; see a private key, a
  preshared key, a password hash or a TOTP seed anywhere after it was
  shown once.
* **Typical journeys:** first setup, users and authentication, cluster and
  HA, firewall policy, settings.

### P02 Olivia Kaya - Senior Network Engineer (on call)

Does most day-to-day changes: firewall rules, NAT, routes, interfaces,
WireGuard peers, load balancing, hosts and services. In the on-call week
she answers alerts at night from her phone.

* **Account:** `olivia`, OIDC, role `operator`, MFA through the IdP.
* **Must be able to:** J1-J11 (hosts, DHCP, scans, port forwards); create
  and confirm rule changes; add a WireGuard peer for a user; request
  access to `db01`; read and acknowledge alerts on the phone; start a
  diagnostic flow (ICMP, TCP, DNS).
* **Must not:** change users, roles or settings
  (`system:write`); approve any access request (including her own);
  confirm someone else's pending change.
* **Typical journeys:** J1-J11, port-forward wizard, alerts on mobile,
  replay of an incident.

### P03 Felix Neumann - Firewall Administrator

Specialist for the packet filter: rules, zones, aliases, GeoIP, URL tables,
NAT. Reads hit counters to clean up rules.

* **Account:** `felix`, OIDC, role `firewall-editor` (`firewall:write`, hosts,
  host groups, services and service groups, `*:read`).
* **Must be able to:** add, order, disable and delete rules and aliases;
  create, change and delete hosts (J1-J3, J6);
  read per-rule hit counters; decode a foreign nftables ruleset ("what's
  blocking me"); see drift reported and reloaded.
* **Must not:** change interfaces, routes or VPN; approve access.

### P04 Nora Petrov - Network Engineer, WAN and VPN

Owns uplinks, routing (static, BGP, OSPF), site-to-site VPN, WireGuard
tunnels and load balancing. Owns the CI pipeline `ci-deploy` (P19).

* **Account:** `nora`, OIDC, role `network-editor`.
* **Must be able to:** set interfaces to DHCP or static; add routes; build
  a site-to-site VPN between `berlin-hq` and `hamburg-branch`; create an
  API token for `ci-deploy`.
* **Must not:** change firewall rules; a token she creates never carries
  more than her own role.

### P05 Sam Ortiz - Branch IT Technician

The only IT person in Hamburg. Does everything there and nothing anywhere
else.

* **Account:** `sam`, local, role `operator@site:<hamburg-branch>`.
* **Account:** the fixture's role `operator-hamburg` is the built-in
  operator's permissions, each limited to `@site:<hamburg-branch>`.
* **Must be able to:** everything P02 can, for objects of `hamburg-branch`
  and its node; read global objects (aliases, services).
* **Must not:** see or change objects of `berlin-hq` or `customer-acme`;
  create a global object; confirm someone else's change; read the change
  history. This persona finds most scoping bugs: test every list, search,
  overview tile and export as Sam.

### P06 Marco Silva - MSP Service Engineer

Works for an outside service provider that runs the network of the
customer site `customer-acme`.

* **Account:** `marco`, local, own role `msp-engineer`:
  `*:read@site:<customer-acme>`, `firewall:write@site:<customer-acme>`,
  `vpn:write@site:<customer-acme>`, `access.voucher_batch:create@site:<customer-acme>`.
* **Must be able to:** compare sites and work on `customer-acme` only.
* **Must not:** see that `berlin-hq` exists beyond what global objects
  show; see personal data of Example Corp's users.

### P07 Priya Nair - Information Security Officer

Decides who gets privileged access and for how long. Reads the
access-event log.

* **Account:** `priya`, OIDC, role `approver`.
* **Must be able to:** see pending requests with justification and ticket;
  approve or deny; revoke an active grant and see its live flows killed;
  read the hash-chained access-event log.
* **Must not:** change firewall, routing or anything outside `access`;
  approve her own request.
* **Typical journeys:** access request round trip (with P15), break-glass
  review (with P01).

### P08 Jonas Weber - SOC Security Analyst

Investigates alerts and incidents: anomalies, threat-list hits, IDS/IPS
events, captures. Changes nothing.

* **Account:** `jonas`, OIDC, role `security-analyst`.
* **Must be able to:** start captures and tcpdump, run diagnostics and
  nmap scans (J5); replay an incident; follow a threat-list hit to the
  host (J9); export external data.
* **Must not:** change a rule to stop the attack; he hands that to P03.

### P09 Lena Hoffmann - IT Service Desk Agent

Answers "my laptop has no network". Runs network access control.

* **Account:** `lena`, host account through PAM, role `nac-operator`.
* **Must be able to:** find Emma's (P13) laptop by user or MAC; see why it
  was rejected; re-authenticate or quarantine an endpoint; change NAC
  policies.
* **Must not:** change the firewall or VPN.

### P10 Rita Lange - NOC Analyst

Watches dashboards on a wall screen and the Web UI. Escalates to P02.

* **Account:** `rita`, OIDC, role `read-only`.
* **Must be able to:** read every page, alerts, flows, health, replay.
* **Must not:** see a write control that works (hidden or refused with a
  reason); read the audit and identity logs (who signed in, who changed
  what). A plain `*:read` does show personal fields of the objects it
  reads.

### P11 Aaron Klein - External Compliance Auditor

Checks ISO 27001 controls once a year for two weeks: who has access, who
approved it, whether the logs are intact.

* **Account:** `aaron`, local, role `auditor` (`*:read`,
  `*:view.personal`); disabled after the two weeks (a user has no expiry
  date in the model).
* **Must be able to:** read users, roles, grants, the access-event log and
  verify its hash chain; read the audit and identity logs; export.
* **Must not:** change anything; sign in after the account was disabled.

### P12 Hannah Vogel - Receptionist

Welcomes visitors and hands them Wi-Fi vouchers. Not technical.

* **Account:** `hannah`, local, own role `front-desk`:
  `access.captive_portal:view@site:<berlin-hq>` (to pick the portal),
  `access.voucher_batch:view@site:<berlin-hq>`,
  `access.voucher_batch:create@site:<berlin-hq>`,
  `access.voucher_batch:export@site:<berlin-hq>`.
* **Must be able to:** make a voucher batch and print it, in one or two
  clicks from where she lands after sign-in.
* **Must not:** see anything else of the console; the landing page must not
  be an empty or broken overview.

---

## Network users

These personas have no console account. QA checks what they experience
on the network after a console user changed something.

### P13 Emma Schulz - Accountant (plain office user)

Sits at a desk at `berlin-hq`, laptop on wired 802.1X and enterprise
Wi-Fi, prints to `printer-2og`, uses `intranet.example.com` and the
internet.

* **Identity:** directory user `emma`, laptop `ws-emma-01`, no Testudo
  role.
* **Must:** get a `lan` address by DHCP and the right DNS answers; reach
  the intranet, the printer and the internet; be blocked from `servers`
  and `mgmt`; keep working when one cluster member fails.
* **QA asks after every change:** does Emma still work? (default-deny,
  zone rename J10, DHCP and DNS changes, a NAC policy change by P09.)

### P14 Victor Hahn - Field Sales Manager (remote worker)

Travels, works from hotels and home over WireGuard on laptop and phone.

* **Account:** `victor`, OIDC, role `vpn-user`; two WireGuard peers.
* **Must be able to:** get a peer config and QR code shown once in the
  browser; reach `intranet.example.com` and nothing else inside; request
  access to a resource through the self-service page or the mobile API.
* **Must not:** sign in to the console pages; see another user's peers.
* **Health signal:** a peer without handshake for 180 s / 300 s / never
  raises WARN / ERROR / CRITICAL.

### P15 Dana Fischer - External Database Contractor

Vendor engineer who patches `db01` a few times a year.

* **Account:** `dana`, local, role `vpn-user`, one WireGuard peer whose
  `expires_at` is the contract's end.
* **Must be able to:** request access to `db01` for 2 h with a
  justification and ticket; after P07 approves, reach `db01` on SSH
  (direct or brokered through Guacamole); lose the connection at once when
  the grant expires or is revoked.
* **Must not:** reach `db01` before approval or after expiry; reach any
  other host.

### P16 Gina Morales - Visitor

Comes for a meeting, joins the guest Wi-Fi with the voucher Hannah (P12)
printed.

* **Identity:** none; a phone on `guest`.
* **Must:** reach only DHCP, DNS, the portal and the walled garden before
  sign-in; reach the internet and nothing inside after it; lose access when
  the voucher runs out; be refused on a device past the voucher's limit.

### P17 Tom Richter - Facility Manager (IoT devices)

Owns the devices nobody logs in to: cameras, door controllers, HVAC,
printers. Tom himself has no console account; his devices are the test
subjects.

* **Identity:** devices with MAC only, MAB on `iot`.
* **Must:** be placed in `iot` by MAB; be found by discovery (J4-J8) with
  vendor and services; be quarantined when a threat list hits them (J9);
  never reach `lan`.

---

## Edge cases

### P18 Kai Brenner - Linux System Administrator (break-glass)

Owns the hosts Testudo runs on. Uses the TUI and the CLI over SSH.

* **Account:** host account in `testudo-admin` (host PAM), and root on the
  host.
* **Must be able to:** sign in to the console as an administrator when the
  model locks everyone out; use `testudo user list|add|del|role|passwd|totp`
  over `<storage>/control.sock` as root; use the TUI read-only views.
* **Audit:** every action shows the human (`actor`) and the process
  (`peer_uid`).

### P19 `ci-deploy` - CI pipeline

A pipeline that publishes a new service and its port forward on every
release.

* **Account:** API token created by P04, so `network-editor` at most.
* **Must be able to:** create and confirm its own changes headless.
* **Must not:** change the firewall (Nora cannot); keep working after the
  token is revoked or Nora's role is reduced.

### P20 Ben Krüger - Former employee (leaver)

Was an operator, left the company today. HR disabled him in the IdP and
P01 disabled him in Testudo.

* **Account:** `ben`, OIDC, role `operator`, disabled; one WireGuard peer;
  an open Web UI session and an API token from before.
* **Must:** lose the session on every cluster member, the token and the
  peer's access at once; his old changes stay attributed to him.

### P21 Mallory - Attacker

Outside or on the guest network, sometimes with a stolen session cookie
or an expired grant.

* **Must not get anything with:** no session; an expired or revoked
  session; a cross-origin state-changing request (CSRF); a forged
  `Origin`; a replayed TOTP code; a revoked access grant; guessed voucher
  codes; direct access to `mgmt` from `guest`. No secret ever appears in
  logs, snapshots, SQLite or an error message she can trigger.

---

## Scenarios across personas

Each scenario is a QA workflow that hands off between personas. Write a
journey for it in [journeys.md](journeys.md) and name the persona per
step.

| Scenario | Steps |
| --- | --- |
| Access request round trip | P15 requests `db01` → P07 approves → P15 connects → grant expires → P15 is cut off → P11 finds it in the log |
| Visitor onboarding | P12 makes vouchers → P16 signs in → P21 guesses codes and fails |
| Branch change | P05 adds a rule in Hamburg → P02 sees it, P10 sees it read-only → P05 cannot see Berlin |
| Lockout and recovery | P01 sets default-deny wrongly and does not confirm → rollback after 60 s; P01 confirms a bad one → P18 recovers through break-glass |
| Office user broken | P13 has no network → P09 finds the rejected 802.1X request → fixes the policy → P13 works |
| Incident | alert fires → P10 escalates → P08 replays and captures → P03 blocks → P13 still works |
| Leaver | P01 disables P20 → session, token and VPN stop on both members |
| Release | P19 publishes a service → P13 reaches it → P04 revokes the token → P19 fails |
| Audit | P11 checks who had access in the last quarter and verifies the log chain |

## Role coverage

Every built-in role has at least one persona:

| Role | Personas |
| --- | --- |
| `admin` | P01 |
| `operator` | P02, P20 (disabled); P05 as `operator-hamburg` |
| `firewall-editor` | P03 |
| `network-editor` | P04, P19 (token) |
| `approver` | P07 |
| `security-analyst` | P08 |
| `nac-operator` | P09 |
| `read-only` | P10 |
| `auditor` | P11 |
| `vpn-user` | P14, P15 |
| own roles | P05 `operator-hamburg`, P06 `msp-engineer`, P12 `front-desk` |
| break-glass | P18 |

When a built-in role is added to `BuiltinRoles`, add a persona for it
here; `TestEveryBuiltinRoleHasAPersona` fails until then.

## The fixture loader

`internal/testutil/personas` holds the personas as Go values (`All`) and
loads them into a fresh model store:

```go
w := personas.Load(t)          // sites, built-in and own roles, one user per persona
p, err := w.SignIn(t, "P05")   // identity.Resolve, as the server does at sign-in
id := w.Users["P05"]           // the user object's ID
site := w.Sites[personas.SiteHamburg]
```

Personas without a console account (P13, P16, P17, P19) get no user
object; P13, P18 and P21 still have a `Login` to prove what a sign-in
gets them. Kai (P18) comes in through the host group `testudo-admin`,
Ben (P20) is a disabled user.

What the loader does not make yet: zones, `db01`, the captive portal, the
802.1X policy and WireGuard peers. Tests that need them add them to the
world's store.

The package's own tests hold this page to the code:

* `TestPersonasHaveWhatTheDocSays` signs in as each persona and asks the
  permission model (`authz.Decide`) the "must" and "must not" of this page;
* `TestAuditLogReaders`: who reads the audit and identity logs;
* `TestCIDeployTokenIsNoWiderThanNora`: P19's token is capped by P04;
* `TestEveryBuiltinRoleHasAPersona`;
* `TestDocMatchesFixture`: the overview table and `All` name the same
  personas with the same job titles.
