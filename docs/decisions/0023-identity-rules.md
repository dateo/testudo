---
type: Architecture Decision
title: "ADR: firewall rules for users and groups (prompt 11, step 2)"
description: "Firewall rules for users and groups: internal/lanid as the one identity map, whose bindings of address to user, groups and device carry a source and a confidence."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-24T15:43:42Z"
generated: { by: docs-agent/1, at: 2026-11-24T15:43:42Z }
---

# ADR: firewall rules for users and groups (prompt 11, step 2)

Status: **approved 2026-11-24** with changes to I1 and I2 (see "Answers
at approval" at the end). Context: the audit
[../identity-rules.md](../development/design-system/identity-rules.md) and the drafts beside this
file. Builds on prompt 10 ([../policy/adr-policy.md](0024-policy.md)):
`from_identities` is part of its From block.

## I1. One identity map, with confidence

**Decision.** `internal/lanid` becomes the one identity map; nothing new
is started beside it. A binding is `address → user, groups, device,
source, confidence, since, until`:

| Source | Confidence | Lifetime |
| --- | --- | --- |
| WireGuard peer bound to a user (model) | exact | while the peer is configured and enabled |
| Captive portal sign-in | session | until the voucher or session ends |
| RADIUS accounting (802.1X, VPN concentrators) | session | until stop or the interim timeout |
| Directory sign-in events (I6, later) | hint | until the next event or a timeout |

The higher confidence wins an address; two claims of the same
confidence by different users keep the newer one (an address handed on
by DHCP is the common case) and raise a finding "Two users claim
10.0.0.40". A peer address that another source claims for someone else
is a finding too, and the peer keeps it.

Peers without a user are findings ("Bind to a user") and never match a
user rule. Every bind and unbind is written to a new log category
`identity` (address, user, source, reporter, start or end; 90 days);
that history also answers "who was at this address then" for old logs.
The access-event log stays for access decisions.

API: `GET /api/v1/identity-bindings` (filter by `address`, `user`,
`group`, `source`), live updates in the existing snapshot's
`identities`, which gains the new fields.

**SSO users are remote users.** A single sign-on (OIDC or SAML) that
the provider proves registers the person: the first time, a `user`
object is written (source `oidc` or `saml`, the subject pinned, no
roles), shown as a **Remote user**; every later sign-in updates its
mapped groups (I2) and its last sign-in. This happens whether or not the
person has a console role; without one they are not given a console
session ("You are registered as a remote user"). The user object is
written by the cluster's leader as the actor `system`, audited, and can
be disabled or deleted like any user (a deleted remote user is written
again at the next sign-in unless disabled). Rules, access policies and
WireGuard peers can then name remote users and their groups before they
are online.

SSO itself does not bind an address: a remote user's addresses come
from their WireGuard peers (exact) and portal or RADIUS sessions. The
draft's KPI "From SSO sessions" becomes "Remote users" (registered
through SSO, and how many of them are online through a device).

## I2. Groups: nesting, flattening, freshness

