---
type: Architecture Decision
title: "ADR: privileged access by name"
description: "How a just-in-time grant opens a resource that users reach by DNS name: names on resources, a virtual address per resource, the VPN interface's resolver, https resources behind the proxy, and grants that follow what a name resolves to."
status: stable
tags: [pam, access, dns, wireguard, firewall, proxy]
timestamp: "2026-11-30T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-30T12:00:00Z }
---

# ADR: privileged access by name

Status: **accepted 2026-11-30** with the recommended answers to Q1–Q4 and
Q6, Q5 answered with **exposure configurable per resource** (DA4), and Q7
with **lookup-driven grants in this round** (DA5). The virtual address
pool is configurable (DA2); there are no per-user DNS views, and the
resolver that already answers on the VPN interface serves the names (DA3).

## Why

People do not reach a database at `10.20.4.17`; they reach
`db1.corp.example`. Access in Testudo knows only addresses. A grant for a
resource whose address changes stops working, a name with several
addresses cannot be granted at all, two sites that use the same private
network cannot both be resources, and a web application behind a shared
address can only be granted at the network layer, together with
everything else on that address.

Two reference projects solve this differently:

* **Tailscale**: MagicDNS answers names inside the tailnet, *split DNS*
  sends chosen domains to chosen servers, *app connectors* follow
  what a domain resolves to and route it, and *4via6* gives overlapping
  site networks unique addresses.
* **Pangolin**: resources are reached by subdomain through a Traefik
  proxy that authenticates the user. WireGuard only connects the
  sites; browser applications need no VPN client.

Testudo has most of the parts already. This ADR puts them together for
access.

## Audit: what Testudo does today

| Area | Today | Gap |
| --- | --- | --- |
| Resource (`access_resource`) | `target` is `cidr_or_ip` only; `type` is `network ssh rdp` (`internal/model/entities.go:847`) | No names; no `https` although `internal/pam/pam.go:40` defines `KindHTTPS` |
| Enforcement | A grant renders `forward accept` from the user's peers to `target` (`internal/fwrender/render.go:1908`) | Follows no change of the address |
| Session kill, usage, capture | Conntrack queries and the pcap filter take one CIDR (`pam.go:456`, `pam.go:538`, `pam.go:680`) | Nothing for a set of addresses |
| Names that change | `namewatch` re-resolves by TTL (1 min to 1 h); `fqdn` aliases are named sets loaded without a reload (ADR 0035, DD5) | Not used by access |
| Resolver | `dns_resolver` answers on chosen interfaces to the networks behind them; `dns_record` adds names; domain forwards (`entities.go:1078`) | Already split DNS for the VPN interface; access does not publish into it |
| WireGuard clients | `wg_tunnel.dns` is pushed to clients (`entities.go:567`); `client_routes` decides what goes through the tunnel | The resolver's address and the resource networks must be in `client_routes` |
| Lookups | `dnstap` joins flows with the names their clients asked for | Not used by access or its audit |
| Proxy | `lb_router` matches `hosts` and `sni`; middleware type `forward_auth` exists (`entities.go:773`); certificates from `pki` / ACME, names from `ddns` | No access check of Testudo's own behind it |
| SSH | `sshca` signs **user** certificates for a grant window (`internal/sshca/sshca.go:118`) | No host certificates; users get a trust-on-first-use prompt per name |

## Decisions

### DA1. Resources have names

`access_resource` gets:

