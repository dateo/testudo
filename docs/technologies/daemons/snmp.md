---
type: Technology
title: "SNMP: Net-SNMP and gosnmp"
description: "The SNMP agent other monitoring polls Testudo with, and the SNMP client Testudo polls switches and network devices with."
tech: deb:snmpd, go:github.com/gosnmp/gosnmp
status: draft
tags: [snmp, monitoring, inventory]
sources:
  - id: svcrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go"
    title: "The services renderer"
  - id: infra
    resource: "https://github.com/dateo/testudo/blob/main/internal/infra/"
    title: "Network devices"
  - id: discovery
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/"
    title: "Discovery"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# SNMP: Net-SNMP and gosnmp

SNMP is the standard protocol to read (and seldom write) the state of network equipment. Net-SNMP's `snmpd` is the agent of Linux; gosnmp is an SNMP client library for Go.

## Why Testudo uses it

Existing monitoring polls with SNMP, so Testudo serves it. Switches answer LLDP neighbours, MAC address tables and interface counters only over SNMP, so Testudo asks them.

## How Testudo uses it

The services renderer writes `snmpd.conf`, readable by root only because it holds the SNMP users' passwords.[^svcrender] Network devices and discovery poll with gosnmp: system data, LLDP, bridge MAC tables, interfaces.[^infra][^discovery] What they answer becomes device evidence.

## Debugging

- `snmpwalk -v3 -l authPriv -u <user> ... <address> system` from another host checks the agent.
- A switch that answers nothing: version, community or v3 user and the switch's own access list; then UDP 161 through every firewall in between.

## Upstream

- [Net-SNMP](http://www.net-snmp.org/)
- [gosnmp](https://github.com/gosnmp/gosnmp)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `snmpd` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |
| `github.com/gosnmp/gosnmp` | v1.47.0 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `svcrender`: [The services renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/render.go)
- `infra`: [Network devices](https://github.com/dateo/testudo/blob/main/internal/infra/)
- `discovery`: [Discovery](https://github.com/dateo/testudo/blob/main/internal/discovery/)

[^svcrender]: The services renderer
[^infra]: Network devices
[^discovery]: Discovery
