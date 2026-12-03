---
type: Runbook
title: "The kernel drifted from the model"
description: "An alert says the firewall table in the kernel differs from the model: what reloads it and how to find who changed it."
status: draft
tags: [runbook, firewall, drift]
sources:
  - id: fwstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go"
    title: "The firewall stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# The kernel drifted from the model

## Symptom

Alerts or System › [Health](../../features/system/health.md) report drift of the table
`inet testudo`.

## What Testudo does

The firewall stage compares the kernel with the model every 30 seconds
and loads the model's table again when they differ.[^fwstage] Rules added
to `inet testudo` by hand are removed; nothing needs to be done for the
policy to be right again.

## Steps

1. Find what changes the table: a script, a configuration management run
   or another tool writing to `inet testudo`. `nft monitor` shows changes
   as they happen.
2. Move the rule into the model (Policy › [Firewall rules](../../features/policy/firewall-rules.md)),
   or let the other tool use a table of its own.
3. Rules of other tables (Docker, libvirt) are not drift; they still see
   every packet. See [iptables](../../technologies/daemons/iptables.md).

# Citations

- `fwstage`: [The firewall stage](https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go)

[^fwstage]: The firewall stage
