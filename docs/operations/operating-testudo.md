---
type: Overview
title: "Operating Testudo"
description: "The tasks of running a Testudo appliance, in the order you meet them: install, first steps, cluster and HA, monitoring, backup, upgrades, and the runbooks for when something is broken."
status: draft
tags: [operations]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Operating Testudo

This page was one long guide until prompt 18; each part is now a concept
of its own.

## Set up

1. [Install Testudo](install.md): the package, the daemons you need, the
   first login.
2. [First steps after installing](first-steps.md): who logs in, zones and
   interfaces, the policy, then rules and services.
3. [Configure interfaces](../how-to/configure-interfaces.md) and
   [Serve DHCP, DNS and NTP](../how-to/serve-dhcp-dns-ntp.md).
4. [Build a cluster of sites](build-a-cluster.md) and
   [Set up an HA pair](ha-pair.md).
5. Tasks such as publishing a server or connecting a site: the
   [how-tos](../how-to/index.md).

## Run

- [Monitor Testudo](monitoring.md): health, readiness, metrics, SNMP.
- [Send logs to a SIEM](logs-and-siem.md), and node settings.
- [Back up and restore](backup-and-restore.md).
- [Upgrade Testudo](upgrades.md); from an installation older than the
  model: [Upgrade from a build before the model](upgrade-from-before-the-model.md).

## When something is broken

The [runbooks](runbooks/index.md): locked out by a change, the identity
provider down, a site cut off, lost quorum, the HA daemons, a refused
service check, a WireGuard peer without a handshake, a drifted firewall.
`journalctl -u testudo` holds the log of Testudo and its helper.

The text before the split is in git history (`git log --follow
docs/operations/operating-testudo.md`).
