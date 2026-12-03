# Security policy

## Reporting a vulnerability

Please report security problems **privately** through GitHub's security
advisories, not in a public issue, pull request or discussion:

**<https://github.com/dateo/testudo/security/advisories/new>**
(the repository's *Security* tab → *Report a vulnerability*)

If you cannot use GitHub, e-mail **<info+security@dateo.io>** instead.

Only the maintainers see the report. Please include:

- the Testudo version (`testudo version`, or the package version of
  `dpkg -s testudo`) and how it runs: a single node or an HA pair, the
  appliance image or the Debian package;
- what an attacker can do, and what they need for it (a console account
  and its permissions, a position on a LAN segment, a VPN peer, a RADIUS
  client, the network between two cluster nodes, nothing at all);
- the steps or a proof of concept, and anything you know about a fix.

## Security contacts

| Who | Role | Contact |
|---|---|---|
| dateo security | security contact | <info+security@dateo.io>, or a GitHub security advisory (above) |

## What happens next

The maintainer aims to acknowledge a report within 7 days, agrees on a
disclosure date with you, fixes the problem in a patch release and
publishes the advisory with it (GitHub can assign a CVE). You are credited
in the advisory unless you prefer not to be.

## Supported versions

| Version | Security fixes |
|---|---|
| the latest 1.x release | yes |
| older releases | no: update to the latest release |

## Scope

Testudo is a firewall: it decides what passes between networks and runs
as a privileged service on the appliance. These matter most:

- anything that lets traffic pass that the rules do not allow, or that
  turns off or bypasses the packet filter, NAT, network access control or
  just-in-time access;
- the console and its API: authentication (local, LDAP, OIDC, SAML),
  sessions, the permission model, and any way to read or change what an
  account's permissions do not allow;
- anything that lets a user or a remote party run code or write files on
  the appliance;
- secrets Testudo holds: credentials, VPN and certificate keys, the
  network access authority, RADIUS shared secrets; they must never reach
  logs, exports, backups in clear, the assistant, or the API;
- replication between the nodes of a cluster, backups and restores, and
  the packages and appliance images.

Problems in the daemons Testudo configures (FreeRADIUS, FRR, strongSwan,
Suricata, Kea …) belong to their projects; tell us too if Testudo
configures or runs them unsafely.
