---
type: Architecture
title: "Privileged access (PAM)"
description: "Testudo's access layer turns the WireGuard concentrator into a remote privileged access system: a human requests time-boxed access to a named resource, a different human approves it (or a policy auto-approves), the grant is compiled…"
status: stable
tags: [architecture]
timestamp: "2026-11-21T19:07:22Z"
generated: { by: docs-agent/1, at: 2026-11-21T19:07:22Z }
---

# Privileged access (PAM)

Testudo's access layer turns the WireGuard concentrator into a **remote
privileged access** system: a human requests time-boxed access to a named
resource, a different human approves it (or a policy auto-approves), the grant
is compiled into firewall rules for exactly that user's devices (their
WireGuard peers, or their devices in the policy's zones), its traffic is
recorded, and when it ends - by TTL or revocation - the rules go and live
connections are killed. Every step is appended to a hash-chained access log.

```text
request ──► pending ──approve──► active ──ttl / revoke──► expired | revoked
               │                   ▲
               └──deny──► denied   └── break-glass (admin, no policy, ≤ 4 h)
```

| Piece | Where | Role |
| ----- | ----- | ---- |
| catalogue | the model | `access_resource`, `access_policy` and `access_grant` objects, replicated to every member |
| control plane | `internal/pam` | requests, approvals, grant lifecycle, separation of duties |
| enforcement | `internal/fwrender` | an `access_grant` → `forward accept` rules from the user's peers (or their identity set from the policy's zones) to the resource's targets, commented with the grant's id |
| session kill | `netops.ListConntrack` / `FlushConntrack` | connections from the peers to the resource are flushed when the grant ends |
| recording | `capture.TCPDumpManager` | one rolling pcap per grant: `(host <peer> …) and net <resource>` |
| identity | `internal/identity` | users, roles, MFA; a WireGuard peer belongs to the user named on it in the model |
| proof | `access_events` (`internal/storage/pam.go`) | SHA-256 hash chain per member; `VerifyAccessEvents` detects edits and deletions; the view merges all members' logs, names the member of each event and shows every member's chain check; the leader alerts when a chain breaks |

## Objects

**Resource** (`access_resource`, model) - what can be reached: type
(`network`, `ssh`, `rdp`), address or network, protocol and ports, a login
name and a broker reference (Guacamole connection id).

**Policy** (`access_policy`, model) - who may ask: users, groups or every
authenticated user, a resource, the longest grant, whether it needs
approval and a second factor.

