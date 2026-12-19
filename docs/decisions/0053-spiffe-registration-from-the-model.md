---
type: Architecture Decision
title: "ADR: SPIFFE registrations come from the model; a controller on the leader keeps SPIRE in step"
description: "The replicated configuration model is the source of truth for trust domains, workload identities, hosts, federation relationships and service accounts; a controller on the Raft leader reconciles them into the SPIRE server with deterministic entry IDs, removes anything else, and leaves agents and issued SVIDs as runtime state."
status: draft
tags: [spiffe, spire, model, decisions]
sources:
  - id: design
    resource: "0051-spiffe-spire-design.md"
    title: "ADR 0051: SPIFFE and SPIRE in Testudo; the technical design"
  - id: adr0052
    resource: "0052-spire-on-the-appliance.md"
    title: "ADR 0052: SPIRE on the appliance"
  - id: adr0017
    resource: "0017-commit-confirm-by-impact.md"
    title: "ADR 0017: commit-confirm by impact"
  - id: confapply
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go"
    title: "Stages, apply and rollback"
  - id: entryproto
    resource: "https://github.com/spiffe/spire-api-sdk/blob/v1.16.1/proto/spire/api/server/entry/v1/entry.proto"
    title: "SPIRE Entry API"
  - id: authpolicy
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/pkg/server/authpolicy/policy_data.json"
    title: "SPIRE server API authorization policy"
  - id: spire-changelog
    resource: "https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md"
    title: "SPIRE changelog"
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# ADR: SPIFFE registrations come from the model; a controller on the leader keeps SPIRE in step

Status: **proposed 2026-12-19.** It is part of the SPIFFE and SPIRE
design, [ADR 0051](0051-spiffe-spire-design.md) §1.6 and §4.[^design]

## Why

SPIRE keeps registration entries, federation relationships and agent
records in its own datastore. In Testudo:
- that datastore is a cache on the leader (ADR 0052);[^adr0052]
- every other kind of configuration is a model object, replicated by
  Raft, confirmed or rolled back within 60 seconds, audited and visible
  in the console.

Two sources of truth would drift, and one of them disappears on every
failover.

## Decisions

1. **The model is the source of truth.**
   - New kinds: `spiffe_settings`, `trust_domain`, `workload_identity`,
     `workload_host` and `service_account`.
   - The rules, routers, peers, connections, NAC policies and access
     policies that name workload identities hold them as typed
     references.
   - Testudo's own component entries are **derived** from
     `cluster_node` and the settings, never stored.
2. **A controller on the Raft leader** (`internal/spirectl`) reconciles
   the desired set into the SPIRE server. It runs:
   - on every applied change;
   - on gaining leadership;
   - when the server starts;
   - every 60 s.

   It talks to the server's local socket. SPIRE treats every caller
   there as an admin,[^authpolicy] so the socket directory is reachable
   only by root and the server's user.
3. **Deterministic entry IDs.**
   - The form is `testudo-<kind>-<16 hex of SHA-256(model uuid, node uuid)>`.
   - They are set on create; SPIRE has accepted custom IDs since
     v1.8.0.[^spire-changelog]
   - Any leader computes the same IDs, so reconcile is idempotent.
   - Updates send only the changed fields (`input_mask`).[^entryproto]
4. **Anything not in the model is removed.**
   - The server belongs to Testudo, so an entry, federation relationship
     or ban that the model does not explain is drift.
   - It is deleted and logged as a WARN in the `workload-identity`
     category.
   - Customers who want to manage their own entries use the `external`
     mode of ADR 0052.
5. **Runtime stays runtime.**
   - Attested agents, issued SVIDs and per-entry status are not model
     state.
   - Bans are mirrored into `workload_host.banned` (model) so they
     survive a failover.
   - Status (entry present, last issued, agents serving) is replicated as
     runtime state for the console and the API.
6. **The controller is not a stage.**
   - A `confapply.Stage` renders and applies on every node.[^confapply]
     Entries exist once per cluster, in a server only the leader runs.
   - The per-node part (agent config, bundle, daemons) is a stage
     (`internal/spirestage`).
   - Because entries are rendered from the model, a commit that rolls
     back reconciles back to the previous entries at once (ADR 0017).[^adr0017]
7. **Enforcement reads the model, not only the SVID.** An SVID cannot be
   revoked before it expires. Every enforcement point checks the
   peer's ID against the live model on each request or binding, so
   removing an identity takes effect at once, whatever its SVIDs say.

## Options not taken

| Option | Why not |
| --- | --- |
| SPIRE's datastore as the source of truth, managed with `spire-server entry` | lost on failover; no commit-confirm, audit or console; not replicated |
| Entries as a replicated Raft record beside the model | a second configuration path that the console, API, permissions and rollback would not cover |
| Keep manual entries next to managed ones (labels or hints) | the controller could not tell drift from intent; an attacker with root on the leader could hide an entry among them |
| Generated entry IDs stored back into the model | every create would be a second model write; deterministic IDs need none |

## Consequences

- Every SPIFFE change goes through the model: permissions (`iam.*`),
  audit, the 60-second confirmation (the new kinds are access kinds) and
  the OpenAPI schema.
- A failover rebuilds the SPIRE state within one reconcile; nothing has
  to be backed up from SPIRE.
- An operator cannot hot-fix SPIRE by hand on the leader. The next
  reconcile reverts it, and that is deliberate.
- An SVID issued for an entry that a rollback removed stays valid until
  its TTL but is refused everywhere (decision 7).

# Citations

- `design`: [ADR 0051: SPIFFE and SPIRE in Testudo; the technical design](0051-spiffe-spire-design.md)
- `adr0052`: [ADR 0052: SPIRE on the appliance](0052-spire-on-the-appliance.md)
- `adr0017`: [ADR 0017: commit-confirm by impact](0017-commit-confirm-by-impact.md)
- `confapply`: [Stages, apply and rollback](https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go)
- `entryproto`: [SPIRE Entry API](https://github.com/spiffe/spire-api-sdk/blob/v1.16.1/proto/spire/api/server/entry/v1/entry.proto)
- `authpolicy`: [SPIRE server API authorization policy](https://github.com/spiffe/spire/blob/v1.16.1/pkg/server/authpolicy/policy_data.json)
- `spire-changelog`: [SPIRE changelog](https://github.com/spiffe/spire/blob/v1.16.1/CHANGELOG.md)
