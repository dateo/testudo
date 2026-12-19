---
type: Technology
title: "SPIRE API SDK and gRPC"
description: "The generated Go client of SPIRE's server API, and gRPC, which it and go-spiffe's Workload API client speak over local sockets."
tech: go:github.com/spiffe/spire-api-sdk, go:google.golang.org/grpc
status: draft
tags: [spiffe, spire, grpc]
sources:
  - id: spirectl
    resource: "https://github.com/dateo/testudo/blob/main/internal/spirectl/"
    title: "The registration controller"
  - id: adr0053
    resource: "../../decisions/0053-spiffe-registration-from-the-model.md"
    title: "ADR 0053: the model is the source of truth for registrations"
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# SPIRE API SDK and gRPC

spire-api-sdk is the SPIRE project's generated Go code for the server's and agent's APIs (entries, agents, bundles, trust domains, the Delegated Identity API). The APIs are gRPC services, so the SDK brings gRPC and Protocol Buffers with it; go-spiffe's Workload API client speaks gRPC too.

## Why Testudo uses it

The model is the source of truth for SPIRE's registration entries ([ADR 0053](../../decisions/0053-spiffe-registration-from-the-model.md)).[^adr0053] The controller on the leader keeps the server's entries in step through the server's Entry API, the interface SPIRE supports for that; its command line is not one.

## How Testudo uses it

- `internal/spirectl` lists, creates, updates and deletes entries over the server's local socket, `/run/testudo-spire/server/private/api.sock`, without TLS: SPIRE treats every caller on that socket as an admin, and only root and the server reach its directory.[^spirectl]
- Entry IDs are Testudo's own (`testudo-<kind>-<hash>`), the same on every leader, so a reconcile after a failover changes nothing that is already right.
- gRPC runs only over local UNIX sockets: the SPIRE server's API and the agent's Workload API. Testudo serves no gRPC.

## Debugging

- `spire-server entry show -socketPath /run/testudo-spire/server/private/api.sock` lists what the controller wrote. An entry whose ID does not start with `testudo-` is removed at the next reconcile.
- "connection refused" on the socket: the server is not running on this node; it runs on the cluster's leader only.

## Upstream

- [spiffe/spire-api-sdk](https://github.com/spiffe/spire-api-sdk)
- [grpc/grpc-go](https://github.com/grpc/grpc-go)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/spiffe/spire-api-sdk` | v1.16.1 | Apache-2.0 | `go.mod` |
| `google.golang.org/grpc` | v1.85.1 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `spirectl`: [The registration controller](https://github.com/dateo/testudo/blob/main/internal/spirectl/)
- `adr0053`: [ADR 0053: the model is the source of truth for registrations](../../decisions/0053-spiffe-registration-from-the-model.md)