**Decision.** Groups are never synced from a directory; they come from
a **mapping**. `Group.claim` (one value) becomes `mappings`: a list of
{identity provider, claim value, label}, so a group says exactly which
provider's group it is ("Entra ID: Finance, 3f2a…"); the single claim
value migrates into a mapping for every provider. At each sign-in the
reported claim values are mapped and stored on the user as
`mapped_groups` with the time (`mapped_at`), replacing the previous
ones, so a person removed from a provider group loses it at their next
sign-in. A user's groups are the union of `User.Groups` (set in the
model), `mapped_groups`, the groups reported with a binding (RADIUS,
the portal's directory sign-in) and, for a device, the peer's own
`Groups`. `Group` gains `member_of`
(groups of the model it belongs to); membership is flattened through
it with loop protection: a loop is refused when the group is saved,
and the flattening stops at a visited group whatever the data says.

Every membership shows where it came from: "in the model" (with the
change that set it) or "mapped at sign-in, 07:52". The drafts' "synced
10 min ago" becomes "mapped at the last sign-in".

**Costs / rules out.** No scheduled group sync: a person removed from a
provider group keeps the mapped group until they sign in again (or an
administrator disables them).

## I3. What `from_identities` means

**Decision.** `from_identities` lists users, groups, devices (WireGuard
peers) and the built-in "Any signed-in user". The rule matches traffic
whose source address is bound to one of them now (OR within the list),
and everything else in the rule must match too (AND with zones,
interfaces, addresses and locations). Traffic from an address without a
binding never matches; the editor says so under the picker. Include
only: "everyone except Finance" is not offered in the first version,
because an address without a binding would match it, which is the
opposite of what such a rule is meant to say. A user who is disabled
matches nothing.

## I4. Sets, refresh, temporary access, the old mechanisms

**Decision.** Each distinct selection renders as one named set per
family (`id4_<hash>`, `id6_<hash>`), shared by the rules with the same
selection, filled through the run-time path (`fwrender.Elements`: flush
and add in one transaction) whenever the map or the model changes,
debounced to one second, without loading the rules. A rule's `ends_at`
(ADR O7) ends its match as today; an access grant's end tears down its
own rules as today.

`identity` aliases keep working and are filled from the same map; a
rule using one shows "Convert to users and groups". Access policies keep
their rendering (peers only, exact) and share the map, the picker and
the user and group pages; an access policy links to the rules that name
the same users, and the other way round.

## I5. Screens and views

**Decision.**

* **Rule editor** (draft `Rule-Users`): Users and groups in the From
  block with the ObjectPicker (All, Groups, Users, Devices; online
  counts; where each comes from); the panel "How Testudo knows the
  user" with each source's state; the sentence naming them; the live
  line "Right now this matches 6 users on 8 devices; a.weber (Finance)
  has no device bound and cannot match".
* **Rule table**: identities as pills in From; the filter chip
  "User: …" shows every rule a user falls under, directly, through a
  group, through a device or through Any signed-in user, each marked.
* **User page, Access tab** (draft `User-Access`): what they can reach
  (rules that name them, their groups or their devices, with the
  destination, service, rule and the group or device that grants it);
  Check a connection (the policy lookup as this user from one of their
  devices); devices with state and Revoke; activity and blocked
  attempts from the flows and the firewall log joined with the binding
  history.
* **Group page**: members, online members, rules using the group,
  members who cannot match.
* **Signed-in addresses** (draft `Identity-Map`) under Users &
  authentication: bindings with source, confidence and lifetime; the
  sources with their state; rules that use identities with "matching
  now" and "not matchable".
* **User names next to addresses** in logs, sessions, traffic, top
  talkers, Diagnose and the anomaly inspector: an ObjectPill when a
  binding exists (now, or at the time of a log line); filters by user
  and group.
* **Hits per user**: the kernel counts per rule, not per user; the
  rule's Activity tab shows top users from the flows the rule allowed
  (conntrack) and the log lines of logged rules, joined with the
  bindings, and says it is derived.

## I6. Directory sign-in events (later)

**Decision.** Windows logon events from domain controllers (through
Windows Event Forwarding or a small agent) are a later integration with
its own ADR, at confidence "hint". The Signed-in addresses page lists
the source as not connected until then.

## Order of work (after approval, after prompt 10's model)

1. Remote users from SSO sign-ins, group mappings and `mapped_groups`.
2. Bindings with confidence, history in the `identity` log category,
   API, findings; `member_of` and flattening.
3. `from_identities` in the From block; identity sets and refresh;
   "Convert to users and groups".
4. Rule editor and rule table.
5. User Access tab, group page, Signed-in addresses.
6. User names in logs, sessions, traffic, Diagnose, the anomaly
   inspector.
7. Policy lookup, zone matrix, Diagnose and "Where is it plugged in?"
   with a user or device as the source.
8. Tests as the brief lists them; screenshots next to each draft, light
   and dark.

## Answers at approval (2026-11-24)

1. I3–I6 approved as written.
2. I1, SSO: "the user that has registered once must be listed as a
   remote user, and the groups come via group mapping, so they can also
   use the policies". Written into I1 (remote users) and I2 (mappings).
3. I2: no group sync, only a clean mapping.

## As built (2026-11-24)

I1 to I5 are built (I6 stays a later integration). Where the build
differs from the text, or stops short of it:

**I1.** `lanid.Build` makes the one view: WireGuard peers bound to a user
(exact), RADIUS and portal sessions (session), directory sign-ins (hint,
no source yet). The higher confidence wins an address, the newer claim of
equal confidence wins; a losing claim of another user is a conflict, and
both conflicts and peers bound to nobody are listed on Signed-in
addresses (they are not raised as alerts). Every bind and unbind goes to
the log category `identity` (90 days, 128 MB);
`GET /api/v1/identity-bindings` answers the view, and the live
snapshot's `identities` are now these bindings. A single sign-on (OIDC,
SAML) registers the person at the first sign-in (`RegisterSignIn`): a
user without roles, `remote`, the provider's subject pinned, the name
made safe for an object name (the source is added when it is taken),
written as the system through the leader with write permission for
exactly what it writes; later sign-ins write again only when the mapped
groups change or a day has passed. Without a console role the person is
told they are registered as a remote user.

