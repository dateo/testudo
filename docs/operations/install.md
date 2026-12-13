---
type: How-to
title: "Install Testudo"
description: "Install the package on Debian or Ubuntu, add the daemons you need, and log in for the first time."
status: draft
tags: [install, packaging]
sources:
  - id: control
    resource: "https://github.com/dateo/testudo/blob/main/packaging/debian/control.in"
    title: "The package's dependencies"
  - id: build
    resource: "https://github.com/dateo/testudo/blob/main/scripts/build-deb.sh"
    title: "Building the package"
  - id: unit
    resource: "https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo.service"
    title: "The service unit"
  - id: default
    resource: "https://github.com/dateo/testudo/blob/main/packaging/default/testudo"
    title: "Extra arguments of the service"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Install Testudo

Testudo is built and tested on Debian 12 (amd64); Ubuntu works the same
way.

## 1. Build and install the package

```sh
./scripts/build-deb.sh                 # dist/testudo_<version>_amd64.deb
apt install ./dist/testudo_*.deb       # pulls nftables, iproute2, PAM
```

The package depends on nftables, iproute2 and PAM only.[^control][^build]
Everything else is recommended or suggested; install what you will use.

## 2. Add the daemons you need

```sh
apt install frr frr-pythontools keepalived conntrackd conntrack wireguard-tools
apt install -t bookworm-backports suricata   # the IPS; Debian 12 has it in backports only
```

- **Traefik**, for the load balancer's proxy mode (HTTP, TLS, SNI, ACME)
  and https access resources, is not packaged by Debian. Install
  Testudo's package of the tested version (the one in
  `packaging/traefik/SOURCES`):
  `apt install ./$(sh scripts/traefik/build.sh)`. It puts the upstream
  release at `/usr/bin/traefik`. A binary of your own at
  `/usr/local/bin/traefik` is used only where `/usr/bin/traefik` is
  missing. Kernel-mode load balancing needs nothing beyond nftables. See [Traefik](../technologies/daemons/traefik.md).
- **FRR** runs only the daemons enabled in `/etc/frr/daemons`: set
  `bgpd`, `ospfd`, `ospf6d` and `bfdd` to `yes` as needed and
  `systemctl restart frr`. A change that needs a daemon that does not run
  is refused and rolled back, and the message names the daemon. See
  [FRR](../technologies/daemons/frr.md).
- Before Testudo serves DHCP, DNS or NTP, stop the distribution's own
  units: see [Serve DHCP, DNS and NTP](../how-to/serve-dhcp-dns-ntp.md).

## 3. Start and log in

The package enables and starts `testudo.service`.[^unit] Extra arguments
(listen address, cluster addresses, node name, `--log-json`) go into
`/etc/default/testudo`.[^default] State lives in `/var/lib/testudo` (mode
0700): the configuration log, secrets, users, TLS material and the
database.

On the first start the built-in user `testudo` gets a random password,
printed once to the log:

```sh
journalctl -u testudo | grep password:
testudo user passwd testudo      # set your own
```

With `--first-admin=code` (the appliance: `TESTUDO_FIRST_ADMIN=code`) no
user is made: the node keeps a one-time setup code instead, which
`testudo console` shows on its screen (and `GET /api/setup` gives over the
control socket). The sign-in page asks for it with the name and password
of the first administrator, then opens the First setup wizard.

The console is at `https://<host>:8443`, with a self-signed certificate
until you configure one in System › Certificates & credentials (Let's
Encrypt or the local authority).

## The CLI on the host

Commands run as root on the host work on `/var/lib/testudo` once the
service has created it (or wherever `$TESTUDO_STORAGE` points); as another
user they use `~/.testudo`; `--storage` overrides both. `testudo user`,
`testudo firewall` and `testudo nat` talk to the running service over
`<storage>/control.sock`, which only root and the service's own user may
use. They act as the break-glass administrator `host-root`, and their
changes are model changes like any other. See the [CLI commands](../cli/index.md).

## Next

[First steps](first-steps.md). Upgrading an installation older than the
configuration model: [Upgrade from a build before the model](upgrade-from-before-the-model.md).

# Citations

- `control`: [The package's dependencies](https://github.com/dateo/testudo/blob/main/packaging/debian/control.in)
- `build`: [Building the package](https://github.com/dateo/testudo/blob/main/scripts/build-deb.sh)
- `unit`: [The service unit](https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo.service)
- `default`: [Extra arguments of the service](https://github.com/dateo/testudo/blob/main/packaging/default/testudo)

[^control]: The package's dependencies
[^build]: Building the package
[^unit]: The service unit
[^default]: Extra arguments of the service
