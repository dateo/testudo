---
type: FAQ
title: "How do I restore a node from a backup?"
question: "How do I restore a node from a backup?"
description: "Stop the service, run testudo backup restore with the passphrase, start it again."
status: draft
tags: [faq]
sources:
  - id: backupcmd
    resource: "https://github.com/dateo/testudo/blob/main/cmd/testudo/backup_cmd.go"
    title: "testudo backup"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# How do I restore a node from a backup?

**Short answer:** Stop the service, run testudo backup restore with the passphrase, start it again.

`systemctl stop testudo`, then `testudo backup restore --storage /var/lib/testudo --in <archive> --passphrase-file <file>`, then start it. `--force` replaces an existing configuration; a cluster member joins again with a new token.[^backupcmd]

**Read more:** [Back up and restore](../operations/backup-and-restore.md).

# Citations

- `backupcmd`: [testudo backup](https://github.com/dateo/testudo/blob/main/cmd/testudo/backup_cmd.go)

[^backupcmd]: testudo backup
