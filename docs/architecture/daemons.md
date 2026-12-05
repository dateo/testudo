---
type: Architecture
title: "The managed daemons"
description: "Every external daemon Testudo runs: which renderer writes its configuration, which stage checks and applies it, and how Testudo observes it afterwards."
status: draft
tags: [daemons, render, stage]
sources:
  - id: daemons
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go"
    title: "The daemons the helper starts, checks and reloads"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "The engine's stages"
  - id: svcstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go"
    title: "The services stage and its dry runs"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# The managed daemons

Testudo renders every daemon's configuration from the model and never
edits it behind the model. A stage checks the rendered configuration
with the daemon's own dry run, then applies it. The privileged helper
starts, checks and reloads the daemons through one narrow, audited
runner.[^daemons]

| Daemon | Rendered by | Applied by | Observed through |
| --- | --- | --- | --- |
| nftables | `fwrender`: one table `inet testudo` | `fwstage`: `nft -c`, then `nft -f` | rule counters by object ID; a drift check every 30 s loads the table again |
| WireGuard | `wgrender` | `wgstage`: wgctrl (generic netlink) | wgctrl: handshakes, bytes, endpoints per peer |
| FRR | `frrrender` | `frrstage`: FRR's reload | route and neighbour state |
| strongSwan (charon, swanctl) | `ipsecstage` | swanctl over VICI | VICI: security associations |
| keepalived, conntrackd | `harender` | `hastage` | VRRP role; conntrackd sync |
| Kea DHCPv4 and v6 | `svcrender` | `svcstage`: `kea-dhcp4 -t`, then reload | the control socket: leases (`lease4-get-all`); DNS registration of clients |
| Unbound | `svcrender` | `svcstage`: `unbound-checkconf`, then reload | `unbound-control`; dnstap: the answers flows are joined with, and the names of addresses (PTR answers, resolved names) kept a day for the lookup |
| chrony | `svcrender` | `svcstage`: its check, then reload | chronyc |
| radvd | `svcrender` | `svcstage` | its state |
| dnsmasq | `svcrender`: a DHCP relay only | `svcstage`: `dnsmasq --test` | its state |
| snmpd | `svcrender`: the SNMP agent | `svcstage` | its state |
| Suricata | `ips` | `ipsstage` | its EVE log: alerts and application protocols per flow |
| FreeRADIUS | `radrender` | `radstage` | the decision API it calls; accounting; health in System › Health |
| Traefik | `lbrender` | `lbstage`: the file provider | its access log: which client reached which backend |
| dhcpcd, dhclient, pppd | `ifstage` | units `testudo-dhcpcd@`, `testudo-dhcp@`, `testudo-pppoe@` | the addresses they set |
| hostapd | `wifistage`: one file per radio | `wifistage`: Go validation (hostapd has no check), unit `testudo-hostapd@` | its state ([ADR 0037](../decisions/0037-wifi-access-point.md)) |
| nmap | not rendered: a scan job | run by the engine, XML output | its results become device evidence |
| tcpdump | not rendered: a capture | the helper, as its own process group | the capture file |

**In words:**

- **One stage each.** Each daemon belongs to exactly one stage, and the
  stages apply in the order of the [configuration pipeline](config-pipeline.md).[^confcore]
- **A dry run first.** Every daemon whose configuration file can be
  checked is checked before anything is applied: `kea-dhcp4 -t`,
  `unbound-checkconf`, `chronyd -p`, `dnsmasq --test`, `nft -c`.[^svcstage]
- **Kea's directories.** Kea 2.6.3 and later open control sockets and
  lease files only where their environment says. Kea and its check run
  with `KEA_CONTROL_SOCKET_DIR` (the sockets in `/run/testudo-svc/kea`)
  and `KEA_DHCP_DATA_DIR` (the leases in `/var/lib/testudo/services`);
  older Kea ignores both.[^daemons][^svcstage]
- **Feeding back.** What the daemons report goes back into the engine as
  events, evidence or bindings. See [observability](observability.md).

# Citations

- `daemons`: [The daemons the helper starts, checks and reloads](https://github.com/dateo/testudo/blob/main/internal/netops/daemons.go)
- `confcore`: [The engine's stages](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)
- `svcstage`: [The services stage and its dry runs](https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go)

[^daemons]: The daemons the helper starts, checks and reloads
[^confcore]: The engine's stages
[^svcstage]: The services stage and its dry runs
