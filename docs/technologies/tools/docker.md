---
type: Technology
title: "Docker (the netns test image)"
description: "The privileged container the real-kernel tests run in."
tech: tool:docker
status: draft
tags: [testing]
sources:
  - id: netns
    resource: "https://github.com/dateo/testudo/blob/main/scripts/netns-tests.sh"
    title: "The real-kernel test runner"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Docker (the netns test image)

Docker runs containers; a privileged container can create network namespaces, nftables tables and interfaces without touching the host's.

## Why Testudo uses it

Unprivileged user namespaces are often blocked; the container is the reliable way to give the tests a kernel of their own.

## How Testudo uses it

`scripts/netns-tests.sh` builds or reuses the image and runs the listed real-kernel tests in it; the image tag is in the facts below.[^netns] See [testing](../../development/testing/index.md).

## Debugging

- `sh scripts/netns-image/build.sh testudo-netns:<n>` rebuilds the image the script asks for (the Dockerfile's `runtime` stage).
- Do not run two netns suites at the same time on one host.

## Upstream

- [Docker](https://docs.docker.com/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `Docker` | the host's; test image testudo-netns:12 | Apache-2.0 | `scripts/netns-tests.sh` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `netns`: [The real-kernel test runner](https://github.com/dateo/testudo/blob/main/scripts/netns-tests.sh)

[^netns]: The real-kernel test runner
