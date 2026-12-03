---
type: Architecture Decision
title: "ADR: dynamic DNS, and services that follow a changing address"
description: "How Testudo keeps names pointed at a WAN address that changes (dynamic DNS), and how NAT, rules, the load balancer, certificates and WireGuard keep working when it does."
status: draft
tags: [dns, dynamic-dns, nat, load-balancing, acme]
timestamp: "2026-11-28T09:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-28T09:00:00Z }
---

# ADR: dynamic DNS, and services that follow a changing address

Status: **accepted 2026-11-28** with the recommended answers to Q1–Q6,
Q1 extended by a **custom provider** (DD1), and Q7 answered with a **new
wizard "Publish from a home line"** (DD7).

## Why

Not every site has a fixed address. A home line, a small office on DSL
or LTE, or a temporary line at an event gets its WAN address by DHCP or
PPPoE, and it changes. The example that prompted this: publishing NetBox
and one or two more tools from a home line, by name, with valid
certificates, behind the firewall and its policies.

For that, three things have to hold whatever the address is:

1. **The name points at the current address** (dynamic DNS).
2. **Everything that uses the address follows it**: port forwards,
   their reflection from inside, rules, the load balancer, certificates.
3. **Rules can name peers that have changing addresses themselves**
   (a phone, another home line) by their names.

## Audit: what Testudo does today

| Area | Today | With a changing WAN address |
| --- | --- | --- |
| Dynamic DNS | Absent. `docs/references/audits/gap-analysis.md` lists "external DDNS" as absent | The name goes stale at the first change |
| Port forward (`nat_rule` dnat) | `destination` is a literal address; empty matches any address on the rule's interface or zone (`internal/fwrender/render.go:1559`) | Works **if** `destination` is empty and the rule names the WAN interface. The wizard writes the external address when one is typed (`wizards.js:222`) |
| NAT reflection (reach the forward from inside by its public name) | Rendered only when `destination` is set (`render.go:1561`) | **Breaks**: with an empty destination there is no reflection, with a literal one it goes stale |
| Filter rules to the firewall itself | Zones (This firewall), not addresses | Follow already |
| Load balancer (`lb_service`) | `address` empty = every address in the zone (`entities.go:737`); routers match host names (`lb_router.hosts`) | Follow already, once the names resolve to the line |
| Certificates (ACME) | HTTP-01 and TLS-ALPN-01 work through the proxy; DNS-01 takes a provider code and **credentials from the proxy's environment** (`entities.go:694`, `lbrender/render.go:444`), which the model cannot set | HTTP-01 works once the name points at the line and port 80 is open. A line that blocks port 80, or a wildcard, needs DNS-01, which is not usable from the model |
| Aliases (`alias.type`) | `host network port url_table geoip identity intel`; no DNS names | A rule cannot say "SSH from my phone's name" |
| WireGuard peers | `endpoint` takes a host name (`hostport`); the kernel resolves it once | A peer whose address changes is lost until reloaded |

## Decisions

### DD1. A model kind `dynamic_dns`

One object per name set and provider, under Network › DNS (tab "Dynamic
DNS"), perm `services.dynamic_dns`, `ai=read+propose`, risk `medium` (it
decides where a name points, not what is allowed). Fields, each with the
full annotation set (`doc`, `sensitive`, `perm`, `audit`, `ai`):