| Field | Meaning |
| --- | --- |
| `names` | DNS names users reach the resource by (at most 16, `fqdn_or_wildcard`) |
| `target` | Now `cidr_or_ip` **or** a host name. A name is kept resolved by `namewatch`, as the `fqdn` aliases are |
| `reach` | `virtual` (DA2, default when `names` is set) or `direct` (today's behaviour: users reach `target` itself) |
| `virtual_address` | Assigned (DA2); read-only in the UI |

`type` gains `https` (DA4). A wildcard in `names` is allowed only with
`reach: direct` and the lookup-driven mode of DA5.

Existing resources keep working unchanged: `reach: direct`, no names.

### DA2. A virtual address per resource

A resource with `reach: virtual` gets one stable address (IPv4, IPv6 or
both) from the **virtual address pool**. Users reach the resource by that
address; every member that runs the WireGuard tunnel translates it to the
real target.

* **The pool is configurable**: one IPv4 and one IPv6 network on a global
  `access_settings` object (defaults proposed in Q2). It is validated
  against every interface network, every `client_routes`, every tunnel
  address range and every site's networks, and refused when it overlaps.
  `100.64.0.0/10` is not the fixed default because ISPs that use CGNAT and
  Tailscale both use it.
* **The address is in the model**: the leader assigns it when the resource
  is created (the lowest free one), and it stays with the resource. So it
  replicates, is audited, and never changes because another resource was
  added or removed. Changing the pool reassigns, through commit-confirm.
* **Rendering** in `inet testudo`:
  * `prerouting`: `iifname <wg> ip daddr <vip> dnat to <target>`; for a
    target name, `dnat to` the named set `namewatch` keeps (one address,
    the first sorted, in the first release; Q4).
  * the grant's `forward` rule matches `ct original daddr <vip>` and the
    resource's protocol and ports. Its comment is still the grant's id.
  * The real address is never reachable from the VPN zone because of a
    grant; only the virtual one is.
* **Session kill, usage and capture** key on the virtual address:
  conntrack by original destination, and the pcap on the tunnel device
  with `host <vip>`. All three stay single-address and stop depending
  on what the target resolves to.
* **Overlapping networks**: two sites with `192.168.1.0/24` give two
  resources two different virtual addresses. The translation happens on
  the member that reaches the site.
* **Clients** only need the pool in `client_routes`, not the customer
  networks. The tunnel's sheet says so, and the WireGuard wizard adds it.

### DA3. Names are answered by the VPN interface's resolver: no per-user views

The `dns_resolver` that already answers on the WireGuard interface *is*
the split DNS for the tunnel, and `wg_tunnel.dns` already points clients
at it. Access does not get a resolver of its own.

* Each resource name is rendered as a local record on every resolver that
  answers on an interface of a tunnel. With `reach: virtual` the record is
  the virtual address; with `reach: direct` it is the target (when the
  target is an address).
* A name outside the local domain becomes `local-zone: "<name>." static`
  for that name only, not the domain, so other names in the same domain
  still resolve through upstream servers or domain forwards.
* These records are generated, not `dns_record` objects; the resolver's
  sheet lists them as "from access resource <name>".

**Per-user views are left out.** Showing each user only the names they
have a grant for would mean:

* an Unbound view per peer address, rebuilt on every grant change, on every
  member;
* answers that differ by who asks, which makes "it works for me"
  hard to debug;
* nothing gained for security: the packet filter decides access, and a
  name a user can resolve but not reach is refused there.

Every user of the tunnel sees every resource name. That is one hiding
measure less, and it is accepted.

Clients must use the pushed resolver: `wg-quick` and the mobile apps do.
A client whose tunnel is not the default route needs the resolver's
address in `client_routes`; the tunnel validation warns when it is
missing.

### DA4. `https` resources behind the proxy (as Pangolin does)

An `https` resource is a web application reached by name through the
managed Traefik, not through the network:

* the resource names `names`, the backend (`target` and port) and its
  `exposure`, configurable per resource (Q5): `vpn` (the router listens
  in the VPN zone only; the default), `public` (on the WAN, with a
  certificate from ACME and, for a changing address, a `dynamic_dns`
  entry; the resource refuses `public` while neither is in place) or
  `both`. A public resource is still only reachable with an active
  grant: the `forward_auth` check is the same;
* an active grant (or a policy without approval) lets the user through a
  `forward_auth` middleware whose address is Testudo's
  `/api/pam/authz`. It answers 200 when the request carries a session of
  a user with an active grant for the resource whose name is the request's
  `Host`, and otherwise sends the browser to the login page;
* the session reaches the application's host through a short redirect via
  Testudo that sets a cookie for that host only, valid until the grant
  ends. No cookie for a parent domain is needed;
* when the grant ends, the next request is refused; open connections are
  closed by the proxy's idle timeout (Q6);
* every request is logged with the user's name (the proxy's access log,
  joined to the grant), so the audit has the application path, not only
  "a flow to port 443";
* certificates come from `pki` / ACME; a public name from `ddns`.

A browser application then needs no WireGuard client, and grants are
enforced by host name, so applications that share one address can be
granted separately.

### DA5. Grants that follow lookups (as app connectors do), opt-in, in this round

For targets that cannot be listed in advance (a wildcard such as
`*.svc.corp.example`, a SaaS host behind a CDN), a `reach: direct`
resource can set `follow_lookups`:

* `dnstap` from the VPN resolver: when a peer of a user with an active
  grant resolves a name that matches the resource, the answered addresses
  go into that grant's named set with the answer's TTL (at least 60 s,
  at most 1 h), without a reload;
* the set only grows from that user's own lookups, so one user's lookups
  open nothing for another;
* it **fails closed**: a client that asks another resolver (DoH, a
  hard-coded server) gets addresses that are not in the set and is
  refused, so blocking other resolvers is for usability, not security;
