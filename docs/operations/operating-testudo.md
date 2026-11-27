---
type: How-to
title: "Operating Testudo"
description: "The runbook for an appliance: install, first steps, sites and pairs, monitoring, backup, upgrades, and the ways back in when something is broken."
generated: { by: docs-agent/1, at: 2026-11-25T12:55:02Z }
---

# Operating Testudo

The runbook for an appliance: install, first steps, sites and pairs,
monitoring, backup, upgrades, and the ways back in when something is
broken. The design behind each part is in the phase notes
([phase-1](../references/history/phase-1-config-core.md) to [phase-10](../references/history/phase-10-ha.md)).

## Install

Debian 12 on amd64.

```sh
./scripts/build-deb.sh                 # dist/testudo_<version>_amd64.deb
apt install ./dist/testudo_*.deb       # pulls nftables, iproute2, PAM
apt install frr frr-pythontools keepalived conntrackd conntrack wireguard-tools   # as needed
apt install -t bookworm-backports suricata   # for the IPS (Debian 12 has it in backports only)
```

The load balancer's proxy mode (HTTP, TLS, SNI, ACME certificates) runs
Traefik, which Debian does not package: put its release binary at
`/usr/local/bin/traefik` (Testudo's tests run 3.3.4):

```sh
curl -fsSL https://github.com/traefik/traefik/releases/download/v3.3.4/traefik_v3.3.4_linux_amd64.tar.gz \
  | tar -xz -C /usr/local/bin traefik
```

Kernel mode needs nothing beyond nftables.

For BGP, OSPF and BFD, FRR runs only the daemons enabled in
`/etc/frr/daemons`: set `bgpd`, `ospfd`, `ospf6d` and `bfdd` to `yes` as
needed and `systemctl restart frr`. A change that needs a daemon that does
not run is refused and rolled back, and the message names the daemon.

The package enables and starts `testudo.service`. Its command line is in
the unit; extra arguments (listen address, cluster addresses, node name,
`--log-json`) go into `/etc/default/testudo`. State lives in
`/var/lib/testudo` (mode 0700): the configuration log, secrets, users, TLS
material, the database.

On the first start the console's built-in user `testudo` gets a random
password, printed once to the log:

```sh
journalctl -u testudo | grep password:
testudo user passwd testudo      # set your own
```

Commands run as root on the host work on `/var/lib/testudo` once the
service has created it (or wherever `$TESTUDO_STORAGE` points); as another
user they use `~/.testudo`. `--storage` overrides both. `testudo user`,
`testudo firewall` and `testudo nat` talk to the running service over
`<storage>/control.sock`, which only root and the service's own user may
use; they act as the break-glass administrator `host-root`, and their
changes are model changes like any other.

### Upgrading from a build before the model

The first start of this build moves the older files into the model, once,
and keeps each original next to it:

| File | Becomes | Kept as |
| --- | --- | --- |
| `users.json` | local users, their hashes and second factors in the secret store | `users.json.migrated` |
| `firewall.json` | firewall policy, zones, filter and NAT rules, with the old WireGuard provisioner's rules | `firewall.json.migrated` |
| access resources, policies, peer bindings and active grants in the database | `access_resource`, `access_policy` and `access_grant` objects, the user on each `wg_peer` | the database rows |
| open access requests in the database | entries of the replicated store | the database rows |
| thresholds and integrations of `settings.json` | a `node_settings` object | `settings.json`, which keeps the node's write switch |

What could not be carried over is in the log and in the audit row
`firewall_migration`. The hand-written forms that changed rules, routes,
interfaces, WireGuard peers, users and settings directly are gone; all of
that is changed in the model now. Interfaces of the model that carry
addresses are now applied: check that they match what the device should
have before upgrading.

Within the model, older forms move to the current ones by themselves:
interfaces named by their device become references to interface
objects, aliases of addresses and ports become hosts and services,
secrets kept inline (a directory's bind password, a source's key)
become credentials. A single node does that when it starts; in a
cluster the leader does it, through the cluster's log, also after an
import of an older snapshot.

The console is at `https://<host>:8443` with a self-signed certificate
until you configure one (Settings → Certificates: Let's Encrypt or the
local authority).

## First steps

1. **Who logs in.** Settings → Users, Groups, Roles; or an OIDC provider;
   or host accounts through PAM (`/etc/pam.d/testudo`). Put the
   administrators' host accounts into the group `testudo-admin`: they get
   in when everything else fails.
2. **Zones and interfaces.** Firewall → Zones, then Interfaces →
   Configuration: the zone of each device and, where Testudo should set
   them, its addresses, DHCP client, MTU and link state (see below).
3. **Policy.** Firewall → Policy. Turning on default-deny, like every
   change, applies at once and **rolls back after 60 seconds unless you
   confirm** (the banner, or `POST /api/v1/apply/confirm`). If the change
   cut you off, wait: it undoes itself. SSH, the console port, loopback,
   ICMP and established connections stay open under any policy, and on a
   cluster member the ports of `--cluster-raft` and `--cluster-api`.
4. **Rules, NAT, routes, tunnels, services** in their sections. Several
   changes can be collected in a change set and applied together.

`testudo config status` and `testudo config history` show the model from
the host; `testudo config compact` folds old history into a snapshot.

## Sites and the cluster

Model the sites and nodes first (Cluster → Sites, Nodes): every node has
its name (the host name, or `--node-name`), its address, and for the
fabric a mesh index and uplinks.

Each node listens for the cluster on the site mesh, never on a WAN:

```sh
# /etc/default/testudo on fw1
TESTUDO_ARGS="--listen 0.0.0.0:8443 --tls-auto --node-name fw1 --cluster-raft 10.255.255.1:7400 --cluster-api 10.255.255.1:7401"
```

On the first node: Cluster → Start a cluster. For every other node: on a
member, Cluster → "Token for a voter" (a site's first node) or "Token for a
member without a vote" (the second node of a pair), then on the new node
Cluster → Join and paste it. Plan one voter per site and an odd number of voting sites;
with two main sites, add a small witness node at a third place.

The fabric (Cluster → Fabric) builds the tunnels and BGP sessions between
the sites from the model; keys fill in by themselves.

## A pair inside a site

1. Two nodes of the site, each with `sync_address` on a dedicated link
   (a cable between the two, or its own VLAN).
2. Cluster → HA pairs → New: both nodes (the first is preferred), the sync
   interface, and one VRRP instance per interface and address family with
   the service addresses. Leave `preempt` off unless you want the addresses
   back on the preferred node whenever it returns.
3. Apply and confirm. The cluster overview shows which node is active and
   whether keepalived and conntrackd run on each.

Routes, NAT and services that clients reach should use the virtual
addresses. Certificates the load balancer obtains by ACME are ordered by
the node with the addresses and copied to its partner, so HTTPS stays
valid through a failover. Test a failover in a maintenance window: stop the active node
(`systemctl stop testudo`) and watch the addresses move; connections
continue.

If the pair's voter is unreachable for 30 seconds and the voters that
are left are still a majority (the other sites' voters, or a witness),
the cluster gives the site's vote to the partner and the audit log says
`cluster_voter_failover`. The old voter comes back as a non-voter.

A cluster that is one pair and nothing else has one voter. When that
node fails, the partner takes the traffic over all the same: the
virtual addresses, the connections and the leases move. What it cannot
do alone is decide: the model takes no change (the API answers 503)
until the voter is back, and the partner's vote cannot be granted by a
cluster that has no majority left. For changes during a failure, add a
third node as a witness voter; if the voter is lost for good, make the
partner a cluster of one with `testudo cluster recover --unsafe`.

## Interfaces

An interface of the model configures the device it names, on its node,
as the first stage of every apply: addresses, a DHCP client (IPv4;
dhclient, else dhcpcd, as the unit `testudo-dhcp@<device>` or
`testudo-dhcpcd@<device>`), the MTU and whether the link is down. Only what is set is configured, and only what Testudo did
is undone: an interface that only names a zone changes nothing, and
addresses from a DHCP lease, the HA pair, WireGuard and router
advertisements stay. Switching an interface off (enabled unchecked)
undoes what Testudo did to the device. What it did is recorded in
`/var/lib/testudo/interfaces/managed.json`. Like every change this
rolls back after 60 seconds unless confirmed, which covers an address
change that cuts the console off. A device the node does not have is
skipped. The DHCP client's script sets the routes and name servers the
lease brings, as the distribution's would; `systemctl status
testudo-dhcp@eth0` and `journalctl -u testudo-dhcp@eth0` show it. The
lease is kept while Testudo restarts.

If the distribution's own network configuration (ifupdown, netplan,
NetworkManager) also manages a device, let only one of them set its
addresses.

### Bonds, bridges, VLANs, PPPoE, DHCPv6

Interfaces → Bonds, Bridges, VLANs, PPPoE and DHCPv6 create those devices
on a node; an interface of the model then gives them addresses and a
zone. Testudo only changes or removes devices it made: a device of the
same name made by the distribution is refused. PPPoE sessions run as
`testudo-pppoe@<device>` and DHCPv6 clients as `testudo-dhcpcd6@<device>`.
A DHCPv6 client can ask the provider for a prefix and give /64s of it to
LAN interfaces; a router advertisement there announces it. DHCP relay
(Services → DHCP relay) passes requests on a LAN to a central DHCP
server.

## IPsec

VPN → IPsec: an IKEv2 tunnel to a partner or a cloud VPN gateway, with a
pre-shared key. Each tunnel has a device (such as `ipsec0`); put it in a
zone under Interfaces → Configuration and allow the traffic with rules;
the remote networks are routed through it. strongSwan runs as
`testudo-ipsec.service` while there are tunnels, which stops the
distribution's own strongSwan (`strongswan-starter`, which the
package `strongswan-charon` brings enabled; only one charon can run):
disable it with `systemctl disable --now strongswan-starter` so it does
not start at boot either; `journalctl -u
testudo-ipsec` and `/var/lib/testudo/ipsec/charon.log` show the
negotiation. The VPN section shows whether each tunnel is up.

## IPS

Firewall → IPS: Suricata runs as `testudo-ips.service` while a policy
wants it, with the configuration, rules and command line Testudo writes
to `/var/lib/testudo/ips`. It inspects on while Testudo restarts or is
upgraded; Testudo takes it over when it comes back and restarts it only
when its configuration changed. Its events are in
`/var/lib/testudo/ips/eve.json`, its own log in `journalctl -u
testudo-ips`. Debian's `suricata.service` is not used: `systemctl disable
--now suricata`. Firewall → Applications drops or accepts connections by
application and server name where the IPS inspects inline; members of a
cluster copy the leader's rule sources instead of downloading them.

## Logs, SIEM and monitoring

* Logged packets (rules with "log" on, the policy's drop logging) show on
  the Firewall page and go to the log exports; they no longer go to the
  kernel log.
* Settings → Log export sends firewall, alerts, access, audit and
  configuration records to a collector as syslog (RFC 5424), CEF or JSON,
  over UDP, TCP or TLS. The Settings page shows each export's state.
* `testudo config verify` checks the hash chain of the configuration log;
  every node also checks it hourly and alerts when it breaks.
* Services → SNMP: an SNMPv3 agent (SHA-256/AES users, read-only) for the
  monitoring networks; Services → SNMP users holds the users. It answers
  on the node's own addresses, on an HA pair not on the virtual ones:
  poll each node.
* Node settings → Flow export protocol: IPFIX or NetFlow v9.

## Node settings

Thresholds, flow export and the integrations (Sentry, Guacamole,
MaxMind) are node settings of the model (Settings → Node settings): one
object for every node, and per site or per node where they differ; the
narrowest applies. An empty value is the built-in default. Whether a
node may write to the kernel stays its own switch (Settings, "allow
netops writes", or `--allow-netops-write`).

## DHCP, DNS and NTP

Services → DHCP, Router advertisements, DNS resolver, DNS records, NTP.
Each object names the interfaces it serves; the firewall opens its port on
those interfaces only. Give the interfaces their addresses in the model
(Interfaces → Configuration): the defaults (gateway, DNS and NTP server
handed to clients) are derived from them, or from the pair's virtual
address. Before the first service, stop the distribution's own units:

```sh
systemctl disable --now kea-dhcp4-server kea-dhcp6-server unbound chrony radvd systemd-timesyncd
```

Ubuntu and Debian confine chronyd, Unbound, Kea and charon with AppArmor.
The package adds what Testudo's files need to their profiles: its rules
are in `/etc/apparmor.d/testudo/`, included from each profile's
`/etc/apparmor.d/local/` file, and the profiles are reloaded on install
and removal. A refused configuration check that names a file under
`/run/testudo-svc` usually means a profile was not reloaded:
`apparmor_parser -r /etc/apparmor.d/usr.sbin.chronyd` (or the daemon's
profile) and `dmesg | grep DENIED` show it.

* **DHCP**: one scope per interface and family, with pools and
  reservations. Tick "Register client names in DNS" to make clients
  resolvable under the scope's domain (default: the resolver's local
  domain, `home.arpa`). Services → Leases lists who has which address.
  Kea runs as `testudo-kea-dhcp4.service` and `testudo-kea-dhcp6.service`
  (its log: `journalctl -u testudo-kea-dhcp4`), started, reloaded and
  stopped by Testudo; the leases are in `/var/lib/testudo/services`, and
  Kea cleans up their file hourly (kea-lfc).
* **IPv6**: a router advertisement per interface. `slaac` for plain
  networks, `managed` with a DHCPv6 scope when addresses must be handed
  out and recorded.
* **DNS**: recursive by default with DNSSEC; or forward to upstreams, over
  TLS as `9.9.9.9#dns.quad9.net`. Internal domains of a directory go into
  domain forwards. VPN clients that reach the resolver through another
  interface go into "Also answer".
* **NTP**: pools or servers to follow. The node sets its own clock
  unless "Leave the system clock alone" is on; with no source reachable it
  keeps serving its clock at stratum 10.

On an HA pair, put the scopes at the site: both nodes run DHCP
hot-standby over the sync link and the standby takes over within seconds
(port 8000/8001 on the sync link). Clients get the virtual address as
gateway, DNS and NTP server.

Logs of the daemons are in `/var/lib/testudo/services/<daemon>.log`; the
configuration in `/run/testudo-svc`.

## Monitoring

| Endpoint | Login | Use |
| --- | --- | --- |
| `/healthz` | no | liveness: the process answers |
| `/readyz` | no | readiness: the configuration is applied |
| `/metrics` | session or API token | Prometheus scrape |

Create a token for the scraper (Settings → API tokens) with read
permissions only, and scrape with `Authorization: Bearer <token>`. Worth
alerting on: `testudo_config_ready == 0`, `testudo_config_pending == 1` for
long, `testudo_cluster_quorum == 0`, `testudo_cluster_unreachable_seconds`,
`testudo_ha_daemon_up == 0`, `testudo_gateway_up == 0`,
`testudo_fabric_path_up == 0`, `testudo_lb_backend_up == 0`,
`testudo_subsystem_ok == 0`.

The audit log (Changes → Audit log) records every change, apply, rollback,
login and override with the person behind it.

## Backup and restore

```sh
umask 077; printf '%s\n' 'a long passphrase' > /root/backup-pass
testudo backup create --storage /var/lib/testudo --out /root/fw1-$(date +%F).tbk --passphrase-file /root/backup-pass
testudo backup inspect --in /root/fw1-2026-11-21.tbk --passphrase-file /root/backup-pass
```

Creating works while the service runs. Keep the archive and the passphrase
apart; the archive holds every private key of the node.

To restore onto a fresh install:

```sh
systemctl stop testudo
testudo backup restore --storage /var/lib/testudo --in fw1.tbk --passphrase-file /root/backup-pass [--force]
systemctl start testudo
```

`--force` replaces a configuration the node already has. A restored cluster
member joins its cluster again with a new token.

A cluster member's archive also holds its consensus state (`backup create`
has the daemon write a fresh snapshot first). If the whole cluster is lost,
restore one member with it and recover it as a cluster of one, with the
cluster's identity and replicated state; then join the others with fresh
tokens:

```sh
testudo backup restore --storage /var/lib/testudo --in fw1.tbk --passphrase-file /root/backup-pass --cluster
testudo cluster recover --unsafe --cluster-raft <addr>
systemctl start testudo
```

## Upgrades

1. Back up.
2. Inside a pair, upgrade the standby first, then the active node; the
   active node's restart moves the addresses once (connections survive).
   A pair that fences on the cluster's majority (`fence_on_cluster`)
   gives the addresses up while its daemon is down for longer than four
   seconds: upgrade the nodes one after the other, never together.
3. Across sites, one node at a time. A change that needs the new version
   is refused ("finish the upgrade first") until every voter runs it.

```sh
apt install ./dist/testudo_<new>_amd64.deb    # restarts the service
curl -fsk https://localhost:8443/readyz
```

## When something is broken

* **Locked out by a change**: wait 60 seconds, the change rolls back. A
  confirmed change that locks you out: log in over SSH or on the console
  port (both stay open) and revert the record in Changes → History.
* **Identity provider down**: a local user such as `testudo`, or a host
  account in `testudo-admin`. As root on the host, `testudo user passwd
  testudo` resets the password through the control socket; the new one is
  good on every member.
* **A site cut off from the cluster**: it keeps running its configuration
  read-only. An urgent local change is an emergency override
  (`POST /api/v1/cluster/override`, break-glass administrators only); it is
  kept and shown on the cluster page until someone resolves it there.
* **Quorum lost for good**: on the surviving member,
  `systemctl stop testudo`, then
  `testudo cluster recover --unsafe --cluster-raft <addr>`,
  start it, and join the others again after wiping their storage.
  Whatever the lost members agreed on and this one never received is gone.
* **The HA daemons**: `/var/lib/testudo/ha` holds the rendered
  configuration and the daemons' logs (`keepalived.log`, `conntrackd.log`),
  `/run/testudo-ha` the pid files and conntrackd's control socket
  (`conntrackd -C /var/lib/testudo/ha/conntrackd.conf -s` for statistics,
  `-i`/`-e` for the internal and external caches).
* **Logs**: `journalctl -u testudo` for Testudo and its helper.
