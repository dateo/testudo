# The Testudo appliance image

A disk image of Debian 13 with Testudo for the **Protectli Vault FW6D**
(Intel i5-8250U, six Intel i211 ports on the `igb` driver, which runs XDP
natively). Built with [mkosi](https://github.com/systemd/mkosi) from this
directory:

```sh
scripts/build-appliance.sh            # dist/appliance/testudo-fw6d_<version>.raw.zst
```

It needs docker (the Testudo and FreeRADIUS packages) and mkosi 25 or newer.
The first build and the test on a box, step by step: [BOX-TEST.md](BOX-TEST.md);
`testudo-box-check` (in the image) checks the box and says what it found.

## Installing on a box

`scripts/build-appliance.sh` builds the **installer stick** as well:
`dist/appliance/testudo-fw6d-installer_<version>.raw`, a disk image to
write to a USB stick as it is (8 GB or more; everything on the stick is
lost):

```sh
sudo dd if=dist/appliance/testudo-fw6d-installer_<version>.raw of=/dev/sdX bs=4M conv=fsync status=progress
```

Boot the box from it (Secure Boot off, BOX-TEST.md step 2). Nothing to
type: the installer starts on the screen by itself (`packaging/installer`),
shows the internal disk and what is on it, and writes the image after a
10 s countdown (any key stops it and asks for the disk's name instead).
It compares what it wrote, makes the disk the firmware's first boot entry
("Testudo") and its next boot, and restarts into it after another 10 s
(keys then: Enter restarts now, s gives a shell, p powers off). The stick
may stay in: booted again, the installer sees the disk already holds this
image version, writes nothing and restarts into it. With more than one
internal disk it asks which. The first boot of the image fills the rest
of the disk (Disk layout).

What an earlier system left on the disk does not stop it: LVM volumes,
software RAID and swap that are active are taken down before the disk is
written (a Debian live system activates them by itself).

The installer is `install-to-disk` (this directory) with the image next
to it. It also runs from any live system: put it beside
`testudo-fw6d_<version>.raw.zst` and run `sh install-to-disk` (there it
asks). It offers
only disks that are neither on USB nor hold the running system or the
image, and writes once the disk's name is typed back.
`scripts/appliance-vm.sh` tries the way onto a box in QEMU: the live
stick, an empty 512 GB NVMe disk, the first boot from it, and an old
Testudo stick plugged in beside it.

## Disk layout

| Partition       | Size        | Made        | Holds |
| --------------- | ----------- | ----------- | ----- |
| ESP             | 512 MB      | image       | systemd-boot, one kernel (UKI) per version |
| `testudo_<version>` (slot A) | 8 GB | image | the system |
| `_empty` (slot B) | 8 GB      | first boot, where there is room | the next version (see Updates) |
| `testudo-state` | rest of disk, 2 GB or more | first boot | `/var/lib/testudo` |

`systemd-repart` (Debian's package of that name, not part of `systemd`)
grows the disk on the first boot from `mkosi.extra/usr/lib/repart.d`: the disk the system booted from (root is
found on the disk of the ESP that booted, there is no `root=`), never
another one. `/var/lib/testudo` is mounted from `/dev/testudo-state`, the
`testudo-state` partition of that same disk
(`udev/rules.d/70-testudo-state.rules`): a USB stick that ran Testudo
before and still has one is left alone. Do not leave a stick in that
holds the very same image as the internal disk: the two have the same
partition UUIDs, and the boot may take root from either
(`testudo-box-check` says so). Testudo's state has its own partition:
re-imaging the box keeps it, and a factory reset wipes only it
(`systemd-repart --factory-reset=yes`, then reboot). `testudo.service`
starts only once the partition is mounted.

**Disk size.** 16 GB is enough to run (a USB stick): there `systemd-repart`
drops slot B (`Priority=10`) and the state partition gets the remaining
5.8 GB. 32 GB or more keeps slot B for image updates (state 12 GB); a 512 GB
SSD gets a state partition of 460 GiB (494 GB). Below
about 11 GB the state partition (2 GB at least) does not fit: Testudo
never starts, and the console says "its state partition is not mounted".

## root

root's password is `testudo` and has to be changed at the first login
(`testudo-root-expire.service` marks it expired on the first boot). It
works at the keyboard only: SSH takes no root password, and SSH is open
from the LAN only. `ROOT_PASSWORD` of `scripts/build-appliance.sh` builds
an image with another password, kept as it is (a test box);
`ROOT_SSH_KEY` adds a key root accepts over SSH.

## Updates

The box updates as a whole: Testudo, its daemons and Debian's fixes come
as one signed image ([Upgrade Testudo](../../docs/operations/upgrades.md),
[ADR 0047](../../docs/decisions/0047-appliance-updates.md)). `apt` is not
used on the appliance.

- **Slots.** Each root slot is labelled with its version
  (`testudo_<version>`), and each version's kernel (a UKI,
  `testudo-fw6d_<version>.efi` in the ESP) names its own root
  (`root=PARTLABEL=testudo_<version>`). An update goes into the other
  slot with `systemd-sysupdate` (`/usr/lib/testudo/sysupdate.d`); the
  running version is never written.
- **Back by itself.** A new version boots with three tries
  (`…+3.efi`). `testudo-ready.service` blesses the boot only once Testudo
  is ready (`/readyz` on the control socket); after three tries that were
  not, systemd-boot boots the old version again.
- **Before every update** a backup goes to `/var/lib/testudo/backups`;
  the old version restores it when the new one left a configuration it
  cannot read.
- **Carried over:** root's password and `authorized_keys`, the SSH host
  keys, the machine ID. Testudo's own state is on the state partition.
- **Trusted keys.** `/usr/share/testudo/update-keys/*.pub`; a build puts
  them there with `UPDATE_KEYS=<dir>`. An image without keys installs
  nothing.
- **Without slot B** (a 16 GB disk) the box takes the release's package
  instead, the same way.
- **A release** of an image: `RELEASE=1 sh scripts/build-appliance.sh`
  writes `dist/appliance/release/<version>/` (root image, UKI, package,
  `release.json`, `SHA256SUMS`) to be signed
  (`testudo update sign`, `testudo update index`).

An image from before this layout (root labelled `root-a`) updates by
package; writing the image again with the installer stick gives it the
slots.

## Port names

The ports are named `port1` … `port6` by their PCI path
(`mkosi.extra/usr/lib/systemd/network/10-fw6d-port*.link`), so the names
follow the case and zones and interfaces in the model stay put across
kernels. **The mapping from PCI path to the case's labels is not checked
yet:** run `testudo-port-map --blink` on a box (or key b on the console), note which
port blinks for which path, and correct the `.link` files. When none of
them matches (other PCI paths, another board, a VM), `testudo-ports-up`
names the Ethernet ports `port1`, `port2`, … in the order of their PCI
addresses before Testudo starts, so the factory network still has its
uplink and its LAN (`192.168.1.1` on `port2`).

## Daemons

The image has the daemons Testudo drives. Their distribution units are
switched off by `system-preset/10-testudo.preset`, because Testudo runs
them from the model under its own units (or directly); only `frr.service`
is Debian's own.

## The network out of the box

At the first start of a fresh model Testudo makes the factory network
(`TESTUDO_FACTORY_NETWORK` in `testudo.service.d/appliance.conf`, the
option `--factory-network`; `internal/engine/factorynet.go`):

- `port1` is the uplink, by DHCP, in zone `wan`;
- `port2` is the LAN, `192.168.1.1/24`, in zone `lan`, with DHCP
  (`.100` to `.199`) and the resolver;
- the LAN goes out through the uplink (one rule and the masquerade);
- default-deny, with SSH and the console (`https://192.168.1.1:8443`)
  reachable from the LAN only (the policy's management zones; the
  uplink never reaches them);
- with the Wi-Fi card (`wifi0`; checked at the first start), the zone
  `wifi` on `192.168.50.1/24` with DHCP and the resolver, out through the
  uplink only: Wi-Fi never reaches the LAN, SSH or the console unless a
  rule or an access grant says so. There is no radio and no network yet:
  their name and passphrase are yours, set in first setup or with the
  "Wi-Fi network" wizard.

They are ordinary model objects, labelled `default=factory-network`, on
the site `default` and this node, which is named after the host name
(`testudo`). Change or delete them like any other; they are made once and
never again (the default-data ledger), and never on a model someone has
used or that has a network already. A box whose host name changes no
longer finds its node: rename the node with it.

## The setup console

The screen (tty1) shows `testudo console` (`testudo-console.service`)
in place of the login prompt; Alt+F2 has one. It shows the Web UI's
address, the ports with their link, zone and address, and offers:

- **b** blinks the chosen port's LEDs for 10 s: which socket is which;
- **a** gives the chosen port a new fixed address; the DHCP scope on it
  moves along (same places in the new network), one change, confirmed;
- **p** gives the administrator `testudo` a new random password and shows
  it once. Whoever has the keyboard has the box: this is the way back in.
- **h** makes a **break-glass account**: a host user in `testudo-admin`
  with a password of your choice. It signs in to the Web UI (through PAM)
  and over SSH from the LAN when the console's own users fail. It is made
  here, by the console running as root, because the daemon's sandbox
  keeps `/etc` read-only.

## The first administrator and the first setup

The appliance makes no user with a password (`TESTUDO_FIRST_ADMIN=code`,
`--first-admin=code`). Until it has an administrator, the console shows a
**setup code** (`XXXX-XXXX-XXXX`), and the Web UI's sign-in page asks for
it with the name and password of the first administrator. Then the
**First setup** wizard opens: how the uplink reaches the internet (DHCP,
a fixed address with its gateway, or PPPoE, optionally over a VLAN such as
Telekom's 7), as one change. The LAN's address is changed on the console
(key a), not in the browser, which would be cut off.

The code stays the same across restarts, lives in the node's secret store
and is spent once an administrator exists (made with the code, or with
the console's new password). Wrong codes count like failed logins. A host
account in `testudo-admin` can still sign in (the link under the form).

Debian packages no Traefik, so the image carries Testudo's package
`testudo-traefik` (`scripts/traefik/build.sh`): the upstream release of
the version in `packaging/traefik/SOURCES`, checked against its pinned
SHA-256, as `/usr/bin/traefik`. It is part of every release image, so an
update brings it along; a binary put into `/usr/local/bin` by hand would
be gone after the next update (issue #184). `testudo-box-check` says which
version runs. While the model has a proxy-mode load balancer or an https
access resource and the image has no Traefik, the start apply fails,
`/readyz` stays unready, and the boot is not blessed: an update that
lost it rolls back.
