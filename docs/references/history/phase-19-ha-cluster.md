---
type: Reference
title: "Phase 19: fencing, backups of the cluster, a canary of your choice"
description: "Three gaps that matter when a site or the whole cluster goes wrong."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T02:39:04Z"
generated: { by: docs-agent/1, at: 2026-11-22T02:39:04Z }
---

# Phase 19: fencing, backups of the cluster, a canary of your choice

Three gaps that matter when a site or the whole cluster goes wrong.

## Fencing an HA pair

Two nodes of a pair that cannot hear each other's VRRP advertisements
both take the virtual addresses: a split brain, with two firewalls
answering for the same gateway. A pair can now fence:

* `witnesses` (up to 8 addresses, IPv4 or IPv6): a node that reaches none
  of them gives the virtual addresses up. Use addresses only a connected,
  healthy node reaches: the upstream router, a core switch. If both nodes
  lose every witness, both give the addresses up.
* `fence_on_cluster`: a node that has lost contact with the cluster's
  majority gives the addresses up too. The check asks the node's own
  daemon, so it also fails while that daemon is down: upgrade the two
  nodes of such a pair one after the other.

keepalived runs `testudo ha fence` every two seconds (a `vrrp_script` that
every instance tracks). Two failed checks in a row put the instances in
FAULT, which releases the addresses to the partner; three good ones bring
the node back as standby (without preemption the partner keeps the
addresses). The check sends one ICMP echo per witness and, for the
cluster, asks the running daemon over its root-only control socket.

### Powering the partner off (STONITH)

Witnesses decide by reachability; a pair can also make sure. With
`stonith` on the pair, a node that becomes active (keepalived's
become-active script runs `testudo ha stonith` in the background) asks the
running daemon to power its partner off when the partner does not answer
on the cluster's member API (three tries a second apart). A partner that
answers is up and is left alone.

The partner is powered off through its `fence_device` (global, one per
node):

* `redfish`: the server's management controller (iDRAC, iLO, XCC and most
  others), built in: `ForceOff` (or `ForceRestart` with the action
  `reboot`) on the controller's first system or the one named, with the
  user and password of the device; a power-off counts once the controller
  reports `Off` (within a minute). The controller's certificate is checked
  against `ca` or the system's authorities.
* `agent`: a program of the fence-agents package (`fence_ipmilan`,
  `fence_apc_snmp`, `fence_vmware_rest`...), run as a separate program
  with its options on standard input (`ip`, `username`, `password`, the
  device's `options`, `action`), never on the command line.

Every fence is audited (`ha.stonith`) and raised as an alert; one that
fails, or a partner without a device, is critical. A node fences at most
once in five minutes. `GET /api/v1/fence-devices/{id}/status` asks a
device for its node's power state, which checks its address and
credentials.

## Backups with the consensus state

A cluster member's backup now holds its consensus state: the member file
and the newest snapshot of the replicated state (the model and the
cluster's own state: members, pending change, rollout). `testudo backup
create` has the running daemon write a fresh snapshot first
(`POST /api/v1/cluster/snapshot`).

Restoring is as before unless asked for more:

* `testudo backup restore` restores the node; it joins its cluster again
  with a token.
* `testudo backup restore --cluster` also restores the consensus state, to
  bring a **lost cluster** back from this member: then `testudo cluster
  recover --unsafe --cluster-raft ADDR` makes it a cluster of one with the
  same identity (authority, key) and replicated state, and the others join
  it again with fresh tokens.

The archive never holds the consensus log; the snapshot replaces it.
Restoring the consensus state replaces the member's whole consensus
directory, so nothing of before is read together with the archive.

## A canary of your choice

A change is applied by one member first, its canary; when it is healthy,
the rollout opens for the others. Until now that was always the leader. A
`rollout_policy` (global) now names:

* `canary_node`, or `canary_site` (a member of that site, the first that
  answers): the member that tries changes first. A member that has not
  reported in two minutes is skipped, and the leader takes the part.
* `max_failed`: how many members may fail to apply a change before it is
  taken back everywhere (default 0: it has to work everywhere).

With another member as the canary, the leader commits the change without
applying it, waits for the canary's report, then opens the rollout and
applies it like everyone else. A canary that fails takes the change back
before anyone else ran it. A change cannot be confirmed before its canary
has applied it (confirming ends the rollout); a canary that never answers
lets the confirmation window run out, and the change goes.

## Drills

`go run ./scripts/drill restore` and `go run ./scripts/drill upgrade`
rehearse both on privileged containers that stand in for machines, each
with the real daemon on a network of its own, driven over the console API
as an operator's tools would be (each step is printed; the steps are the
same on real machines):

* **restore**: three machines form a cluster and get a model; a backup of
  one member (with the consensus state) is taken off them; every machine
  is lost; a new machine restores that member with `--cluster`, recovers
  it as a cluster of one (`testudo cluster recover --unsafe`), logs in with
  the cluster's old administrator, has the model, and two new machines
  join it with fresh tokens and get a new change.
* **upgrade**: three machines run an older build (`--from`, default
  `origin/main`), form a cluster and get a model; one node at a time, and
  only while every member votes, is stopped, given the new build and
  started again, while the others keep a majority and take a change; at
  the end every member runs the new build and has every change.

Running them found three faults, now fixed: an archive larger than 4 KiB
could not be opened (the header it is checked with was overwritten while
the body was read); a member's backup asked the leader, not itself, for
the snapshot of the consensus state, so it held none; a member recovered
alone whose own record was made when it joined could not announce itself,
and so could not take a token.

## Tests

* Unit: the fence script and keepalived's tracking; the archive's cluster
  part (the member file and the newest snapshot, nothing else of the
  consensus directory, restored only on request).
* In process (a real cluster of three): a lost cluster comes back from one
  member's backup with its model, and a new member joins it; another
  member as the canary applies first; a failing canary takes the change
  back with nobody else having run it; an unreachable canary cannot be
  confirmed and the change goes; a tolerated failure keeps the change.
* Real kernel: a pair's preferred node that loses its witness (only that:
  its links and the partner's advertisements stay) gives the address up
  and the partner takes it; the fence command answers for reachable
  witnesses, refuses without one, and asks the daemon for the cluster.

## Open

