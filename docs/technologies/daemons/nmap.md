---
type: Technology
title: "nmap"
description: "Active scans: scan jobs run nmap and turn its results into device evidence."
tech: run:nmap
status: draft
tags: [discovery, scanning]
sources:
  - id: nmap
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/nmap.go"
    title: "Running nmap"
  - id: scanjob
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/scanjob.go"
    title: "Scan jobs"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# nmap

nmap is the network scanner: host discovery, port scanning, service and version detection, OS fingerprinting.

## Why Testudo uses it

Passive observation does not see a device that does not talk. nmap's service and OS detection is far better than anything worth rewriting.

## How Testudo uses it

A scan job runs nmap with XML output; ports, services and OS guesses become evidence on the device (OS evidence ranks above DHCP fingerprints).[^nmap][^scanjob] Scans are off unless a job asks for one. See [discovery and inventory](../../architecture/discovery-and-inventory.md).

## Debugging

- The scan job's log shows the exact command line; run it by hand with `-oX -` to see what Testudo parsed.
- OS detection (`-O`) needs raw sockets, so it needs privileges a plain user does not have.

## Upstream

- [nmap](https://nmap.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `nmap` | the host's | the distribution package's | `internal/discovery/nmap.go` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `nmap`: [Running nmap](https://github.com/dateo/testudo/blob/main/internal/discovery/nmap.go)
- `scanjob`: [Scan jobs](https://github.com/dateo/testudo/blob/main/internal/discovery/scanjob.go)

[^nmap]: Running nmap
[^scanjob]: Scan jobs
