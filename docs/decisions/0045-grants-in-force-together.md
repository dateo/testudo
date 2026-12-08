---
type: Architecture Decision
title: "ADR: grants in force together; exclusivity as a policy"
description: "A person's grants are all in force at once, each opening its own resource for its own time; exclusivity is opt-in (an access policy can make resources one at a time, and a resource can pause its holder's standing access), and a grant that waits for another starts its clock when it comes into force, with the console saying why it waits and for what."
status: draft
tags: [pam, access, ztna, firewall]
timestamp: "2026-12-08T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-08T00:00:00Z }
---

# ADR: grants in force together; exclusivity as a policy

Status: **accepted 2026-12-08** (issue #144). It supersedes
[ADR 0040](0040-pam-one-resource-at-a-time.md) and decision 4 of
[ADR 0043](0043-access-workflows-and-device-posture.md) (exclusive
resources). The rest of ADR 0043 stands.

## Why

ADR 0040 let a person hold one grant in force at a time: of their grants,
the newest was in force and the others waited. ADR 0043 then made new
resources exclusive by default: a grant to one also cut the person's
standing access. Both were too strict for zero trust. A person who needs a
web server and its database at once had to choose one, and a person with
standing access to one service lost it when they asked for anything else.

It also caused a bug. A grant's end was fixed when it was granted, so a
grant that waited could run out before it ever came into force, while the
app showed a countdown for it.

## Decisions

1. **Grants combine by default.** Every grant opens its own resource for
   its own time, beside the person's other grants and standing access.
   `model.GrantsInForce` returns every grant as in force unless a policy
   says otherwise; the packet filter renders a rule for each.

2. **One at a time is a policy.** The grant step of an access policy may
   name resources under **One at a time with** (`exclusive_with`). The
   policy's own resource and those resources form a set: a person holds at
   most one grant in force of the set. This covers both "one at a time for
   a set of resources" and "while A is in force, not B" (the set A, B).
   It applies to all of the person's grants to those resources, whichever
   policy they came under, break-glass grants too. An empty list (the
   default) combines.

3. **Who holds, who waits.** Grants that have come into force hold first,
   in the order they did; then waiting grants, in the order they were
   made. A grant is in force unless one of the same person in force before
   it is in a set with it. So a later grant waits for the earlier one, and
   never cuts it. The same function (`model.Exclusivity.Hold`) decides for
   the packet filter, the engine, the console and the access manager, so
   every member decides alike.

4. **A waiting grant's clock starts when it comes into force.** A grant
   keeps its length (`duration`) and gets its start (`started`) and end
   (`ends`) only when it comes into force. While it waits, it has no end
   and cannot expire. When the grant in its way ends, the access manager
   starts the waiting one (its time, its brokered session, the access-log
   event `started`) and writes the start and end into the model grant. The
   leader also starts any grant that is in force without an end, for
   example after a policy change. We chose waiting over refusing the
   request: a refusal would make the person ask again at the right moment,
   and a policy change can make two existing grants one at a time anyway,
   so a waiting state exists either way.

5. **Pausing standing access is the resource's.** "While this is in force,
   no standing access" is the resource's **Pauses standing access**
   (`pauses_standing`). It replaces `combinable`. While a person's grant
   in force opens such a resource, their standing access is paused and its
   live connections are cut. Their other grants stay. It stays on the
   resource, not on the policy, because the upgrade has to keep the
   meaning of each existing resource: the schema 8 migration turns every
   resource that was not combinable into one that pauses standing access,
   and every combinable one into one that does not. New resources pause
   nothing.

6. **The console says why a grant waits.** The access manager's
   `Waiting` returns, for each waiting grant, the grant in its way and the
   policy. The app's grant list (`GET /api/v1/me/access/grants`) gives a
   waiting grant `waiting`, `wait_reason`, `waits_for` and
   `waits_for_resource`, and no `starts_at` or `ends_at`, so the app shows
   no countdown. `GET /api/v1/me/status` lists every grant in force
   (`grants_in_force`) and still names the one that ends first as
   `grant_in_force`. The access log records `waiting` and `started`
   instead of `suspended` and `resumed`.

## Consequences

- A person's device may reach several resources at once. If two
  resources must never be reached together, name them in a policy's
  **One at a time with**.
- An upgraded model keeps its meaning for standing access. Grants that
  were waiting under ADR 0040 come into force with the upgrade, unless a
  policy now makes them one at a time.
- The schema moves to 8: an older member cannot read a grant without an
  end.

## Tests

`TestGrantsInForceTogether`, `TestGrantsOneAtATime` and
`TestStandingPausedBy` (model); `TestGrantsOneAtATime`,
`TestPausesStanding` and `TestAccessPoliciesFollowIdentity` (rendering);
`TestGrantsCombine` and `TestOneAtATimeWaits` (access manager);
`TestActiveGrantOneAtATime`, `TestPausedStanding` and `TestStartGrantOp`
(engine); `TestMigratePausesStanding` (migration).
