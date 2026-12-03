---
type: Reference
title: "Phase 16: directories, single sign-on and users on the LAN"
description: "Enterprises keep their people in Active Directory or another LDAP directory, sign in through an identity provider, and run RADIUS or TACACS+ for the administrators of network devices."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T02:22:49Z"
generated: { by: docs-agent/1, at: 2026-11-22T02:22:49Z }
---

# Phase 16: directories, single sign-on and users on the LAN

Enterprises keep their people in Active Directory or another LDAP
directory, sign in through an identity provider, and run RADIUS or TACACS+
for the administrators of network devices. Phase 16 lets the console use
all of them, and lets the packet filter name users and groups instead of
addresses.

## Console logins

| Model kind | Proves the password with | Groups come from |
| --- | --- | --- |
| `ldap_directory` | a bind as the user after the service account found them (LDAPS or StartTLS only) | `memberOf` (or another attribute); nested groups through Active Directory's in-chain match |
| `radius_server` | PAP with a Message-Authenticator on every request (BlastRADIUS, CVE-2024-3596) | `Filter-Id` or `Class` in the answer |
| `tacacs_server` | PAP, obfuscated with the shared secret or over TLS 1.3 (RFC 9887) | an authorization request for the service `testudo`: each `group=` pair |
| `saml_provider` | the identity provider's signed answer (SAML 2.0, HTTP-Redirect out, HTTP-POST back) | an attribute (`groups`, `memberOf` and the Entra ID claim by default) |
| `oidc_provider` | the provider's ID token (phase 6) | a claim |

A group the directory reports maps to the model's `group` whose claim value
matches (for LDAP the group's common name or its DN); that group's roles are
the user's. A directory user without a mapped group is refused with "no
role". A `user` object with the source `ldap`, `radius`, `tacacs` or `saml`
can pin roles or disable one person.

The login form asks the local users first, then each enabled directory in
the order of its `order` field (a directory that is down or does not know
the user passes the login on), then the host's PAM stack. Break-glass stays
where it was: a host account in `testudo-admin` and root on the control
socket do not depend on any directory.

### TACACS+ over TLS

`tls` on a `tacacs_server` speaks TACACS+ over TLS 1.3 (RFC 9887, servers
usually on port 300): the server's certificate is checked against
`server_ca` (or the system's authorities) and the host of its address, a
`certificate` of the model is offered as the client's when the server asks
for one, and the packets travel inside TLS in the clear with the
unencrypted flag; the shared secret is not used. A server that obfuscates
anyway, or offers less than TLS 1.3, is refused.

### SAML

* The console is the service provider. Its metadata is at
  `<console address>/auth/saml/metadata`; the provider posts its answer to
  `/auth/saml/acs`.
* The provider's metadata is pasted into the model, or fetched from its
  address (`idp_metadata_url`). Fetched metadata is taken only with an
  enveloped signature by the certificate pinned in the model
  (`idp_metadata_signer`, the provider's or its federation's), not past its
  `validUntil`, and only what the signature covers is used: whoever can
  change the metadata can log in as anyone. It is fetched again once a
  day, kept in `<storage>/config` (0600), and the last good copy stays in
  use while the address cannot be reached and the copy is valid. A login
  fetches only when the copy is a day old.
* Each login is a request with an ID of its own; the answer must name it
  (unsolicited answers are refused) and is good once. The request is found
  by its RelayState, kept on the node, because the provider's cross-site
  POST carries no SameSite cookie.
* With a certificate of the model (`certificate`, imported or issued by
  the internal authority) the requests are signed and the provider may
  encrypt the assertion to it.
* **Single logout** (`/auth/saml/slo`, in the console's metadata, HTTP-
  Redirect and HTTP-POST): logging out of the console sends the browser on
  to the provider with a logout request for the session (NameID and
  SessionIndex); only the provider's answer to a request the console sent
  is taken. A logout the provider starts (the user logged out elsewhere)
  must be signed by it; it ends that user's console sessions on every
  member (sessions are shared), those of its session indexes when it names
  them, and is answered. A provider without single logout leaves the
  console's logout local.

### Secrets

The bind password and the RADIUS and TACACS+ secrets are model secrets:
masked in the API and in snapshots, never in the audit log.

## Users on the LAN

Who is behind an address comes from two places:

* **RADIUS accounting** (`radius_accounting`, per node): switches and
  access points that run 802.1X, and VPN concentrators, report each
  session's start, updates and stop with the framed address. Reports are
  taken only from the listed client networks and must carry the right
  authenticator; an Accounting-On or -Off clears what that reporter said. A
  session that is not renewed ends after the session timeout (12 h, or
  three of the reporter's interim intervals). When a report carries no
  groups, the groups are looked up in an LDAP directory of the model with
  the service account (answers are kept for 10 minutes).
* **WireGuard peers** that name their user: each host address of the peer.

The map is kept in `<storage>/config/lanid.json` (0600), so a restart does
not forget who is where.

The two nodes of an HA pair share it: each hands its partner what it
learned itself, over the cluster's member API (`POST /cluster/v1/lanid`,
mutual TLS), when that changes and once a minute. Reporters send
accounting to one node of the pair (the virtual address is enough); the
standby that takes over knows who is where. An entry the node learned
itself and that is not older wins over the partner's; what the partner
learned from a third is not taken, and nothing is handed back.

### Identity aliases

An alias of type `identity` lists user names and `group:<group>` (a group of
the model). User names compare without case, domain (`CORP\alice`) or realm
(`alice@corp`). A user is in a group when the directory reported the group's
claim value for them or when a `user` object of that name lists it.

The packet filter renders an identity alias as a named set, like a URL
table; its content follows the map. When someone comes or goes the table is
loaded again (held back two seconds, so a switch that comes back with many
sessions causes one reload), atomically, without a model change and without
touching established connections.

```text
alias admins (identity): alice, group:ops
rule  forward accept tcp from admins to servers port 22
```

### Where it shows

* Flows name the user behind either address (after a WireGuard peer's own
  user), in the console and in the flows other members join.
* Devices → "Users on the network" lists every address, user, groups, and
  who reported it.

## Tests

* Unit: LDAP against an LDAPS server (gldap) with escaping, an untrusted
  certificate and plain LDAP refused; RADIUS with failover and the
  Message-Authenticator; TACACS+ with failover and a wrong secret; SAML
  against an in-process identity provider with signed requests, encrypted
  assertions, a changed answer, an answer to another request, an
  unsolicited answer and another provider's key; the identity map,
  accounting from allowed and other clients and with a forged
  authenticator; alias membership; flow attribution; the rendered set.
* End to end (the real daemon): logins through LDAPS, RADIUS and SAML,
  with role mapping, a wrong password, a user without a role and a replayed
  SAML answer. On a real kernel: accounting starts fill the identity set of
  a rule with alice, a member of `ops` and a WireGuard peer's user, but not
  a stranger; a stop and an Accounting-On take theirs out again.

## Open

