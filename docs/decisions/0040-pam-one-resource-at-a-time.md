---
type: Architecture Decision
title: "ADR: privileged access, one resource at a time"
description: "Privileged access never combines networks: every resource counts as a network of its own, and of a person's grants only the newest is in force while the others wait, leaving standing access from policies as it is."
status: stable
tags: [pam, access, ztna, firewall]
timestamp: "2026-12-05T23:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T23:00:00Z }
---

# ADR: privileged access, one resource at a time

Status: **superseded 2026-12-08** by
[ADR 0045](0045-grants-in-force-together.md): grants combine, and one at a
time is a policy's choice. Accepted 2026-12-05. It builds on the just-in-time grants of
[privileged access](../user/privileged-access.md) and on
[ADR 0036](0036-access-by-name.md).

## Why

A device that reaches two networks at once can bridge them. An attacker
on that device can then move from one network to the other. Zero trust
asks for a person's privileged reach to stay as narrow as their task, so
privileged access never combines networks.

## Decisions

1. **Every resource is a network of its own.** That covers a network, a
   host, a load balancer's destination, and an SSH, RDP or HTTPS target.
   The rule applies to all resource types, including the brokered ones.
2. **One grant in force per person.** Of a person's grants, the newest
   (made last) is in force. `model.GrantsInForce` decides this from the
   grants' creation in the model, the same way on every member. The
   access manager (`internal/pam`) decides it from the activation time,
   which it keeps strictly increasing per person.
3. **Switch, not refuse.** Turning on a second grant makes the first one
   wait:
   - its rules stop rendering (`internal/fwrender`);
   - its tracked connections are cut on every member (`grantLoop`) and by
     the access manager;
   - its brokered session ends;
   - it opens nothing: no launch link, no SSH certificate, no HTTPS access
     through the proxy, and no follow-lookups pairs.

   When the newer grant ends, the one before it is back in force, with a
   new brokered session, as long as its own time has not run out. The
   access log records `suspended` and `resumed`.
4. **Standing access is not a grant.** A policy without approval or a
   second factor gives standing access. That access stays when a grant
   becomes active.

## Consequences

- A person who needs two resources at once has to ask for a resource
  that covers both, which an administrator then decides on.
- Grants show the state *waiting* in the console.
- `TestOneNetworkAtATime` (access manager), `TestGrantsInForce` (model),
  the grant rendering test, `TestAccessUnder` (proxy) and
  `TestActiveGrantOneAtATime` (lookups) hold the rule.
