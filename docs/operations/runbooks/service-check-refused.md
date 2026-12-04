---
type: Runbook
title: "A service's configuration check is refused"
description: "Kea, Unbound, chrony or charon refuse a rendered configuration: usually an AppArmor profile that was not reloaded."
status: draft
tags: [runbook, apparmor, services]
sources:
  - id: svcstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go"
    title: "The services stage and its dry runs"
  - id: apparmor
    resource: "https://github.com/dateo/testudo/blob/main/packaging/apparmor/"
    title: "The AppArmor rules Testudo adds"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# A service's configuration check is refused

## Symptom

A change to DHCP, DNS, NTP or IPsec rolls back, and the message is a
refused configuration check that names a file under `/run/testudo-svc`.

## Why

Ubuntu and Debian confine chronyd, Unbound, Kea and charon with AppArmor.
The package adds what Testudo's files need to their profiles: its rules
are in `/etc/apparmor.d/testudo/`, included from each profile's
`/etc/apparmor.d/local/` file, and the profiles are reloaded on install
and removal.[^apparmor] A profile that was not reloaded refuses the files.

## Steps

1. `dmesg | grep DENIED` names the profile and the file.
2. Reload the profile, for example
   `apparmor_parser -r /etc/apparmor.d/usr.sbin.chronyd`.
3. Apply again. The stage runs the daemon's own check first (`kea-dhcp4 -t`,
   `unbound-checkconf`, `chronyd -p`, `dnsmasq --test`).[^svcstage]

Daemon logs are in `/var/lib/testudo/services/<daemon>.log`; the
configuration in `/run/testudo-svc`. Kea's control sockets are in
`/run/testudo-svc/kea/` (Kea 2.6.3 and later open them only there); the
`kea-lfc` profile allows their locks in that directory, so reload it too
after an update.[^apparmor][^svcstage]

# Citations

- `svcstage`: [The services stage and its dry runs](https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go)
- `apparmor`: [The AppArmor rules Testudo adds](https://github.com/dateo/testudo/blob/main/packaging/apparmor/)

[^apparmor]: The AppArmor rules Testudo adds
[^svcstage]: The services stage and its dry runs
