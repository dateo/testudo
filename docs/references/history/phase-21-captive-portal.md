---
type: Reference
title: "Phase 21: the captive portal"
description: "Guests and devices that do not do 802.1X get onto a network by signing in on a page of the firewall."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T02:22:49Z"
generated: { by: docs-agent/1, at: 2026-11-22T02:22:49Z }
---

# Phase 21: the captive portal

Guests and devices that do not do 802.1X get onto a network by signing in
on a page of the firewall.

## The model

`captive_portal` (global, per site or per node) holds the devices of its
`zones` until their user signs in:

| Sign-in (`methods`) | What the guest does | Who they are on the network |
| --- | --- | --- |
| `vouchers` | types a code of a `voucher_batch` | `voucher:<code>` |
| `directory` | an account of the console's local users or its directories (LDAP, RADIUS, TACACS+), limited to `directory_groups` when set | the user name |
| `terms` | accepts the terms of use | `guest:<address>` |
| `register` | an email address (of `register_domains` when set) gets a six-digit code, good for 15 minutes, sent through `smtp_server` (STARTTLS when offered, a login only over TLS) | the address |

With `terms` set every guest accepts them, whatever the method. A session
lasts `duration` (8 h by default); a voucher has its own.

`voucher_batch` (global) makes `count` codes for a portal (up to 1000),
each good for `duration` from its first use, on up to `devices` devices at
a time, first usable until `valid_until`. The codes are an HMAC of a key
the cluster keeps in its replicated secret store (made by the member that
leads), so every member checks them and nobody can make one without the
key; their first use is recorded there too. `GET
/api/v1/voucher-batches/{id}/codes` lists them for printing, with their
first use (it needs `access:write`: the codes let devices on).

## In the packet filter

For each zone of an enabled portal:

* the input chain lets the zone reach DNS, DHCP (and DHCPv6) and the
  portal's port (8008 by default);
* in the forward chain, after established connections, the zone reaches
  the `garden` aliases (the walled garden) and, from an address that has
  not signed in, nothing else (rejected, so the device notices at once);
* plain web requests (TCP 80) of such an address go to the portal's page
  (a redirect in NAT prerouting). HTTPS cannot be taken over without a
  certificate warning; the operating systems' captive-portal checks use
  plain HTTP and open the page themselves.

The signed-in addresses are run-time sets (`pt4_…`, `pt6_…`), outside the
table's generation like URL tables: a sign-in or its end loads only them.

## Sessions

A device that signs in is an entry of the map of users on the network
(source `portal`, its reporter the portal): it has a user name for its
session (identity aliases and the flows name it), the map keeps it over a
restart, the HA partner gets it, and it ends when the session does. Sign
out on the page ends it at once. Connections that are open when a session
ends finish on their own; new ones are held.

The page is served by the node on the portal's port, follows the model,
and is plain HTML with its own small style sheet (no script; light and
dark). Sign-ins are limited to ten attempts in five minutes per address;
the client's address is the connection's, never a header. Every sign-in is
audited (`portal.signin`).

## Tests

* Unit: voucher codes (made from the key, typed loosely, unknown and past
  the count refused), attempt limits, registration codes (good once, for
  their address, for 15 minutes), email domains; the engine's vouchers
  (good from their first use for their duration, once recorded, used up
  after) and sign-ins; the packet filter's lines and sets; the
  registration mail (no header through the title).
* Real kernel, through the daemon: a guest's web request is answered by
  the portal; a wrong code is refused; a voucher of the model lets the
  guest through while another address of the network stays held; the same
  code on a second device is refused; signing out holds the guest again.

## Open

* Sign-in through the console's identity provider (OIDC, SAML) on the
  portal, which needs the portal's address registered there.
* The captive-portal API and DHCP option (RFC 8908, RFC 8910), so devices
  find the page without a redirect.
* Bandwidth per guest.
