---
type: Reference
title: "Phase 20: the IPS on its own, application rules, early drop, the SYN proxy"
description: "Follow-ups of phases 17 and 18, and what they left open."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T01:45:22Z"
generated: { by: docs-agent/1, at: 2026-11-22T01:45:22Z }
---

# Phase 20: the IPS on its own, application rules, early drop, the SYN proxy

Follow-ups of phases 17 and 18, and what they left open.

## Suricata as its own unit

Under systemd Suricata runs as `testudo-ips.service`, no longer under the
privileged helper: it inspects on while Testudo restarts or is upgraded.

* Testudo writes the configuration, the rules and the command line under
  `/var/lib/testudo/ips`; the command line (the queues, or `--af-packet`)
  goes into `suricata.env`, which the unit reads. The helper writes it
  from the request it checked; each argument is one plain word.
* When Testudo comes back it takes the running Suricata over: the same
  configuration keeps it running, a changed command line restarts it, and
  only the datasets and rules that changed while Testudo was away are
  loaded over the command socket.
* A reload (the event log is rotated at 64 MiB) is a SIGHUP, not a
  restart.
* Without systemd (containers, tests) the helper runs Suricata as before.

## The leader's copy of rule sources

Rule sources are fetched once per cluster, like intelligence sources: the
leader downloads them, the other members copy its file by hash over the
member API (`GET /cluster/v1/ips-rules/{id}`, compressed on the way). A
copy that is not what the leader said is refused and the last one kept;
a member that leads asks the source itself. A cluster of twenty members
asks Emerging Threats once a day, not twenty times.

## Application rules

`app_rule` accepts or drops connections by what the IPS recognises on
them:

* `applications`: Suricata's names of application protocols (`tls`,
  `http`, `quic`, `ssh`, `smb`, `rdp`, `bittorrent-dht` and the others it
  detects), whatever port they use.
* `server_names`: `example.com` matches it and its subdomains,
  `*.example.com` only the subdomains; looked for in TLS and QUIC server
  names and HTTP hosts.
* `source`, `destination`: aliases of addresses and networks. Host and
  network aliases go into the rule; a side with aliases filled at run time
  (URL tables, intelligence, GeoIP, users) becomes an address set: a
  category of Suricata's IP reputation (`categories.txt`,
  `reputation.list`), networks included. New content of the aliases is
  written there and loaded with the rules, without a restart. Up to 59
  such sets.

They become Suricata rules (`apps.rules`, a change is loaded without a
restart) and run where the node's IPS inspects the traffic:

* An accept wins over a drop, whatever their order: block an application
  or a domain broadly, accept exceptions. The connection an accept matches
  skips the IPS's other rules too.
* In detection mode (`ids`) a drop alerts instead.
* A node without an IPS policy ignores them; the traffic has to pass
  through Suricata's queue (the policy's zones).
* What is dropped shows as an IPS alert naming the rule.

## Early drop by port and rate

An early-drop filter can now drop, besides its aliases' networks:

* `tcp_ports`, `udp_ports`: packets to these destination ports, before
  connection tracking. Only ports nothing behind the interfaces uses: a
  reply to a client whose port happens to be listed is dropped too.
* `udp_source_ports`: packets from these ports, the services reflection
  floods come from (memcached 11211, chargen 19, SSDP 1900). Never 53 or
  123 while the node or its clients ask DNS or NTP servers outside.
* `syn_rate`: TCP connection attempts (SYN without ACK) one source may make
  a second; one source is an IPv4 address or an IPv6 /64. The rest of that
  second is dropped. Sources are counted in least-recently-used tables of
  65,536 each.

The node's filters work together: one program on all their interfaces,
the union of their ports and the strictest rate. The program reads one
VLAN tag, IPv4 with options, and IPv6 with up to four extension headers
(hop-by-hop, routing, destination options, fragment, authentication);
fragments after the first carry no ports and pass, as does ESP. Drops are
counted by reason (`lists`, `ports`, `syn`) and shown in the console.

A per-source rate stops floods from real addresses. Against a flood from
spoofed addresses every source is new and under the rate; that is the job
of the SYN proxy.

## The SYN proxy

An accept rule over tcp with destination addresses and ports can have the
firewall answer connection attempts itself (`syn_proxy`, nftables'
`synproxy`): a SYN cookie goes back, and only a client that completes the
handshake gets a connection to the server. A flood from spoofed addresses
fills neither the server's backlog nor the connection table.

* In the chain before connection tracking (`untracked`, priority raw) the
  rule's connection attempts are not tracked; ahead of the stateful lines
  they and the handshakes' last packets go to the proxy. The raw chain
  runs before routing, so it matches the source zone, the addresses and
  the ports, and the rule has to name its destinations by address.
* The proxy offers an MSS of 1460 (IPv4) or 1440 (IPv6), window scale 7,
  timestamps and SACK.
* Connection tracking must not pick up TCP connections it did not see
  begin (`nf_conntrack_tcp_loose=0`), or the handshake's last packet never
  reaches the proxy. The packet filter sets it while a rule uses the proxy
  and sets it back when none does, if it was the one that changed it (it
  remembers that in the configuration directory). Through the privileged
  helper, which changes only the settings on its list.
* What the proxy answers counts for the rule.
* Proxied connections are offloaded like others.

## Tests

* Unit: Suricata as its unit (the environment file, a changed command line
  restarts it, an unchanged one keeps it, a reload is a SIGHUP, bad
  arguments never reach systemctl); a running Suricata is taken over; the
  rule store takes the leader's copy, refuses a damaged one and asks the
  source when it leads; the application rules as Suricata rules and their
  aliases; the early-drop ports and rate of several filters.
* In process (a real cluster of three): a member gets the leader's rules
  compressed and by hash, a current copy is not sent again, nobody outside
  the cluster gets them.
* Real kernel: Suricata drops HTTP and TLS to a blocked name and its
  subdomains, accepts the excepted subdomain and other names, and drops a
  name for the networks of a URL table, then not for its new content,
  without a restart; the early-drop program passes the verifier, drops a
  listed destination port and source port, finds a port behind an IPv6
  destination options header, holds a source to three connection attempts
  a second in IPv4 and IPv6 while another source connects; through the
  daemon, a filter of the model drops a listed port and reports the drops
  by reason; the SYN proxy answers for a server (IPv4 and IPv6, offloaded),
  a closed port is accepted and then reset where without it it is refused,
  and connection tracking's pickup goes off and back on with it.
* Unit: the SYN proxy's lines (untracked before routing, the proxy ahead
  of the stateful lines) and the rules it refuses; the kernel settings
  outside the list are refused.

## Open

* The SYN proxy's MSS for links with a smaller MTU (PPPoE, tunnels) as an
  option of the rule.
* More than 59 address sets of application rules (one category per set is
  Suricata's limit).
