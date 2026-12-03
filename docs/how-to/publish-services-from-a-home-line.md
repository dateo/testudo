---
type: How-to
title: "Publish services from a home line"
description: "NetBox from a home line by name, with a valid certificate, behind the firewall and its policies: dynamic DNS, the proxy, the certificate and the rules, end to end."
status: draft
tags: [dynamic-dns, load-balancing, https, acme]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: ddns
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/dynamicdns.go"
    title: "The dynamic DNS loop"
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "The load-balancer renderer"
timestamp: "2026-11-28T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T12:00:00Z }
---

# Publish services from a home line

The example: NetBox runs at `192.168.1.10:8000` at home; it is to be
reached as `https://netbox.example.org` with a valid certificate, only from
Germany and Austria, although the line's address changes.

Needs [Traefik](../technologies/daemons/traefik.md) installed on the node,
an interface of the WAN zone that gets its address by DHCP or PPPoE, and
an account at a DNS provider (any dyndns2 provider, DuckDNS, Cloudflare,
deSEC, or one's own DNS server with TSIG).

## Before you start

- **CGNAT.** If the WAN address is in `100.64.0.0/10`, the line is behind
  the carrier's NAT and no name reaches it. Ask the provider for a public
  IPv4 address (or publish over IPv6). The wizard says so.
- **Port 80.** Let's Encrypt's HTTP-01 check comes in on port 80. If the
  provider blocks it, or for a wildcard, take DNS-01 (Cloudflare, deSEC,
  RFC 2136, DuckDNS).

## With the wizard

Start **Publish from a home line** from Network › DNS › Dynamic DNS or the
search (Ctrl K).[^wizards]

1. **Service:** name `netbox`, server `192.168.1.10:8000`.
2. **Public name:** the WAN zone; *A new dynamic DNS entry*; name
   `netbox.example.org`; provider (for example Cloudflare with the zone
   `example.org`, or a dyndns2 provider from the presets); the token or
   account and password.
3. **Certificate:** DNS-01 when the provider offers it, else HTTP-01; the
   e-mail for Let's Encrypt.
4. **Who may:** *Only from some countries*: `DE, AT`.
5. **Checks:** all green, or a warning you understand.
6. **Review**, then **Create and apply**, and confirm within 60 s once the
   site works.

## What happens then

1. The dynamic DNS entry publishes the line's address within a minute
   (Network › DNS › Dynamic DNS, column **Published**).[^ddns]
2. The proxy starts serving `netbox.example.org` on 443 of the WAN zone
   and orders the certificate.[^lbrender]
3. When the line gets a new address, the entry updates the name within two
   minutes; the proxy listens on every address of the zone, so nothing
   else changes.

## Check it

- `dig +short netbox.example.org` answers the line's current address.
- `curl -v https://netbox.example.org/` from outside shows Let's Encrypt's
  certificate; from inside the same works (the proxy answers on the
  firewall's address).
- Not working: [My name points at the old address](../faq/my-name-points-at-the-old-address.md)
  and the sheet of the certificate.

## A port forward instead

A service that is not HTTP (SSH, a game server): the
[Port forward](../features/wizards/port-forward.md) wizard. On a DHCP or
PPPoE line it names the interface and no address, with NAT reflection, so
the forward follows the address too
([Why does my forward not work from inside?](../faq/why-does-my-forward-not-work-from-inside.md)).

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `ddns`: [The dynamic DNS loop](https://github.com/dateo/testudo/blob/main/internal/engine/dynamicdns.go)
- `lbrender`: [The load-balancer renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)

[^wizards]: The wizards
[^ddns]: The dynamic DNS loop
[^lbrender]: The load-balancer renderer
