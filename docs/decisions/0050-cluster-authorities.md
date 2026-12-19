---
type: Architecture Decision
title: "ADR: Member keys in the replicated state, and one signing authority per voter"
description: "A member's certificate is accepted only for a current member and only with the key the replicated state records for it; each voter has its own signing authority, the trust bundle is the voters' authorities, replicated by Raft, and the shared cluster authority key leaves every member."
status: stable
tags: [cluster, pki, security]
timestamp: "2026-12-18T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-18T00:00:00Z }
---

# ADR: Member keys in the replicated state, and one signing authority per voter

Status: **accepted 2026-12-18**, built for GHSA-4qfh-9xfh-w53m
([ADR 0049](0049-spiffe-spire-ztna-analysis.md), section 3.5 and H1).

## Why

Members trust each other through one certificate authority, made when
the cluster is made, and whichever member leads signs the certificates
of joining and renewing members. This ADR is the fix for
GHSA-4qfh-9xfh-w53m. Its goals:

- a member's certificate is bound to that member and its key;
- no member holds a key that signs for the whole cluster;
- a member that leaves takes the trust it gave with it;
- an existing cluster moves over without a flag day and without
  cutting a member off.

## Decisions

### 1. A member is its key, as the replicated state records it

- `Member` gains `KeyHash` and `PrevKeyHash` (the SHA-256 of the
  certificate's SubjectPublicKeyInfo), `Issuer` (the authority that
  signed it) and `PrevSerial`. The leader records them whenever it signs
  for a member (join, renewal); a member's own announcement does not
  change them. Members of a cluster from before get the key they connect
  with recorded once.
- Once every member's key is recorded, the leader turns on pinning
  (`State.Pinned`). From then on a certificate from the first authority
  or from a retiring one (decision 3) counts only when:
  - its ID (the CN) is a current member;
  - its key is that member's `KeyHash` or `PrevKeyHash`;
  - its serial is not revoked.
- A certificate from an active voter's authority counts on its chain,
  serial and a current member's name. A member that was away while
  others renewed their keys still knows the leader that way. The
  leader's own routes (proposals, renewals) check the key of every
  certificate, so a voter's authority makes nothing for another member
  that they take.
- Only a member of the consensus group announces itself; removing a
  member revokes its current and its previous certificate.
- Pinning covers the first authority and the retired ones: the
  authorities whose keys are no longer only with the voter that made
  them.
- The key and serial before a renewal stay good until the next one;
  then the older serial is revoked.
- A join records the new member, with its key, before the node is added
  to the Raft configuration, so the leader's first connection to it
  already checks.

### 2. One authority per voter; the trust bundle is replicated

- Each voter makes its own authority (ECDSA P-256, self-signed, the
  internal authority's 10 years). Its key stays in the member's own
  secret store and is never replicated.
- The bundle is replicated state (`State.Authorities`): authority ID (the
  SHA-256 of its certificate) → certificate and state (`active`,
  `legacy`, `retiring`). Members check certificates against it; before a
  joining node has the state, against the bundle the join answer gave it.
- A voter adds its own authority through the leader, once, after the
  first authority joined the bundle. A member may propose nothing else
  about the bundle, and nothing the bundle has under another member, the
  first authority or one that left the bundle: an authority that leaves
  is never taken back. A voter whose own one left makes a new one.
- Each member keeps its own copy of the bundle and takes a snapshot when
  the bundle changes. A member that restarts holds the state of its
  last snapshot until the leader sends it the rest; with its copy it
  still knows the leader's authority.
- A leader whose authority not every member trusts, once the first
  authority is gone, cannot sign: it hands leadership to a voter that
  can. This is the case after the failover of an HA pair, while the
  voter that is down holds the new partner's authority back.
- A voter signs with its own authority only once every member has
  announced that it trusts it (`Member.Trusts`). Until then it signs with
  the first authority. A member that is down holds this back; nobody is
  cut off.
- A join token names the authority of the member that issued it. That
  member passes the join on to the leader over member TLS instead of
  sending the new node there, so the new node only talks to the member it
  checked.

### 3. A voter that stops voting retires its authority

- When a voter is removed or demoted, its authority becomes `retiring`:
  trusted, signing nothing. Members whose certificates it signed renew
  with the leader's. When none is left, it leaves the bundle.
- Its key makes nothing anyone accepts meanwhile: certificates from a
  retiring authority are checked by key (decision 1).
- Retiring does not wait for every member's build.
- A member whose authority left the bundle while it was away can still
  renew: the member API takes a renewal by the member's recorded key.

### 4. Existing clusters move over without a flag day

1. A build that knows the bundle announces it (`Commands`). Nothing
   changes until every member, voter or not, runs one.
2. The leader adds the cluster's first authority to the bundle as
   `legacy`, so every certificate it issued stays good.
3. Each voter adds its own; keys are pinned once all are recorded.
4. Every member whose certificate is not from an active authority renews
   with the leader's, once every member trusts it.
5. When no member's certificate is from the first authority, the leader
   drops it from the bundle. From then on, every round, the leader
   deletes its key from the replicated secrets while they still hold it,
   and every member deletes it from its own store (a member that caught
   up by a snapshot was never told to).

A new cluster goes through the same steps a few seconds after `Init`.
Rollback before step 5 is the older build. After step 5 an older build
cannot check its peers; the release notes say so.

### 5. The cluster key is not rotated now

The cluster key seals the replicated secrets in the log and snapshots.
Rotating it belongs with the secret store at rest (ADR 0049, H12).

### 6. Out of scope

- Short certificate lifetimes and authority rotation (ADR 0049, Phase 1).
  Member certificates stay at 90 days.
- SPIFFE IDs in certificates and binding the Raft `ServerID` to the
  certificate (H4).
- What a member may propose besides its authority (GHSA-7fc2-j2m6-3r6q).

## Lost quorum

`cluster recover --unsafe` keeps the bundle the recovering node has; it
signs with its own authority, which every member that rejoins trusts.

## Tests

- `internal/cluster/trust_test.go`, three and four members on loopback:
  - a cluster moves off its first authority; no member keeps that key;
    a certificate made with a copy of it is refused; a new member joins
    afterwards;
  - a removed voter's authority retires and leaves the bundle, and
    certificates made with a copy of its key are refused, while the
    cluster keeps writing;
  - pinning refuses a certificate from a copy of the first authority's
    key for a member with another key, and one for a node that is no
    member;
  - a cluster of an older build moves only once every member is
    upgraded, one at a time;
  - the first authority's certificate is refused as a voter's own; a
    voter's authority makes no certificate for another member that the
    leader's key check takes; a removed member's current and previous
    serials are revoked; a member that gets the first authority's key
    back loses it again; a member that restarts after the move takes
    the leader.
- The other cluster tests (joins, renewal, failover of an HA pair's
  vote, forwarding) run on the new trust as they are.

## Docs

`docs/architecture/cluster-and-ha.md` ("Trust between members"), an
"As built" note in ADR 0049 naming only the advisory, and the release
notes of the release that carries it (a cluster moved over is not
checked by an older build).
