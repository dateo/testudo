---
type: Tutorial
title: "Networking basics for Testudo"
description: "Where to start if you are new to networking: a learning path from addresses and ports to zones, NAT and DNS, the minimum to understand every page of the console."
status: draft
tags: [learning-path, basics]
sources:
  - id: rfc1918
    resource: "https://www.rfc-editor.org/rfc/rfc1918"
    title: "RFC 1918: private address space"
  - id: rfc4291
    resource: "https://www.rfc-editor.org/rfc/rfc4291"
    title: "RFC 4291: IPv6 addressing"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Networking basics for Testudo

**Prerequisites:** none. **Time:** about two hours with the linked pages.
**At the end** you can read a firewall rule, a NAT rule, a route and a
flow and say what each does.

## 1. Addresses and prefixes

An IPv4 address is 32 bits, written `192.168.1.20`. A **prefix** such as
`/24` says how many leading bits name the network: `192.168.1.0/24` is
the 256 addresses from `.0` to `.255`. Private ranges (10/8, 172.16/12,
192.168/16) are not routed on the internet.[^rfc1918] IPv6 addresses are
128 bits (`2001:db8::10`); networks are usually /64.[^rfc4291]

*Try:* on a Linux host, `ip addr` shows each interface's addresses and
prefixes.

## 2. Layers: MAC, IP, ports

On one network segment devices talk by **MAC address**; ARP (IPv4) or
neighbour discovery (IPv6) finds the MAC for an address. Across networks,
**routers** forward by IP address. **Ports** (TCP, UDP) say which program
on a host is meant: 443 HTTPS, 53 DNS, 22 SSH.

## 3. Routing

A router looks up the destination in its table; the longest matching
prefix wins, and the default route catches the rest.
Read: [Routing, OSPF and BGP](../explanations/routing-bgp-ospf.md).

## 4. Getting an address

Read: [DHCP, router advertisements and SLAAC](../explanations/dhcp-and-slaac.md).

## 5. Names

Read: [DNS](../explanations/dns.md).

## 6. Filtering

Read in order: [Zones and policies](../explanations/zones-and-policies.md),
[Connection tracking](../explanations/connection-tracking.md),
[Network address translation](../explanations/nat.md).

## 7. Check yourself

- Why does a rule only need to match the first packet of a connection?
- A LAN client reaches the internet, but a server inside is not reachable
  from outside. Which two objects are missing?
- Which prefix is more specific, `10.0.0.0/8` or `10.1.0.0/16`?

Answers: established connections are accepted before any rule;
a DNAT rule and the filter rule that lets the sources in
([Publish a server](../how-to/publish-a-server.md)); `10.1.0.0/16`.

**Next path:** [How a packet crosses Testudo](how-a-packet-crosses-testudo.md).

# Citations

- `rfc1918`: [RFC 1918: private address space](https://www.rfc-editor.org/rfc/rfc1918)
- `rfc4291`: [RFC 4291: IPv6 addressing](https://www.rfc-editor.org/rfc/rfc4291)

[^rfc1918]: RFC 1918: private address space
[^rfc4291]: RFC 4291: IPv6 addressing
