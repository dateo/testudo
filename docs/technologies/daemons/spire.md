---
type: Technology
title: "SPIRE"
description: "The SPIFFE runtime: a server that issues identities for the cluster's trust domain and an agent on every node that attests processes and hands them their SVIDs."
tech: other:spire
status: draft
tags: [spiffe, identity, daemons]
sources:
  - id: sources
    resource: "https://github.com/dateo/testudo/blob/main/packaging/spire/SOURCES"
    title: "The SPIRE release Testudo ships"
  - id: build
    resource: "https://github.com/dateo/testudo/blob/main/scripts/spire/build.sh"
    title: "Building the package"
  - id: adr0052
    resource: "../../decisions/0052-spire-on-the-appliance.md"
    title: "ADR 0052: SPIRE on the appliance"
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# SPIRE

SPIRE is the SPIFFE project's runtime. A **server** holds the trust domain's signing keys and the registration entries; an **agent** on each machine proves to the server which machine it is (node attestation), works out which process asks it for an identity (workload attestation), and hands that process its X.509 and JWT SVIDs over the Workload API, rotating them before they expire.

## Why Testudo uses it

Testudo's components and the workloads it protects need SPIFFE identities, and SPIRE is how they are issued, attested and rotated the way auditors and other SPIFFE deployments know ([ADR 0052](../../decisions/0052-spire-on-the-appliance.md)).[^adr0052]

## How Testudo uses it

- The package `testudo-spire` holds upstream's static musl release (version and SHA-256 pinned in `packaging/spire/SOURCES`[^sources]) under `/usr/lib/testudo/spire/bin`, and two units, `testudo-spire-server.service` and `testudo-spire-agent.service`. `scripts/spire/build.sh` refuses a tarball without the pinned checksum and builds the same package byte for byte.[^build]
- Neither unit is enabled. Testudo writes `/var/lib/testudo-spire/server.conf` and `agent.conf` from its model and starts the agent on every node and the server on the Raft leader only, while SPIFFE is enabled.
- The server runs as `testudo-spire` with no capabilities; its datastore and keys are in `/var/lib/testudo-spire/server` (0700). Its API socket, `/run/testudo-spire/server/private/api.sock`, is reachable by root's group only: SPIRE treats every caller there as an admin.
- The agent runs as root with `CAP_SYS_PTRACE` and `CAP_DAC_READ_SEARCH` only, so its unix and systemd attestors can read other processes. Its Workload API socket is `/run/testudo-spire/agent/public/api.sock`, open to every local process by SPIRE's design; its admin socket is in a 0700 directory.

## Debugging

- `systemctl status testudo-spire-agent testudo-spire-server` and `journalctl -u testudo-spire-agent`: the units do not start while their configuration file is missing (`ConditionPathExists`).
- `/usr/lib/testudo/spire/bin/spire-server healthcheck -socketPath /run/testudo-spire/server/private/api.sock` on the leader; `spire-agent healthcheck -socketPath /run/testudo-spire/agent/public/api.sock` on any node.
- The installed release is in `/usr/share/doc/testudo-spire/SOURCE`.

## Upstream

- [spiffe/spire](https://github.com/spiffe/spire)
- [SPIRE documentation](https://spiffe.io/docs/latest/spire-about/)

## Facts

<!-- facts -->
<!-- /facts -->

# Citations

- `sources`: [The SPIRE release Testudo ships](https://github.com/dateo/testudo/blob/main/packaging/spire/SOURCES)
- `build`: [Building the package](https://github.com/dateo/testudo/blob/main/scripts/spire/build.sh)
- `adr0052`: [ADR 0052: SPIRE on the appliance](../../decisions/0052-spire-on-the-appliance.md)
