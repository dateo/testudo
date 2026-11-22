# ADR 0017: Confirmation by what a commit changes

Status: proposed, 2026-11-22. Touches rule 3 of the original brief; needs
explicit approval.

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

## Decision (proposed)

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
