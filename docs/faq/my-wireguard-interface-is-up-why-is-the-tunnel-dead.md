---
type: FAQ
title: "My WireGuard interface is UP. Why is the tunnel dead?"
question: "My WireGuard interface is UP. Why is the tunnel dead?"
description: "Link state says nothing about WireGuard; the age of each peer's last handshake does."
status: draft
tags: [faq]
sources:
  - id: wireguard
    resource: "https://github.com/dateo/testudo/blob/main/internal/wireguard/"
    title: "The handshake anomaly"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# My WireGuard interface is UP. Why is the tunnel dead?

**Short answer:** Link state says nothing about WireGuard; the age of each peer's last handshake does.

A WireGuard interface is up as soon as it exists. Whether a peer is connected shows only in its last handshake, which Testudo reads over generic netlink: WARN after 180 s, ERROR after 300 s, CRITICAL when never established.[^wireguard]

**Read more:** [A WireGuard peer has no handshake](../operations/runbooks/wireguard-no-handshake.md).

# Citations

- `wireguard`: [The handshake anomaly](https://github.com/dateo/testudo/blob/main/internal/wireguard/)

[^wireguard]: The handshake anomaly
