---
type: How-to
title: "Renew SSH host certificates"
description: "Give an ssh target a host certificate so people connect by name without a prompt, see when it needs renewing, and renew it from the target with an API token and a timer."
status: draft
tags: [pam, ssh, certificates]
sources:
  - id: hostcerts
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/sshhostcerts.go"
    title: "SSH host certificates"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0036-access-by-name.md"
    title: "ADR 0036: privileged access by name"
timestamp: "2026-11-30T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-30T12:00:00Z }
---

# Renew SSH host certificates

An ssh [access resource](../model/access_resource.md) with a host key gets
host certificates from Testudo's host CA, valid for a year, for the
resource's names, virtual addresses and target address.[^adr] Clients with
the `known_hosts` line from the Access tab then trust the target by name.
Testudo cannot install a certificate on the target, so it keeps what it
issued and warns before it ends.[^hostcerts] Background:
[privileged access](../architecture/privileged-access.md).

## Before

- The resource is of type `ssh` and has the target's **host key**: the
  content of `/etc/ssh/ssh_host_ed25519_key.pub` on the target.
- Clients have the `@cert-authority …` line from Access › Brokers in
  `~/.ssh/known_hosts` (or in `/etc/ssh/ssh_known_hosts`).

## Issue the first certificate

1. Access › Brokers: **Host certificate for <resource>**. The console shows
   the certificate and how to install it.
2. On the target, save it next to the key it signs, as
   `/etc/ssh/ssh_host_ed25519_key-cert.pub`, add
   `HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub` to
   `/etc/ssh/sshd_config`, and reload sshd.

## See when to renew

Next to each button the Access tab shows the newest certificate's state:

| State | Meaning |
| --- | --- |
| valid until … | nothing to do |
| ends on …; renew it | less than 30 days left: a WARN alert |
| ended on … | an ERROR alert; clients prompt (or refuse with strict checking) |
| does not cover … | the resource got a name or address since: issue again |
| the host key changed | the target has a new host key: put it into the resource, issue again |

System › Health shows the subsystem `ssh-host-certs` as degraded while
any resource needs a new certificate. Each state is alerted once.

## Renew from the target

An [API token](../model/api_token.md) with the permission `access:write`
can ask for the certificate. Create it logged in, in the console's API
tokens tab or with `POST /api/v1/tokens`
(`{"name":"hostcert-db1","permissions":["access:write"],"ttl_hours":8784}`);
the token is shown once. Save it on the target as
`/etc/ssh/testudo-token`, mode 0600.

On the target, as root, `/usr/local/sbin/testudo-hostcert`:

```bash
#!/bin/sh
# Fetches this host's certificate from Testudo and reloads sshd when it changed.
set -eu
TOKEN=$(cat /etc/ssh/testudo-token)          # 0600, the token above
RESOURCE=00000000-0000-4000-8000-000000000000 # the access resource's id
CERT=/etc/ssh/ssh_host_ed25519_key-cert.pub
new=$(curl -fsS -X POST https://testudo.example/api/pam/ssh/host-cert \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"resource_id\":\"$RESOURCE\"}" | jq -er .certificate)
if [ "$new" != "$(cat "$CERT" 2>/dev/null)" ]; then
  printf '%s\n' "$new" > "$CERT.new" && mv "$CERT.new" "$CERT"
  sshd -t && systemctl reload ssh
fi
```

And a timer that runs it every month:

```ini
# /etc/systemd/system/testudo-hostcert.service
[Service]
Type=oneshot
ExecStart=/usr/local/sbin/testudo-hostcert

# /etc/systemd/system/testudo-hostcert.timer
[Timer]
OnCalendar=monthly
Persistent=true
RandomizedDelaySec=1h

[Install]
WantedBy=timers.target
```

`systemctl enable --now testudo-hostcert.timer`. Each run issues a new
certificate (audited as `pam_ssh_host_cert`, by the token); the state on
the Access tab follows.

## Good to know

- The token can change access resources: keep it to `access:write`,
  give it an expiry, and keep the file 0600.
- The host CA is the cluster's: whichever member answers, the certificate
  is signed with the same key, and every member's Access tab knows it. A
  member that had its own keys before the CA was shared lists them on its
  Access tab; remove those from `known_hosts` and `TrustedUserCAKeys`.

# Citations

- `hostcerts`: [SSH host certificates](https://github.com/dateo/testudo/blob/main/internal/engine/sshhostcerts.go)
- `adr`: [ADR 0036: privileged access by name](https://github.com/dateo/testudo/blob/main/docs/decisions/0036-access-by-name.md)

[^hostcerts]: [SSH host certificates](https://github.com/dateo/testudo/blob/main/internal/engine/sshhostcerts.go)
[^adr]: [ADR 0036: privileged access by name](https://github.com/dateo/testudo/blob/main/docs/decisions/0036-access-by-name.md)
