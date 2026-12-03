---
type: Technology
title: "gopacket"
description: "Packet decoding for capture and passive discovery: Ethernet, IP, TCP, UDP, ARP and DHCP layers."
tech: go:github.com/google/gopacket
status: draft
tags: [capture, discovery]
sources:
  - id: capture
    resource: "https://github.com/dateo/testudo/blob/main/internal/capture/capture.go"
    title: "Capture"
  - id: dhcpsniff
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/dhcpsniff.go"
    title: "DHCP fingerprints"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# gopacket

gopacket is Google's packet decoding library for Go: layers, flows and pcap reading and writing.

## Why Testudo uses it

Decoding protocols correctly is tedious and error-prone; gopacket's layers are tested and fast.

## How Testudo uses it

The capture reads packets from AF_PACKET sockets and decodes them with gopacket's layers; passive discovery decodes DHCP requests for fingerprints.[^capture][^dhcpsniff]

## Debugging

- A pcap written by Testudo opens in Wireshark to compare what was decoded.

## Upstream

- [gopacket](https://github.com/google/gopacket)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/google/gopacket` | v1.1.19 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `capture`: [Capture](https://github.com/dateo/testudo/blob/main/internal/capture/capture.go)
- `dhcpsniff`: [DHCP fingerprints](https://github.com/dateo/testudo/blob/main/internal/discovery/dhcpsniff.go)

[^capture]: Capture
[^dhcpsniff]: DHCP fingerprints
