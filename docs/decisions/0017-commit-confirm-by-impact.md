---
type: Architecture Decision
title: "ADR 0017: Confirmation by what a commit changes"
description: "Every commit applies at once and rolls back unless confirmed within 60 s (confapply.DefaultWindow)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-23T08:29:54Z"
generated: { by: docs-agent/1, at: 2026-11-23T08:29:54Z }
---

# ADR 0017: Confirmation by what a commit changes

Status: accepted (option A), 2026-11-22. Rule 3 of the original brief holds
as written.

## Context

Every commit applies at once and rolls back unless confirmed within 60 s
(`confapply.DefaultWindow`). Rule 3 of the original brief: *every
ruleset change is applied atomically with an automatic rollback unless
confirmed within 60 seconds, and a local break-glass admin always
exists.* Saving a host description therefore starts the same countdown
as changing the default policy, and small edits feel heavy. The round-4
brief asks for a countdown only where a commit can affect connectivity
or management access.

## Options

**A. By rendered output (proposed).** The engine already renders every
stage's artifact for the dry run. A commit whose artifacts are
byte-identical to the running ones, and that touches none of the
*access kinds* (users, groups, roles, API tokens, authentication sources,
cluster, HA, node settings), changes nothing the kernel or a daemon
runs: it is committed and applied with no countdown, and Undo reverts the
record. Every other commit keeps the countdown — including any change to
the nftables ruleset, however small. Rule 3 holds as written.

**B. By management impact (the brief's wording).** As A, and in addition
a ruleset change that cannot touch management access (the input chain's
management openings, interfaces, routes, HA, VPN untouched) applies with
Undo instead of the countdown. Fewer countdowns; relaxes rule 3 for rule
changes judged safe by analysis.

**C. Keep it as it is.**

## Decision

A, together with **drafts**: edits collect in a draft change set and one
commit applies them all, so a batch of edits costs one countdown, not one
per object. B is not taken without an explicit decision, because it
replaces "every ruleset change" by an analysis that can be wrong.

The server decides and says so before the commit: the review shows
"applies directly (nothing running changes)" or "applies with a 60 s
confirmation (changes the firewall ruleset, interfaces)" with the stages
whose artifacts differ.

## Consequences

* Descriptions, tags, unused objects, schedules nobody uses, credentials'
  metadata, dashboards and intelligence sources no rule uses no longer start
  a countdown; anything that reaches the kernel still does.
* Rendering is already done for the dry run; comparing artifacts is a
  hash per stage.
* Break-glass is unchanged.

## As built (2026-11-23)

* `confapply.Engine.Apply` renders every stage for the dry run as before
  and compares each output with what runs. When no stage's output differs
  and no access kind is touched (user, group, role, API token, OIDC,
  SAML, LDAP, RADIUS, TACACS+, site, cluster node, HA pair, node
  settings), the record is committed with no countdown: `Pending.Direct`,
  the answer's header `Testudo-Applied-Directly` instead of
  `Testudo-Pending`, and the console offers Undo (a revert of the record,
  itself a change like any other). Every other change keeps the 60 s
  confirmation; so does every change in a cluster for now.
* `POST /api/v1/plan` answers the impact (`confirm`, the stages whose
  output differs, the access kinds), and the review in the side sheet,
  the change sets' combined diff and the wizards' summary say "Applies
  directly" or "Applies with a 60 s confirmation: it changes …".
* The system's own changes use `ApplyConfirmed` (apply, then confirm
  unless direct).
* A disabled rule renders nothing, so making one applies directly;
  enabling it changes the ruleset and waits.
* Drafts: change sets and "Add to a change set" exist; the header's
  draft counter with Review and Commit is not built yet.
