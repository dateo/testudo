---
type: Technology
title: "go-spiffe"
description: "The SPIFFE library for Go: SPIFFE IDs, X.509 and JWT SVIDs, trust bundles, the Workload API client and TLS configurations that authorize peers by SPIFFE ID."
tech: go:github.com/spiffe/go-spiffe/v2
status: draft
tags: [spiffe, identity, tls]
sources:
  - id: spiffeids
    resource: "https://github.com/dateo/testudo/blob/main/internal/spiffeids/"
    title: "SPIFFE IDs"
  - id: design
    resource: "../../decisions/0051-spiffe-spire-design.md"
    title: "ADR 0051: SPIFFE and SPIRE in Testudo; the technical design"
timestamp: "2026-12-19T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-19T00:00:00Z }
---

# go-spiffe

go-spiffe is the SPIFFE project's own Go library. It parses and builds SPIFFE IDs (`spiffeid`), verifies X.509 and JWT SVIDs against trust bundles (`x509svid`, `jwtsvid`, `x509bundle`, `spiffebundle`), talks to a SPIRE agent's Workload API (`workloadapi`), and builds `crypto/tls` configurations whose peer check is a SPIFFE ID (`tlsconfig`).

## Why Testudo uses it

Testudo gives its components and the workloads it protects SPIFFE identities from SPIRE ([ADR 0051](../../decisions/0051-spiffe-spire-design.md)).[^design] go-spiffe is the reference implementation of the SPIFFE standards, so IDs and SVIDs are checked the way every other SPIFFE consumer checks them.

## How Testudo uses it

- `internal/spiffeids` builds and checks the IDs of ADR 0054 with `spiffeid`.[^spiffeids]
- Later: the engine's SVID from the local agent through `workloadapi`, mTLS listeners with `tlsconfig`, and SVID checks at forward-auth.

## Debugging

- An ID refused with "is not a lowercase UUID": IDs carry model UUIDs in their canonical form only.
- A trust domain refused: trust domain names are lowercase letters, digits, `.`, `-` and `_`.

## Upstream

- [spiffe/go-spiffe](https://github.com/spiffe/go-spiffe)
- [The SPIFFE standards](https://github.com/spiffe/spiffe/tree/main/standards)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/spiffe/go-spiffe/v2` | v2.11.0 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `spiffeids`: [SPIFFE IDs](https://github.com/dateo/testudo/blob/main/internal/spiffeids/)
- `design`: [ADR 0051: SPIFFE and SPIRE in Testudo; the technical design](../../decisions/0051-spiffe-spire-design.md)
