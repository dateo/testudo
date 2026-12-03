---
type: Technology
title: "tcpdump"
description: "Packet captures on demand: the helper runs tcpdump for selective captures, with the file limited and rotated."
tech: run:tcpdump
status: draft
tags: [capture, pcap]
sources:
  - id: tcpdump
    resource: "https://github.com/dateo/testudo/blob/main/internal/capture/tcpdump.go"
    title: "Running tcpdump"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# tcpdump

tcpdump captures packets with libpcap and writes them as pcap files, filtered by a BPF expression.

## Why Testudo uses it

Testudo never stores all packets; a capture is the exception, for an incident or an operator's question. tcpdump is on every system and its files open in Wireshark.

## How Testudo uses it

A capture runs tcpdump as its own process group through the helper, with a filter and a file size limit (`-C`).[^tcpdump] The capture file is offered for download in the console.

## Debugging

- A capture that stays empty: the interface (`any` sees everything but loses link headers) and the filter.
- `tcpdump -r <file> -nn` reads a capture back on the node.

## Upstream

- [tcpdump](https://www.tcpdump.org/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `tcpdump` | the host's | the distribution package's | `cmd/testudo/helper_cmd.go` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `tcpdump`: [Running tcpdump](https://github.com/dateo/testudo/blob/main/internal/capture/tcpdump.go)

[^tcpdump]: Running tcpdump