| Field | Meaning |
| --- | --- |
| `enabled` | A disabled entry is never updated |
| `provider` | `dyndns2` (the common update protocol: many providers), `duckdns`, `cloudflare`, `desec`, `rfc2136` (one's own DNS server with TSIG), or `custom` (below) |
| `server` | For `dyndns2`: the provider's update URL (presets per known provider); for `rfc2136`: the server and port |
| `zone` | For `cloudflare`, `desec`, `rfc2136`: the zone the names are in |
| `hostnames` | The names to keep pointed (FQDNs, at most 16) |
| `credential` | A `credential` object (the token, password or TSIG secret stays in the secret store; never in the model, logs or audit) |
| `address_from` | `interface` (the WAN interface's address, default) or `lookup` (the address the outside sees, for a firewall behind a router or CGNAT) |
| `interface` | With `interface`: which one |
| `lookup_url` | With `lookup`: an HTTPS URL that answers the caller's address (no preset: nothing is asked of the internet unless configured) |
| `family` | `ipv4`, `ipv6` or `both` (A and AAAA) |
| `ttl` | For providers that take one (Cloudflare, deSEC, RFC 2136) |
| `refresh` | Update even when unchanged after this long (default 24 h; providers delete names that never update) |

**The custom provider** covers any service with an HTTP update API:
`custom_method` (GET, POST, PUT, PATCH), `custom_url` (HTTPS; HTTP only to
a private address), `custom_headers` and `custom_body`, each a template
with the placeholders `{hostname}`, `{ipv4}`, `{ipv6}`, `{ip}`, `{username}`
and `{secret}` (the last two from the credential, substituted only into
the request, never logged or audited), and `custom_success` (the HTTP
codes, and optionally a regular expression the answer must match) and
`custom_stop` (a regular expression whose match means do not retry). The
templates are validated when the object is saved (known placeholders,
`{secret}` not in the URL's query when the URL is HTTP).

### DD2. The update loop in the engine

No kernel stage: an engine loop (pure Go, no shell-out) that:

- checks the address of each enabled entry every 60 s (interface: from
  the live addresses netops reports; lookup: at most every 5 min);
- updates the provider only when the address changed or `refresh` is due,
  and once more after a change of the entry itself;
- keeps the last published address, the provider's answer and the time
  in SQLite (`dynamic_dns_state`), so a restart does not update again;
- backs off on errors (1, 2, 5, 10, 30 min) and **stops** on answers that
  say "do not retry" (`badauth`, `nohost`, `abuse`, HTTP 401/403) until
  the entry or its credential changes;
- on an HA pair: only the node that holds the interface's address updates
  (as ACME in ADR 0019); the partner shows the state read-only.

Every update is audited (entry, names, old and new address, the
provider's answer), never the credential.

### DD3. State, health and alerts

- The entry's row and sheet show the published address, the current one,
  the last update, the provider's answer and the next refresh.
- System › Health gets the subsystem `dynamic-dns`.
- Alerts: WARN after two failed updates; ERROR while the published
  address differs from the current one for more than 15 min or the loop
  stopped on a do-not-retry answer.
- The assistant: a read tool `dynamic_dns_state`, and the kind in the
  navigation catalogue (generated) and the documentation.

### DD4. Port forwards and reflection follow the address

- The port-forward wizard leaves `destination` empty and names the WAN
  interface when the interface takes its address by DHCP or PPPoE.
- **Reflection without a literal destination**: rendered as "a packet
  from inside to an address of this node on the forward's port" (nft
  `fib daddr type local`, narrowed to the forward's port and protocol),
  so it follows every address change without a reload. A rule with a
  literal destination keeps today's rendering.
- Golden-file tests for both; a real-kernel test (netns) that changes the
  WAN address and reaches the forward from inside before and after.

### DD5. Names in rules: alias type `fqdn`

- `alias.type = fqdn` with `entries` as DNS names.
- The engine resolves them (honouring the TTL, at least 60 s, at most
  1 h), and keeps them in named nftables sets updated in place (no
  ruleset reload, no commit-confirm: the set's contents are live data,
  the alias is the configuration).
- A name that does not resolve keeps its last addresses for 24 h, then
  empties, with a WARN.
- WireGuard peers whose `endpoint` is a name are re-resolved the same way,
  and the endpoint is set again when the address changes.

### DD6. Certificates for names on a home line: DNS-01 from the model

- A `certificate` with `challenge: dns-01` may name a `dynamic_dns` entry
  (`dns_from`) instead of `dns_provider`. Its provider and credential
  become the proxy's DNS-01 provider (Cloudflare, deSEC, RFC 2136; not
  `dyndns2` and DuckDNS for anything but their own TXT support, see Q5).
- The credential is handed to the proxy as an environment file the proxy
  reads, written by the privileged helper (mode 0600), never in the
  rendered configuration or the logs.
- This makes wildcards and lines with port 80 closed work.

### DD7. The wizard "Publish from a home line"

A new wizard **Publish from a home line** (beside "Publish a web
service", which stays as it is for fixed addresses): it offers (or creates) the
`dynamic_dns` entry for the name, uses the load balancer on the WAN zone
with an empty address, a router for the name to the backend (NetBox at
`192.168.1.10:8000`), an ACME certificate (HTTP-01, or DNS-01 when the
entry's provider supports it), and the filter rule that admits 80 and 443
to the firewall. One change set; commit-confirm as always.

### DD8. Documentation and tests

- OKF concepts: `features/network/dynamic-dns.md` (what it does, the
  providers, the HA behaviour), `how-to/publish-services-from-a-home-line.md`
  (the NetBox example end to end), the providers under `technologies/`,
  and the generated model reference (annotations at 100 %); the FAQ
  "Why does my forward not work from inside?" (reflection).
- Tests: each provider client against a recorded fake (the exact request:
  URL, auth scheme, body), the loop (a change makes one update, no change
  none, refresh, back-off, the stop answers, HA), the renderer's golden
  files (reflection, fqdn sets), a real-kernel test, browser specs for the
  kind and its state, the assistant's scenarios for the new kind, and a
  lab suite: a fake dyndns2 server in the Testudo segment, and the PPPoE
  line `tdo-isp` changing its address.

## Questions for approval

1. **Providers in the first release**: `dyndns2` (generic: No-IP, Dynu,
   Strato, OVH DynHost, FreeDNS and others), DuckDNS, Cloudflare, deSEC,
   RFC 2136 *(recommended)*. Hetzner DNS, INWX, Route 53, Gandi, Porkbun
   later, or now?
2. **Address source**: interface by default, `lookup` for a firewall
   behind a router or CGNAT, with **no preset lookup service** (offline
   first; the operator names one) *(recommended)*?
3. **HA**: only the node holding the address updates *(recommended)*?
4. **Names in rules and WireGuard endpoints** (DD5) in this round
   *(recommended)*, or later?
5. **DNS-01 from the model** (DD6) for Cloudflare, deSEC and RFC 2136 in
   this round *(recommended)*? DuckDNS supports TXT records too; include?
6. **Reflection without a literal destination** (DD4): it changes the
   rendering of forwards that have reflection and no destination (today
   they get none) *(recommended)*?
7. **Wizard**: extend "Publish a web service" *(recommended)*, or a new
   wizard "Publish from a home line"?

## As built

### (a) The kind, the providers, the loop, state, health and alerts

- **Kind** `dynamic_dns` (`internal/model/dynamicdns.go`), Network › DNS ›
  Dynamic DNS, perm `services.dynamic_dns` with the operational action
  `dynamic_dns.update` ("Update now"; `services:write` brings it). Field
  groups: `provider`, `names`, `address`, `custom`. Beyond DD1:
  - `tsig_algorithm` (RFC 2136; empty is hmac-sha256). The TSIG key is a
    `basic` credential: user name = key name, value = base64 secret.
  - `custom_success` holds the codes only; the regular expression the
    answer must match is its own field, `custom_success_match`.
  - `server` is also an alternative API base for cloudflare, desec and
    duckdns (a test, a proxy, the lab's fake).
  - `lookup_url` may be plain HTTP to a private address (the upstream
    router), like `custom_url`.
- **Providers** in `internal/ddns`: dyndns2, duckdns, cloudflare, desec,
  rfc2136 (miekg/dns, TSIG) and custom. dyndns2 presets are data
  (`internal/ddns/presets.json`, replaced on a node by
  `<storage>/dynamic-dns-presets.json`), served at
  `GET /api/v1/dynamic-dns/presets`. Every answer passes `ddns.Redact`
  (the secret and the user name, raw and URL-escaped); a failed request's
  error never carries its URL (DuckDNS has the token in it).
- **Loop**: `ddns.Runner` decides (pure, tested with a fake clock),
  `internal/engine/dynamicdns.go` wires it to the node: every 60 s and on
  every model change; fingerprint = the entry without who/when, plus the
  credential object (its `set_at`), so a new value resumes a stopped
  entry. State in SQLite `dynamic_dns_state` (JSON per entry). HA holder =
  not in an enabled pair, or holding the pair's addresses
  (`Engine.pairRole`).
- **State and health**: `GET /api/v1/runtime` → `dynamic_dns`; the list's
  column **Published**, the sheet's card "On this node" with **Update
  now** (`POST /api/v1/dynamic-dns/{id}/update`, 409 on the partner);
  subsystem `dynamic-dns`; alerts with source `dynamic-dns`. An entry never
  published counts as "differs" too: ERROR after 15 minutes without a
  successful update.

### (b) Reflection and the port-forward wizard

- `fwrender`: a forward with reflection and no `destination` gets
  `iifname != <its zone, or its interface> fib daddr type local
  <family> daddr != { <own inside addresses> } <proto> th dport <port>
  dnat …` and the masquerade towards the target that reflection always had.
  Beyond DD4: the node's own **configured** inside addresses are left out,
  so a connection to the firewall itself on that port (its console, its
  SSH) stays the firewall's; an inside interface that takes its address
  by DHCP is not known to the renderer and not left out. Reflection now
  also works for a forward that names an interface but no zone. A forward
  with a literal destination renders as before. Golden: `site.nft`
  (rule `publish-home`).
- Real kernel: `fwstage.TestNetnsForwardFollowsTheWANAddress` reaches a
  forward from outside and inside, changes the WAN address, reaches it
  again by the new one and not the old one, and checks the loaded table
  did not change.
- Wizard: the zone's interface with `dhcp` or a PPPoE link's device makes
  the forward name that interface and no address (a typed address is
  refused with the reason); **From inside too** sets `reflection`
  (default yes).

### (c) Names in rules, and WireGuard endpoints

- `alias.type = fqdn`: entries are DNS names (no wildcards, no
  addresses). The renderer treats it as a run-time alias (named sets
  `a4_…`/`a6_…`, golden `site.nft`); `internal/namewatch` asks each name
  again by its TTL, clamped to 1 minute–1 hour, keeps the last addresses
  for 24 h of failures, then empties them with a WARN (source `aliases`).
  The engine (`internal/engine/fqdn.go`) puts the addresses into the
  run-time elements; `fwstage` loads a change of set content only (flush
  and add elements in one transaction): no reload, no commit-confirm, the
  rules keep their handles and counters
  (`fwstage.TestNetnsFQDNSetUpdatedInPlace`).
- WireGuard: the same watcher resolves peer endpoints that are names;
  `wgstage` puts the address into the sync spec (`WGPeerSpec.Resolved`),
  so a new address is a new artifact that `Refresh` applies without a
  model change. The privileged sync sets the endpoint again only when the
  kernel's differs and the peer has had no handshake for 135 s (longer
  than a rekey), so a live session that roamed is not moved
  (`netops.TestStaleEndpoint`).

### (d) DNS-01 from the model

- `certificate.dns_from` (ref role `validates_with`); a DNS-01 certificate
  takes either it or `dns_provider`, not both (`Certificate.Rules`). The
  tag `required_if=Challenge dns-01` on `dns_provider` went into that rule.
- `lbrender`: the entry's provider maps to the proxy's code (cloudflare,
  desec, rfc2136, duckdns; dyndns2 and custom are refused) and a resolver
  of its own, `acme-dns-01-<code>`. A certificate with a provider code
  keeps the resolver `acme-dns-01` it had, so nothing Traefik stored is
  lost. `Result.Env` names lego's variables and where each comes from
  (a literal, or a credential's value or user name), never a value. Two
  entries of one provider with different settings are refused: one
  process holds one set per provider.
- `lbstage` fills the values (`Stage.Credential`), hands them to the
  privileged side with `ProxyControlEnv`, and restarts the proxy when
  their digest changes. The privileged side writes `traefik.env` (0600,
  `KEY=value`, no newlines) and starts Traefik with it; the helper's audit
  row for the request names the variables only.

### (e) The wizard "Publish from a home line"

- `wizards.js` `publishHome`: steps Service, Public name (an existing
  entry or a new one with its credential, the value going into the change
  set and the secret store with it), Certificate (DNS-01 only offered for
  providers that can set TXT records), Who may (everyone, countries as a
  GeoIP alias, or a list), Checks, Review. The checks block when the
  zone has no DHCP/PPPoE interface, when DNS-01 is chosen for a provider
  that cannot, and when a port forward takes 80/443 of the zone for
  HTTP-01; they warn about CGNAT (from the node's live addresses) and
  about lines that block port 80.
- One change set: the credential and entry when new, the HTTPS service on
  the zone with no address (an existing one is reused) and with HTTP-01
  the HTTP one on 80, the certificate (DNS-01 names the entry in
  `dns_from`), pool, router, the GeoIP alias, and the filter rules: 443
  from whoever may reach it and, with HTTP-01, 80 from everyone, so a
  country restriction cannot make Let's Encrypt's check fail.
- Browser test `tests/e2e/specs/publish-home.spec.mjs`. The console under
  test runs no proxy, so the review's plan is refused by the load-balancer
  stage's check; the test reads the wizard's change set through the API
  instead of applying it.

### (f) The assistant

- Read tool `dynamic_dns_state` (`internal/assistant/reads.go`): resource
  `services.dynamic_dns`, action `view`, sensitivity `none`, risk `low`.
  It shows only the entries the person may see (`DecideAI`), each passed
  through `model.Redact(…, ForAI, …)`, with the node's state from
  `Reads.DynamicDNS`. The A2UI catalog has no evidence kind for it, so an
  entry is **object** evidence (`obj:<id>`), which opens its sheet.
- Routing: questions about a name that does not follow the line ("points
  at the old address", "dyndns not updating", "IP changed") get the new
  intent `troubleshoot-names` first, then the documentation, then the core
  checks; how-to and what-is questions about dynamic DNS still go to the
  documentation.
- Scenarios: `trb-031`–`trb-034` (state, refusal without the
  permission, the forward without reflection), `nav-042`–`nav-044`,
  `docs-051`–`docs-055` on the fixture `home-line`; the kind is in the
  generated navigation catalogue.

### (g) The lab

In 950-flux (genesis test), branch `feat/scan-lab-tdo-ddns`: a fake dyndns2
provider on tdo-rtr (`ddns_fake` in `labconf/device.sh`, with dnsmasq for
`ddns.lab.test`), a per-node address override on tdo-isp's PPPoE servers,
the model's entry, forwards and fqdn alias, and `testudo/ddnstest.sh`
(update after the change, quiet while unchanged, reflection, the fqdn
rule, the stop on badauth, the failover's new holder). It needs a
testudo-vm built from this branch: the running image does not know the
new kind.

### Found in the lab

- **"Update now" stays on the member it was sent to.** A member that does
  not lead passes writes on to the leader; "Update now" acts on this
  member's runner and address, which the leader may not hold, so it is
  in `localOnly` (`internal/web/config.go`). On the pair, the request to the
  active tdo2 had reached the leader tdo1, which refused it.
- **Reflection leaves out the pair's virtual addresses** inside, as it
  leaves out the node's own: an inside client connecting to a virtual
  address on the forwarded port (the proxy on 443, say) stays with the
  firewall. A virtual address in the network of the forward's own
  interfaces stays in.
- **A name may end in a dot, and dyndns2 sends it as written.** A real
  dyndns2 service (dyndns.exanio.cloud) answered `403 Unauthorized to
  update this DNS entry` to `hostname=testudo.nzeumer.dyndns.exanio.cloud`
  and `good` to the same name with its trailing dot. Host names take the
  rule `dnsname` (a name, optionally `*.` in front and a dot at the end);
  dyndns2 and custom send each name as written, the zone providers
  without the dot.
- **The custom provider has `{basic}`**: the credential as HTTP basic
  authentication (base64 of `username:secret`), for `Authorization: Basic
  {basic}`; a service such as dyndns.exanio.cloud is driven like `curl -u`.
  It is redacted from answers like `{secret}`.
- **DNS-01 by RFC 2136 checks on the entry's server.** The lab's zone
  `home.lab.test` lives on a private BIND; the proxy looked for its SOA
  through the node's resolver (public DNS) and gave up (`could not find
  the start of authority … NXDOMAIN`). The certificate's resolver now
  names the entry's server for the zone lookup and the propagation
  check. The proxy then still asked the zone's NS hosts, resolving
  `ns.home.lab.test` through the node's resolver (`no such host`): an
  rfc2136 resolver skips that check (`disableANSChecks`) and waits 30 s
  for secondaries instead; the entry's server is the zone's primary.
- A port forward's connections are accepted by the defaults (`ct status
  dnat accept`), so a filter rule naming an fqdn alias decides routed
  traffic, not forwarded traffic; the lab suite tests it on routed traffic.
