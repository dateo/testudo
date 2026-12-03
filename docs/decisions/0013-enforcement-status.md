---
type: Architecture Decision
title: "ADR 0013: What is enforced comes from the engine"
description: "config.js keeps a hard-coded ENFORCED list and shows \"Stored, versioned and audited; not applied to the running system yet.\" for every kind outside it."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-22T17:42:09Z"
generated: { by: docs-agent/1, at: 2026-11-22T17:42:09Z }
---

# ADR 0013: What is enforced comes from the engine

Status: accepted, 2026-11-22.

## Context

`config.js` keeps a hard-coded `ENFORCED` list and shows "Stored,
versioned and audited; not applied to the running system yet." for every
kind outside it. The list lacks 16 kinds the renderers use (hosts,
service groups, VLANs, bonds, bridges, PPPoE, DHCP relay, policy sets,
SNMP, log export, node settings …), so the console says enforced objects
are not ([audit](../references/history/webui-ia.md#82-the-briefs-findings-checked-against-the-code)).

## Decision

* Each `confapply.Stage` declares `Kinds() []model.Kind`: the kinds its
  `Render` reads. Consumers outside the stages (intelligence, credentials,
  identity, PAM, discovery schedules, node settings) register theirs with
  the engine the same way.
* A test walks `model.Registry` and fails for any kind that no stage or
  consumer claims and that is not in an explicit `StoredOnly` list with a
  reason.
* `GET /api/v1/enforcement` answers per kind `{state, by: [stage],
  detail}` and, with `?ids=`, per object. States:
  * **applied**: in the last confirmed apply, its stage healthy;
  * **pending**: in a change waiting for confirmation;
  * **failed**: its stage failed in the last apply (stage name and
    message);
  * **n/a here**: scoped to another site or node, or its subsystem is not
    installed on this node (e.g. no IPS engine);
  * **stored only**: no stage or consumer reads it (the `StoredOnly`
    list).
  For the firewall stage, "applied" is also checked against the kernel:
  each rule's comment carries its object id (`fwrender`), so a rule
  missing from the running table reports failed with "not in the kernel".
* The console shows the state as a pill in lists and the side sheet and
  drops `ENFORCED`.

## Consequences

* The console cannot claim more or less than the engine does; adding a
  kind without wiring it fails a test instead of showing a wrong banner.
* Every stage gets a one-line method; the per-object state costs one map
  lookup per object (from the last apply's record and the reverse
  reference index).
