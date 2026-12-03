---
type: Technology
title: "dnsmasq"
description: "Used only as a DHCP relay, for networks whose DHCP server is elsewhere."
tech: deb:dnsmasq-base
status: draft
tags: [dhcp, relay]
sources:
  - id: relay
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcrender/relay.go"
    title: "The relay renderer"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# dnsmasq

dnsmasq is a small DNS forwarder and DHCP server. Testudo uses neither: it uses dnsmasq's DHCP relay.

## Why Testudo uses it

A relay forwards DHCP broadcasts from one network to a server on another. dnsmasq does it with a few lines of configuration and is in every distribution.

## How Testudo uses it

The services renderer writes `dnsmasq-relay.conf` with `port=0`, which turns DNS off, and only `dhcp-relay` lines.[^relay] The stage checks it with `dnsmasq --test`.

## Debugging

- `dnsmasq --test -C /run/testudo-svc/dnsmasq-relay.conf` repeats the check.
- `tcpdump -ni any port 67` on the relay shows the request arriving and leaving towards the server.

## Upstream

- [dnsmasq](https://thekelleys.org.uk/dnsmasq/doc.html)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `dnsmasq-base` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Recommends)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `relay`: [The relay renderer](https://github.com/dateo/testudo/blob/main/internal/svcrender/relay.go)

[^relay]: The relay renderer
