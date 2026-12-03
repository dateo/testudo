---
type: How-to
title: "Monitor Testudo"
description: "Health and readiness endpoints, the Prometheus scrape with a read-only token, the metrics worth alerting on, and SNMP."
status: draft
tags: [monitoring, prometheus, snmp]
sources:
  - id: metrics
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/metrics.go"
    title: "The metrics"
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/web.go"
    title: "The health endpoints"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Monitor Testudo

| Endpoint | Login | Use |
| --- | --- | --- |
| `/healthz` | no | liveness: the process answers |
| `/readyz` | no | readiness: the configuration is applied |
| `/metrics` | session or API token | Prometheus scrape |

The endpoints are served by the console.[^web]

## Scrape with Prometheus

Create a token for the scraper (System › [Users & authentication](../features/system/users-and-authentication.md),
API tokens) with read permissions only, and scrape with
`Authorization: Bearer <token>`.

## Worth alerting on

| Metric | Means |
| --- | --- |
| `testudo_config_ready == 0` | the configuration is not applied |
| `testudo_config_pending == 1` for long | a change waits for confirmation |
| `testudo_cluster_quorum == 0` | the cluster takes no changes |
| `testudo_cluster_unreachable_seconds` | how long a member has been gone |
| `testudo_ha_daemon_up == 0` | keepalived or conntrackd is down |
| `testudo_gateway_up == 0` | a gateway does not answer |
| `testudo_fabric_path_up == 0` | a path between sites is down |
| `testudo_lb_backend_up == 0` | a load-balancer backend is down |
| `testudo_subsystem_ok == 0` | a subsystem reports a problem |

The metrics are defined in the engine.[^metrics]

## SNMP

An SNMPv3 agent (SHA-256 and AES users, read-only) answers the monitoring
networks; its users and the agent are in System › [Settings](../features/system/settings.md).
It answers on the node's own addresses, on an HA pair not on the virtual
ones: poll each node. See [SNMP](../technologies/daemons/snmp.md).

## Audit

The audit log (System › [Changes](../features/system/changes.md)) records every
change, apply, rollback, login and override with the person behind it.

# Citations

- `metrics`: [The metrics](https://github.com/dateo/testudo/blob/main/internal/engine/metrics.go)
- `web`: [The health endpoints](https://github.com/dateo/testudo/blob/main/internal/web/web.go)

[^web]: The health endpoints
[^metrics]: The metrics
