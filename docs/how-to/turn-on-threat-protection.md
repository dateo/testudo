---
type: How-to
title: "Turn on threat protection"
description: "The IPS inspecting chosen zones, threat lists from well-known sources, and early drop of listed sources on the uplinks."
status: draft
tags: [ips, intel, xdp]
sources:
  - id: wizards
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js"
    title: "The wizards"
  - id: ipsstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/ipsstage/stage.go"
    title: "The IPS stage"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Turn on threat protection

Needs [Suricata](../technologies/daemons/suricata.md) for the IPS. Disable Debian's own
unit first: `systemctl disable --now suricata`.

## With the wizard

Start **Threat protection** from Policy › [Threat prevention](../features/policy/threat-prevention.md).[^wizards]

1. **Inspect:** the zones whose traffic the IPS inspects, and whether it
   drops what its rules drop (inline, IPS) or only reports a copy (IDS).
2. **Threat lists:** free sources to add, refreshed at their own pace,
   and the categories of names to drop (command and control, malware,
   phishing, botnets).
3. **Early drop:** the uplink devices where listed sources are dropped
   before the firewall (empty skips it), and how many new connections a
   source may open per second.
4. **Review**, create and apply.

## What it makes

- an [intelligence source](../model/intel_source.md) per list;
- an [IPS policy](../model/ips_policy.md) `threat-protection` with the zones, the mode and
  the categories;
- with uplinks, a threat alias of the categories c2, botnet and attacker,
  and an [XDP filter](../model/xdp_filter.md) that drops them in the driver (see
  [eBPF](../technologies/go/ebpf.md)).

Suricata runs as `testudo-ips.service` while a policy wants it, with its
configuration, rules and command line in `/var/lib/testudo/ips`; it keeps
inspecting while Testudo restarts.[^ipsstage] Applications (on the same
page) drops or accepts connections by application and server name where
the IPS inspects inline. Members of a cluster copy the leader's rule
sources instead of downloading them.

## Check it

Its events are in `/var/lib/testudo/ips/eve.json` and the logs; its own
log in `journalctl -u testudo-ips`.

# Citations

- `wizards`: [The wizards](https://github.com/dateo/testudo/blob/main/internal/web/assets/wizards.js)
- `ipsstage`: [The IPS stage](https://github.com/dateo/testudo/blob/main/internal/ipsstage/stage.go)

[^wizards]: The wizards
[^ipsstage]: The IPS stage
