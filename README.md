<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/development/design-system/assets/Logos/testudo-horizontal-reversed.svg">
    <img src="docs/development/design-system/assets/Logos/testudo-horizontal.svg" alt="Testudo" width="374">
  </picture>
</p>

```text
      ___    __________ ________   ______ __________  __   __   _______     ______
 ,,  // \\   \__    __/ |  ____/  /  ___/ \__    __/ |  | |  | |   ___  \  /  __   \
(_,\/ \_/ \     |  |    |  |___   \  \       |  |    |  | |  | |  |   \  \ |  |  |  |
  \ \_/_\_/>    |  |    |   ___|   \  \      |  |    |  | |  | |  |   |  | |  |  |  |
  /_/  /_/      |  |    |  |_____  /  /      |  |    |  |_|  | |  |___/  / |  |__|  |
                |__|    |_______/ /__/       |__|     \_____/  |________/   \______/
```

# Testudo

Testudo is an enterprise firewall and network observability platform in
one Linux appliance. It is a firewall that shows you the network it
protects: packet filter, NAT, VPN, routing, DHCP, DNS and load balancing,
together with flows, devices, topology, anomalies and replay. It also
decides who gets in:

- **Network access control (NAC):** 802.1X and MAB for switches and
  Wi-Fi, a role, zone and VLAN for every device, Monitor before Enforce.
- **Privileged access management (PAM):** just-in-time access to
  servers and networks, approved by someone else, time-limited, revoked
  with its live connections, and written to a hash-chained audit log.
- **Identity and access management:** users, groups and fine-grained
  roles from local accounts, LDAP/AD, OIDC, SAML, RADIUS or TACACS+,
  with a required second factor; the same identities drive the firewall
  rules, the VPN and NAC.

One configuration model, one console, one binary.

## Why

A firewall decides what passes; the questions after that are asked
elsewhere. Which device is 10.1.0.77, who uses it, and which switch port
is it on? Why did the VPN drop at 03:14, and what changed just before?
Does the DNS record still point where the host moved? The answers sit in
six tools that do not know each other: the firewall, a flow collector, a
scanner, the DHCP and DNS servers, the switches and a monitoring stack.

Testudo puts the deciding and the seeing in one place. Every object of
the network, from a host or a DHCP scope to a rule, a tunnel or a NAC
policy, is in one replicated model. Every observation (a flow, a lease,
an nmap result, a RADIUS request) is tied back to that model as it was
at the time. So "what is this address, and is it allowed" has one
answer, with its history.

## What it does

| Area | What you get | Read more |
| --- | --- | --- |
| Policy | Zone-based rules with sections, aliases and GeoIP; NAT and port forwards; IPS and threat lists; a guest portal | [firewall](docs/architecture/firewall.md), [features](docs/features/index.md) |
| Network access control | 802.1X (EAP-TLS) and MAB through FreeRADIUS; roles that give a zone and VLAN; policies by group, certificate, vendor, port or SSID; Monitor and Enforce per scope; quarantine and registration | [network access](docs/user/network-access-control.md), [NAC ADR](docs/decisions/0026-nac.md) |
| Privileged access | Resources and access policies; just-in-time grants approved by someone else; break-glass; brokered SSH and RDP with an SSH CA; revoke kills live connections; hash-chained access-event log | [privileged access](docs/user/privileged-access.md), [architecture](docs/architecture/privileged-access.md) |
| Objects | Hosts, services and groups that DNS records, DHCP reservations and port forwards follow when they change | [journeys](docs/development/testing/journeys.md) |
| Network | Interfaces, VLANs, bonds, routing with BGP and OSPF, DHCP, DNS, NTP, WireGuard and IPsec VPNs, load balancing | [features](docs/features/index.md) |
| Inventory | Every device with what each source said about it (ARP, DHCP, LLDP, SNMP, nmap, NAC, switch MAC tables), merges, network devices and a layered topology | [devices ADR](docs/decisions/0033-journeys.md) |
| Logs & monitoring | Flows with their device, host, user and the DNS name asked for; logs; sessions; anomalies; alerts; replay | [alerts](docs/features/logs-monitoring/alerts.md), [replay](docs/features/logs-monitoring/replay.md) |
| Identity | Users, groups and roles with fine-grained permissions per site or node; local, host, LDAP/AD, OIDC, SAML, RADIUS and TACACS+ sources; a required second factor; API tokens | [users, groups and roles](docs/user/users-groups-and-roles.md), [identity and permissions](docs/architecture/identity-and-permissions.md) |
| System | A cluster with HA pairs; certificates; changes that alter what runs roll back unless confirmed | [features](docs/features/index.md) |