* addresses shared with other services (CDNs) are opened for the user at
  the network layer. The resource's sheet says so, and `https` (DA4) is
  the better choice for web applications.

### DA6. SSH by name

* `sshca` also signs **host** certificates: the resource takes the target's
  host public key (`host_key`), and Testudo issues a certificate whose
  principals are the resource's `names` (and virtual address), valid for
  one year, renewed 30 days before it ends.
* The Access tab shows the `@cert-authority` line for `known_hosts`, so a
  user's client trusts every resource by name without a prompt.
* User certificates carry the resource name in an extension
  (`testudo-resource@…`), and `source-address` stays the grant's peers.

### DA7. Lookups in the access log

The first lookup of a resource name by a granted user's peer during a
grant is appended to the hash-chained access log ("alice resolved
db1.corp.example → 100.70.0.12 under grant …"). Later lookups are counted,
not logged, to bound the volume.

### DA8. Documentation and tests

* `docs/architecture/privileged-access.md` gets names, virtual addresses
  and `https` resources; the WireGuard and DNS feature pages get the pool
  and the generated records.
* Golden-file tests for the DNAT, the grant rules by `ct original daddr`,
  the generated resolver records and the proxy routes.
* Real-kernel tests (`scripts/netns-tests.sh`): a grant to a virtual
  address while the target's name moves to another address; two resources
  on overlapping networks; a grant ending kills the flow to the virtual
  address.
* `internal/pam` tests for session kill, usage and capture on virtual
  addresses.

## Order of work

1. Model: `names`, `reach`, `virtual_address`, target names, `https` type,
   `access_settings` with the pool and its validation.
2. Rendering: DNAT and grant rules (DA2), resolver records (DA3);
   `internal/pam` keyed on the virtual address.
3. `https` resources with configurable exposure (DA4).
4. Lookup-driven grants (DA5); the `dnstap` reader they need also gives
   the lookups in the log (DA7).
5. SSH host certificates (DA6).

All five are in this round.

## Answers

| # | Question | Answer |
| --- | --- | --- |
| 1 | New resources with names reach by a virtual address; existing ones stay `direct` | Yes |
| 2 | Pool defaults | `100.70.0.0/16` and a ULA `/64` generated once per installation, both changeable |
| 3 | No per-user DNS views (DA3) | Yes: the VPN interface's resolver answers every resource name |
| 4 | Targets with several addresses | The first address |
| 5 | `https` exposure | Configurable per resource: `vpn` (default), `public` or `both` (DA4) |
| 6 | Ending an `https` grant | New requests are refused; open connections end by the proxy's idle timeout |
| 7 | Lookup-driven grants (DA5) | In this round |

## As built

### Step 1: the model

* `access_settings` (`internal/model/access.go`): global only, at most
  one (a store check). `virtual_pool_v4` (empty is `100.70.0.0/16`;
  /8 to /30, no loopback, link-local or multicast) and `virtual_pool_v6`
  (a unique local network, /48 to /120). The first resource that needs a
  virtual address makes the object: the store adds its creation as an
  operation, with a random `/64` (RFC 4193), **before** it prepares the
  transaction, so preparing stays deterministic and the members apply
  the recorded result. A preview shows other random bits than the commit.
* `access_resource` gains `names`, `target_host`, `reach`,
  `virtual_addresses` (read-only, set by the server) and the type `https`.
  **Differs from DA1**: a target by name is a reference to a **host**
  object (`target_host`, as `dns_record` does), not a host name in
  `target`; hosts already follow their DNS names, and the purpose is
  defined once (ADR 0009). Exactly one of `target` and `target_host`.
  `EffectiveReach`: `proxy` for https, else `reach`, else `virtual` with
  names and `direct` without. Wildcard names are refused until DA5; a
  virtual address stands for one target address, not a network; an
  https resource needs names and tcp, and takes no `reach`.
* Assignment (`internal/confstore/virtual.go`), in every transaction
  that touches resources or the settings: an edit keeps the addresses the
  resource had (a write cannot set them; a create keeps given ones that
  are free and in the pool, for imports); the missing ones are the lowest
  free (not the first or, for IPv4, the last of the pool), in id order;
  a resource reached directly gives them back; a new pool moves every
  resource outside it, each move a change of its own in the record.
* Checks: the pools may not overlap an interface's addresses, a tunnel's
  addresses, a site's networks, a static route (not the default routes)
  or a resource's target; a virtual address belongs to one resource; a
  full pool is an error on the resource. **Differs from DA2**: the pools
  are not checked against `client_routes`, which must contain them.
* Until step 2 renders the translation, the packet filter **opens
  nothing** for a resource reached by a virtual address, a target host or
  https (`internal/fwrender`, closed rather than wider); a grant for one
  records nothing (no capture filter without an address).
  `internal/pam` sees the IPv4 virtual address as the resource's address.
* Console: the kind is the tab "Access settings" of Access; the browser
  spec `tests/e2e/specs/access-by-name.spec.mjs` covers it and the
  resources list.

### Step 2: translation, names, PAM on the virtual address

* **Translation per grant, not per resource** (`internal/fwrender/access.go`).
  The forward chain accepts every connection that was translated
  (`ct status dnat`) ahead of the rules, so an unconditional translation
  of a virtual address would open it to every peer. Each policy without
  approval and each grant renders its own prerouting rule instead:
  `iifname <tunnel> ip saddr { <the user's peers> } ip daddr <virtual>
  [protocol and ports] counter dnat ip to <target>`, commented with the
  policy's or grant's id. **Differs from DA2**, which matched
  `ct original daddr` in the forward chain.
* The target is the target address, the target host's first static
  address of the family, or, for a host that follows DNS names, a lookup
  in a map per resource and family (`am4_…`, `am6_…`: virtual address to
  the host's first address now). The map is filled at run time like the
  hosts' sets and refilled in place (`flush map`); a name that does not
  resolve translates nothing. No translation between the families.
* Forwarded traffic to the virtual pools that nothing translated is
  dropped ahead of the rules (`access:virtual-pool`): a virtual address
  never reaches a route.
* **A target host is reached by a virtual address only** (a model rule).
  Grants are cut off, counted and recorded at one address; a host's
  addresses, and those its names follow, have that address in the
  virtual one. Direct access keeps a literal target.
* **Names in a resolver view** (`internal/svcrender/access.go`): the
  resolver that answers on a tunnel's device gets the view
  `testudo-access` (`view-first: yes`) for the tunnels' networks
  (`access-control-view`). It holds a static zone per name with the
  virtual address (IPv4 always, IPv6 only toward a target with a static
  IPv6 address) or, reached directly, the target. **Differs from DA3**,
  which put the records into the server's data: the node resolves the
  target hosts' names through its own resolver, and a resource named
  like its target host would have resolved to its own virtual address;
  the LAN would have got addresses it cannot reach. A name belongs to
  one resource (a store check).
* PAM: session kill and usage use the original destination, the virtual
  address, and the capture on the tunnel sees it; nothing else changed.
* Tests: golden-file lines for the translation, the map and the pool
  drop; the view; a real-kernel test (`internal/fwstage/access_linux_test.go`)
  that loads it and refills the map when the name moves.

### Step 3: https resources through the proxy

* **Exposure is the listeners the resource names** (`listeners`, proxy
  services of protocol https; asked and answered 2026-11-30, option A).
  **Differs from DA4 and Q5**: there is no field `exposure: vpn | public
  | both`; a service in the VPN zone, one on the WAN, or both, is the same
  choice made concrete, and nothing has to guess which zones are
  "public". The resource also names its `certificate`, which has to cover
  every name (a store check), and the one port its backend answers on.
* `internal/lbrender/access.go`: per resource and listener a router for
  the names (TLS terminated with the certificate) to a pool of the one
  backend: the target address, the target host's first address, or its
  first DNS name (the proxy resolves it through the node's resolver,
  which answers the real address). They go through the same rendering as
  the operator's routers (TLS, ACME, counters). The backend is spoken to
  over HTTP; HTTPS backends are not supported yet.
* **The check** (`internal/web/accessgrant.go`): the router's
  `forwardAuth` asks `?resource=<id>`. The visitor logs in on the console
  and is handed back to the resource's host with a ticket, as for routers
  that require a group (`internal/web/access.go`). A request passes with a
  grant for the resource that has not ended, or a policy for it without
  approval or second factor that names the person, one of their groups or
  everyone; the session's user is the model user of the same name and
  source. Else 403, audited as `access_denied`. When a grant ends the next
  request is refused; open connections end by the proxy's idle timeout
  (Q6).
* Who made each request: the check answers `X-Forwarded-User` and
  `X-Testudo-Grant` (the grant's or policy's id); both are kept in the
  proxy's JSON access log.
* A grant for an https resource needs no WireGuard peer (a browser
  without a tunnel) and records no capture.
* The resolver view answers an https resource's names with the proxy's
  address in the tunnel's zone: the listener's own address, or the
  tunnel's. A listener on the WAN is the operator's public DNS.
* The packet filter opens the listeners as for any proxy service: by the
  operator's rules (the wizard "Publish a web service" writes them).

### Step 4: grants that follow lookups, lookups in the access log

* `access_resource.follow_lookups`: the resource has no target (what its
  names resolve to is the target), is of type network, is reached
  directly, and only then may its names be wildcards (`*.x` matches any
  name below `x`, one label or more).
* `internal/dnstap`: answers carry the shortest TTL of their address
  records; `Recent.Watch` tells the engine of every address answer.
* `internal/engine/lookups.go`: an answer to a peer whose user has a
  grant for the resource that has not ended, or a policy for it without
  approval or second factor (as the packet filter renders it), adds pairs
  of that peer's address and each answered address of the same family,
  for the TTL clamped to 1 minute to 1 hour. Every 5 s the follower drops
  pairs whose time ran out and pairs of people without access now; for
  the latter it cuts their connections to those addresses (conntrack,
  checked against the pair again), on the member that holds them. A
  change reloads the sets in place.
* `internal/fwrender`: per resource a set `lk4_…` (`ipv4_addr .
  ipv4_addr`) and `lk6_…`; each policy and grant renders `ip saddr {
  its peers } ip saddr . ip daddr @lk4_… [protocol and ports] accept`.
  A pair only matches the peer that looked up, so one person's lookups
  open nothing for another. It **fails closed**: a client that asks
  another resolver gets addresses that are in no set.
* DA7: the first answer of a resource's name to a peer of a user with a
  grant for it is appended to the hash-chained access log as `resolved`
  ("alice resolved db1.corp.example -> 100.70.0.12 (peer 10.8.0.2)"),
  under the grant's request; later answers are not logged. Since issue
  #17, an answer under a policy without a grant is logged too, the first
  per person, resource and UTC day, without a grant and naming the policy
  ("… under policy <name> (<id>)").
* Pairs live with the member whose resolver answered. Since issue #16
  they are kept in its SQLite (`lookup_pairs`) on every change, a longer
  time included, and taken back at the start: those whose time has not
  run out and whose person still has access; the connections of the
  others are cut. In an HA pair (issue #23) each node also gives its pairs
  to the partner through the replicated secret store (`lookups-<node id>`,
  on every change); the node that becomes the active one takes the
  partner's, with the same checks as after a restart. Outside a pair
  nothing is written there.
* Tests: the follower (pairs, TTL, other people and names, loss of
  access), the rendered sets and rules, decoding the TTL; the real-kernel
  test loads a pair set too.

### Step 5: SSH by name

* **A host CA of its own** (`internal/sshca`): `<storage>/sshca/host_ca`
  (0600) beside the user CA, made on first use. A key clients trust for
  hosts cannot sign logins, and the other way round. **Differs from
  DA6**, which used "the same CA".
* `access_resource.host_key` (ssh resources only): the target's public
  host key. `POST /api/pam/ssh/host-cert {resource_id}` (the right to
  change access resources, `access:write`) signs it for a year for the
  resource's names, virtual addresses and target address, audited as
  `pam_ssh_host_cert`. The Access tab has a button per ssh resource with
  a host key, and shows the certificate with how to install it
  (`HostCertificate` in `sshd_config`).
* **Not renewed automatically** (differs from DA6, "renewed 30 days
  before it ends"): Testudo cannot install a certificate on a target. The
  answer and the audit row say until when it is valid; renewing is asking
  again (an API token can script it). Since issue #13 the issued certificates are kept
  (`ssh_host_certs`, public data only); the Access tab shows each
  resource's newest, an hourly check alerts (WARN 30 days before the end
  or when it no longer covers the resource or its host key, ERROR when it
  ended) and System › Health has `ssh-host-certs`. Renewing from the target
  with a token and a timer: [how-to](../how-to/renew-ssh-host-certificates.md).
* `GET /api/pam` gives the host CA's key and fingerprint and the
  `known_hosts` line: `@cert-authority <every name and address of the ssh
  resources with a host key> <host CA key>`; the Access tab shows it.
* User certificates carry the resource's name in the extension
  `testudo-resource@testudo`; sshd ignores it, the key id and the
  target's logs name the grant.
* Until issue #21 each member kept its own CA keys. Since then
  both CA keys are the **cluster's**: entries `ssh-user-ca` and
  `ssh-host-ca` of the replicated secret store, made by the leader (on a
  single node by the node), from the leader's keys of before in
  `<storage>/sshca/` when it has them, so what trusted the leader keeps
  working. A member's own keys of before that are not the cluster's are
  shown on its Access tab, to be removed from targets and clients; nothing
  is signed with them. Issued host certificates are recorded as entries
  `ssh-hc-<serial>` of the same store, so every member's Access tab and
  alerts know them.
