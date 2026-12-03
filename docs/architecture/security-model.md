---
type: Architecture
title: "The security model"
description: "How Testudo protects itself and what it manages: least privilege, secrets outside the model, commit-confirm, one decision for every permission, and an audit log of everything changed."
status: draft
tags: [security, permissions, secrets, audit]
sources:
  - id: privsep
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/protocol.go"
    title: "Privilege separation"
  - id: seccomp
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/seccomp_linux_amd64.go"
    title: "The helper's seccomp filter"
  - id: secrets
    resource: "https://github.com/dateo/testudo/blob/main/internal/secrets/secrets.go"
    title: "The secret store"
  - id: authz
    resource: "https://github.com/dateo/testudo/blob/main/internal/authz/authz.go"
    title: "One decision for every permission"
  - id: adr
    resource: "../decisions/0031-annotations-and-permissions.md"
    title: "ADR: model annotations and fine-grained permissions"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# The security model

```mermaid
flowchart TB
  U[Person or token] -->|session, MFA| A[authz.Decide:<br/>resource, action, field groups, scope]
  A -->|allowed| W[Change set]
  W --> CC[Commit-confirm:<br/>rolls back unless confirmed]
  CC --> HLP[Privileged helper:<br/>narrow operations, seccomp, write gate]
  A -.->|every decision| AU[(Audit log)]
  W -.-> AU
  SEC[(Secret store:<br/>keys and passwords, 0600)] -->|at render time| R[Renderers]
  W --> R --> CC
```

**In words:**

1. A person or a token signs in (local, host PAM, OIDC, SAML, LDAP,
   RADIUS or TACACS+, with TOTP).
2. Every change and every operational action is decided by one function,
   `authz.Decide`. It weighs the resource, the action, the field groups
   the change touches and the scope.[^authz] Each decision is audited.
3. A change that alters what runs rolls back unless confirmed.
4. Only the privileged helper touches the kernel. It holds two
   capabilities, runs under a seccomp filter, and refuses writes without
   `--allow-netops-write`.[^privsep][^seccomp]
5. Secrets never enter the model. Renderers fetch them from the secret
   store when they render.

# Rules that hold everywhere

- **No secret in the model, logs or SQLite.** WireGuard private and
  preshared keys, passwords and certificate keys live in the node's
  secret store (one file each, mode 0600, directory 0700). The model
  holds only the credential's name.[^secrets] In a cluster they replicate
  sealed.
- **Least privilege.** The engine, the console and the TUI run without
  capabilities. AppArmor profiles confine Kea, Unbound, chrony and
  strongSwan.
- **One decision.** Routes, model changes, operational actions and AI
  tool calls all go through `authz.Decide`.[^adr] A token or a role
  handed on is never wider than its maker. Personal data needs
  `view.personal`.
- **The management plane stays reachable.** Whatever the policy says, the
  input chain keeps established connections, loopback, ICMP, SSH, the
  console's port and the cluster's ports open.
- **Everything is audited.** The audit log names the person (`actor`)
  beside the process (`peer_uid`). The access-event log is
  hash-chained.

See [identity and permissions](identity-and-permissions.md) and
[privileged access](privileged-access.md).

# Citations

- `privsep`: [Privilege separation](https://github.com/dateo/testudo/blob/main/internal/privsep/protocol.go)
- `seccomp`: [The helper's seccomp filter](https://github.com/dateo/testudo/blob/main/internal/privsep/seccomp_linux_amd64.go)
- `secrets`: [The secret store](https://github.com/dateo/testudo/blob/main/internal/secrets/secrets.go)
- `authz`: [One decision for every permission](https://github.com/dateo/testudo/blob/main/internal/authz/authz.go)
- `adr`: [ADR: model annotations and fine-grained permissions](../decisions/0031-annotations-and-permissions.md)

[^privsep]: Privilege separation
[^seccomp]: The helper's seccomp filter
[^secrets]: The secret store
[^authz]: One decision for every permission
[^adr]: ADR: model annotations and fine-grained permissions
