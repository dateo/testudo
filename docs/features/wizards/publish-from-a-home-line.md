---
type: Feature
title: "Wizard: Publish from a home line"
description: "A service on HTTPS by name from a line whose address changes: the dynamic DNS entry for the name, the proxy, the certificate and who may reach it, in one change set."
status: draft
tags: [console, wizard, dynamic-dns]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: spec
    resource: "https://github.com/dateo/testudo/blob/main/tests/e2e/specs/publish-home.spec.mjs"
    title: "The browser test of the wizard"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0035-dynamic-dns.md"
    title: "ADR 0035, DD7"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Wizard: Publish from a home line

A service on HTTPS by name from a line whose address changes (a home line,
DSL, LTE): the [dynamic DNS](../network/dynamic-dns.md) entry that keeps
the name pointed at the line, the proxy, the certificate and who may reach
it, as one change set.[^adr] For a line with a fixed address use
[Publish a web service](publish-web-service.md).

# How it works

1. Start it from Network › DNS › Dynamic DNS, Load balancing, or the
   search (Ctrl K).
2. **Service:** a name and the server inside (`192.168.1.10:8000`).
3. **Public name:** the zone of the line (first offered: the zone with
   an interface that gets its address by DHCP or PPPoE), and an existing dynamic DNS
   entry or a new one: its provider, the update URL (dyndns2 presets),
   the zone (Cloudflare, deSEC, RFC 2136), and a credential, existing or
   entered here (stored in the node's secret store with the change, never
   shown again).
4. **Certificate:** HTTP-01 (port 80 of the line), or DNS-01 through the
   DNS provider when it can set TXT records (Cloudflare, deSEC, RFC 2136,
   DuckDNS), and the e-mail for Let's Encrypt.
5. **Who may:** everyone, some countries, or a list (an
   [fqdn alias](../objects/dynamic-lists.md) or another).
6. **Checks**, before it offers to apply:[^wizards]

   | Check | When it fails |
   | --- | --- |
   | The zone's interface gets its address by DHCP or PPPoE | Blocks: use Publish a web service |
   | The line's address is not carrier-grade NAT (100.64.0.0/10) | Warns: a public name cannot reach the line |
   | HTTP-01: no port forward takes port 80 or 443 of the zone; the line must let port 80 in | Blocks when a forward takes it; warns about providers that block port 80 |
   | DNS-01: the provider can set the TXT record | Blocks for dyndns2 |

7. **Review**, create and apply: one change, confirmed like any other.

# What it makes

- a [credential](../../model/credential.md) and a
  [dynamic DNS entry](../../model/dynamic_dns.md) on the line's interface,
  when new;
- the [HTTPS service](../../model/lb_service.md) on port 443 of the zone with
  no address (it follows the line), or the one the proxy already has on
  port 443, whatever its zone (the proxy listens on every address, so
  there is one per port); with HTTP-01 also the HTTP service on port 80,
  likewise;
- a [certificate](../../model/certificate.md) from Let's Encrypt for the name;
  with DNS-01 it names the entry in **DNS from**;
- a [backend pool](../../model/lb_backend_pool.md) and a
  [router](../../model/lb_router.md) for the name;
- with countries a GeoIP [alias](../../model/alias.md);
- the [filter rules](../../model/filter_rule.md): 443 from whoever may reach
  it, and with HTTP-01 port 80 from everyone (Let's Encrypt checks from
  places of its own choosing).

The browser test walks the NetBox example and reads the change set.[^spec]

# Permissions

Creating each of them: `services.dynamic_dns`, `objects.credential`,
`pki.certificate`, the load balancer's kinds, `firewall.alias` and
`firewall.filter_rule`. A user without them does not see the wizard.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `spec`: [The browser test of the wizard](https://github.com/dateo/testudo/blob/main/tests/e2e/specs/publish-home.spec.mjs)
- `adr`: [ADR 0035, DD7](https://github.com/dateo/testudo/blob/main/docs/decisions/0035-dynamic-dns.md)

[^wizards]: The wizards
[^spec]: The browser test of the wizard
[^adr]: ADR 0035, DD7
