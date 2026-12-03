---
type: Technology
title: "Suricata"
description: "The intrusion prevention system: rules and threat lists rendered from the model, its EVE log read back as alerts and application protocols."
tech: deb:suricata
status: draft
tags: [ips, ids]
sources:
  - id: ips
    resource: "https://github.com/dateo/testudo/blob/main/internal/ips/"
    title: "The IPS renderer"
  - id: ipsstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipsstage/stage.go"
    title: "The IPS stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Suricata

Suricata is a network threat detection engine: signature-based IDS and inline IPS, protocol parsers and a JSON event log (EVE).

## Why Testudo uses it

An enterprise firewall needs intrusion prevention. Suricata is the maintained open-source engine, runs inline through nfqueue and logs application protocols that enrich flows.

## How Testudo uses it

The IPS renderer writes Suricata's configuration and rule selection; the IPS stage writes them with the command line to `/var/lib/testudo/ips` and runs `testudo-ips.service` while a policy wants it.[^ips][^ipsstage] Suricata keeps inspecting while Testudo restarts; Testudo restarts it only when its configuration changed. Its EVE log (`eve.json`) goes into the log store.

## Debugging

- `journalctl -u testudo-ips` is Suricata's own log; `/var/lib/testudo/ips/eve.json` its events.
- Debian's `suricata.service` is not used: `systemctl disable --now suricata`.
- `suricata -T -c <conf>` tests a configuration; `suricatasc` talks to the running engine.
- Traffic stopping with the IPS on: the nfqueue bypass setting and Suricata's own health in System › Health.

## Upstream

- [Suricata](https://suricata.io/)
- [Suricata documentation](https://docs.suricata.io/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `suricata` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Suggests)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `ips`: [The IPS renderer](https://github.com/dateo/testudo/blob/main/internal/ips/)
- `ipsstage`: [The IPS stage](https://github.com/dateo/testudo/blob/main/internal/ipsstage/stage.go)

[^ips]: The IPS renderer
[^ipsstage]: The IPS stage