**Request** (the replicated store, shared by a cluster's members) - one
request and its whole life: user, resource, policy, state, justification,
ticket, requested/decided/started/ended timestamps, capture id, observed
flows/bytes, break-glass flag. Any member shows, decides and revokes it;
the leader expires it and lets it go 30 days after it ended.

**Grant** (`access_grant`, model) - what an approved request, a policy
without approval or a break-glass becomes: user, resource, end, policy,
justification, approver. While it exists the packet filter of every member
lets the user's devices reach the resource.

## Rules

* A **justification is mandatory**; break-glass needs at least 10 characters.
* **Separation of duties**: operators request, approvers/admins approve - and
  nobody approves their own request.
* **MFA-gated resources** refuse requesters who have not enrolled an
  authenticator.
* A user with **no WireGuard peer** in the model cannot be granted anything
  (`ErrNoPeer`) under a policy used from the VPN only; a peer belongs to the
  user named on it. A policy whose workflow has a **from** step (ADR
  0041, ADR 0043) is used from the devices tied to the user in those zones (their
  identity set) and needs no peer.
* A network resource may have **more targets** (hosts, host groups,
  aliases, networks): one resource, opened together, cut and counted at
  each target (ADR 0041).
* Activation is a model change: if it fails, the request stays pending with
  the error shown.
* **Break-glass** (admin only) bypasses policy and approval, is capped at 4 h,
  and raises a WARN alert.
* Resources with grants cannot be deleted (the model refuses to delete an
  object something refers to).
* **One resource at a time** ([ADR 0040](../decisions/0040-pam-one-resource-at-a-time.md)):
  privileged access never combines networks, and every resource counts as
  a network of its own. Of a person's grants the newest is in force; the
  others **wait**. A grant that waits:
  - renders no rules;
  - loses its tracked connections and its brokered session;
  - gets no launch link, no SSH certificate, no HTTPS access through the
    proxy and no follow-lookups pairs.

  `model.GrantsInForce` decides this from the grants' creation in the
  model, the same way on every member. The manager decides it from
  `starts_at`, which it keeps strictly increasing per person. Standing
  access from a policy without approval or a second factor is not a grant
  and is not affected.

## Lifecycle details

* **Activate**: create the `access_grant` object (forwarded to the cluster's
  leader, with the actor `system`) → every member renders it into its packet
  filter → start the capture → state `active`, `ends_at = now + ttl`.
* **Activate** a second grant of the same person: the earlier ones wait.
  Every member stops rendering their rules and flushes their conntrack
  entries; the manager also ends their brokered sessions and records
  `suspended`.
* **Deactivate** (expire / revoke): delete the grant object → every member's
  ruleset loses its rules, and every member flushes the conntrack entries
  from the peers to the resource → stop the capture → record how many flows
  were killed. If it was the grant in force, the person's newest remaining
  grant is back: its rules render again, a new brokered session is made,
  and the manager records `resumed`.
* The manager ticks every 10 s: expires overdue requests and samples
  conntrack so `observed_flows` / `observed_bytes` show whether the access was
  used. The cluster's leader also removes any grant 30 s past its end, so a
  grant ends even when the member that made it is down.
* After a restart the grants are still in the model and still in the
  ruleset; the ones whose end passed while Testudo was down are removed.

Resources and policies are edited like every other model object (Access in
the Web UI, `/api/v1`). Those of older builds were moved into the model on
the first start.

## Resources by name

A resource can have DNS names ([ADR 0036](../decisions/0036-access-by-name.md)).
With names it is reached by a **virtual address** of its own, taken from
the pools of the access settings (`100.70.0.0/16` and a generated unique
local `/64` by default) and kept for the resource's life:

* the resolver that answers on a WireGuard tunnel answers the names to the
  tunnel's clients (a view of their own) with the virtual address; the
  node and the other networks keep the real answers;
* each policy and grant translates the virtual address to the target for
  the user's peers only; traffic to the pool that nothing translated is
  dropped;
* the target is an address or a host object, whose DNS names the
  translation follows;
* session kill, usage and recording work on the virtual address.

Clients need the pool in their tunnel's routes. A resource without names
is reached at its target address, as before.

An **https** resource is a web application behind the proxy: it names the
proxy services it is offered on (one in the VPN zone, one on the WAN, or
both) and a certificate for its names. Each request is checked against
the person's grants: a visitor logs in on the console once, and gets
through while a grant (or a policy without approval) lets them; the
proxy's access log names the person and the grant of every request. Such
a grant needs no WireGuard peer. The proxy speaks HTTP to the backend, or
HTTPS (`backend_tls`: `verify` against a backend authority and name, or
`skip_verify`).

A resource that **follows lookups** has names but no target: a wildcard
such as `*.svc.corp.example`, or a service behind a CDN. When a person
with access resolves one of its names through the tunnel's resolver, the
answered addresses are opened for that person's peer for the answer's
time to live; when the access ends, those connections are cut. The first
lookup of a resource's name under a grant is written to the access log.

An **ssh** resource can carry its target's public host key. A host CA,
kept apart from the user CA, signs it for the resource's names and
addresses (a year; ask again to renew), and the Access tab shows the
`known_hosts` line that trusts the host CA for them: users connect by
name without a first-use prompt. User certificates carry the resource's
name in the extension `testudo-resource@testudo`.

## HTTP API

| Method | Path | Role |
| ------ | ---- | ---- |
| GET | `/api/pam` | any (overview, events, chain check) |
| POST | `/api/pam/request` | operator+ |
| POST | `/api/pam/approve`, `/api/pam/deny` | approver or admin |
| POST | `/api/pam/revoke` | requester, approver or admin |
| POST | `/api/pam/breakglass` | admin |

Alerts: break-glass, denials and activation failures surface as WARN
anomalies; the ordinary lifecycle as INFO (source `pam`).

## Brokered sessions (no standing credentials)

**Guacamole** (`internal/integrations/guacamole`): with API credentials set in
Settings (`Guacamole API user / password`, an account allowed to manage
connections), an `ssh` or `rdp` grant creates a **per-grant connection**
named `pam-<grant>-<user>`: the parameters of the resource's template
connection (`broker ref`, where an admin stored the target credentials) are
cloned, `recording-path` / `typescript-path` are set so the session is
recorded under the grant id, and a Guacamole user with the same name as the
Testudo user is given READ on it. The Access tab shows **open session**. At
grant end the live session is killed and the connection deleted; the target
credential never left Guacamole. A broker failure is recorded
(`broker_failed`) and does not block the L3 grant.

**SSH CA** (`internal/sshca`): Testudo keeps an Ed25519 user CA (and a
host CA) in the secret store, which the cluster replicates: every member
signs with the same keys (private keys 0600, never exported; made by the
leader, from its keys of before in `<storage>/sshca/` when it has them).
Targets trust it with

```text
TrustedUserCAKeys /etc/ssh/testudo_ca.pub      # the key shown on the Access tab
```

For an active `ssh` grant the requester pastes their own public key (**ssh
cert** on the Access tab, or `POST /api/pam/ssh/cert`) and receives a
certificate valid exactly for the grant window, for the resource's `login`
as principal, usable only from the grant's peer addresses
(`source-address`). Nothing is left to revoke: the certificate expires with
the grant.

## Out of scope (by design)

Password vaulting and rotation, endpoint privilege elevation. See
[GAP-ANALYSIS.md](../references/audits/gap-analysis.md) for what is still open
(export/replay, enrollment links, approvals notifications).
