---
type: Runbook
title: "HA daemons not running"
description: "keepalived or conntrackd down on a pair member: where their configuration, logs and sockets are, and how to read them."
status: draft
tags: [runbook, ha]
sources:
  - id: harender
    resource: "https://github.com/dateo/testudo/blob/main/internal/harender/render.go"
    title: "The HA renderer"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "Run directories"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# HA daemons not running

## Symptom

`testudo_ha_daemon_up == 0`, or the cluster overview shows keepalived or
conntrackd down on a member.

## Where things are

- `/var/lib/testudo/ha`: the rendered configuration and the daemons' logs
  (`keepalived.log`, `conntrackd.log`).[^harender]
- `/run/testudo-ha`: the pid files and conntrackd's control socket.[^confcore]

## Steps

1. Read `keepalived.log` and `conntrackd.log`: a refused configuration
   names the line.
2. `conntrackd -C /var/lib/testudo/ha/conntrackd.conf -s` shows the sync
   statistics; `-i` and `-e` the internal and external caches.
3. Both members claiming the addresses: they cannot hear each other's VRRP
   advertisements. `tcpdump -ni <iface> vrrp` on each, then the sync link.
4. `journalctl -u testudo` for Testudo and its helper.

See [keepalived](../../technologies/daemons/keepalived.md) and
[conntrack-tools](../../technologies/daemons/conntrack-tools.md).

# Citations

- `harender`: [The HA renderer](https://github.com/dateo/testudo/blob/main/internal/harender/render.go)
- `confcore`: [Run directories](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)

[^harender]: The HA renderer
[^confcore]: Run directories
