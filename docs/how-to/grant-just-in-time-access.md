---
type: How-to
title: "Grant just-in-time access"
description: "An operator requests access to a resource, an approver approves it, the grant opens firewall rules for the requester's devices and closes on expiry."
status: draft
tags: [pam, zero-trust, access-grant]
sources:
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Grant just-in-time access

Privileged access on top of WireGuard: resources and policies are model
objects, and a grant opens firewall rules for the requester's devices on
every member until it expires or is revoked: their WireGuard peers, or,
for a policy used from zones, their devices Testudo ties to them in those
zones.[^pam] Where: Policy ›
[Zero-trust access](../features/policy/zero-trust-access.md). Background:
[privileged access](../architecture/privileged-access.md).

## Before

- The person has a [WireGuard peer](../model/wg_peer.md) that names them as its user
  ([Set up a remote access VPN](remote-access-vpn.md)), or the policy is
  **used from zones** and their device there is tied to them (802.1X,
  RADIUS accounting or the captive portal).
- An [access resource](../model/access_resource.md) describes the target, or several
  (**More targets**: hosts, host groups, aliases, networks), and an
  [access policy](../model/access_policy.md) says who may request it (users, groups or
  everyone), for how long at most (`max_duration`, for example `4h`), and
  whether a request needs an approver and a second factor.

## Steps

1. The **operator** requests access to the resource, with a reason and a
   duration.
2. An **approver** or administrator approves it; nobody approves their
   own request. A policy whose workflow has no approval step on the requester's path grants at once.
3. The grant becomes an [access grant](../model/access_grant.md) object and renders into
   filter rules for the requester's devices, on every member. Its rules show
   the grant as their owner.
4. On expiry or revocation the grant object is deleted, its rules go, and
   the live connections it allowed are killed.

A person has **one grant in force at a time**: every resource counts as
a network of its own, and privileged access never combines networks.
When a second grant becomes active, the first one waits (its rules stop,
its connections and brokered session end) until the second one ends.
Then the first one is back, if its own time has not run out. See
[One resource at a time](../user/privileged-access.md#one-resource-at-a-time).

## Break-glass

An administrator can grant themselves access without approval for at most
four hours; it raises a WARN.

Every step is in the hash-chained access-event log, with the person
(`actor`) next to the process.

# Citations

- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)

[^pam]: Privileged access