The full list is in the [documentation index](docs/index.md), with one
concept per feature, kind of the model, API route, permission, log
category and command.

## Who it is for

- **Network and firewall administrators** who run a site, or several,
  and want one console instead of six.
- **Security teams** who need to know which device and which person
  stand behind an address, at the time something happened.
- **People learning networking:** every feature links to the concepts
  behind it, from zones and NAT to 802.1X and BGP.

## The name

*Testudo* is Latin for **tortoise**, and the word lives in two worlds that
both describe this tool. In biology it is the genus of the European land
tortoises: slow, and "the network feels slow" is exactly the symptom
Testudo was first built to diagnose. In the Roman legions a *testudo* was
the formation in which soldiers locked their shields overhead and on the
flanks into a shell without gaps: many small parts that cover each other,
so nothing falls through. The turtle in the banner is the mascot, peeking
out from under its shell. The whole story:
[what the name means](docs/overview/the-name.md).

## How to try it

Testudo runs on Debian and Ubuntu with systemd and nftables.

```sh
# Build the package (Go and Docker), install it
sh scripts/build-deb.sh
sudo apt install ./dist/testudo_*.deb

# The console listens on https://<address>:8443 with a certificate made on
# first start; the first start also prints the password of the user testudo
sudo journalctl -u testudo | grep password
```

Without a package, the binary runs on its own:

```sh
go build -o testudo ./cmd/testudo
sudo ./testudo web --listen 127.0.0.1:8080   # the console
sudo ./testudo                              # the terminal UI
```

The [operating guide](docs/operations/operating-testudo.md) covers
installation, upgrades, backups and HA.

## How it is built

Testudo is one Go binary. The **configuration model** holds every object
and is replicated across a cluster with Raft. A change is validated,
committed, **rendered** into each daemon's configuration (nftables, FRR,
Kea, Unbound, chrony, keepalived, strongSwan, WireGuard, Traefik,
FreeRADIUS, Suricata) and **applied** by stages through a small
privileged helper. It is confirmed within 60 seconds or rolled back.
**Collectors** read the kernel and the daemons (packets, conntrack,
leases, dnstap, LLDP, SNMP) onto an event bus. The **engine** turns what
they see into flows, devices, bindings and anomalies, resolved against the
model as it was at the time. The console and the terminal UI are two
faces of the same engine.

```mermaid
flowchart LR
  subgraph Decide
    M[Configuration model<br/>replicated with Raft] --> R[Renderers] --> S[Stages] --> H[Privileged helper] --> K[Kernel and daemons]
  end
  subgraph See
    K --> C[Collectors] --> B[Event bus] --> E[Engine:<br/>flows, devices, bindings, anomalies]
  end
  M -. resolves .-> E
  E --> UI[Console and TUI]
  UI -- changes --> M
```

The parts: on the left, the model is rendered and applied through the
helper to the kernel and the daemons. On the right, collectors feed the
engine, which resolves what it sees against the model. The console and
the TUI read the engine and write to the model. The
[architecture overview](docs/architecture/overview.md) goes further.

## Where to learn more

- [User guides](docs/user/index.md): the console page by page, with
  screenshots.
- [Documentation index](docs/index.md): every concept, by area.
- [Learning paths](docs/tutorials/learning-paths.md): tutorials from
  networking basics to 802.1X, with the explanations behind them.
- [Operating Testudo](docs/operations/operating-testudo.md) and the
  [how-tos](docs/how-to/index.md).
- [Concept types](docs/okf-types.md) and how the bundle is kept current.
- [Contributing](CONTRIBUTING.md) (bug reports, pull requests) and
  [development](DEVELOPER.md): building, tests (`make ci`) and the design
  system. Security problems go privately to a GitHub security advisory:
  see [SECURITY.md](SECURITY.md).
- [Architecture decisions](docs/decisions/index.md).
- [`llms.txt`](llms.txt): a map of the documentation for tools and
  assistants.

## Licence

Testudo is licensed under the **Apache License 2.0**
([LICENSE](LICENSE); attributions in [NOTICE](NOTICE)). Releases up to
v1.0.0 were published under the Mozilla Public License 2.0. The name, the
logo and the banner are governed by [TRADEMARKS.md](TRADEMARKS.md): fork
and modify freely, but ship a substantively different product under its
own name.

Copyright (c) 2026 Noah Zeumer. Testudo is a product **by dateo**.
