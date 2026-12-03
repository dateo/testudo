---
type: Architecture Decision
title: "ADR 0019: ACME certificates on an HA pair"
description: "Both nodes of an HA pair run the load balancer's proxy with the same configuration, and both ordered every ACME certificate."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-24T08:23:43Z"
generated: { by: docs-agent/1, at: 2026-11-24T08:23:43Z }
---

# ADR 0019: ACME certificates on an HA pair

Status: accepted, 2026-11-24 (decided by the project owner).

## Context

Both nodes of an HA pair run the load balancer's proxy with the same
configuration, and both ordered every ACME certificate. An HTTP-01 or
TLS-ALPN-01 challenge reaches the node that holds the pair's virtual
addresses, so the partner's orders could never succeed: its challenge was
answered by the other node. Against Let's Encrypt every such failure
counts towards the failed-validation limit of the hostname, which can
block the active node's renewals too. After a failover the new active node
had no certificate and served the proxy's default one until something made
it order again. The scan lab showed both: Pebble declared the partner's
order invalid, and HTTPS through the virtual address failed verification
for as long as it was watched after a failover.

## Decision

**The node with the addresses orders; both serve.**

- The node of an enabled pair that holds the pair's virtual addresses is
  the only one whose routers name an ACME resolver. Its partner's routers
  terminate TLS without one (`lbrender.Options.ACMEPassive`); the static
  configuration is the same on both, so a role change needs no restart.
- What the active node's proxy obtains, the engine copies into the secret
  store (`acme-cert-<certificate id>`, `acme-key-<certificate id>`), which
  the cluster replicates. The partner's proxy serves the copies as file
  certificates (hot-reloaded), so it has the certificate before it is
  needed. The active node does not: the proxy orders no name that a file
  certificate covers, and would stop renewing.
- When a node becomes or stops being the active one, or a copy arrives,
  its proxy is applied again (`lbstage.Stage.Refresh`, every 10 s; no
  model change, the configuration is the one already confirmed).
- A node that becomes active, or whose proxy is restarted because a
  certificate is missing, puts the copies into its own ACME stores
  before its proxy restarts, so it renews the certificate its partner
  obtained instead of ordering a new one (Let's Encrypt also limits
  duplicate certificates).

DNS-01 would let each node validate on its own, but it needs a DNS
provider and its credentials; the decision covers the challenges that
need nothing but the proxy.

## Consequences

- A private key obtained by ACME is in the secret store, like an imported
  certificate's key, and travels between the members like every secret
  (mutual TLS). It is never in the model, the configuration log, an API
  answer or the audit log.
- A failover leaves HTTPS valid: the new active node serves the copy at
  once and renews it when it is due.
- A single node is unchanged: it orders, and keeps a copy that nobody
  needs.
