---
type: Architecture Decision
title: "ADR: A sign-in counts on every member only when the leader proved it"
description: "The leader checks the proof of a sign-in itself and records the session; a sign-in only a member could check is good on that member alone; session entries are named by a hash of the token; forwarded requests name their session, not their user."
status: stable
tags: [cluster, identity, security]
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# ADR: A sign-in counts on every member only when the leader proved it

Status: **accepted 2026-12-19**, for GHSA-fg3q-fv4j-xwrg
([ADR 0049](0049-spiffe-spire-ztna-analysis.md), [ADR 0050](0050-cluster-authorities.md)).

## Why

A cluster replicates console sessions, so a login on one member is good
on all of them, and members forward writes to the leader on behalf of
the person signed in. This ADR is the fix for GHSA-fg3q-fv4j-xwrg. Its
goals:

- a member that is taken over stays that member's problem: it cannot
  act as a user, or change a user's credentials, anywhere else;
- a person who signs in once is still signed in on every member;
- a member cut off from the leader still lets people sign in on it.

## Decisions

### 1. Two kinds of session: proven by the leader, or local to a member

A **cluster session** is one the leader recorded after it checked the
proof of the sign-in itself. It is good on every member, with the rights
the model gives the user.

A **member session** is one a member recorded after a check only it
could make. It is good on that member only, and its rights are scoped to
that member (`<area>:<action>@node:<id>`, as a forwarded break-glass
principal already is).

| Sign-in | Proof the leader checks | Kind |
| --- | --- | --- |
| local password, TOTP | the password and code, checked on the leader | cluster |
| directory (LDAP, RADIUS, TACACS+) | the leader binds or asks the directory | cluster |
| OIDC | the leader redeems the code with the PKCE verifier and checks the token and nonce | cluster |
| SAML | the leader checks the signed response; a response ID counts once | cluster |
| phone (device token) | the device's signature, against the device object | cluster |
| host account (PAM), break-glass | none: the host is the member's | member |
| any of the above while the leader cannot be reached | none | member |

The member collects the proof as today and hands it to the leader over
the member API (`/cluster/v1/sign-in`); the leader answers with the
session or a refusal. A password passes through the member it is typed
on, as it does today.

### 2. Session entries are named by a hash of the token

The token in the cookie (or the phone's bearer token) is never stored.
A cluster session is `session-<key>`, the key being the first 128 bits
of the token's SHA-256; a member session is `session-n<tag>-<key>`, the
tag being the first 64 bits of the SHA-256 of the member's name (the
secret store takes names of 63 characters). A member looks a request up
under these two names only, its own tag in the second, so a member never
reads another member's sessions. Access tickets and grants of published
services follow the same rule (`access-t-`, `access-g-`) and refer to
their session by its key.

### 3. The leader holds the names

The leader accepts from a member that does not lead:

- entries in that member's own namespace (`session-n<id>-`,
  `access-t-n<id>-`, `access-g-n<id>-`), the member's ID taken from its
  verified certificate;
- the entries that decide nothing about who is signed in (preferences,
  phone push tokens) under the prefixes the engine names;
- the deletion of a cluster session, ticket or grant (a logout, access
  withdrawn);
- nothing that decides who someone is or how they sign in, new or not:
  passwords, second factors, cluster sessions, and phone pairings and
  logins are written by the leader only.

### 4. Forwarded requests name their session

A member forwards the hash of the request's session (or the API
token's ID), not the user and groups. The leader looks the session up:
a cluster session gives the user's rights from the leader's model; a
member session of the forwarding member gives rights scoped to it; any
other gives nothing. System and break-glass stay as GHSA-cmf6-w93v-4r68
left them.

### 5. Changing credentials goes to the leader

Changing one's own password or second factor, and confirming a required
second factor, are forwarded to the leader. They need a cluster session,
and a password change also the current password; a member session may
only set up a second factor the account has none of yet. Pairing a
phone needs a cluster session; the phone's pairing, its sign-in and
unpairing it go to the leader. The setup claim is a sign-in.

### 6. Moving over

Sessions under the old names are dropped when every member runs the
fixed build: people sign in again once. Nothing else moves.

## As built

- A member passes a sign-in on as the request it is, with its cookies
  (`cluster.Manager.ForwardWith`); the leader answers it with its own
  handlers, so the sign-in's steps (the code step, the identity
  provider's state, the SAML request ID, which counts once) live on the
  leader. The leader passes a host account's sign-in back to the member,
  and a member keeps a step it began itself.
- A member asks the leader for the ticket of a cluster session, and to
  renew a cluster session at the identity provider
  (`cluster.Manager.AskLeader`).
- Access requests (`access-r-`) and their decisions stay where they are
  made, as do the other entries members keep for their own work: they
  move with the entries under "Out of scope".
- A member may still create other secrets the cluster does not have yet;
  that too moves with "Out of scope".

## Consequences

- A member that is taken over can act as whoever signs in on it, and
  sees their passwords as they type them. It cannot reach users who sign
  in elsewhere.
- While the leader cannot be reached, a sign-in gives rights on that
  member only. Writes needed the leader before as well.
- A host account's sign-in no longer reaches other members. Break-glass
  was already scoped this way.
- Every sign-in is one more round trip to the leader.

## Out of scope

- The other entries members keep for their own work (`access-r-`,
  `nac-enrol-`, `ssh-hc-`, `portal-voucher-used-`, `lookups-`), and the
  secrets a member creates, decide nothing about who is signed in. They
  move under the namespace rule in a later change.
- Sealing the secret store at rest (ADR 0049, H12).

## Docs

- `docs/architecture/cluster-and-ha.md`: the trust between members
  section gains the two kinds of session.
- `docs/architecture/identity-and-permissions.md`: which sign-ins are
  good on every member.
