---
type: How-to
title: "Back up and restore"
description: "Encrypted backups of a node, restoring onto a fresh install, and recovering a whole cluster from one member's archive."
status: draft
tags: [backup, restore]
sources:
  - id: backupcmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/backup_cmd.go"
    title: "testudo backup"
  - id: backup
    resource: "https://github.com/dateo/testudo/blob/main/internal/backup/"
    title: "The archive format"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Back up and restore

## Back up

```sh
umask 077; printf '%s\n' 'a long passphrase' > /root/backup-pass
testudo backup create --storage /var/lib/testudo --out /root/fw1-$(date +%F).tbk --passphrase-file /root/backup-pass
testudo backup inspect --in /root/fw1-2026-11-21.tbk --passphrase-file /root/backup-pass
```

Creating works while the service runs.[^backupcmd] Keep the archive and
the passphrase apart: the archive holds every private key of the node,
encrypted with the passphrase.[^backup]

## Restore onto a fresh install

```sh
systemctl stop testudo
testudo backup restore --storage /var/lib/testudo --in fw1.tbk --passphrase-file /root/backup-pass [--force]
systemctl start testudo
```

`--force` replaces a configuration the node already has. A restored
cluster member joins its cluster again with a new token.

## Recover a whole cluster

A cluster member's archive also holds its consensus state (`backup
create` has the daemon write a fresh snapshot first). If the whole cluster
is lost, restore one member with it and recover it as a cluster of one,
with the cluster's identity and replicated state; then join the others
with fresh tokens:

```sh
testudo backup restore --storage /var/lib/testudo --in fw1.tbk --passphrase-file /root/backup-pass --cluster
testudo cluster recover --unsafe --cluster-raft <addr>
systemctl start testudo
```

# Citations

- `backupcmd`: [testudo backup](https://github.com/dateo/testudo/blob/main/cmd/testudo/backup_cmd.go)
- `backup`: [The archive format](https://github.com/dateo/testudo/blob/main/internal/backup/)

[^backupcmd]: testudo backup
[^backup]: The archive format