**I2.** As written: `mappings` {source, value, label} replace `claim`
(schema 5; an old claim becomes a mapping from any provider), groups nest
through `member_of` with a loop refused when saved, `mapped_groups`,
`mapped_at` and `last_sign_in` on the user. Groups a RADIUS session or
the portal reports map through mappings of any source.

**I3.** As written, with "Any signed-in user" the reserved ID
`any-signed-in`. A RADIUS user the model has no object for is signed in
(Any signed-in user, groups by mapping); a disabled user matches nothing.
A rule whose From is only This firewall takes no identities.

**I4.** Sets `id4_`/`id6_` and 12 hex digits of the selection's sorted
IDs, filled from the view by the engine; a change of bindings refreshes
their content after 2 seconds (not 1) without loading the rules; a
change of users, groups or peers in the model loads the ruleset as any
model change does. The SYN proxy refuses users and groups. Identity
aliases work as before; the rule editor offers "Convert to users and
groups" for a rule that uses one. **Not built:** the links between an
access policy and the rules for the same users.

**I5.** The rule editor (Users and groups with Any signed-in user, how
Testudo knows the user, the sentence "traffic of …", the live line on
who matches now and who cannot), the rule table (identity pills, the
`user:` filter through groups, devices and Any signed-in user), the
user's Access tab (what they can reach and through what, Check a
connection as the user or one of their devices from its tunnel's zone,
devices with Revoke, which disables the peer, sign-ins and logs), the
group's Members tab, and Signed-in addresses are built. User names show
next to addresses in flows, sessions and the firewall log (live). The
policy lookup decides identities (`Identify`, `As`) and says why;
Diagnose uses the bindings; "Where is it plugged in?" takes a user or a
device; the lookup and the impact lines take this node's site and node
when none is given. **Not built:** hits per user (top users of a rule),
user names in the log store's history, top talkers and the anomaly
inspector, filters by group in the traffic views, Diagnose and the zone
matrix "as a user" (the matrix keeps identities as conditions), blocked
attempts per user (the Access tab links to the logs).

Tests: `TestSignInRegistersRemoteUsers`, `TestNestedGroups`,
`TestBindings`, `TestIdentityRuleFollowsBindings`, `TestIdentitySets`,
`TestLookupIdentities`, the identity rule in `TestFromToLoadsIntoAKernel`;
`scripts/ui-identity.mjs` (10 checks: Signed-in addresses, the Access
tab and Check a connection, the group, the editor's live line);
screenshots `screenshots/built-*.png` next to the drafts, light and dark.
